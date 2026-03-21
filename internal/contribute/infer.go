package contribute

import (
	"context"
	"fmt"
	"maps"
	"time"
)

type adjustment struct {
	Previous, Observed int
	Reason             string
}

func sunday(d time.Time) time.Time {
	return d.AddDate(0, 0, -int(d.Weekday()))
}

type weeklyTarget struct {
	Peak    int
	Set     []int `json:",omitempty"`
	Ceiling int
}

// A week is a half-open interval in UTC. Split both sides at New Year
// when either year has a policy. Otherwise keep the full Sunday week.
type week struct {
	start, end time.Time
	levels     []int
}

func (r *runner) weekOf(day time.Time) week {
	start := sunday(day)
	end := start.AddDate(0, 0, 7)
	y := start.Year()
	if y != start.AddDate(0, 0, 6).Year() && (len(r.sets[y]) > 0 || len(r.sets[y+1]) > 0) {
		jan := time.Date(y+1, time.January, 1, 0, 0, 0, 0, time.UTC)
		if day.Before(jan) {
			end = jan
		} else {
			start = jan
		}
	}
	return week{start, end, r.sets[day.Year()]}
}

// Only the profile can set the peak. Outgoing commits consume capacity,
// but must never unlock the next level.
func (w week) target(counts snapshot) weeklyTarget {
	t := weeklyTarget{Set: w.levels}
	for d := w.start; d.Before(w.end); d = d.AddDate(0, 0, 1) {
		t.Peak = max(t.Peak, counts[d.Format(time.DateOnly)])
	}
	t.Ceiling = max(5, t.Peak)
	for _, level := range t.Set {
		t.Ceiling = level
		if level >= t.Peak {
			break
		}
	}
	return t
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
	weeks := map[string]week{}
	for k := range h.Ahead {
		d := dayOf(k)
		if d.Year() < 1970 || d.After(today) {
			return nil, nil, fmt.Errorf("%s: ahead outside UTC dates through today", k)
		}
		w := r.weekOf(d)
		weeks[w.start.Format(time.DateOnly)] = w
	}
	for d := firstDay; need > 0 && !d.After(today); {
		w := r.weekOf(d)
		weeks[w.start.Format(time.DateOnly)] = w
		d = w.end
	}
	l, counts := limits{}, snapshot{}
	r.result.Targets = make(map[string]weeklyTarget)
	for _, key := range dates(weeks) {
		w := weeks[key]
		var keys []string
		for d := w.start; d.Before(w.end); d = d.AddDate(0, 0, 1) {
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
		r.result.Targets[key] = w.target(values)
		target := r.result.Targets[key].Ceiling
		for _, k := range keys {
			d := dayOf(k)
			n := h.Ahead[k]
			if n > 0 {
				l[k] = target
			}
			if d.Before(firstDay) || need <= 0 {
				continue
			}
			start, end := window(d, h.After, now)
			slots := min(target-values[k]-n, 1+int(end.Sub(start)/time.Second))
			// Include today on failure to distinguish a full day from a
			// window that has not opened yet.
			if slots > 0 || d.Equal(today) {
				l[k] = target
				need -= max(0, slots)
			}
		}
		if need <= 0 && w.end.After(firstDay) {
			break
		}
	}
	r.result.Observed = counts
	return l, counts, nil
}
