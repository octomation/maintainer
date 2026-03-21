package contribute

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestRecovery(t *testing.T) {
	s, f, o := fixture(t)
	ctx := t.Context()
	r := simulated(s, f)
	// Receive the objects, then lose the response.
	require.NoError(t, os.WriteFile("git", []byte(`#!/bin/sh
if [ "$3" = remote ] && [ "$4" = get-url ]; then echo https://github.com/example/project.git; exit 0; fi
PATH="$ORIGINAL_PATH"
export PATH
if [ "$3" = push ]; then echo push >>sent; git "$@"; exit 1; fi
exec git "$@"
`), 0700))
	require.ErrorContains(t, r.run(ctx, "push", o), "outcome unknown")
	st, e := s.get("id")
	require.NoError(t, e)
	require.Equal(t, gitOK(t, "rev-parse", "HEAD"), st.Pending.SHA)
	gitOK(t, "--git-dir=remote.git", "update-ref", "refs/heads/main", st.Pending.Parent)
	f.values[first] = 5
	require.ErrorContains(t, simulated(s, f).run(ctx, "push", options{check: true}), "uncertain")
	gitOK(t, "--git-dir=remote.git", "update-ref", "refs/heads/main", st.Pending.SHA)
	// Persist the Git acknowledgement even if the next calendar read fails.
	f.readErr = context.DeadlineExceeded
	require.ErrorIs(t, simulated(s, f).run(ctx, "push", options{check: true}), f.readErr)
	st, e = s.get("id")
	require.NoError(t, e)
	require.True(t, st.Pending.Accepted)
	f.readErr = nil
	f.values[first] = 4
	blocked := simulated(s, f)
	start := blocked.now()
	require.ErrorContains(t, blocked.run(ctx, "push", options{check: true}), "5 polls")
	require.Equal(t, 55*time.Second, blocked.now().Sub(start))
	st, e = s.get("id")
	require.NoError(t, e)
	require.Equal(t, 5, st.Pending.Attempts)
	require.ErrorContains(t, simulated(s, f).run(ctx, "push", o), "5 polls")
	f.values[first] = 5
	require.NoError(t, simulated(s, f).run(ctx, "push", options{check: true}))
	sent, e := os.ReadFile("sent")
	require.NoError(t, e)
	require.Equal(t, "push\n", string(sent))
	// Another repository filled the last slot on Sunday.
	st, e = s.get("id")
	require.NoError(t, e)
	b := simulated(s, f)
	b.st = st
	b.record(&receipt{Repo: "B", Days: vector{first: {Expected: 25}}})
	require.NoError(t, s.save(stateName("id"), b.st))
	f.values[first] = 25
	o.apply = false
	o.Paths = []string{"b"}
	a := simulated(s, f)
	require.NoError(t, a.run(ctx, "push", o))
	require.Equal(t, second, a.result.Stamp[:10])
	f.values[first] = 26
	a = simulated(s, f)
	require.NoError(t, a.run(ctx, "push", o))
	require.Equal(t, 26, a.result.Adjustments[first].Observed)
	require.Equal(t, second, a.result.Stamp[:10])
	p := simulated(s, f)
	require.NoError(t, p.run(ctx, "prune", options{}))
	require.ErrorContains(t, p.run(ctx, "prune", options{discard: "wrong"}), "state changed")
	require.NoError(t, p.run(ctx, "prune", options{discard: p.result.ResetID}))
	require.NoFileExists(t, s.path(stateName("id")))
}

func TestPartialObservation(t *testing.T) {
	s, f, _ := fixture(t)
	ctx := t.Context()

	r := simulated(s, f)
	r.viewer, _ = f.Viewer(ctx)
	v, _, e := project(limits{first: 6, second: 6}, f.values, map[string]int{first: 1, second: 1}, time.Time{}, time.Time{}, false)
	require.NoError(t, e)
	r.st = state{Viewer: "id", Dates: map[string]confirmed{}, Pending: &receipt{Viewer: "id", Repo: "example/project", Branch: "main", Accepted: true, SHA: "tip", Days: v, Sent: r.now()}}
	wait := r.wait
	r.wait = func(ctx context.Context, d time.Duration) error {
		if d == 5*time.Second {
			f.values[first] = 5
		} else {
			f.values[second] = 5
		}
		return wait(ctx, d)
	}
	require.NoError(t, r.confirm(ctx, false))
	require.Len(t, r.st.Dates, 2)
}

func TestOtherWorktree(t *testing.T) {
	s, f, o := fixture(t)
	ctx := t.Context()
	gitOK(t, "worktree", "add", "-b", "another", "other-tree")
	t.Chdir("other-tree")
	require.NoError(t, s.locked(func() error {
		second, err := openStore()
		require.NoError(t, err)
		require.ErrorIs(t, simulated(second, f).run(ctx, "push", o), errBusy)
		return nil
	}))
}

func TestExistingOnly(t *testing.T) {
	s, f, o := fixture(t)
	ctx := t.Context()
	ahead(t, first+"T08:00:00Z")
	head := gitOK(t, "rev-parse", "HEAD")
	o.change = change{}
	require.ErrorContains(t, simulated(s, f).run(ctx, "push", o), "include-ahead")
	o.ahead = head
	r := simulated(s, f)
	r.wait = func(context.Context, time.Duration) error { f.values[first] = 5; return nil }
	require.NoError(t, r.run(ctx, "push", o))
	require.Equal(t, head, gitOK(t, "rev-parse", "origin/main"))
}

func TestSeriesForecast(t *testing.T) {
	s, f, o := fixture(t)
	ctx := t.Context()
	ahead(t, first+"T10:00:00Z")
	head := gitOK(t, "rev-parse", "HEAD")
	o.change = change{}
	o.apply = false
	f.values[first] = 23
	o.limits[first] = 25
	o.forecast = 3
	r := simulated(s, f)
	require.NoError(t, r.run(ctx, "push", o))
	require.Len(t, r.result.Forecast, 3)
	for i, d := range []string{first, second, second} {
		stamp := r.result.Forecast[i]
		require.Equal(t, d, stamp.Format(time.DateOnly))
		if i > 0 {
			require.True(t, stamp.After(r.result.Forecast[i-1]))
		}
	}
	require.Equal(t, 1, r.result.Days[first].Ahead)
	require.Equal(t, 25, r.result.Days[first].Expected)
	require.Equal(t, 6, r.result.Days[second].Expected)
	o.forecast++
	r = simulated(s, f)
	require.ErrorContains(t, r.run(ctx, "push", o), "item 4 of 4")
	require.Len(t, r.result.Forecast, 3)
	require.Equal(t, head, gitOK(t, "rev-parse", "HEAD"))
	require.NotEqual(t, head, gitOK(t, "rev-parse", "origin/main"))
	require.NoFileExists(t, s.path(stateName("id")))
}
