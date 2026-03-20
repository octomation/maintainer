package contribute

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	cal "go.octolab.org/toolset/maintainer/internal/model/github/contribution"
	gh "go.octolab.org/toolset/maintainer/internal/service/github"
)

type source interface {
	Viewer(context.Context) (gh.Viewer, error)
	ExactYear(context.Context, string, int, []string) (cal.HeatMap, []string, error)
	CheckBoundary(context.Context, string, time.Time, int) error
}
type snapshot map[string]int

// One calendar reconstruction per year, irrespective of the number of days.
func (r *runner) observe(ctx context.Context, keys []string) (snapshot, error) {
	ctx, end := r.span(ctx, "profile")
	defer end()
	out := snapshot{}
	var heat cal.HeatMap
	var bad []string
	var year int
	for _, key := range keys {
		day := dayOf(key)
		if day.Year() != year {
			year = day.Year()
			var err error
			heat, bad, err = r.src.ExactYear(ctx, r.viewer.Login, year, keys)
			if err != nil {
				return nil, fmt.Errorf("profile for %d: %w", year, err)
			}
		}
		n, ok := heat[day]
		if !ok || slices.Contains(bad, key[:7]) {
			return nil, fmt.Errorf("%s: incomplete UTC calendar", key)
		}
		// Only weekly peak checks read the open day, for the current weekly peak.
		// An overlapping month check would query tomorrow. Dates that can
		// receive commits always go through the full boundary check.
		if day.Equal(r.now().UTC().Truncate(24 * time.Hour)) {
			out[key] = int(n)
			continue
		}
		if err := r.src.CheckBoundary(ctx, r.viewer.Login, day, int(n)); err != nil {
			return nil, fmt.Errorf("%s: %w", key, err)
		}
		out[key] = int(n)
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
	// A successful git push already acknowledged the exact ref update.
	// After a lost response, never infer delivery from an unrelated +1.
	if !p.Accepted {
		c, err := inspect(ctx)
		if err != nil || c.Repo != p.Repo || c.Branch != p.Branch {
			return fmt.Errorf("publication uncertain: run push --check in %s on %s", p.Repo, p.Branch)
		}
		tip, err := remote(ctx, c)
		if err != nil {
			return fmt.Errorf("%s: publication uncertain: %w", p.Repo, err)
		}
		if tip != p.SHA {
			return fmt.Errorf("%s: publication uncertain, expected remote %s, got %s", p.Repo, p.SHA, tip)
		}
		p.Accepted = true
		if err := r.save(stateName(p.Viewer), r.st); err != nil {
			return err
		}
	}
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
		actual, e := r.observe(ctx, dates(p.Days))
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
	r.result.Observed = actual
	all := true
	for _, k := range dates(p.Days) {
		v := p.Days[k]
		got, ok := actual[k]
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
		if got > v.Seen {
			r.lag(ctx, "profile observed", p.Sent)
		}
		v.Seen = got
		p.Days[k] = v
	}
	return all, nil
}

func (r *runner) record(p *receipt) {
	for day, delta := range p.Days {
		r.st.Dates[day] = confirmed{Profile: delta.Expected, At: r.now().UTC()}
	}
}
