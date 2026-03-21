package github

import (
	"context"
	"errors"
	"time"

	"go.octolab.org/toolset/maintainer/internal/model/github/contribution"
)

// ExactYear uses the snapshot reconstruction but lets a writer reject ambiguous months.
func (s *Service) ExactYear(ctx context.Context, login string, year int, days []string) (contribution.HeatMap, []string, error) {
	refresh := map[string]bool{}
	for _, day := range days {
		if len(day) >= 7 {
			refresh[day[:7]] = true
		}
	}
	return s.yearEvents(ctx, login, year, refresh)
}

// CheckBoundary cross-checks a day at a month seam inside one overlapping
// request window. A disagreement (including ambiguous repeated reviews)
// blocks a write even if the yearly snapshot raised no warning.
func (s *Service) CheckBoundary(ctx context.Context, login string, day time.Time, want int) error {
	if day.Day() != 1 && day.AddDate(0, 0, 1).Day() != 1 {
		return nil
	}
	// Like yearEvents, include both adjacent account days. A late UTC
	// review can already belong to tomorrow in the account's time zone.
	window := span{from: day.AddDate(0, 0, -1), to: day.AddDate(0, 0, 2).Add(-time.Second)}
	spans := []span{window}
	totals, err := s.monthTotals(ctx, login, spans)
	if err != nil {
		return err
	}
	events, err := s.fetchMonth(ctx, login, window, totals[0])
	if err != nil {
		return err
	}
	counts, _, err := placeEvents(day, day, spans, map[string]monthEvents{window.label(): events})
	if err != nil {
		return err
	}
	if events.Calendar != nil || int(counts[day]) != want {
		return errors.New("uncertain month boundary, check the profile")
	}
	return nil
}
