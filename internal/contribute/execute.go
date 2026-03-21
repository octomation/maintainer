package contribute

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"time"

	"go.octolab.org/toolset/maintainer/internal/config"
	gh "go.octolab.org/toolset/maintainer/internal/service/github"
)

type options struct {
	change
	limits              limits
	forecast            int
	apply, check, local bool
	ahead, discard      string
}
type result struct {
	Action                   string
	Adjustments              map[string]adjustment   `json:",omitempty"`
	Inferred                 bool                    `json:",omitempty"`
	Targets                  map[string]weeklyTarget `json:",omitempty"`
	Forecast                 []time.Time             `json:",omitempty"`
	Account, Project, Branch string
	Git                      *history `json:",omitempty"`
	LocalSHA                 string   `json:",omitempty"`
	Stamp                    string   `json:",omitempty"`
	Tree                     string   `json:",omitempty"`
	Days                     vector   `json:",omitempty"`
	Previous                 *state   `json:",omitempty"`
	Observed                 snapshot `json:",omitempty"`
	Pending                  *receipt `json:",omitempty"`
	ResetID, Reason          string
	TelemetryGaps            int64
}
type runner struct {
	store
	telemetry
	sets   map[int][]int
	viewer gh.Viewer
	src    source
	st     state
	now    func() time.Time
	wait   func(context.Context, time.Duration) error
	result result
}

func (r *runner) run(ctx context.Context, action string, o options) error {
	if o.local && (action != "push" || o.apply || o.check || o.forecast != 0 || o.ahead != "" || o.Message == "" || len(o.Paths) == 0) {
		return errors.New("local commit requires dates, files and a message without publication flags")
	}
	var c checkout
	var e error
	if action == "push" && !o.check {
		home, _ := os.UserHomeDir()
		r.sets, e = config.ContributionTargets(os.Getenv, home)
		if e != nil {
			return e
		}
		c, e = inspect(ctx)
		if e != nil {
			return e
		}
		r.result.Project, r.result.Branch = c.Repo, c.Branch
	}
	return r.locked(func() error {
		r.viewer, e = r.src.Viewer(ctx)
		if e != nil {
			return e
		}
		r.result.Account = r.viewer.Login
		r.st, e = r.get(r.viewer.ViewerID)
		if e != nil {
			return e
		}
		if action == "prune" {
			return r.prune(ctx, o.discard)
		}
		if r.st.Pending != nil {
			r.result.Action = "confirm previous push"
			r.result.Pending = r.st.Pending
			if e = r.confirm(ctx, true); e != nil {
				return e
			}
			r.result.Pending = nil
			r.result.Observed = nil
		}
		if o.check {
			r.result.Action = "no outstanding push"
			r.result.Previous = &r.st
			return nil
		}
		return r.publish(ctx, c, o)
	})
}

func (r *runner) prune(ctx context.Context, discard string) error {
	r.result.Action = "inspect saved forecast"
	r.result.Previous = &r.st
	if r.st.Pending == nil && len(r.st.Dates) == 0 {
		return nil
	}
	id := fingerprint(r.st)
	r.result.ResetID = id
	if p := r.st.Pending; p != nil {
		current, e := r.observe(ctx, dates(p.Days))
		if e == nil {
			r.result.Observed = current
		} else if discard == "" {
			return fmt.Errorf("cannot verify outstanding publication: %w", e)
		}
	}
	if discard == "" {
		return nil
	}
	if discard != id {
		return errors.New("state changed, inspect prune again")
	}
	r.result.Action = "discard local forecast"
	return os.Remove(r.path(stateName(r.st.Viewer)))
}

func (r *runner) baseline(ctx context.Context, keys []string) (snapshot, error) {
	ctx, cancel := context.WithTimeout(ctx, budget)
	defer cancel()
	start := r.now()
	var previous snapshot
	var drift error
	for i := 0; ; i++ {
		s, e := r.observe(ctx, keys)
		if e != nil {
			return s, errors.Join(drift, e)
		}
		r.result.Observed = s
		drift = nil
		verified := map[string]adjustment{}
		for _, k := range keys {
			old, ok := r.st.Dates[k]
			if !ok {
				continue
			}
			if got := s[k]; old.Profile != got {
				if got > old.Profile && previous[k] == got {
					verified[k] = adjustment{old.Profile, got, "external increase verified by two consecutive profile reads"}
					continue
				}
				drift = fmt.Errorf("%s: previous profile %d, current %d; inspect prune", k, old.Profile, got)
				break
			}
		}
		previous = s
		if drift == nil {
			if len(verified) > 0 {
				if r.result.Adjustments == nil {
					r.result.Adjustments = map[string]adjustment{}
				}
				maps.Copy(r.result.Adjustments, verified)
			}
			return s, nil
		}
		if i == len(backoff) || r.now().Sub(start)+backoff[i] >= budget {
			return s, drift
		}
		if e = r.wait(ctx, backoff[i]); e != nil {
			return s, errors.Join(drift, e)
		}
	}
}

func (r *runner) publish(ctx context.Context, c checkout, o options) error {
	r.result.Action = "inspect outgoing commits"
	r.result.Previous = &state{Viewer: r.st.Viewer, Dates: maps.Clone(r.st.Dates)}
	h, e := inspectRange(ctx, c)
	r.result.Git = &h
	if e != nil {
		return e
	}
	create := len(o.Paths) > 0
	if create != (o.Message != "") || create && !validMessage(o.Message) {
		return errors.New("supply files and one sole-author message together")
	}
	if !create && h.Head == h.Remote && o.forecast == 0 {
		return errors.New("nothing ahead, provide -m and files")
	}
	if o.apply && (h.Head != h.Remote && o.ahead != h.Head || h.Head == h.Remote && o.ahead != "") {
		return fmt.Errorf("review the outgoing range, require --include-ahead %s only when ahead", h.Head)
	}
	now := r.now().UTC().Truncate(time.Second)
	if len(h.Ahead) > 0 && h.After.Add(-time.Second).After(now) {
		return errors.New("outgoing author time is in the future")
	}
	var before snapshot
	if len(o.limits) == 0 {
		if o.apply || o.local {
			return errors.New("pin forecast dates with --day or --week before writing")
		}
		r.result.Inferred = true
		need := o.forecast
		if create {
			need = 1
		}
		o.limits, before, e = r.infer(ctx, h, need, now)
	} else {
		for k, n := range h.Ahead {
			if o.limits[k] == 0 {
				return fmt.Errorf("%s: %d ahead without permission", k, n)
			}
		}
		before, e = r.baseline(ctx, dates(o.limits))
	}
	if e != nil {
		return e
	}
	if o.forecast > 0 {
		r.result.Action = "forecast"
		err := r.forecast(o.limits, before, h, o.forecast, now)
		if gap := r.chronology(ctx, h, before, r.result.Days, r.result.Forecast...); gap != nil {
			r.result.Forecast = nil
			r.result.Days = nil
			return gap
		}
		return err
	}
	v, stamp, e := project(o.limits, before, h.Ahead, h.After, now, create)
	r.result.Days = v
	if e != nil {
		return e
	}
	if e = r.chronology(ctx, h, before, v, stamp); e != nil {
		return e
	}
	s := step{change: o.change, Stamp: stamp}
	if create {
		base, err := read(ctx, "rev-parse", h.Head+"^{tree}")
		if err != nil {
			return err
		}
		s.Tree, e = tree(ctx, base, s.change)
		if e != nil {
			return e
		}
		r.result.Tree = s.Tree
		r.result.Stamp = stamp.Format(time.RFC3339)
	}
	r.result.Action = "preview"
	if !o.apply && !o.local {
		return nil
	}
	file := stateName(r.viewer.ViewerID)
	if !o.local {
		if e = r.save(file, r.st); e != nil {
			return e
		}
	}
	sha := h.Head
	if create {
		r.result.Action = "commit"
		sha, e = commit(ctx, c, h.Head, s)
		if e != nil {
			return e
		}
		r.result.LocalSHA = sha
	}
	if o.local {
		r.result.Action = "committed locally"
		return nil
	}
	r.result.Action = "recheck before push"
	tip, err := remote(ctx, c)
	if err != nil {
		return err
	}
	if tip != h.Remote {
		return fmt.Errorf("remote drift from %s to %s: inspect before retrying", h.Remote, tip)
	}
	keys := dates(before)
	after, err := r.observe(ctx, keys)
	if err != nil {
		return err
	}
	r.result.Observed = after
	for _, k := range keys {
		if before[k] != after[k] {
			return fmt.Errorf("%s: calendar changed after inspection from %d to %d, check local HEAD %s and forecast again", k, before[k], after[k], sha)
		}
	}
	if e = ready(ctx, c, sha); e != nil {
		return e
	}
	days := vector{}
	for key, d := range v {
		if d.Delta > 0 {
			days[key] = d
		}
	}
	p := &receipt{Viewer: r.viewer.ViewerID, Repo: c.Repo, Branch: c.Branch, Parent: h.Remote, SHA: sha, Days: days, Sent: r.now().UTC()}
	r.result.Action = "save intent"
	r.st.Pending = p
	if e = r.save(file, r.st); e != nil {
		return e
	}
	r.result.Pending = p
	r.result.Action = "push once"
	push, end := r.span(ctx, "push")
	e = send(push, c, h.Remote, sha)
	end()
	if e != nil {
		return fmt.Errorf("push outcome unknown, use push --check: %w", e)
	}
	p.Accepted = true
	p.Sent = r.now().UTC()
	if e = r.save(file, r.st); e != nil {
		return e
	}
	r.result.Action = "confirm push"
	if e = r.confirm(ctx, false); e != nil {
		return e
	}
	r.result.Action = "confirmed"
	r.result.Pending = nil
	return nil
}

// Forecast assumes each earlier push was confirmed. Only the first push
// includes the existing outgoing range. No slot is reserved by a forecast.
func (r *runner) forecast(l limits, counts map[string]int, h history, n int, now time.Time) error {
	days, _, err := project(l, counts, h.Ahead, h.After, now, false)
	r.result.Days = days
	if err != nil {
		return err
	}
	current := make(map[string]int, len(days))
	for k, d := range days {
		current[k] = d.Expected
	}
	anchor := h.After
	for i := range n {
		_, stamp, err := project(l, current, nil, anchor, now, true)
		if err != nil {
			return fmt.Errorf("item %d of %d: %w", i+1, n, err)
		}
		key := stamp.Format(time.DateOnly)
		d := days[key]
		d.Delta++
		d.Expected++
		days[key] = d
		current[key] = d.Expected
		r.result.Forecast = append(r.result.Forecast, stamp)
		anchor = stamp.Add(time.Second)
	}
	return nil
}
