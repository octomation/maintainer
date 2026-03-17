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
	values    map[string]pair
	tip, repo string
}

func (f *fake) PushViewer(context.Context, string) (gh.PushIdentity, error) {
	return gh.PushIdentity{ViewerID: "id", Login: "me"}, nil
}
func (f *fake) PushCount(ctx context.Context, repo, branch string, d time.Time) (gh.PushIdentity, int, error) {
	id, _ := f.PushViewer(ctx, "")
	id.RepositoryID = f.repo
	id.Tip = f.tip
	var e error
	if id.Tip == "" {
		id.Tip, e = remote(ctx, checkout{Branch: branch})
	}
	return id, f.values[d.Format(time.DateOnly)].Repository, e
}
func (f *fake) ExactYear(context.Context, string, int, []string) (cal.HeatMap, []string, error) {
	h := cal.HeatMap{}
	for k, v := range f.values {
		h[dayOf(k)] = uint(v.Profile)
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
	must("init", "--bare", "-q", "remote.git")
	_, e := git(ctx, []string{"GIT_AUTHOR_DATE=2025-12-01T00:00:00Z"}, "commit", "--allow-empty", "-m", "base")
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
	return st, &fake{repo: "project", values: map[string]pair{first: {4, 1}, second: {4, 2}}}, options{change: change{"one", []string{"a"}}, limits: limits{first: 6, second: 6}, apply: true}
}
