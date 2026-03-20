package contribute

import (
	"context"
	"fmt"
	"maps"
	"time"
)

// Check the entire interval, including dates omitted by explicit bounds.
// A ceiling can narrow permission but cannot make an earlier gap disappear.
func (r *runner) chronology(ctx context.Context, h history, before snapshot, days vector, stamps ...time.Time) error {
	last := maps.Clone(h.last)
	prev := h.After.Add(-time.Second)
	for _, stamp := range stamps {
		if stamp.IsZero() {
			continue
		}
		if !stamp.After(prev) {
			return fmt.Errorf("author time %s must be strictly after %s", stamp, prev)
		}
		last[stamp.UTC().Format(time.DateOnly)] = stamp
		prev = stamp
	}
	start := h.remoteTime.Truncate(24 * time.Hour)
	end := prev.UTC().Truncate(24 * time.Hour)
	if !start.Before(end) {
		return nil
	}
	if start.Year() < 1970 {
		return fmt.Errorf("cannot verify gaps before 1970")
	}
	today := r.now().UTC().Truncate(24 * time.Hour)
	stop := sunday(end.AddDate(0, 0, -1)).AddDate(0, 0, 7)
	var missing []string
	for d := sunday(start); d.Before(stop) && !d.After(today); d = d.AddDate(0, 0, 1) {
		k := d.Format(time.DateOnly)
		if _, ok := before[k]; !ok && d.Year() >= 1970 {
			missing = append(missing, k)
		}
	}
	if len(missing) > 0 {
		extra, err := r.baseline(ctx, missing)
		if err != nil {
			return err
		}
		maps.Copy(before, extra)
		r.result.Observed = before
	}
	for d := start; d.Before(end); d = d.AddDate(0, 0, 1) {
		k := d.Format(time.DateOnly)
		if !last[k].Add(time.Second).Before(d.Add(19 * time.Hour)) {
			continue
		}
		target := 25
		for i := range 7 {
			target = max(target, before[sunday(d).AddDate(0, 0, i).Format(time.DateOnly)])
		}
		if n := before[k] + days[k].Delta; n < target {
			return fmt.Errorf("%s: earlier slot available (%d of %d), forecast again without bounds before advancing", k, n, target)
		}
	}
	return nil
}
