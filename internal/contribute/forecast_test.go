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
