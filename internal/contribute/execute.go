package contribute

import (
	"context"

	"time"

	gh "go.octolab.org/toolset/maintainer/internal/service/github"
)

type options struct {
	change
	limits         limits
	forecast       int
	apply, check   bool
	ahead, discard string
}
type result struct {
	Action                   string
	Forecast                 []time.Time `json:",omitempty"`
	Account, Project, Branch string
	Git                      *history  `json:",omitempty"`
	Stamp                    string    `json:",omitempty"`
	Tree                     string    `json:",omitempty"`
	Days                     vector    `json:",omitempty"`
	Previous                 *state    `json:",omitempty"`
	Observed                 *snapshot `json:",omitempty"`
	Pending                  *receipt  `json:",omitempty"`
	ResetID, Reason          string
	TelemetryGaps            int64
}
type runner struct {
	store
	telemetry
	viewer gh.PushIdentity
	src    source
	st     state
	now    func() time.Time
	wait   func(context.Context, time.Duration) error
	result result
}
