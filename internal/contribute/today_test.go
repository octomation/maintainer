package contribute

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestSameDayPush(t *testing.T) {
	const date = "2026-12-31"
	s, f, o := fixture(t)
	ctx := t.Context()
	ahead(t, date+"T18:55:42Z")
	gitOK(t, "push", "origin", "main")
	f.values = snapshot{"2026-12-27": 24, "2026-12-28": 25, "2026-12-29": 50, "2026-12-30": 50, date: 43}
	now := dayOf(date).Add(19*time.Hour + 22*time.Minute + 46*time.Second)
	run := func(o options, reason string) result {
		t.Helper()
		r := simulated(s, f)
		r.now = func() time.Time { return now }
		r.wait = func(context.Context, time.Duration) error {
			f.values[date] += r.st.Pending.Days[date].Delta
			return nil
		}
		err := r.run(ctx, "push", o)
		if reason != "" {
			require.ErrorContains(t, err, reason)
		} else {
			require.NoError(t, err)
		}
		return r.result
	}
	one := run(options{forecast: 1}, "")
	require.Equal(t, projection{43, 44, 43, 0, 1, 50}, one.Days[date])
	l, err := bounds([]string{date + ":50"}, nil, now)
	require.NoError(t, err)
	seven := run(options{forecast: 7}, "")
	require.Equal(t, one.Forecast[0], seven.Forecast[0])
	prev := dayOf(date).Add(18*time.Hour + 55*time.Minute + 42*time.Second)
	for _, stamp := range seven.Forecast {
		require.True(t, stamp.After(prev))
		require.True(t, stamp.Before(dayOf(date).Add(19*time.Hour)))
		prev = stamp
	}
	for _, limit := range []limits{nil, l} {
		for _, n := range []int{1, 7, 8} {
			reason := ""
			if n == 8 {
				reason = "item 8 of 8: no slot"
			}
			got := run(options{limits: limit, forecast: n}, reason)
			require.Equal(t, seven.Forecast[:min(7, n)], got.Forecast)
			require.Equal(t, 50, got.Days[date].Ceiling)
			require.Equal(t, 43+min(7, n), got.Days[date].Expected)
		}
	}
	now = dayOf("2027-01-01")
	f.values["2027-01-01"] = 0
	require.Equal(t, seven.Forecast, run(options{forecast: 7}, "").Forecast)
	run(options{forecast: 8}, "item 8 of 8")
	now = now.Add(-time.Second)
	o.limits = l
	o.apply = false
	require.Equal(t, one.Forecast[0].Format(time.RFC3339), run(o, "").Stamp)
	o.local = true
	local := run(o, "")
	require.Equal(t, one.Forecast[0].Format(time.RFC3339), local.Stamp)
	next := run(options{forecast: 6}, "")
	require.Equal(t, seven.Forecast[1:], next.Forecast)
	require.Equal(t, 1, next.Days[date].Ahead)
	o.local = false
	o.apply = true
	o.ahead = local.LocalSHA
	o.Paths = []string{"b"}
	got := run(o, "")
	require.Equal(t, "confirmed", got.Action)
	require.Equal(t, seven.Forecast[1].Format(time.RFC3339), got.Stamp)
	require.Equal(t, 45, f.values[date])
}

func TestElapsedSeconds(t *testing.T) {
	s, f, _ := fixture(t)
	f.values[first] = 0
	open := dayOf(first).Add(5 * time.Hour)
	for _, lim := range []limits{nil, {first: 25}} {
		for _, seconds := range []int{0, 1, 2, 3} {
			r := simulated(s, f)
			r.now = func() time.Time { return open.Add(time.Duration(seconds)*time.Second - time.Nanosecond) }
			err := r.run(t.Context(), "push", options{limits: lim, forecast: 4})
			require.ErrorContains(t, err, "no elapsed")
			require.Len(t, r.result.Forecast, seconds)
			for i, stamp := range r.result.Forecast {
				require.Equal(t, open.Add(time.Duration(i)*time.Second), stamp)
			}
		}
	}
	f.values[first] = 4
	r := simulated(s, f)
	r.now = func() time.Time { return open.AddDate(0, 0, 1) }
	require.NoError(t, r.run(t.Context(), "push", options{forecast: 2}))
	require.Equal(t, first, r.result.Forecast[0].Format(time.DateOnly))
	require.Equal(t, r.now(), r.result.Forecast[1])
}

func TestTodayGuards(t *testing.T) {
	s, f, o := fixture(t)
	now := dayOf(first).Add(6 * time.Hour)
	_, err := bounds([]string{second + ":25"}, nil, now)
	require.Error(t, err)
	_, err = bounds(nil, []string{first + ":25"}, now)
	require.Error(t, err)
	o.limits = limits{first: 4}
	base := gitOK(t, "rev-parse", "HEAD")
	run := func(src source, reason string) {
		t.Helper()
		r := simulated(s, f)
		r.now = func() time.Time { return now }
		r.src = src
		require.ErrorContains(t, r.run(t.Context(), "push", o), reason)
		require.Equal(t, base, gitOK(t, "--git-dir=remote.git", "rev-parse", "main"))
	}
	run(f, "reached its ceiling")
	o.limits[first] = 5
	delete(f.values, first)
	run(f, "incomplete UTC calendar")
	f.values[first] = 3
	ahead(t, first+"T06:00:01Z")
	o.change = change{}
	o.ahead = gitOK(t, "rev-parse", "HEAD")
	run(f, "future")
	now = now.Add(time.Second)
	run(changingCalendar{f}, "calendar changed")
}

func TestBeforeOpeningAfterFullDay(t *testing.T) {
	for _, count := range []int{4, 5} {
		for _, l := range []limits{nil, {first: 5, second: 5}} {
			f := &fake{values: snapshot{first: count, second: 0}}
			r := simulated(store{}, f)
			h := history{After: dayOf(first)}
			now := dayOf(second).Add(4 * time.Hour)
			n := 6 - count
			if l == nil {
				var err error
				l, _, err = r.infer(t.Context(), h, n, now)
				require.NoError(t, err)
			}
			require.ErrorContains(t, r.forecast(l, f.values, h, n, now), "no elapsed")
			require.Len(t, r.result.Forecast, n-1)
		}
	}
}
