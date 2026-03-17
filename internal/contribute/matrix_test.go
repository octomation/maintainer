package contribute

import (
	"encoding/json"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	gh "go.octolab.org/toolset/maintainer/internal/service/github"
)

// Cross the decisions in publication order. Read actual histories once per
// Git case. The independent oracle below uses the fixture's known capacities.
func TestMatrix(t *testing.T) {
	var rows [][]string
	for _, kind := range []string{"equal", "one", "two", "split", "behind", "diverged", "offset", "unknown"} {
		t.Run(kind, func(t *testing.T) {
			s, f, _ := fixture(t)
			base := gitOK(t, "rev-parse", "HEAD")
			switch kind {
			case "one", "two", "split":
				ahead(t, first+"T06:00:00Z")
				if kind == "two" {
					ahead(t, first+"T07:00:00Z")
				}
				if kind == "split" {
					ahead(t, second+"T06:00:00Z")
				}
			case "behind", "diverged":
				ahead(t, first+"T06:00:00Z")
				gitOK(t, "push", "origin", "main")
				gitOK(t, "reset", "--hard", base)
				if kind == "diverged" {
					ahead(t, first+"T08:00:00Z")
				}
			case "offset":
				ahead(t, first+"T01:00:00+03:00")
			case "unknown":
				gitOK(t, "branch", "-m", "missing")
			}
			ctx := t.Context()
			c, e := inspect(ctx)
			require.NoError(t, e)
			h, gitErr := inspectRange(ctx, c)
			valid := kind == "equal" || kind == "one" || kind == "two" || kind == "split"
			require.Equal(t, valid, gitErr == nil)
			busy := s.locked(func() error { return s.locked(func() error { return nil }) })
			require.Error(t, busy)
			for _, capacity := range []string{"room", "last", "full", "excluded", "partial"} {
				l := limits{first: 7, second: 7}
				counts := map[string]pair{first: {4, 1}, second: {4, 2}}
				switch capacity {
				case "last":
					l[first] = 5
				case "full":
					l[first] = 4
					l[second] = 4
				case "excluded":
					delete(l, first)
				case "partial":
					delete(counts, second)
				}
				for _, agent := range []string{"solo", "busy", "pending", "other", "different"} {
					r := simulated(s, f)
					r.st = state{Dates: map[string]confirmed{}}
					if agent == "other" || agent == "different" {
						key := first
						if agent == "different" {
							key = "2025-12-21"
						}
						r.record(&receipt{Repository: "B", Days: vector{key: {Expected: pair{5, 1}}}})
						if key == first {
							counts[first] = pair{5, 1}
						}
					}
					if agent != "other" {
						counts[first] = pair{4, 1}
					}
					v, stamp, err := project(l, counts, h.Ahead, h.After, true)
					for _, network := range []string{"exact", "profile", "repo", "partial", "lost", "jump", "regress", "tip", "unavailable"} {
						outcome := ""
						switch {
						case agent == "busy" && busy != nil:
							outcome = "busy"
						case agent == "pending":
							p := projection{Before: pair{3, 0}, Seen: pair{3, 0}, Expected: pair{4, 1}, Delta: 1}
							ok, e := compare(first, p, p.Before)
							require.NoError(t, e)
							require.False(t, ok)
							outcome = "pending"
						case gitErr != nil:
							outcome = "git"
						case err != nil:
							outcome = "capacity"
						default:
							outcome = simulateRead(t, v, network)
						}
						want := "confirmed"
						switch {
						case agent == "busy" || agent == "pending":
							want = agent
						case !valid:
							want = "git"
						case capacity == "full" || capacity == "partial" || capacity == "excluded" && kind != "equal" || capacity == "last" && (kind == "two" || agent == "other" && kind != "equal"):
							want = "capacity"
						case network == "lost":
							want = "timeout"
						case network == "jump" || network == "regress" || network == "tip" || network == "unavailable":
							want = "drift"
						}
						row := []string{kind, capacity, agent, network, outcome}
						if outcome == "confirmed" || outcome == "timeout" || outcome == "drift" {
							day := "1"
							if stamp.Format(time.DateOnly) == second {
								day = "2"
							}
							row = append(row, day)
						}
						require.Equal(t, want, outcome, row)
						rows = append(rows, row)
					}
				}
			}
		})
	}
	require.Len(t, rows, 8*5*5*9)
	if path := os.Getenv("MAINTAINER_TEST_MATRIX"); path != "" {
		data, e := json.Marshal(rows)
		require.NoError(t, e)
		require.NoError(t, os.WriteFile(path, data, 0600))
	}
}

func simulateRead(t *testing.T, v vector, mode string) string {
	t.Helper()
	p := &receipt{Repository: "A", SHA: "new", Days: vector{}}
	actual := snapshot{ID: gh.PushIdentity{RepositoryID: "A", Tip: "new"}, Values: map[string]pair{}}
	for key, d := range v {
		if d.Delta > 0 {
			p.Days[key] = d
			actual.Values[key] = d.Expected
		}
	}
	key := dates(p.Days)[0]
	d := p.Days[key]
	r := runner{st: state{Pending: p}}
	switch mode {
	case "profile":
		actual.Values[key] = pair{d.Before.Profile, d.Expected.Repository}
	case "repo":
		actual.Values[key] = pair{d.Expected.Profile, d.Before.Repository}
	case "partial", "lost":
		actual.Values[key] = d.Before
	case "jump":
		actual.Values[key] = d.Expected.add(1)
	case "regress":
		actual.Values[key] = pair{d.Expected.Profile, d.Before.Repository}
		ok, e := r.observeReceipt(t.Context(), actual)
		require.NoError(t, e)
		require.False(t, ok)
		actual.Values[key] = d.Before
	case "tip":
		actual.ID.Tip = "other"
	case "unavailable":
		delete(actual.Values, key)
	}
	for range backoff {
		ok, e := r.observeReceipt(t.Context(), actual)
		if e != nil {
			return "drift"
		}
		if ok {
			return "confirmed"
		}
		if mode != "lost" {
			actual.Values[key] = d.Expected
		}
	}
	return "timeout"
}
