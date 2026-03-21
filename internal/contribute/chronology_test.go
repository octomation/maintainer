package contribute

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestChronology(t *testing.T) {
	for _, stamp := range []string{first + "T00:00:00Z", "2025-12-27T23:59:59Z", first + "T05:59:59Z"} {
		t.Run(stamp, func(t *testing.T) {
			s, f, _ := fixture(t)
			if stamp == first+"T05:59:59Z" {
				ahead(t, first+"T06:00:00Z")
			}
			ahead(t, stamp)
			require.ErrorContains(t, simulated(s, f).run(t.Context(), "push", options{forecast: 1}), "strictly after parent")
		})
	}
}

func TestNoSkippedDays(t *testing.T) {
	for _, tc := range []struct {
		day, late              string
		count, peak, target, n int
		config                 string
	}{
		{"2026-03-18", "2026-03-19", 19, 25, 25, 7, ""},
		{"2026-03-03", "2026-12-22", 24, 50, 60, 37, "[[contribution.2026]]\nset=[15,25,60]"},
		{"2026-11-24", "2026-12-22", 40, 50, 50, 13, ""},
	} {
		t.Run(tc.day, func(t *testing.T) {
			s, f, _ := fixture(t)
			if tc.config != "" {
				setTargets(t, tc.config)
			}
			ahead(t, tc.day+"T05:33:23Z")
			gitOK(t, "push", "origin", "main")
			base := gitOK(t, "rev-parse", "HEAD")
			now := dayOf("2026-12-31")
			for d := sunday(dayOf(tc.day)); d.Before(now); d = d.AddDate(0, 0, 1) {
				f.values[d.Format(time.DateOnly)] = 25
			}
			f.values[sunday(dayOf(tc.day)).Format(time.DateOnly)] = tc.peak
			f.values[tc.day] = tc.count
			f.values[tc.late] = 11
			require.NoError(t, s.save(stateName("id"), state{Viewer: "id", Dates: map[string]confirmed{tc.day: {Profile: tc.count - 1}}}))
			run := func(o options, want string) *runner {
				r := simulated(s, f)
				r.now = func() time.Time { return now }
				err := r.run(t.Context(), "push", o)
				if want == "" {
					require.NoError(t, err)
				} else {
					require.ErrorContains(t, err, want)
					require.Empty(t, r.result.Forecast)
				}
				return r
			}
			r := run(options{forecast: tc.n}, "")
			require.Equal(t, tc.target, r.result.Days[tc.day].Expected)
			require.Equal(t, tc.n-(tc.target-tc.count), r.result.Days[dayOf(tc.day).AddDate(0, 0, 1).Format(time.DateOnly)].Delta)
			l := limits{tc.late: 25}
			gap := tc.day + ": earlier slot"
			run(options{forecast: 1, limits: l}, gap)
			for _, mode := range []string{"preview", "local", "apply"} {
				run(options{limits: l, change: change{"one", []string{"a"}}, local: mode == "local", apply: mode == "apply"}, gap)
				require.Equal(t, base, gitOK(t, "rev-parse", "HEAD"))
			}
			ahead(t, tc.late+"T05:00:00Z")
			run(options{limits: l, apply: true, ahead: gitOK(t, "rev-parse", "HEAD")}, gap)
			run(options{forecast: 1}, gap)
			require.Equal(t, base, gitOK(t, "--git-dir=remote.git", "rev-parse", "main"))
		})
	}
}

func TestDayTransition(t *testing.T) {
	s, f, _ := fixture(t)
	f.values[first] = 4
	o := options{limits: limits{first: 4, second: 5}, forecast: 1}
	run := func() error { return simulated(s, f).run(t.Context(), "push", o) }
	require.ErrorContains(t, run(), "4 of 5")
	f.values[first] = 15
	require.NoError(t, run())
	f.values[first] = 25
	f.values["2025-12-31"] = 50
	require.ErrorContains(t, run(), "25 of 50")
	ahead(t, first+"T18:59:58Z")
	gitOK(t, "push", "origin", "main")
	require.ErrorContains(t, run(), "earlier slot")
	ahead(t, first+"T18:59:59Z")
	gitOK(t, "push", "origin", "main")
	require.NoError(t, run())
}
