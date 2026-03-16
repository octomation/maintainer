package github

import (
	"context"
	"errors"
	"fmt"
	"strings"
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

type PushIdentity struct{ Login, ViewerID, RepositoryID, Tip string }

// PushViewer checks the linked email without exposing it in an error.
func (s *Service) PushViewer(ctx context.Context, email string) (PushIdentity, error) {
	u, _, err := s.client.Users.Get(ctx, "")
	if err != nil {
		return PushIdentity{}, err
	}
	if u.GetNodeID() == "" || u.GetLogin() == "" {
		return PushIdentity{}, errors.New("missing viewer")
	}
	id := PushIdentity{Login: u.GetLogin(), ViewerID: u.GetNodeID()}
	if email == "" || strings.EqualFold(email, fmt.Sprintf("%d+%s@users.noreply.github.com", u.GetID(), id.Login)) {
		return id, nil
	}
	list, _, err := s.client.Users.ListEmails(ctx, nil)
	if err != nil {
		return PushIdentity{}, errors.New("cannot verify author email with this token")
	}
	for _, e := range list {
		if e.GetVerified() && strings.EqualFold(e.GetEmail(), email) {
			return id, nil
		}
	}
	return PushIdentity{}, errors.New("author email must be verified on the token account")
}

const pushQuery = `query($owner:String!, $name:String!, $from:DateTime!, $to:DateTime!) {
 repository(owner:$owner,name:$name){ id isFork viewerPermission defaultBranchRef{name target{oid}} }
 viewer { id login contributionsCollection(from:$from,to:$to){
 totalCommitContributions
 commitContributionsByRepository(maxRepositories:100){
 repository{id} contributions(first:100){pageInfo{hasNextPage} nodes{occurredAt commitCount}}
 } } }
}`

type pushData struct {
	Repository struct {
		ID, ViewerPermission string
		IsFork               *bool
		DefaultBranchRef     struct {
			Name   string
			Target struct{ OID string }
		}
	}
	Viewer struct {
		ID, Login               string
		ContributionsCollection struct {
			TotalCommitContributions        *int
			CommitContributionsByRepository []struct {
				Repository    struct{ ID string }
				Contributions struct {
					PageInfo struct{ HasNextPage *bool }
					Nodes    []struct {
						OccurredAt  time.Time
						CommitCount int
					}
				}
			}
		}
	}
}

func (s *Service) PushCount(ctx context.Context, repo, branch string, day time.Time) (PushIdentity, int, error) {
	owner, name, _ := strings.Cut(repo, "/")
	var d pushData
	err := s.queryGraphQL(ctx, pushQuery, map[string]any{"owner": owner, "name": name, "from": day, "to": day.Add(24*time.Hour - time.Second)}, &d)
	if err != nil {
		return PushIdentity{}, 0, errors.New("cannot read repository contributions")
	}
	return d.count(branch, day)
}

func (d pushData) count(branch string, day time.Time) (PushIdentity, int, error) {
	r, v := d.Repository, d.Viewer
	id := PushIdentity{Login: v.Login, ViewerID: v.ID, RepositoryID: r.ID, Tip: r.DefaultBranchRef.Target.OID}
	if id.Tip == "" || r.ID == "" || v.ID == "" || v.Login == "" || r.IsFork == nil || *r.IsFork || r.DefaultBranchRef.Name != branch ||
		(r.ViewerPermission != "ADMIN" && r.ViewerPermission != "MAINTAIN" && r.ViewerPermission != "WRITE") {
		return id, 0, errors.New("need a writable non-fork default branch and authenticated viewer")
	}
	c := v.ContributionsCollection
	missing := errors.New("incomplete repository counts")
	if c.TotalCommitContributions == nil || c.CommitContributionsByRepository == nil {
		return id, 0, missing
	}
	seen := map[string]bool{}
	total, count := 0, 0
	for _, g := range c.CommitContributionsByRepository {
		key, p := g.Repository.ID, g.Contributions.PageInfo.HasNextPage
		if key == "" || seen[key] || p == nil || *p || len(g.Contributions.Nodes) == 0 {
			return id, 0, missing
		}
		seen[key] = true
		for _, n := range g.Contributions.Nodes {
			if n.CommitCount <= 0 || n.OccurredAt.Format(time.DateOnly) != day.Format(time.DateOnly) {
				return id, 0, missing
			}
			total += n.CommitCount
			if key == r.ID {
				count += n.CommitCount
			}
		}
	}
	if total != *c.TotalCommitContributions {
		return id, 0, missing
	}
	return id, count, nil
}

// CheckBoundary cross-checks a day at a month seam inside one overlapping
// request window. A disagreement (including ambiguous repeated reviews)
// blocks a write even if the yearly snapshot raised no warning.
func (s *Service) CheckBoundary(ctx context.Context, login string, day time.Time, want int) error {
	if day.Day() != 1 && day.AddDate(0, 0, 1).Day() != 1 {
		return nil
	}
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
