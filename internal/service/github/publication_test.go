package github

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestPushCount(t *testing.T) {
	const raw = `{"repository":{"id":"project","isFork":false,"viewerPermission":"WRITE","defaultBranchRef":{"name":"main","target":{"oid":"tip"}}},
"viewer":{"id":"account","login":"example","contributionsCollection":{"totalCommitContributions":2,"commitContributionsByRepository":[
{"repository":{"id":"project"},"contributions":{"pageInfo":{"hasNextPage":false},"nodes":[{"occurredAt":"2025-12-31T00:00:00+03:00","commitCount":2}]}}
]}}}`
	day := time.Date(2025, 12, 31, 0, 0, 0, 0, time.UTC)
	var d pushData
	require.NoError(t, json.Unmarshal([]byte(raw), &d))
	id, n, e := d.count("main", day)
	require.NoError(t, e)
	require.Equal(t, 2, n)
	require.Equal(t, "account", id.ViewerID)
	for _, change := range [][2]string{
		{"WRITE", "READ"}, {"main", "dev"}, {`"isFork":false`, `"isFork":true`}, {"2025-12-31", "2026-01-01"},
		{`"commitCount":2`, `"commitCount":1`}, {`"hasNextPage":false`, `"hasNextPage":true`},
		{"totalCommitContributions", "omitted"}, {"commitContributionsByRepository", "omitted"},
	} {
		var bad pushData
		require.NoError(t, json.Unmarshal([]byte(strings.ReplaceAll(raw, change[0], change[1])), &bad))
		_, _, e = bad.count("main", day)
		require.Error(t, e, change)
	}
}
