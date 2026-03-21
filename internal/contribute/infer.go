package contribute

import (
	"context"
	"fmt"
	"maps"
	"time"

	cal "go.octolab.org/toolset/maintainer/internal/model/github/contribution"
)

type adjustment struct {
	Previous, Observed int
	Reason             string
}

func sunday(d time.Time) time.Time {
	return d.AddDate(0, 0, -int(d.Weekday()))
}

// Read complete week distributions, including days before HEAD. Stop as
// soon as there is room. Only expose dates needed to replay this preview.
func (r *runner) infer(ctx context.Context, h history, need int, now time.Time) (limits, snapshot, error) {
	today := now.UTC().Truncate(24 * time.Hour)
	firstDay := h.After.UTC().Truncate(24 * time.Hour)
	if firstDay.Year() < 1970 {
		return nil, nil, fmt.Errorf("cannot infer dates before 1970")
	}
	if start, end := window(firstDay, h.After, now); firstDay.Equal(today) && start.After(end) || firstDay.After(today) {
		need = 0
	}
	weeks := map[string]bool{}
	for k := range h.Ahead {
		d := dayOf(k)
		if d.Year() < 1970 || d.After(today) {
			return nil, nil, fmt.Errorf("%s: ahead outside UTC dates through today", k)
		}
		weeks[sunday(d).Format(time.DateOnly)] = true
	}
	for w := sunday(firstDay); need > 0 && !w.After(today); w = w.AddDate(0, 0, 7) {
		weeks[w.Format(time.DateOnly)] = true
	}
	l, counts := limits{}, snapshot{}
	for _, key := range dates(weeks) {
		week := dayOf(key)
		var keys []string
		for i := range 7 {
			d := week.AddDate(0, 0, i)
			if d.Year() < 1970 {
				continue
			}
			if d.After(today) {
				break
			}
			keys = append(keys, d.Format(time.DateOnly))
		}
		values, err := r.baseline(ctx, keys)
		if err != nil {
			return nil, nil, err
		}
		maps.Copy(counts, values)
		var dist cal.WeekDistribution
		for k, n := range values {
			dist[dayOf(k).Weekday()] = uint(n)
		}
		_, target := dist.Suggest(time.Sunday, 25)
		for _, k := range keys {
			d := dayOf(k)
			n := h.Ahead[k]
			if n > 0 {
				l[k] = int(target)
			}
			if d.Before(firstDay) || need <= 0 {
				continue
			}
			start, end := window(d, h.After, now)
			slots := min(int(target)-values[k]-n, 1+int(end.Sub(start)/time.Second))
			// Include today on failure to distinguish a full day from a
			// window that has not opened yet.
			if slots > 0 || d.Equal(today) {
				l[k] = int(target)
				need -= max(0, slots)
			}
		}
		if need <= 0 && !week.Before(sunday(firstDay)) {
			break
		}
	}
	r.result.Observed = counts
	return l, counts, nil
}
