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

func TestSpacing(t *testing.T) {
	anchor := dayOf(first).Add(5*time.Hour + 3*time.Second)
	r := runner{}
	require.NoError(t, r.forecast(limits{first: 50}, snapshot{first: 28}, history{After: anchor}, 6, dayOf(second)))
	gaps := map[time.Duration]bool{}
	for i, stamp := range r.result.Forecast {
		gap := stamp.Sub(anchor)
		require.GreaterOrEqual(t, gap, time.Duration(0))
		require.Less(t, gap, dayOf(first).Add(19*time.Hour).Sub(anchor)/time.Duration(22-i))
		gaps[gap] = true
		anchor = stamp.Add(time.Second)
	}
	require.Greater(t, len(gaps), 1)
	r = runner{}
	anchor = dayOf(first).Add(19*time.Hour - 2*time.Second)
	require.ErrorContains(t, r.forecast(limits{first: 50, second: 1}, snapshot{first: 48, second: 0}, history{After: anchor}, 4, dayOf(second).Add(19*time.Hour)), "item 4 of 4")
	require.Equal(t, []time.Time{anchor, anchor.Add(time.Second)}, r.result.Forecast[:2])
	require.Equal(t, second, r.result.Forecast[2].Format(time.DateOnly))
}

func TestGitForecast(t *testing.T) {
	s, f, _ := fixture(t)
	ctx := t.Context()
	const fri = "2026-01-02"
	ahead(t, fri+"T10:00:00Z")
	gitOK(t, "push", "origin", "main")
	for d := dayOf(first); d.Before(dayOf("2026-01-11")); d = d.AddDate(0, 0, 1) {
		f.values[d.Format(time.DateOnly)] = 0
	}
	f.values[first] = 50
	f.values[fri] = 42
	r := simulated(s, f)
	require.NoError(t, r.run(ctx, "push", options{forecast: 2}))
	require.True(t, r.result.Inferred)
	require.Equal(t, projection{42, 44, 42, 0, 2, 50}, r.result.Days[fri])
	explicit := limits{fri: 50}
	o := options{limits: explicit, change: change{"subject", []string{"a"}}}
	for _, local := range []bool{false, true} {
		o.local = local
		p := simulated(s, f)
		require.NoError(t, p.run(ctx, "push", o))
		require.Equal(t, r.result.Forecast[0].Format(time.RFC3339), p.result.Stamp)
	}
	p := simulated(s, f)
	require.NoError(t, p.run(ctx, "push", options{forecast: 1}))
	require.Equal(t, r.result.Forecast[1], p.result.Forecast[0])
	require.Equal(t, 1, p.result.Days[fri].Ahead)
	f.values[fri] = 49
	p = simulated(s, f)
	require.NoError(t, p.run(ctx, "push", options{}))
	require.Len(t, p.result.Days, 1)
	require.Equal(t, 1, p.result.Days[fri].Ahead)
	f.values["2026-01-03"] = 50
	p = simulated(s, f)
	require.NoError(t, p.run(ctx, "push", options{forecast: 1}))
	require.Equal(t, 25, p.result.Days["2026-01-04"].Ceiling)
	require.ErrorContains(t, simulated(s, f).run(ctx, "push", options{limits: explicit, forecast: 1}), "no slot")
	require.ErrorContains(t, simulated(s, f).run(ctx, "push", options{forecast: 151}), "item 151")
}

func TestExternalIncrease(t *testing.T) {
	s, f, _ := fixture(t)
	ctx := t.Context()
	const day = "2026-01-07"
	ahead(t, day+"T05:33:23Z")
	gitOK(t, "push", "origin", "main")
	f.values[day] = 19
	require.NoError(t, s.save(stateName("id"), state{Viewer: "id", Dates: map[string]confirmed{day: {Profile: 18}}}))
	o := options{limits: limits{day: 25}, forecast: 2}
	r := simulated(s, f)
	require.NoError(t, r.run(ctx, "push", o))
	require.Equal(t, 2, f.reads)
	require.Equal(t, 18, r.result.Adjustments[day].Previous)
	require.Equal(t, 19, r.result.Adjustments[day].Observed)
	require.Equal(t, 21, r.result.Days[day].Expected)
	// A delayed count can catch up to the confirmed value on retry.
	f.values[day] = 17
	r = simulated(s, f)
	r.wait = func(context.Context, time.Duration) error { f.values[day] = 18; return nil }
	require.NoError(t, r.run(ctx, "push", o))
	require.Empty(t, r.result.Adjustments)
	require.Equal(t, 20, r.result.Days[day].Expected)
	f.values[day] = 25
	require.ErrorContains(t, simulated(s, f).run(ctx, "push", o), "item 1")
	for _, n := range []int{17, 19} {
		f.values[day] = n
		r = simulated(s, f)
		wait := r.wait
		r.wait = func(ctx context.Context, d time.Duration) error {
			if n == 19 {
				f.values[day] = 39 - f.values[day]
			}
			return wait(ctx, d)
		}
		require.ErrorContains(t, r.run(ctx, "push", o), "previous profile 18")
		require.Empty(t, r.result.Adjustments)
	}
}

type changingCalendar struct{ *fake }

func (c changingCalendar) CheckBoundary(_ context.Context, _ string, day time.Time, _ int) error {
	c.values[day.Format(time.DateOnly)]++
	return nil
}

func TestRevalidateAhead(t *testing.T) {
	s, f, o := fixture(t)
	ahead(t, first+"T08:00:00Z")
	o.change = change{}
	o.ahead = gitOK(t, "rev-parse", "HEAD")
	r := simulated(s, f)
	r.src = changingCalendar{f}
	require.ErrorContains(t, r.run(t.Context(), "push", o), "calendar changed")
	require.NotEqual(t, o.ahead, gitOK(t, "--git-dir=remote.git", "rev-parse", "main"))
}

type boundaryCalendar struct {
	*fake
	checked []string
}

func (c *boundaryCalendar) CheckBoundary(_ context.Context, _ string, day time.Time, _ int) error {
	c.checked = append(c.checked, day.Format(time.DateOnly))
	return nil
}

func TestInferenceWindow(t *testing.T) {
	today := dayOf("2026-01-31")
	f := &fake{values: snapshot{}}
	src := &boundaryCalendar{fake: f}
	r := simulated(store{}, f)
	r.now = func() time.Time { return today }
	r.src = src
	r.result.Inferred = true
	ctx := t.Context()
	_, _, err := r.infer(ctx, history{After: dayOf("1969-12-30")}, 1, today)
	require.Error(t, err)
	l, _, err := r.infer(ctx, history{After: today}, 1, today)
	require.NoError(t, err)
	require.Empty(t, l)
	require.Zero(t, f.reads)
	for i := range 7 {
		f.values[today.AddDate(0, 0, -i).Format(time.DateOnly)] = i
	}
	f.values["2026-01-31"] = 42
	l, _, err = r.infer(ctx, history{After: dayOf("2026-01-30")}, 1, today)
	require.NoError(t, err)
	require.Equal(t, limits{"2026-01-30": 42}, l)
	require.Contains(t, src.checked, "2026-01-30")
	require.Contains(t, src.checked, "2026-01-31")
}
