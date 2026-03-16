// Package contribute admits a single publication against the GitHub calendar.
package contribute

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	cal "go.octolab.org/toolset/maintainer/internal/model/github/contribution"
	xt "go.octolab.org/toolset/maintainer/internal/pkg/time"
)

type limits map[string]int
type pair struct{ Profile, Repository int }

func (p pair) add(n int) pair { return pair{p.Profile + n, p.Repository + n} }

type change struct {
	Message string
	Paths   []string
}
type step struct {
	change
	Tree  string
	Stamp time.Time
}
type projection struct {
	Before, Expected, Seen pair
	Ahead, Delta, Ceiling  int
}
type vector map[string]projection

func bounds(days, weeks []string, now time.Time) (limits, error) {
	l := limits{}
	for width, entries := range map[int][]string{1: days, 7: weeks} {
		for _, entry := range entries {
			date, raw, _ := strings.Cut(entry, ":")
			start, e := time.Parse(time.DateOnly, date)
			cap, err := strconv.Atoi(raw)
			if e != nil || err != nil || cap <= 0 || cap > 1000000 || start.Year() < 1970 || width == 7 && start.Weekday() != time.Sunday || start.AddDate(0, 0, width).After(now.UTC()) {
				return nil, fmt.Errorf("need a past UTC day or completed Sunday week and ceiling YYYY-MM-DD:N, got %q", entry)
			}
			for i := range width {
				key := start.AddDate(0, 0, i).Format(time.DateOnly)
				if l[key] != 0 {
					return nil, fmt.Errorf("overlapping permission for %s", key)
				}
				l[key] = cap
			}
		}
	}
	if len(l) == 0 {
		return nil, errors.New("provide --day or --week with a daily ceiling")
	}
	return l, nil
}

func dayOf(key string) time.Time { day, _ := time.Parse(time.DateOnly, key); return day }
func dates[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}

// Choose the first eligible second after the latest outgoing author time.
// Reserve the whole unpublished range before considering one new change.
func project(l limits, counts map[string]pair, ahead map[string]int, anchor time.Time, create bool) (vector, time.Time, error) {
	v := vector{}
	var stamp time.Time
	for _, k := range dates(ahead) {
		if l[k] == 0 {
			return v, stamp, fmt.Errorf("%s: %d ahead without a ceiling", k, ahead[k])
		}
	}
	h := cal.HeatMap{}
	for _, k := range dates(l) {
		b, ok := counts[k]
		if !ok || b.Profile < 0 || b.Repository < 0 || b.Repository > b.Profile {
			return v, stamp, fmt.Errorf("%s: missing or inconsistent counts %+v", k, b)
		}
		n := ahead[k]
		v[k] = projection{b, b.add(n), b, n, n, l[k]}
		if n > 0 && b.Profile+n > l[k] {
			return v, stamp, fmt.Errorf("%s: profile %d + %d ahead exceeds %d", k, b.Profile, n, l[k])
		}
		h[dayOf(k)] = uint(b.Profile + n)
	}
	if !create {
		return v, stamp, nil
	}
	for _, k := range dates(l) {
		d := dayOf(k)
		a := v[k]
		if a.Expected.Profile >= a.Ceiling {
			continue
		}
		start, end := d, d.Add(19*time.Hour-time.Second)
		if anchor.After(start) {
			start = anchor.UTC()
		}
		if start.After(end) {
			continue
		}
		pick := cal.Suggest(h, start, end, xt.Everyday(xt.Hours(5, 19, 0)), uint(l[k]))
		if pick.Time.IsZero() {
			continue
		}
		a.Delta++
		a.Expected = a.Before.add(a.Delta)
		v[k] = a
		return v, pick.Time, nil
	}
	return v, stamp, fmt.Errorf("no slot at or after %s within approved days and ceilings", anchor.UTC().Format(time.RFC3339))
}

// No individual counter may regress, including after an interrupted wait.
func compare(key string, p projection, got pair) (bool, error) {
	w := p.Expected
	if got.Profile < p.Seen.Profile || got.Repository < p.Seen.Repository || got.Profile > w.Profile || got.Repository > w.Repository {
		return false, fmt.Errorf("%s: drift from %+v to %+v, expected %+v", key, p.Seen, got, w)
	}
	return got == w, nil
}
