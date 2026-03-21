package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestContributionTargets(t *testing.T) {
	home := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", "")
	got, err := ContributionTargets(os.Getenv, home)
	require.NoError(t, err)
	require.Empty(t, got)
	raw, err := os.ReadFile("testdata/contribution/valid/guide-contributions-1.toml")
	require.NoError(t, err)
	dir := filepath.Join(home, ".config", "maintainer")
	require.NoError(t, os.MkdirAll(dir, 0700))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "contributions.toml"), raw, 0600))
	got, err = ContributionTargets(os.Getenv, home)
	require.NoError(t, err)
	require.Equal(t, map[int][]int{2023: {15, 25, 60}, 2026: {20, 50}}, got)
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	got, err = ContributionTargets(os.Getenv, home)
	require.NoError(t, err)
	require.Empty(t, got)
	t.Setenv("XDG_CONFIG_HOME", ".")
	_, err = ContributionTargets(os.Getenv, home)
	require.ErrorContains(t, err, "absolute")
}

func TestInvalidTargets(t *testing.T) {
	empty, err := os.ReadFile("testdata/contribution/invalid/empty.toml")
	require.NoError(t, err)
	for _, raw := range []string{
		string(empty), "[[contribution.1969]]\nset=[5]", "[[contribution.abc]]\nset=[1]",
		"[[contribution.2023]]", "[[contribution.2023]]\nset=[0]", "[[contribution.2023]]\nset=[1000001]",
		"[[contribution.2023]]\nset=[15,15]", "[[contribution.2023]]\nset=[25,15]",
		"[[contribution.2023]]\nset=[15]\n[[contribution.2023]]\nset=[25]",
		"[[contribution.2023]]\nset=[15]\nextra=true", "other=true", "invalid!",
	} {
		_, err := decodeTargets([]byte(raw))
		require.Error(t, err, raw)
	}
}

func TestContributionExampleFixtures(t *testing.T) {
	examples := guideExamples(t, "contributions")
	require.NotEmpty(t, examples)
	checkExampleFixtures(t, examples, filepath.Join("testdata", "contribution", "valid"), []string{"guide-*"}, "TestContributionExampleFixtures")
}
