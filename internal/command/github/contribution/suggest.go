package contribution

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"go.octolab.org/toolset/maintainer/internal/config"
	"go.octolab.org/toolset/maintainer/internal/model/github/contribution"
	"go.octolab.org/toolset/maintainer/internal/pkg/exit"
	xtime "go.octolab.org/toolset/maintainer/internal/pkg/time"
	"go.octolab.org/toolset/maintainer/internal/pkg/time/jitter"
)

// jitterLimit is the most a random jitter shifts a suggestion by.
const jitterLimit = time.Hour

func Suggest(cmd *cobra.Command, cnf *config.Tool) *cobra.Command {
	var (
		delta  bool
		short  bool
		target uint
	)
	cmd.Args = func(cmd *cobra.Command, args []string) error {
		return exit.WithUser(cobra.MaximumNArgs(1)(cmd, args))
	}
	cmd.SetFlagErrorFunc(func(_ *cobra.Command, err error) error { return exit.WithUser(err) })
	cmd.Short = "Suggest a moment to contribute"
	cmd.Long = `Suggests the first moment between the anchor and now, both inclusive,
on a day with fewer contributions than its week requires: the most a day
of the week has, but not less than --target. A moment is within the
schedule, 05:00-19:00 UTC every day. A random jitter moves it by less than
an hour and less than the time left until now or the end of the schedule,
whichever is earlier, divided by the contributions the day still needs, so
the rest of them fit; without time left, it stays. The table of the weeks
around the suggestion marks its day with brackets in stderr, and stdout
gets only the timestamp, in UTC, e.g., to pass it to git commit --date:
the commit keeps the chosen day in any time zone.

The argument is date[/weeks], the same as lookup has: the date is empty,
git, now, YYYY, YYYY-MM, YYYY-MM-DD, or RFC 3339, the weeks add to the week
of the date: +N after it, -N before it, or N/2, rounded down, on each side,
so an even N shows N+1 weeks; 5 without them, five weeks. The date is
the anchor; YYYY and YYYY-MM are anchored at the first day. An empty date
or git starts one second after the author date of HEAD in the current repository, or in the one
GIT_DIR points to; outside a repository, or in one without commits, it is
now. N is at most 53, so the table shows up to 54 weeks, and the year is not
before 1970.

It fails with a non-zero exit code if the anchor is in the future,
or if there is no suitable moment up to now.
` + tokenNote
	cmd.Example = `  git commit --date="$(maintainer github contribution suggest)"
  maintainer github contribution suggest --delta 2013-11-20
  maintainer github contribution suggest --target=5 2013/+10
  maintainer github contribution suggest --short 2013-11/-10`
	cmd.Flags().BoolVar(&delta, "delta", false, "prints the suggestion relative to now, e.g., -3d2H0M0S")
	cmd.Flags().BoolVar(&short, "short", false, "hides the table")
	cmd.Flags().UintVar(&target, "target", 5, "the minimum contributions a day requires")
	// TODO:configure setup from flags
	// TODO:extend support Location
	schedule := xtime.Everyday(xtime.Hours(5, 19, 0)) // TODO:extend UTC correction

	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		// The moment is printed to the second, so the window is whole seconds.
		now := time.Now().Truncate(time.Second)
		if target == 0 {
			return exit.WithUser(fmt.Errorf("please provide a positive target, e.g., --target=5"))
		}

		// data provisioning
		anchor, err := SuggestAnchor(args, now)
		if err != nil {
			return err
		}
		opts, scope, err := SuggestScope(args, anchor, now)
		if err != nil {
			return exit.WithUser(err)
		}

		if err := RequireToken(cnf); err != nil {
			return exit.WithUser(err)
		}
		service := NewService(cmd, cnf)
		chm, err := service.ContributionHeatMap(cmd.Context(), scope)
		if err != nil {
			return err
		}

		suggestion := contribution.Suggest(chm, opts.Value, now, schedule, target)
		if suggestion.Time.IsZero() {
			return Missed(cmd, args, chm, opts, now, schedule, target, short)
		}
		suggestion.Time = Moment(suggestion.Time, now, schedule, suggestion.Target-suggestion.Actual, jitter.FullRandom())

		// data presentation
		if !short {
			opts.Value = suggestion.Time // reuse options
			area, err := contribution.LookupRange(opts).ExcludeFuture(now)
			if err != nil {
				return err
			}

			accent := xtime.TruncateToDay(suggestion.Time)
			TableView(cmd.ErrOrStderr(), chm, area, func(day time.Time, txt string) string {
				if !day.Equal(accent) {
					return txt
				}
				return "[" + txt + "]"
			})
		}
		cmd.PrintErr("Suggestion is ")
		if delta {
			cmd.PrintErr(suggestion.Time.UTC().Format(time.RFC3339), ": ")
			cmd.Print(Datetime(suggestion.Time.UTC(), now))
		} else {
			cmd.Print(suggestion.Time.UTC().Format(time.RFC3339))
		}
		cmd.PrintErrf(", %d → %d\n", suggestion.Actual, suggestion.Target)
		return nil
	}

	return cmd
}

// SuggestAnchor uses a zero fallback to distinguish a real HEAD dated exactly now.
func SuggestAnchor(args []string, now time.Time) (time.Time, error) {
	head, err := FallbackDate(args, time.Time{})
	if err != nil {
		return time.Time{}, err
	}
	if head.IsZero() {
		return now, nil
	}
	next := head.UTC().Add(time.Second)
	// The generic schedule includes its endpoint. Git commits must stay
	// within the same half-open window as contribution push.
	if next.Hour() == 19 && next.Minute() == 0 && next.Second() == 0 {
		next = next.Add(time.Second)
	}
	return next, nil
}

// SuggestScope returns the lookup of the argument in format date[/weeks],
// where an empty or git date is the anchor and no weeks mean five centered
// on it, and the data a suggestion needs: from the beginning of the lookup
// up to now, because any moment between the anchor and now may be suggested.
func SuggestScope(
	args []string,
	anchor, now time.Time,
) (contribution.DateOptions, xtime.Range, error) {
	opts, err := ParseDate(args, anchor, 5, now)
	if err != nil {
		return opts, xtime.Range{}, err
	}
	opts.Value = ceilSecond(opts.Value)
	if opts.Value.After(now) {
		return opts, xtime.Range{}, fmt.Errorf(
			"the anchor %s is in the future, now is %s: nothing to suggest between them",
			opts.Value.Format(time.RFC3339), now.Format(time.RFC3339),
		)
	}

	scope, err := contribution.LookupRange(opts).ExcludeFuture(now)
	if err != nil {
		return opts, xtime.Range{}, err
	}
	// The lookup may end before now, but the data must not: a day without
	// data looks like a gap, whatever contributions it has.
	return opts, scope.Until(now), nil
}

// Jitter shifts the suggested time by a random duration, which is less than
// the jitter limit and less than the share of each remaining contribution
// in the time available from the suggested time to the earlier of now
// and the end of the schedule interval the time lies in, so the remaining
// contributions still fit there. No time available or a share shorter
// than a nanosecond means no shift.
func Jitter(t, now time.Time, hours xtime.Schedule, remaining uint, random jitter.Transformation) time.Time {
	end := hours.End(t)
	if end.IsZero() {
		return t
	}
	available := min(now.Sub(t), end.Sub(t))
	// the share is zero when it is shorter than a nanosecond,
	// which also keeps a huge count from overflowing the duration
	if available <= 0 || uint64(remaining) >= uint64(available) {
		return t
	}
	if margin := min(jitterLimit, available/time.Duration(max(remaining, 1))); margin > 0 {
		return t.Add(random.Apply(margin))
	}
	return t
}

// Moment jitters the suggested time and drops fractional seconds:
// the moment is printed to the second, and its delta from now must agree.
// It stays within the window, because the anchor and now are whole seconds.
func Moment(t, now time.Time, hours xtime.Schedule, remaining uint, random jitter.Transformation) time.Time {
	return Jitter(t, now, hours, remaining, random).Truncate(time.Second)
}

// Missed explains in stderr why there is nothing to suggest: the table
// of the weeks around the day that tells it, unless short, the reason,
// when a day short of its week opens, and the command with the least higher
// target that has a moment up to now. It returns the error the command fails with.
func Missed(
	cmd *cobra.Command,
	args []string,
	chm contribution.HeatMap,
	opts contribution.DateOptions,
	now time.Time,
	schedule xtime.Schedule,
	target uint,
	short bool,
) error {
	anchor := opts.Value
	miss := contribution.Explain(chm, anchor, now, schedule, target)
	if !short {
		// reuse options; the day is known, as the anchor is not after now
		if opts.Value = miss.Day; opts.Value.IsZero() {
			opts.Value = now
		}
		// the weeks may start at now, e.g., a pending Sunday, and show nothing
		area, err := contribution.LookupRange(opts).ExcludeFuture(now)
		if err != nil && !errors.Is(err, xtime.ErrFuturePeriod) {
			return err
		}
		if err == nil {
			TableView(cmd.ErrOrStderr(), chm, area)
		}
	}
	reason := Explanation(cmd, miss, anchor, now)
	if raised := contribution.Raise(chm, anchor, now, schedule, target); raised > 0 {
		cmd.PrintErrln("Or raise the target:", Rerun(cmd, args, raised))
	}
	return exit.WithNothing(fmt.Errorf(
		"nothing to suggest between %s and %s: %s",
		anchor.Format(time.RFC3339), now.Format(time.RFC3339), reason,
	))
}

// dayStamp names a day in a sentence, unlike the padded one of the table.
const dayStamp = "Jan 2"

// Explanation prints in stderr why there is nothing to suggest
// and when a day short of its week opens, and returns the reason in short.
func Explanation(cmd *cobra.Command, miss contribution.Miss, anchor, now time.Time) string {
	day := miss.Day.Format(dayStamp) // Closed and Pending
	var reason string
	switch miss.Reason {
	case contribution.CaughtUp:
		reason = "caught up"
		if !miss.Day.IsZero() {
			_, week := xtime.GregorianWeek(miss.Day)
			cmd.PrintErrf("Every day since %s has what its week requires, %d in #%02d.\n",
				xtime.TruncateToDay(anchor.UTC()).Format(dayStamp), miss.Target, week)
		}
	case contribution.Closed:
		reason = "the schedule is over by the anchor"
		cmd.PrintErrf("%s has %d of %d, but its schedule is over by the anchor.\n", day, miss.Actual, miss.Target)
	case contribution.Pending:
		reason = "the schedule has not opened yet"
		cmd.PrintErrf("%s has %d of %d, but its schedule opens at %s, in %s.\n", day, miss.Actual, miss.Target,
			miss.Next.UTC().Format(time.RFC3339), Datetime(miss.Next.UTC(), now))
		return reason
	}
	if !miss.Next.IsZero() {
		cmd.PrintErrf("The next gap opens at %s, in %s.\n",
			miss.Next.UTC().Format(time.RFC3339), Datetime(miss.Next.UTC(), now))
	}
	return reason
}

// shellSafe matches an argument that needs no quotes in a shell.
var shellSafe = regexp.MustCompile(`^[A-Za-z0-9_./:+@%=,-]+$`)

// Rerun returns the command line that runs the command again with the target:
// the same arguments and the flags of its own that are set, but no inherited
// ones, so the token stays out of it.
func Rerun(cmd *cobra.Command, args []string, target uint) string {
	line := []string{cmd.CommandPath()}
	cmd.LocalNonPersistentFlags().VisitAll(func(flag *pflag.Flag) {
		switch {
		case !flag.Changed, flag.Name == "target":
		case flag.Value.Type() == "bool" && flag.Value.String() == "true":
			line = append(line, "--"+flag.Name)
		default:
			line = append(line, "--"+flag.Name+"="+shellQuote(flag.Value.String()))
		}
	})
	line = append(line, fmt.Sprintf("--target=%d", target))
	for _, arg := range args {
		line = append(line, shellQuote(arg))
	}
	return strings.Join(line, " ")
}

// shellQuote quotes the argument for a shell, unless it needs no quotes.
func shellQuote(arg string) string {
	if shellSafe.MatchString(arg) {
		return arg
	}
	return "'" + strings.ReplaceAll(arg, "'", `'\''`) + "'"
}

// ceilSecond rounds the time up to a whole second: a moment is printed
// to the second, which must not move it before the anchor.
func ceilSecond(t time.Time) time.Time {
	if floor := t.Truncate(time.Second); !floor.Equal(t) {
		return floor.Add(time.Second)
	}
	return t
}
