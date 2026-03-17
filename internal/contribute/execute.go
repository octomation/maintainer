package contribute

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"strings"
	"time"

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
	Forecast                 []time.Time `json:",omitempty"`
	Account, Project, Branch string
	Git                      *history  `json:",omitempty"`
	LocalSHA                 string    `json:",omitempty"`
	Stamp                    string    `json:",omitempty"`
	Tree                     string    `json:",omitempty"`
	Days                     vector    `json:",omitempty"`
	Previous                 *state    `json:",omitempty"`
	Observed                 *snapshot `json:",omitempty"`
	Pending                  *receipt  `json:",omitempty"`
	ResetID, Reason          string
	TelemetryGaps            int64
}
type runner struct {
	store
	telemetry
	viewer gh.PushIdentity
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
		c, e = inspect(ctx)
		if e != nil {
			return e
		}
		r.result.Project, r.result.Branch = c.Repo, c.Branch
	}
	r.viewer, e = r.src.PushViewer(ctx, c.Email)
	if e != nil {
		return e
	}
	r.result.Account = r.viewer.Login
	return r.locked(func() error {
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
		current, e := r.observe(ctx, p.Repo, p.Branch, dates(p.Days))
		if e == nil {
			r.result.Observed = &current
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

func (r *runner) baseline(ctx context.Context, c checkout, h history, l limits) (snapshot, error) {
	for k, n := range h.Ahead {
		if l[k] == 0 {
			return snapshot{}, fmt.Errorf("%s: %d ahead without permission", k, n)
		}
	}
	keys := dates(l)
	ctx, cancel := context.WithTimeout(ctx, budget)
	defer cancel()
	start := r.now()
	for i := 0; ; i++ {
		s, e := r.observe(ctx, c.Repo, c.Branch, keys)
		if e != nil {
			return s, e
		}
		r.result.Observed = &s
		if s.ID.Tip != h.Remote {
			return s, fmt.Errorf("remote tip %s differs from GitHub %s", h.Remote, s.ID.Tip)
		}
		var drift error
		for _, k := range keys {
			old, ok := r.st.Dates[k]
			if !ok {
				continue
			}
			got := s.Values[k]
			previous, known := old.Repositories[s.ID.RepositoryID]
			if old.Profile != got.Profile || known && previous != got.Repository {
				drift = fmt.Errorf("%s: previous profile %d, repository %d (known=%t), current %+v; inspect prune", k, old.Profile, previous, known, got)
				break
			}
		}
		if drift == nil {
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
	if create != (o.Message != "") || strings.Contains(strings.ToLower(o.Message), "co-authored-by:") {
		return errors.New("supply files and one sole-author message together")
	}
	if !create && h.Head == h.Remote && o.forecast == 0 {
		return errors.New("nothing ahead, provide -m and files")
	}
	before, e := r.baseline(ctx, c, h, o.limits)
	if e != nil {
		return e
	}
	if o.forecast > 0 {
		r.result.Action = "forecast"
		return r.forecast(o.limits, before.Values, h, o.forecast)
	}
	v, stamp, e := project(o.limits, before.Values, h.Ahead, h.After, create)
	r.result.Days = v
	if e != nil {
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
	if o.apply && (h.Head != h.Remote && o.ahead != h.Head || h.Head == h.Remote && o.ahead != "") {
		return fmt.Errorf("review the outgoing range, require --include-ahead %s only when ahead", h.Head)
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
	id, e := r.src.PushViewer(ctx, c.Email)
	if e != nil || id != r.viewer {
		return errors.Join(errors.New("author or viewer changed, inspect local HEAD"), e)
	}
	after, e := r.observe(ctx, c.Repo, c.Branch, dates(o.limits))
	if e != nil {
		return e
	}
	r.result.Observed = &after
	if after.ID != before.ID || !maps.Equal(before.Values, after.Values) {
		return fmt.Errorf("GitHub changed after inspection, check local HEAD %s and the outgoing range", sha)
	}
	if e = ready(ctx, c, sha); e != nil {
		return e
	}
	tip, e := remote(ctx, c)
	if e != nil || tip != h.Remote {
		return fmt.Errorf("remote drift from %s to %s: inspect before retrying", h.Remote, tip)
	}
	days := vector{}
	for key, d := range v {
		if d.Delta > 0 {
			days[key] = d
		}
	}
	p := &receipt{Viewer: r.viewer.ViewerID, Repository: before.ID.RepositoryID, Repo: c.Repo, Branch: c.Branch, Parent: h.Remote, SHA: sha, Days: days, Sent: r.now().UTC()}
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
func (r *runner) forecast(l limits, counts map[string]pair, h history, n int) error {
	days, _, err := project(l, counts, h.Ahead, h.After, false)
	r.result.Days = days
	if err != nil {
		return err
	}
	current := make(map[string]pair, len(days))
	for k, d := range days {
		current[k] = d.Expected
	}
	anchor := h.After
	for i := range n {
		_, stamp, err := project(l, current, nil, anchor, true)
		if err != nil {
			return fmt.Errorf("item %d of %d: %w", i+1, n, err)
		}
		key := stamp.Format(time.DateOnly)
		d := days[key]
		d.Delta++
		d.Expected = d.Expected.add(1)
		days[key] = d
		current[key] = d.Expected
		r.result.Forecast = append(r.result.Forecast, stamp)
		anchor = stamp.Add(time.Second)
	}
	return nil
}
