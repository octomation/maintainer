package contribution_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"
	"golang.org/x/oauth2"

	. "go.octolab.org/toolset/maintainer/internal/command/github/contribution"
	"go.octolab.org/toolset/maintainer/internal/config"
)

// calendarTransport answers as GitHub does for an account whose January 2025
// has 15 commits a day, except 14 on January 3.
type calendarTransport struct{}

func (calendarTransport) count(day time.Time) uint {
	if day.Format(time.DateOnly) == "2025-01-03" {
		return 14
	}
	return 15
}

// days returns the days of January 2025 in the range of the dates of from and to.
func (c calendarTransport) days(from, to string) []time.Time {
	var out []time.Time
	for day := time.Date(2025, time.January, 1, 0, 0, 0, 0, time.UTC); day.Month() == time.January; day = day.AddDate(0, 0, 1) {
		if date := day.Format(time.DateOnly); date >= from[:10] && date <= to[:10] {
			out = append(out, day)
		}
	}
	return out
}

func (c calendarTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	if r.Header.Get("Authorization") != "Bearer test-token" {
		return nil, fmt.Errorf("missing API authentication")
	}

	body := `{"login":"traveller","node_id":"account"}`
	if r.URL.Path == "/graphql" {
		var request struct {
			Query     string            `json:"query"`
			Variables map[string]string `json:"variables"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			return nil, err
		}
		user := map[string]any{}
		if strings.Contains(request.Query, "contributionCalendar") {
			for i := 0; ; i++ {
				from, present := request.Variables[fmt.Sprintf("from%d", i)]
				if !present {
					break
				}
				var total uint
				for _, day := range c.days(from, request.Variables[fmt.Sprintf("to%d", i)]) {
					total += c.count(day)
				}
				user[fmt.Sprintf("m%d", i)] = map[string]any{"contributionCalendar": map[string]any{"totalContributions": total}}
			}
		} else {
			var (
				total uint
				nodes []any
			)
			for _, day := range c.days(request.Variables["from"], request.Variables["to"]) {
				nodes = append(nodes, map[string]any{"occurredAt": day.Add(8 * time.Hour).Format(time.RFC3339), "commitCount": c.count(day)})
				total += c.count(day)
			}
			empty := map[string]any{"totalCount": 0, "pageInfo": map[string]any{"hasNextPage": false}, "nodes": []any{}}
			user["contributionsCollection"] = map[string]any{
				"totalCommitContributions": total,
				"commitContributionsByRepository": []any{map[string]any{"contributions": map[string]any{
					"pageInfo": map[string]any{"hasNextPage": false}, "nodes": nodes,
				}}},
				"pullRequestReviewContributions": empty,
				"issueContributions":             empty,
				"pullRequestContributions":       empty,
				"repositoryContributions":        empty,
			}
		}
		raw, err := json.Marshal(map[string]any{"data": map[string]any{"user": user}})
		if err != nil {
			return nil, err
		}
		body = string(raw)
	}
	return &http.Response{
		StatusCode: http.StatusOK, Status: "200 OK", Header: make(http.Header),
		Body: io.NopCloser(strings.NewReader(body)), Request: r,
	}, nil
}

func TestCommandsKeepTheDayWhenTravelling(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	original := time.Local
	t.Cleanup(func() { time.Local = original })

	var previous string
	for _, zone := range []string{"UTC", "Europe/Moscow", "Asia/Tokyo", "America/Los_Angeles"} {
		t.Run(zone, func(t *testing.T) {
			var err error
			time.Local, err = time.LoadLocation(zone)
			require.NoError(t, err)
			ctx := context.WithValue(context.Background(), oauth2.HTTPClient, &http.Client{Transport: calendarTransport{}})

			for _, suggest := range []bool{false, true} {
				var out, diagnostic bytes.Buffer
				cmd := &cobra.Command{Use: "test"}
				cnf := &config.Tool{Token: "test-token"}
				if suggest {
					cmd = Suggest(cmd, cnf)
					cmd.SetArgs([]string{"--target=15", "2025-01-03T18:00:00Z/+0"})
				} else {
					cmd = Lookup(cmd, cnf)
					cmd.SetArgs([]string{"2025-01-03/+0"})
				}
				cmd.SetOut(&out)
				cmd.SetErr(&diagnostic)
				require.NoError(t, cmd.ExecuteContext(ctx))

				if suggest {
					// A late UTC moment is the next day in Tokyo: printed in UTC,
					// it stays on the day the calendar needs.
					value := out.String()
					require.True(t, strings.HasPrefix(value, "2025-01-03T18:"), value)
					require.True(t, strings.HasSuffix(value, "Z"), value)
					require.Contains(t, diagnostic.String(), "[14]")
					continue
				}
				if previous != "" {
					require.Equal(t, previous, out.String())
				}
				previous = out.String()
			}
		})
	}
}

// lookup prints its table on stdout, its only result; suggest prints the
// suggestion on stdout and its table on stderr, next to the diagnostics.
func TestCommandsPrintTablesWhereTheirResultGoes(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	ctx := context.WithValue(context.Background(), oauth2.HTTPClient, &http.Client{Transport: calendarTransport{}})
	run := func(build func(*cobra.Command, *config.Tool) *cobra.Command, args ...string) (string, string) {
		var out, diagnostic bytes.Buffer
		cmd := build(&cobra.Command{Use: "test"}, &config.Tool{Token: "test-token"})
		cmd.SetArgs(args)
		cmd.SetOut(&out)
		cmd.SetErr(&diagnostic)
		require.NoError(t, cmd.ExecuteContext(ctx))
		return out.String(), diagnostic.String()
	}

	out, diagnostic := run(Lookup, "2025-01-03/+0")
	require.Contains(t, out, "Day / Week")
	require.Contains(t, out, "distribution{")
	require.NotContains(t, diagnostic, "Day / Week")
	require.NotContains(t, diagnostic, "distribution{")

	out, diagnostic = run(Suggest, "--target=15", "2025-01-03T18:00:00Z/+0")
	require.True(t, strings.HasPrefix(out, "2025-01-03T18:"), out)
	require.NotContains(t, out, "Day / Week")
	require.Contains(t, diagnostic, "Day / Week")
	require.Contains(t, diagnostic, "Suggestion is ")
}

// The jitter of suggest shrinks with the contributions the day still needs,
// and stdout gets one timestamp whatever the target: January 3 has 14,
// and an hour of its schedule is left after the anchor.
func TestSuggestJitterFollowsTheTarget(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	ctx := context.WithValue(context.Background(), oauth2.HTTPClient, &http.Client{Transport: calendarTransport{}})
	anchor := time.Date(2025, time.January, 3, 18, 0, 0, 0, time.UTC)

	tests := map[string]struct {
		target string
		limit  time.Duration // the offset is less
	}{
		"1 remaining":         {target: "15", limit: time.Hour},
		"50 remaining":        {target: "64", limit: 72 * time.Second},
		"a very large target": {target: "18446744073709551615", limit: time.Nanosecond},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			for range 20 {
				var out, diagnostic bytes.Buffer
				cmd := Suggest(&cobra.Command{Use: "test"}, &config.Tool{Token: "test-token"})
				cmd.SetArgs([]string{"--short", "--target=" + test.target, anchor.Format(time.RFC3339) + "/+0"})
				cmd.SetOut(&out)
				cmd.SetErr(&diagnostic)
				require.NoError(t, cmd.ExecuteContext(ctx))

				moment, err := time.Parse(time.RFC3339, out.String())
				require.NoError(t, err, "stdout is one timestamp: %q", out.String())
				require.Equal(t, moment.UTC().Format(time.RFC3339), out.String())
				require.False(t, moment.Before(anchor), out.String())
				require.Less(t, moment.Sub(anchor), test.limit, out.String())
				require.Contains(t, diagnostic.String(), ", 14 → ")
			}
		})
	}
}
