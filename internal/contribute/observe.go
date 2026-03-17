package contribute

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"time"

	"golang.org/x/sync/errgroup"

	cal "go.octolab.org/toolset/maintainer/internal/model/github/contribution"
	gh "go.octolab.org/toolset/maintainer/internal/service/github"
)

type source interface {
	PushViewer(context.Context, string) (gh.PushIdentity, error)
	PushCount(context.Context, string, string, time.Time) (gh.PushIdentity, int, error)
	ExactYear(context.Context, string, int, []string) (cal.HeatMap, []string, error)
	CheckBoundary(context.Context, string, time.Time, int) error
}
type snapshot struct {
	ID     gh.PushIdentity
	Values map[string]pair
}

func (r *runner) observe(ctx context.Context, repo, branch string, keys []string) (snapshot, error) {
	out := snapshot{Values: map[string]pair{}}
	ids := make([]gh.PushIdentity, len(keys))
	totals := make([]int, len(keys))
	heat := cal.HeatMap{}
	years := map[int]bool{}
	for _, key := range keys {
		years[dayOf(key).Year()] = true
	}
	g, ctx := errgroup.WithContext(ctx)
	g.SetLimit(3)
	g.Go(func() error {
		ctx, end := r.span(ctx, "profile")
		defer end()
		for y := range years {
			h, bad, e := r.src.ExactYear(ctx, r.viewer.Login, y, keys)
			if e != nil {
				return fmt.Errorf("profile for %d: %w", y, e)
			}
			for _, k := range keys {
				d := dayOf(k)
				if d.Year() != y {
					continue
				}
				n, ok := h[d]
				if !ok || slices.Contains(bad, d.Format("2006-01")) {
					return fmt.Errorf("%s: incomplete UTC calendar", k)
				}
				if e = r.src.CheckBoundary(ctx, r.viewer.Login, d, int(n)); e != nil {
					return fmt.Errorf("%s: %w", k, e)
				}
				heat[d] = n
			}
		}
		return nil
	})
	for i, k := range keys {
		g.Go(func() error {
			ctx, end := r.span(ctx, "repository")
			defer end()
			id, n, e := r.src.PushCount(ctx, repo, branch, dayOf(k))
			if e != nil {
				return fmt.Errorf("%s %s: %w", repo, k, e)
			}
			ids[i], totals[i] = id, n
			return nil
		})
	}
	if e := g.Wait(); e != nil {
		return out, e
	}
	for i, k := range keys {
		id := ids[i]
		if id.ViewerID != r.viewer.ViewerID || id.Login != r.viewer.Login || id != ids[0] {
			return out, errors.New("inconsistent account, repository or default branch tip")
		}
		out.ID = id
		out.Values[k] = pair{int(heat[dayOf(k)]), totals[i]}
	}
	return out, nil
}

func sleep(ctx context.Context, d time.Duration) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(d):
		return nil
	}
}

const budget = time.Minute

var backoff = []time.Duration{5 * time.Second, 8 * time.Second, 12 * time.Second, 15 * time.Second, 15 * time.Second}

// A later invocation may take one fresh observation after the original
// budget expires. It cannot start another retry loop or resend the push.
func (r *runner) confirm(ctx context.Context, checkNow bool) error {
	p := r.st.Pending
	if p == nil {
		return nil
	}
	deadline := p.Sent.Add(budget)
	left := func() time.Duration { return deadline.Sub(r.now()) }
	limit := left()
	if checkNow && limit <= 0 {
		limit = budget
	}
	if limit <= 0 {
		return context.DeadlineExceeded
	}
	ctx, cancel := context.WithTimeout(ctx, min(limit, budget))
	defer cancel()
	for {
		if !checkNow {
			if p.Attempts >= len(backoff) || left() <= backoff[p.Attempts] {
				return fmt.Errorf("confirmation stopped after %d polls (60s budget), inspect with push --check", p.Attempts)
			}
			wait, end := r.span(ctx, "sleep")
			err := r.wait(wait, backoff[p.Attempts])
			end()
			if err != nil {
				return err
			}
			p.Attempts++
			if err := r.save(stateName(r.viewer.ViewerID), r.st); err != nil {
				return err
			}
		}
		actual, e := r.observe(ctx, p.Repo, p.Branch, dates(p.Days))
		if e != nil {
			return e
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if !checkNow && left() <= 0 {
			return context.DeadlineExceeded
		}
		done, e := r.observeReceipt(ctx, actual)
		if e != nil {
			return e
		}
		if done {
			r.record(p)
			r.st.Pending = nil
		}
		if e = r.save(stateName(r.viewer.ViewerID), r.st); e != nil {
			return e
		}
		if done {
			return nil
		}
		if left() <= 0 {
			return errors.New("previous forecast still outstanding, inspect before prune")
		}
		checkNow = false
	}
}

func (r *runner) observeReceipt(ctx context.Context, actual snapshot) (bool, error) {
	p := r.st.Pending
	r.result.Observed = &actual
	if actual.ID.RepositoryID != p.Repository || actual.ID.Tip != p.SHA {
		return false, fmt.Errorf("%s: expected remote %s, got %s, publication uncertain", p.Repo, p.SHA, actual.ID.Tip)
	}
	all := true
	for _, k := range dates(p.Days) {
		v := p.Days[k]
		got, ok := actual.Values[k]
		if !ok {
			return false, fmt.Errorf("missing %s", k)
		}
		equal, e := compare(k, v, got)
		if e != nil {
			return false, e
		}
		if !equal {
			all = false
		}
		if got.Profile > v.Seen.Profile {
			r.lag(ctx, "profile observed", p.Sent)
		}
		if got.Repository > v.Seen.Repository {
			r.lag(ctx, "repository observed", p.Sent)
		}
		v.Seen = got
		p.Days[k] = v
	}
	return all, nil
}

func (r *runner) record(p *receipt) {
	for day, delta := range p.Days {
		prev := r.st.Dates[day]
		prev.Repositories = maps.Clone(prev.Repositories)
		if prev.Repositories == nil {
			prev.Repositories = map[string]int{}
		}
		prev.Profile = delta.Expected.Profile
		prev.Repositories[p.Repository] = delta.Expected.Repository
		prev.At = r.now().UTC()
		r.st.Dates[day] = prev
	}
}
