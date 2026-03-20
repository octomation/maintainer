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
func (r *runner) infer(ctx context.Context, h history, need int) (limits, snapshot, error) {
	today := r.now().UTC().Truncate(24 * time.Hour)
	firstDay := h.After.UTC().Truncate(24 * time.Hour)
	if firstDay.Year() < 1970 {
		return nil, nil, fmt.Errorf("cannot infer dates before 1970")
	}
	if !firstDay.Before(today) {
		need = 0
	}
	weeks := map[string]bool{}
	for k := range h.Ahead {
		d := dayOf(k)
		if d.Year() < 1970 || !d.Before(today) {
			return nil, nil, fmt.Errorf("%s: ahead outside past UTC days", k)
		}
		weeks[sunday(d).Format(time.DateOnly)] = true
	}
	for w := sunday(firstDay); need > 0 && w.Before(today); w = w.AddDate(0, 0, 7) {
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
			if d.Equal(today) {
				break
			}
			n := h.Ahead[k]
			if n > 0 {
				l[k] = int(target)
			}
			if d.Before(firstDay) || need <= 0 {
				continue
			}
			start := d.Add(5 * time.Hour)
			if h.After.After(start) {
				start = h.After
			}
			slots := min(int(target)-values[k]-n, int(d.Add(19*time.Hour).Sub(start)/time.Second))
			if slots > 0 {
				l[k] = int(target)
				need -= slots
			}
		}
		if need <= 0 && !week.Before(sunday(firstDay)) {
			break
		}
	}
	r.result.Observed = counts
	return l, counts, nil
}
