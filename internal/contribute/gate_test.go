package contribute

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	cal "go.octolab.org/toolset/maintainer/internal/model/github/contribution"
	gh "go.octolab.org/toolset/maintainer/internal/service/github"
)

type fake struct {
	values         snapshot
	reads, viewers int
	readErr        error
}

func (f *fake) Viewer(context.Context) (gh.Viewer, error) {
	f.viewers++
	return gh.Viewer{ViewerID: "id", Login: "me"}, nil
}
func (f *fake) ExactYear(context.Context, string, int, []string) (cal.HeatMap, []string, error) {
	f.reads++
	if f.readErr != nil {
		return nil, nil, f.readErr
	}
	h := cal.HeatMap{}
	for k, v := range f.values {
		h[dayOf(k)] = uint(v)
	}
	return h, nil, nil
}
func (f *fake) CheckBoundary(context.Context, string, time.Time, int) error { return nil }
func simulated(s store, f *fake) *runner {
	now := dayOf("2026-01-10")
	return &runner{store: s, src: f, now: func() time.Time { return now }, wait: func(_ context.Context, d time.Duration) error { now = now.Add(d); return nil }}
}
func gitOK(t *testing.T, args ...string) string {
	t.Helper()
	out, e := read(t.Context(), args...)
	require.NoError(t, e, args)
	return out
}
func ahead(t *testing.T, date string) {
	_, e := git(t.Context(), []string{"GIT_AUTHOR_DATE=" + date}, "commit", "--allow-empty", "-m", "outgoing")
	require.NoError(t, e)
}
func fixture(t *testing.T) (store, *fake, options) {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("XDG_CONFIG_HOME", "")
	for _, entry := range os.Environ() {
		k, _, _ := strings.Cut(entry, "=")
		if strings.HasPrefix(k, "GIT_") {
			v := os.Getenv(k)
			t.Cleanup(func() { require.NoError(t, os.Setenv(k, v)) })
			require.NoError(t, os.Unsetenv(k))
		}
	}
	t.Chdir(dir)
	ctx := t.Context()
	must := func(args ...string) { _, e := read(ctx, args...); require.NoError(t, e) }
	must("init", "-q", "-b", "main")
	must("config", "user.name", "Example")
	must("config", "user.email", "test@example.invalid")
	must("config", "commit.gpgsign", "false")
	must("init", "--bare", "-q", "-b", "main", "remote.git")
	_, e := git(ctx, []string{"GIT_AUTHOR_DATE=2025-12-28T00:00:00Z"}, "commit", "--allow-empty", "-m", "base")
	require.NoError(t, e)
	must("remote", "add", "origin", filepath.Join(dir, "remote.git"))
	must("push", "origin", "HEAD:refs/heads/main")
	real, e := read(ctx, "rev-parse", "--show-toplevel")
	require.NoError(t, e)
	require.NoError(t, os.WriteFile("git", []byte(`#!/bin/sh
if [ "$3" = remote ] && [ "$4" = get-url ]; then
 echo https://github.com/example/project.git
 exit 0
fi
PATH="$ORIGINAL_PATH"
export PATH
exec git "$@"
`), 0700))
	t.Setenv("ORIGINAL_PATH", os.Getenv("PATH"))
	t.Setenv("PATH", real+":"+os.Getenv("PATH"))
	for _, name := range []string{"a", "b", "other"} {
		require.NoError(t, os.WriteFile(name, []byte(name), 0600))
	}
	st, e := openStore()
	require.NoError(t, e)
	values := snapshot{first: 4, second: 4}
	for i := 2; i < 7; i++ {
		values[dayOf(first).AddDate(0, 0, i).Format(time.DateOnly)] = 0
	}
	return st, &fake{values: values}, options{change: change{"one", []string{"a"}}, limits: limits{first: 6, second: 6}, apply: true}
}
func TestHistory(t *testing.T) {
	for _, kind := range []string{"aligned", "ahead", "split", "overflow", "behind", "diverged", "offset", "coauthor", "hook", "sign", "disk", "index", "lease", "merge"} {
		t.Run(kind, func(t *testing.T) {
			s, f, o := fixture(t)
			ctx := t.Context()
			r := simulated(s, f)
			base := gitOK(t, "rev-parse", "HEAD")
			switch kind {
			case "ahead", "overflow", "split":
				f.values[first] = 23
				o.limits[first] = 25
				ahead(t, first+"T06:00:00Z")
				day := first
				if kind == "split" {
					day = second
					f.values[first] = 24
				}
				ahead(t, day+"T07:00:00Z")
				o.ahead = gitOK(t, "rev-parse", "HEAD")
				if kind == "overflow" {
					o.limits[first] = 5
				}
			case "behind", "diverged", "lease":
				ahead(t, first+"T06:00:00Z")
				gitOK(t, "push", "origin", "main")
				gitOK(t, "reset", "--hard", base)
				if kind == "diverged" || kind == "lease" {
					ahead(t, first+"T08:00:00Z")
				}
				if kind == "lease" {
					require.Error(t, send(ctx, checkout{Branch: "main"}, base, gitOK(t, "rev-parse", "HEAD")))
					return
				}
			case "merge":
				gitOK(t, "checkout", "-b", "side")
				ahead(t, first+"T06:00:00Z")
				gitOK(t, "checkout", "main")
				gitOK(t, "merge", "--no-ff", "side", "-m", "merge")
			case "offset":
				ahead(t, first+"T01:00:00+03:00")
			case "coauthor":
				gitOK(t, "commit", "--allow-empty", "-m", "Co-authored-by: A <a@example.invalid>")
			case "index":
				gitOK(t, "add", "b")
			case "sign":
				gitOK(t, "config", "commit.gpgsign", "true")
				gitOK(t, "config", "gpg.program", "false")
			case "hook":
				require.NoError(t, os.WriteFile(".git/hooks/pre-commit", []byte("#!/bin/sh\nexit 1\n"), 0700))
			case "disk":
				r.syncFile = func(*os.File) error { return os.ErrPermission }
			}
			head, index := gitOK(t, "rev-parse", "HEAD"), gitOK(t, "write-tree")
			wait := r.wait
			r.wait = func(ctx context.Context, d time.Duration) error {
				for k, v := range r.st.Pending.Days {
					f.values[k] = v.Expected
				}
				return wait(ctx, d)
			}
			e := r.run(ctx, "push", o)
			switch kind {
			case "aligned", "ahead", "split":
				require.NoError(t, e)
				require.Equal(t, "confirmed", r.result.Action)
				require.Equal(t, gitOK(t, "rev-parse", "HEAD"), gitOK(t, "rev-parse", "origin/main"))
				require.Nil(t, r.st.Pending)
				if kind != "aligned" {
					require.Equal(t, second, r.result.Stamp[:10])
					require.Equal(t, 3, r.result.Days[first].Delta+r.result.Days[second].Delta)
				}
			default:
				require.Error(t, e)
				require.Equal(t, head, gitOK(t, "rev-parse", "HEAD"))
				require.Equal(t, index, gitOK(t, "write-tree"))
				if kind == "behind" || kind == "diverged" {
					require.ErrorContains(t, e, kind)
				}
			}
		})
	}
}

func TestCalendarGate(t *testing.T) {
	s, f, o := fixture(t)
	ctx := t.Context()
	require.NoError(t, s.locked(func() error {
		require.ErrorIs(t, simulated(s, f).run(ctx, "push", o), errBusy)
		return nil
	}))
	require.Zero(t, f.viewers)
	require.Zero(t, f.reads)
	base := gitOK(t, "rev-parse", "HEAD")
	r := simulated(s, f)
	// Git accepts the author but the token account gets no credit.
	require.ErrorContains(t, r.run(ctx, "push", o), "5 polls")
	require.Equal(t, 1, f.viewers)
	require.Equal(t, 2+len(backoff), f.reads)
	tip := gitOK(t, "rev-parse", "HEAD")
	require.NotEqual(t, base, tip)
	require.Equal(t, tip, gitOK(t, "--git-dir=remote.git", "rev-parse", "refs/heads/main"))
	st, err := s.get("id")
	require.NoError(t, err)
	require.NotNil(t, st.Pending)
	require.Equal(t, tip, st.Pending.SHA)
	o.Paths = []string{"b"}
	require.ErrorContains(t, simulated(s, f).run(ctx, "push", o), "5 polls")
	require.Equal(t, tip, gitOK(t, "rev-parse", "HEAD"))
}

func TestSharedCalendar(t *testing.T) {
	// Two distinct origins, one state directory and one calendar.
	s, f, o := fixture(t)
	ctx := t.Context()
	for _, repo := range []string{"project", "second"} {
		if repo == "second" {
			gitOK(t, "init", "-q", "--bare", "-b", "main", "second.git")
			gitOK(t, "remote", "set-url", "origin", "second.git")
			gitOK(t, "push", "origin", "HEAD:main")
			script, err := os.ReadFile("git")
			require.NoError(t, err)
			require.NoError(t, os.WriteFile("git", []byte(strings.ReplaceAll(string(script), "project.git", "second.git")), 0700))
			o.Paths = []string{"b"}
		}
		r := simulated(s, f)
		before := f.values[first]
		r.wait = func(ctx context.Context, _ time.Duration) error {
			// No other process can observe or mutate the forecast mid-push.
			require.ErrorIs(t, simulated(s, f).run(ctx, "push", o), errBusy)
			f.values[first]++
			return nil
		}
		require.NoError(t, r.run(ctx, "push", o))
		require.Equal(t, "example/"+repo, r.result.Project)
		require.Equal(t, before, r.result.Days[first].Before)
		require.Equal(t, before+1, r.st.Dates[first].Profile)
	}
	require.Equal(t, 2, f.viewers)
	require.Equal(t, 6, f.values[first])
	f.values[first] = 25
	o.apply, o.Paths = false, []string{"other"}
	r := simulated(s, f)
	require.NoError(t, r.run(ctx, "push", o))
	require.Equal(t, second, r.result.Stamp[:10])
}
