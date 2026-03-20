package contribute

import (
	"context"
	"io"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"go.octolab.org/toolset/maintainer/internal/config"
)

func TestMessageFlags(t *testing.T) {
	msg, err := joinMessage([]string{"subject", "  indented"})
	require.NoError(t, err)
	require.Equal(t, "subject\n\n  indented", msg)
	for _, body := range []string{"", "  ", "x\r", "x\x00", "x\x7f", "x\nCo-Authored-By: User", "x\nco-authored-by : User\nmore"} {
		cmd := Push(&config.Tool{})
		cmd.SetOut(io.Discard)
		cmd.SetErr(io.Discard)
		cmd.SetArgs([]string{"-m", "subject", "--message", body, "a"})
		require.ErrorContains(t, cmd.Execute(), "sole-author")
	}
}

func TestDirectMessage(t *testing.T) {
	s, f, o := fixture(t)
	msg, err := joinMessage([]string{"subject", "# body\nline", "Why this matters."})
	require.NoError(t, err)
	require.Equal(t, "subject\n\n# body\nline\n\nWhy this matters.", msg)
	o.Message = msg
	gitOK(t, "config", "commit.cleanup", "strip")
	r := simulated(s, f)
	require.NoError(t, r.run(t.Context(), "push", options{forecast: 1, limits: o.limits}))
	stamp := r.result.Forecast[0]
	r = simulated(s, f)
	r.wait = func(context.Context, time.Duration) error { f.values[first]++; return nil }
	require.NoError(t, r.run(t.Context(), "push", o))
	require.Equal(t, o.Message+"\n", gitOK(t, "--git-dir=remote.git", "log", "-1", "--format=%B"))
	require.True(t, utcMatch(gitOK(t, "log", "-1", "--format=%aI"), stamp))
}

func TestSpacing(t *testing.T) {
	anchor := dayOf(first).Add(5*time.Hour + 3*time.Second)
	r := runner{}
	require.NoError(t, r.forecast(limits{first: 50}, snapshot{first: 28}, history{After: anchor}, 6))
	gaps := map[time.Duration]bool{}
	for i, stamp := range r.result.Forecast {
		gap := stamp.Sub(anchor)
		require.GreaterOrEqual(t, gap, time.Duration(0))
		require.Less(t, gap, dayOf(first).Add(19*time.Hour).Sub(anchor)/time.Duration(22-i))
		gaps[gap] = true
		anchor = stamp.Add(time.Second)
	}
	require.Greater(t, len(gaps), 1)
	r = runner{}
	anchor = dayOf(first).Add(19*time.Hour - 2*time.Second)
	require.ErrorContains(t, r.forecast(limits{first: 50, second: 1}, snapshot{first: 48, second: 0}, history{After: anchor}, 4), "item 4 of 4")
	require.Equal(t, []time.Time{anchor, anchor.Add(time.Second)}, r.result.Forecast[:2])
	require.Equal(t, second, r.result.Forecast[2].Format(time.DateOnly))
}
