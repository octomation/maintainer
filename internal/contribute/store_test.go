package contribute

import (
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestRetention(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	s, openErr := openStore()
	require.NoError(t, openErr)
	ctx := t.Context()
	now := time.Now()
	name := stateName("id")
	st := state{Viewer: "id", Dates: map[string]confirmed{first: {At: now.Add(-24 * time.Hour)}, second: {At: now}}, Pending: &receipt{Viewer: "id", SHA: "tip", Repo: "A", Branch: "main", Sent: now.Add(-24 * time.Hour), Days: vector{first: {Delta: 1, Ceiling: 1, Expected: 1}}}}
	require.NoError(t, s.save(name, st))
	info, e := os.Stat(s.path(name))
	require.NoError(t, e)
	require.Equal(t, os.FileMode(0600), info.Mode().Perm())
	require.NoError(t, s.save("current.json", st))
	require.NoError(t, s.locked(func() error {
		require.Error(t, s.sweep(ctx, now))
		require.Error(t, s.locked(func() error { t.Fatal("second writer"); return nil }))
		return nil
	}))
	require.NoError(t, s.sweep(ctx, now))
	got, e := s.get("id")
	require.NoError(t, e)
	require.Nil(t, got.Pending)
	require.Len(t, got.Dates, 1)
	require.Contains(t, got.Dates, second)
	require.NoError(t, s.sweep(ctx, now.Add(24*time.Hour)))
	require.NoFileExists(t, s.path(name))
	require.FileExists(t, s.path("current.json"))
}
