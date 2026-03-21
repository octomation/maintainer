package contribute

import (
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"go.octolab.org/toolset/maintainer/internal/config"
	web "go.octolab.org/toolset/maintainer/internal/pkg/http"
	gh "go.octolab.org/toolset/maintainer/internal/service/github"
)

// Backdated pushes can change a past year whose request range stays
// constant. Require HTTP revalidation even for those historical reads.
type revalidate struct{ http.RoundTripper }

func (t revalidate) RoundTrip(req *http.Request) (*http.Response, error) {
	q := req.Clone(req.Context())
	q.Header.Set("Cache-Control", "no-cache")
	return t.RoundTripper.RoundTrip(q)
}

func Push(cnf *config.Tool) *cobra.Command {
	var o options
	var messages, days, weeks []string
	cmd := &cobra.Command{Use: "push [files...]", Short: "Preview or publish one calendar-checked change", Long: `Run at the checkout root with GITHUB_TOKEN. Preview by default.
Without bounds, preview after HEAD through now in UTC. Targets shows each
Sunday week's profile peak and ceiling, normally the higher of 5 and the peak.
To choose levels, inspect histogram YEAR and add [[contribution.2023]] with
set = [15, 25, 60] on the next line in ~/.config/maintainer/contributions.toml
(or $XDG_CONFIG_HOME/maintainer/contributions.toml). Use [[...]] once per year.
Split the week on January 1 if either year has a set. Choose the first level
at or above the peak, capped at the last. Empty weeks use the first level.
Every author timestamp must follow its parent strictly. Even explicit
limits cannot skip an earlier open day after the remote tip.
Pin the reviewed ceilings with --day or --week for --local and --apply.
Use --day for today. Author times run from 05:00:00 to 18:59:59 UTC.
If no working second has elapsed after HEAD, retry when one has.
At the ceiling, wait for another eligible day. If the calendar is
incomplete or uncertain, verify the profile before retrying.
A stable increase over a confirmed count appears in Adjustments.
Use -m 'subject' -m 'body' or one multiline message. No co-authors.
Use --local with files and a message to commit without pushing.
This still reads GitHub and reserves no capacity. At a CI boundary, test HEAD
and use --apply --include-ahead SHA without files to publish the whole range.
Use --forecast N to preview N new changes plus the existing outgoing range.
Otherwise omit files and message to check only the existing outgoing range.
Use --check to inspect an earlier push. After a lost Git response, run it
from the original repository on the published branch.`}
	f := cmd.Flags()
	f.BoolVar(&o.apply, "apply", false, "publish the outgoing range, optionally adding one commit")
	f.BoolVar(&o.local, "local", false, "create one local commit without pushing (exclusive with --apply)")
	f.IntVar(&o.forecast, "forecast", 0, "estimate UTC slots for N new changes without publishing")
	f.BoolVar(&o.check, "check", false, "verify any outstanding push without publishing")
	f.StringVar(&o.ahead, "include-ahead", "", "approve outgoing commits through this full HEAD SHA")
	f.StringArrayVarP(&messages, "message", "m", nil, "commit message (repeat for separate paragraphs)")
	f.StringArrayVar(&days, "day", nil, "UTC date through today and daily ceiling YYYY-MM-DD:N (repeatable)")
	f.StringArrayVar(&weeks, "week", nil, "completed UTC week, Sunday and daily ceiling YYYY-MM-DD:N (repeatable)")
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		o.Paths = args
		message, err := joinMessage(messages)
		if err != nil {
			return err
		}
		o.Message = message
		if o.local && (o.apply || o.check || cmd.Flags().Changed("include-ahead") || cmd.Flags().Changed("forecast") || len(args) == 0 || o.Message == "") {
			return errors.New("use --local only with dates, -m and files, without --apply, --include-ahead, --check or --forecast")
		}
		if cmd.Flags().Changed("forecast") && (o.forecast < 1 || o.apply || o.check || o.ahead != "" || o.Message != "" || len(args) > 0) {
			return errors.New("use --forecast with a positive count and only --day or --week")
		}
		if o.check {
			if len(args)+len(days)+len(weeks) > 0 || o.apply || o.ahead != "" || o.Message != "" {
				return errors.New("use --check alone")
			}
		} else if len(days)+len(weeks) > 0 || o.local || o.apply {
			l, e := bounds(days, weeks, time.Now())
			if e != nil {
				return e
			}
			o.limits = l
		}
		return invoke(cnf, cmd, o)
	}
	return cmd
}

func joinMessage(messages []string) (string, error) {
	for _, m := range messages {
		if strings.TrimSpace(m) == "" {
			return "", errors.New("expected a nonempty sole-author message paragraph")
		}
	}
	msg := strings.Join(messages, "\n\n")
	if len(messages) > 0 && !validMessage(msg) {
		return "", errors.New("expected a nonempty sole-author message without invalid control characters or outer whitespace")
	}
	return msg, nil
}

func Prune(cnf *config.Tool) *cobra.Command {
	var o options
	cmd := &cobra.Command{Use: "prune", Short: "Show the saved forecast and ResetID, or discard that exact state", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error { return invoke(cnf, cmd, o) }}
	cmd.Flags().StringVar(&o.discard, "discard", "", "owner only: discard this ResetID after independent verification")
	return cmd
}
func invoke(cnf *config.Tool, cmd *cobra.Command, o options) error {
	if cnf.Token == "" {
		return errors.New("set GITHUB_TOKEN")
	}
	ctx := cmd.Context()
	home, _ := os.UserHomeDir()
	client := web.GitHubClient(ctx, string(cnf.Token), func(base http.RoundTripper) http.RoundTripper {
		return revalidate{base}
	})
	st, e := openStore()
	if e != nil {
		return e
	}
	r := runner{store: st, src: gh.New(client).WithCache(gh.DefaultCacheDir(os.Getenv, home)), now: time.Now, wait: sleep}
	r.result.Action = cmd.Name()
	stop := r.tracing(ctx)
	e = r.run(ctx, cmd.Name(), o)
	stop()
	r.result.TelemetryGaps = r.gaps.Load()
	if e != nil {
		r.result.Reason = e.Error()
	}
	enc := json.NewEncoder(cmd.OutOrStdout())
	enc.SetIndent("", "  ")
	return errors.Join(e, enc.Encode(r.result))
}
