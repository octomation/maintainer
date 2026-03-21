// Package contribute admits a single publication against the GitHub calendar.
package contribute

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"
	"time"

	"go.octolab.org/toolset/maintainer/internal/config"
)

type limits map[string]int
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
	Before, Expected, Seen int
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
			if e != nil || err != nil || cap <= 0 || cap > config.MaxContributionLimit || start.Year() < 1970 || start.After(now) || width == 7 && (start.Weekday() != time.Sunday || start.AddDate(0, 0, 7).After(now)) {
				return nil, fmt.Errorf("need a UTC day through today or completed Sunday week and ceiling YYYY-MM-DD:N, got %q", entry)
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

// window includes both endpoints. Freeze the last elapsed second for the whole batch.
func window(day, anchor, now time.Time) (time.Time, time.Time) {
	start, end := day.Add(5*time.Hour), day.Add(19*time.Hour-time.Second)
	if anchor.After(start) {
		start = anchor.UTC()
	}
	if now.Before(end) {
		end = now.UTC().Truncate(time.Second)
	}
	return start, end
}

// Choose the first eligible second after the latest outgoing author time.
// Reserve the whole unpublished range before considering one new change.
func project(l limits, counts map[string]int, ahead map[string]int, anchor, now time.Time, create bool) (vector, time.Time, error) {
	v := vector{}
	var stamp time.Time
	for _, k := range dates(ahead) {
		if l[k] == 0 {
			return v, stamp, fmt.Errorf("%s: %d ahead without a ceiling", k, ahead[k])
		}
	}

	for _, k := range dates(l) {
		b, ok := counts[k]
		if !ok || b < 0 {
			return v, stamp, fmt.Errorf("%s: missing or inconsistent counts %+v", k, b)
		}
		n := ahead[k]
		v[k] = projection{b, b + n, b, n, n, l[k]}
		if n > 0 && b+n > l[k] {
			return v, stamp, fmt.Errorf("%s: profile %d + %d ahead exceeds %d", k, b, n, l[k])
		}
	}
	if !create {
		return v, stamp, nil
	}
	const unavailable = "no elapsed working second within approved days"
	reason := unavailable
	firstDay := anchor.UTC().Truncate(24 * time.Hour)
	for _, k := range dates(l) {
		day := dayOf(k)
		if day.Before(firstDay) {
			continue
		}
		a := v[k]
		if a.Expected >= a.Ceiling {
			reason = fmt.Sprintf("%s has reached its ceiling (%d of %d)", k, a.Expected, a.Ceiling)
			continue
		}
		start, end := window(day, anchor, now)
		if start.After(end) {
			reason = unavailable
			continue
		}
		a.Delta++
		a.Expected = a.Before + a.Delta
		v[k] = a
		return v, varied(start, end, a.Ceiling-a.Expected+1), nil
	}
	return v, stamp, fmt.Errorf("no slot at or after %s: %s", anchor.UTC().Format(time.RFC3339), reason)
}

// Seed from the first free second and remaining capacity. Both are the
// same when replaying a forecast one commit at a time, even after a push.
func varied(start, last time.Time, remaining int) time.Time {
	seconds := int(last.Sub(start)/time.Second) + 1
	width := min(3600, seconds/remaining)
	if width <= 1 {
		return start
	}
	rng := rand.New(rand.NewPCG(uint64(start.Unix()), uint64(remaining)))
	return start.Add(time.Duration(rng.IntN(width)) * time.Second)
}

// No calendar day may regress, including after an interrupted wait.
func compare(key string, p projection, got int) (bool, error) {
	w := p.Expected
	if got < p.Seen || got > w {
		return false, fmt.Errorf("%s: drift from %+v to %+v, expected %+v", key, p.Seen, got, w)
	}
	return got == w, nil
}
