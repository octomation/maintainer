package contribute

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func setTargets(t *testing.T, text string) {
	t.Helper()
	base := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", base)
	dir := filepath.Join(base, "maintainer")
	require.NoError(t, os.MkdirAll(dir, 0700))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "contributions.toml"), []byte(text), 0600))
}

func TestWeeklyTargets(t *testing.T) {
	r := runner{sets: map[int][]int{2023: {15, 25, 60}}}
	for peak, want := range map[int]int{0: 15, 15: 15, 16: 25, 25: 25, 30: 60, 50: 60, 60: 60, 61: 60} {
		counts := snapshot{"2023-07-08": 80, "2023-07-09": peak, "2023-07-16": 90}
		require.Equal(t, want, r.weekOf(dayOf("2023-07-15")).target(counts).Ceiling, peak)
	}
}

func TestConfiguredForecast(t *testing.T) {
	s, f, _ := fixture(t)
	const head = "2025-12-21"
	ahead(t, head+"T05:00:00Z")
	gitOK(t, "push", "origin", "main")
	setTargets(t, "[[contribution.2025]]\nset=[15,25,60]")
	for i := range 7 {
		f.values[dayOf(head).AddDate(0, 0, i).Format(time.DateOnly)] = 25
		f.values[dayOf(first).AddDate(0, 0, i).Format(time.DateOnly)] = 30
	}
	r := simulated(s, f)
	require.NoError(t, r.run(t.Context(), "push", options{forecast: 2}))
	require.Equal(t, projection{30, 32, 30, 0, 2, 60}, r.result.Days[first])
	require.Equal(t, weeklyTarget{30, []int{15, 25, 60}, 60}, r.result.Targets[first])
	require.Equal(t, 25, r.result.Targets[head].Ceiling)
	pins := limits{first: 60}
	require.ErrorContains(t, simulated(s, f).run(t.Context(), "push", options{forecast: 1, limits: limits{second: 60}}), first+": earlier slot")
	for _, local := range []bool{false, true} {
		p := simulated(s, f)
		require.NoError(t, p.run(t.Context(), "push", options{local: local, limits: pins, change: change{"one", []string{"a"}}}))
		require.Equal(t, r.result.Forecast[0].Format(time.RFC3339), p.result.Stamp)
	}
	p := simulated(s, f)
	require.NoError(t, p.run(t.Context(), "push", options{forecast: 1}))
	require.Equal(t, r.result.Forecast[1], p.result.Forecast[0])
	require.Equal(t, 1, p.result.Days[first].Ahead)
	pub := simulated(s, f)
	pub.wait = func(context.Context, time.Duration) error { f.values[first]++; return nil }
	require.NoError(t, pub.run(t.Context(), "push", options{apply: true, ahead: gitOK(t, "rev-parse", "HEAD"), limits: pins}))
	require.Equal(t, "confirmed", pub.result.Action)
}

func TestNewYearTargets(t *testing.T) {
	s, f, _ := fixture(t)
	setTargets(t, "[[contribution.2025]]\nset=[15,25,60]\n[[contribution.2026]]\nset=[20,50]")
	for i := range 4 {
		f.values[dayOf(first).AddDate(0, 0, i).Format(time.DateOnly)] = 60
	}
	f.values[first] = 59
	r := simulated(s, f)
	require.NoError(t, r.run(t.Context(), "push", options{forecast: 2}))
	const jan = "2026-01-01"
	require.Equal(t, 60, r.result.Days[first].Expected)
	require.Equal(t, 20, r.result.Days[jan].Ceiling)
	require.Equal(t, 0, r.result.Targets[jan].Peak)
	require.NoError(t, simulated(s, f).run(t.Context(), "push", options{forecast: 2, limits: limits{first: 60, jan: 20}}))
}

func TestPinnedSlotTaken(t *testing.T) {
	s, f, o := fixture(t)
	setTargets(t, "[[contribution.2025]]\nset=[15,25,60]")
	f.values[first] = 14
	o.limits = limits{first: 15}
	o.local, o.apply = true, false
	base := gitOK(t, "rev-parse", "HEAD")
	require.NoError(t, simulated(s, f).run(t.Context(), "push", o))
	sha := gitOK(t, "rev-parse", "HEAD")
	f.values[first] = 15
	f.values[second] = 30 // the new weekly target would be 60
	pub := options{apply: true, ahead: sha, limits: o.limits}
	require.ErrorContains(t, simulated(s, f).run(t.Context(), "push", pub), "15 + 1 ahead exceeds 15")
	require.Equal(t, sha, gitOK(t, "rev-parse", "HEAD"))
	require.Equal(t, base, gitOK(t, "--git-dir=remote.git", "rev-parse", "main"))
}

func TestBadTargetsBlockWrites(t *testing.T) {
	s, f, o := fixture(t)
	setTargets(t, "[[contribution.2025]]\nset=[]")
	base := gitOK(t, "rev-parse", "HEAD")
	require.ErrorContains(t, simulated(s, f).run(t.Context(), "push", o), "contributions.toml")
	require.Equal(t, base, gitOK(t, "rev-parse", "HEAD"))
	require.NoError(t, simulated(s, f).run(t.Context(), "push", options{check: true}))
}

func TestOneSidedNewYear(t *testing.T) {
	const jan = "2026-01-01"
	for _, tc := range []struct {
		name, config string
		dec, jan     int
	}{
		{"default", "", 50, 50},
		{"december", "[[contribution.2025]]\nset=[15,25,60]", 25, 50},
		{"january", "[[contribution.2026]]\nset=[20,60]", 25, 60},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, f, _ := fixture(t)
			if tc.config != "" {
				setTargets(t, tc.config)
			}
			for i := range 4 {
				f.values[dayOf(first).AddDate(0, 0, i).Format(time.DateOnly)] = tc.dec
			}
			f.values[first]--
			f.values["2026-01-02"] = 50
			r := simulated(s, f)
			require.NoError(t, r.run(t.Context(), "push", options{forecast: 2}))
			require.Equal(t, tc.dec, r.result.Days[first].Ceiling)
			require.Equal(t, tc.jan, r.result.Days[jan].Ceiling)
			if tc.config == "" {
				require.Len(t, r.result.Targets, 1)
				require.Contains(t, r.result.Targets, first)
				return
			}
			require.Len(t, r.result.Targets, 2)
			require.Equal(t, 50, r.result.Targets[jan].Peak)
			require.NoError(t, simulated(s, f).run(t.Context(), "push", options{forecast: 2, limits: limits{first: tc.dec, jan: tc.jan}}))
			// Neither inference nor a gap check in December needs a January observation.
			delete(f.values, jan)
			require.NoError(t, simulated(s, f).run(t.Context(), "push", options{forecast: 1}))
			f.values[first]++
			f.values[second]--
			require.NoError(t, simulated(s, f).run(t.Context(), "push", options{forecast: 1, limits: limits{second: tc.dec}}))
		})
	}
}

func TestPeakChangesAcrossDays(t *testing.T) {
	s, f, _ := fixture(t)
	setTargets(t, "[[contribution.2025]]\nset=[15,25,60]")
	f.values[first], f.values[second] = 61, 58
	r := simulated(s, f)
	require.NoError(t, r.run(t.Context(), "push", options{forecast: 2}))
	require.Equal(t, 60, r.result.Days[second].Expected)
	require.NotContains(t, r.result.Days, first)
	f.values[first], f.values[second] = 15, 14
	o := options{forecast: 1, limits: limits{second: 15}}
	require.NoError(t, simulated(s, f).run(t.Context(), "push", o))
	f.values["2025-12-30"] = 16
	require.ErrorContains(t, simulated(s, f).run(t.Context(), "push", o), first+": earlier slot available (15 of 25)")
}
