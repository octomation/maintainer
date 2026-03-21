---
title: GitHub contributions
description: See your contribution pace and choose where to focus your next open source session.
---

# GitHub contributions

Use your contribution calendar as a record of visible activity: read recent weeks, identify a lighter day, and choose a target for your next open source session. These commands read the account identified by `GITHUB_TOKEN` in the environment through GitHub's GraphQL API. Use `push --local` to commit locally or `push --apply` to publish.

```sh
export GITHUB_TOKEN=your_token
maintainer github contribution lookup 2026-01-12/4
```

```text
 Day / Week   #01   #02   #03   #04   #05    Date
------------ ----- ----- ----- ----- ----- --------
 Sunday       25    25    25    15    15    Jan 25
 Monday       25    25    17    15    15    Jan 26
 Tuesday      25    25    15    15    15    Jan 27
 Wednesday    25    25    15    15    15    Jan 28
 Thursday     25    25    15    15    15    Jan 29
 Friday       25    25    15    15    15    Jan 30
 Saturday     25    25    15    15    15    Jan 31
------------ ----- ----- ----- ----- ----- --------
               distribution{15: 19, 17: 1, 25: 15}
```

Each day shows what the calendar of that year on your profile shows, wherever you and your computer are: a pull request review, an opened issue or pull request, and a created repository count on their UTC date, and commits on the date they carry. A pull request you reviewed more than once in a year counts once, on the day of the latest review, as on the profile.

The table lets you compare days across weeks. Weeks start on Sunday, and the week that contains January 1 is `#01`. A `-` is a day with no contributions; a `?` marks a future day in the displayed window. The final Date column locates each row in the last week. The footer counts the shown past days by their number of contributions: here 19 days had 15. Counts show GitHub activity, not the value or difficulty of the work. Without a token, the command fails before any request and names `GITHUB_TOKEN`.

## See your recent pace

```sh
maintainer github contribution lookup                 # the latest commit's week and the one before
maintainer github contribution lookup now/-3          # recent weeks through today
maintainer github contribution lookup 2026-09-05/4    # centered on a date
maintainer github contribution lookup 2026-09-05/+2   # look forward from a date
maintainer github contribution lookup now/-3 > pace.txt  # keep the table in a file
```

The argument is `date[/weeks]`. The date is empty, `git`, `now`, a year (`2026`), a month (`2026-09`), a day (`2026-09-05`), or an RFC 3339 timestamp; a year or month is anchored at its first day, not shown whole. An empty date and `git` mean the author date of HEAD in the current repository, or in the one `GIT_DIR` points to; outside a repository, or in one without commits, they mean now. The weeks add to the date's week: `+N` after it, `-N` before it, or `N` split as ⌊N/2⌋ on each side. Without them, `lookup` uses `-1`. `N` is at most 53, so the table shows up to 54 weeks, the year is not before 1970, and a period entirely in the future is an error. The table goes to stdout, so it can be saved to a file or piped to `grep`; notes about the data, such as a month with reviews below, go to stderr.

## Choose a contribution target

```sh
maintainer github contribution suggest --target 25 git/3
maintainer github contribution suggest --short --target 25 2026-01-12
git commit --date="$(maintainer github contribution suggest)"
```

`suggest` takes the same `date[/weeks]` argument, with `5` weeks by default; an empty date or `git` starts one second after HEAD’s author time when a commit exists. An explicit date is inclusive. It answers with the first moment from the anchor up to now, within 05:00–19:00 UTC, on a day with fewer contributions than its week requires: the highest count in that week, but not less than `--target` (default `5`). The table goes to stderr with the day marked by brackets, such as `[20]`, and stdout gets only the timestamp in UTC, such as `2026-01-26T05:51:27Z`, so it can feed `git commit --date` and the commit lands on the chosen day in any time zone. `--short` hides the table and `--delta` prints the time relative to now.

For a batch with unpublished commits, use `push --forecast`. A single `suggest` reads HEAD and the profile without reserving slots for local commits.

The moment includes a random jitter, so repeat runs differ. It is less than an hour and less than the time left until now or the end of the schedule, whichever comes first, divided by the contributions the day still needs: with 50 to go and an hour left, it is under 72 seconds, so the rest still fit, and with no time left there is none. The moment never moves past now or out of the schedule. An anchor in the future or another input error, such as a zero `--target`, exits with `2`. If no suitable moment exists up to now, `suggest` says why in stderr instead of guessing: every day since the anchor has what its week requires, or the day's schedule is over or not open yet. It tells when the next gap opens, proposes a higher `--target` when one has a moment, and exits with `4`. Nothing is committed or scheduled.

## Keep a baseline, then compare

```sh
maintainer github contribution snapshot 2026 > before.json
# Return later, after GitHub has recorded more contributions.
maintainer github contribution diff before.json 2026
```

`snapshot` writes a JSON object of UTC dates and daily counts for one calendar year, cut at now. Without a year it uses the current year. `diff` takes **base then head**: each argument is either a snapshot file or a four-digit year fetched from GitHub. An argument that is `--token` or starts with `--token=` is refused, because the flag is removed: write a snapshot file of that name as `./--token…`. It prints a row for each day that differs, with a signed difference:

```text
 Day          before   after   diff
------------ -------- ------- ------
 2026-09-08     25      28      +3
 2026-09-09     25      23      -2
```

A day only one side has counts as zero on the other and is shown as `-`, so it is listed only if it has contributions; a line under the table names the days only one side covers. When nothing differs, `diff` says `There is no diff between …`. For two saved points in time, run `maintainer github contribution diff before.json after.json`; comparing two files needs no token.

Snapshots record what GitHub reported at the time of the read. Current-day counts can still change as GitHub processes activity; keep the original file if you need a stable comparison.

## Find the shape of a year

```sh
maintainer github contribution histogram 2026
maintainer github contribution histogram 2026-09
maintainer github contribution histogram --with-zero 2026-09-25
```

`histogram` groups days by their contribution count, a row per count from the lowest, with the exact number of days and a bar of `#`, one per day:

```text
Contributions  Days  Distribution
4                 1  #
15               95  ####################
18                3  #
25              191  ########################################
50               22  #####
```

When the most frequent count has more than 40 days, the bars are scaled so that its bar is 40 characters, and a row with days keeps at least one `#`; the Days column stays exact. The output does not depend on the terminal: a narrow one and a file get the same lines. Pass a year, month, or day; a day selects its week. Zero-count days are hidden by default, and `--with-zero` includes them.

## Fast repeat runs

The commands keep the contributions they read in `$XDG_CACHE_HOME/maintainer/contributions`, or in `~/.cache/maintainer/contributions` without it. Each run asks GitHub for the totals of the months it shows and reads again only the months whose totals have changed, and a recent month that shows GitHub's calendar ([below](#contributions-without-a-date)), so a repeated `lookup` takes about a second; the first run of a year takes several seconds. Deleting the folder is safe: the next run reads everything again.

## Contributions without a date

GitHub counts some contributions without saying when they happened, such as ones in private repositories your token cannot read. A month with them shows the days of GitHub's own calendar instead, which puts reviews on the dates of your GitHub account's time zone, so a review there can be a day off. GitHub also dates its latest contributions with a delay, so the current month may take the calendar for a while: the commands read it again on every run until two days after the month ends, so a contribution GitHub has dated by then counts on its own day. If such a month has reviews, the command names it on stderr:

```text
warn: the GitHub API gives no date for some contributions of 2023-06, such as ones in private repositories the token cannot read, so the days there are those of its calendar, where a review may be a day off
```

## Check a calendar push

Keep your list of changes separately. From the checkout root, preview one message and its files. Set `GITHUB_TOKEN` for the account whose calendar you want to track. Git sets the author from `user.name` and `user.email`. Maintainer does not request access to your email list. Use a clean index and the writable default branch of a non-fork GitHub.com repository.

```sh
maintainer github contribution push --day 2025-12-28:25 --day 2025-12-29:25 -m 'docs: explain setup' -- README.md
```

Pass one multiline message or repeat `-m` for separate paragraphs. For example, `-m 'docs: explain setup' -m 'Keep the command next to the expected output.'` adds an explanation after a blank line. Lines starting with `#` survive. Each argument must contain text. Body indentation is preserved. The combined message must have no outer whitespace, co-author trailers or control characters other than line feeds and tabs.

To forecast a list, pass the number of **new** changes. Keep the ordered messages and paths with your agent.

```sh
maintainer github contribution push --forecast 2
```

Without dates, the forecast and single-change preview look for slots after HEAD through the current second in UTC. Each author timestamp must be strictly later than its parent’s, starting at the remote tip. Two commits can share a day but never the same second.

By default, each Sunday week has a daily limit of 5 or the week’s highest profile count, whichever is higher. An empty week starts at 5. A week already level at 15 stays at 15. If Friday has 42 and the peak is 50, two changes take Friday to 44. Pin the reviewed date with `--day 2026-01-02:50` before writing.

### Choose weekly targets for a year

Run `maintainer github contribution histogram 2023` to see which daily totals are common. Suppose you want to keep weeks at 15 and 25 and bring weeks at 30 or 50 up to 60. Create `~/.config/maintainer/contributions.toml`. If you set `XDG_CONFIG_HOME`, use `$XDG_CONFIG_HOME/maintainer/contributions.toml` instead.

```toml filename="contributions.toml"
[[contribution.2023]]
set = [15, 25, 60]

[[contribution.2026]]
set = [20, 50]
```

Use double brackets and one entry per UTC year from 1970 through 9999. List one or more strictly increasing integers from 1 through 1,000,000. The file applies to all checkouts for this user. Standalone `suggest` keeps its own `--target` rule.

Run `maintainer github contribution push --forecast 2` without dates. The first level that covers the week’s peak becomes the daily ceiling. Count days before HEAD when finding the peak. If either year has a set, split the week at January 1 UTC. Each part has its own peak and uses its year’s set or the default rule. If neither year has a set, keep the whole week together.

| Weekly peak in 2023 | Daily ceiling | Result |
| --- | --- | --- |
| 0 | 15 | Start an empty week at the first level. |
| 15 or 25 | Same as the peak | Fill gaps and leave a full week alone. |
| 30 or 50 | 60 | A day at 30 with room after HEAD goes to 32. |
| 61 | 60 | Leave days at or above 60 alone and fill lighter days up to 60. |

When `Inferred` is true, `Targets` gives the profile `Peak`, the optional `Set` and the chosen `Ceiling` by Sunday or January 1. Unpublished commits use up space without raising the peak. Pin the dates and ceilings from `Days` for replay. If the first available date is July 9, use `--day 2023-07-09:60` for both changes. Explicit bounds supply their own ceilings. If another project takes the last slot, stop and check the unpublished commits before changing the plan.

### Keep the earliest available date

Every UTC day, including weekends, has a window from 05:00:00 through 18:59:59. A lower ceiling or a missing date cannot authorize skipping room before that window closes. If March 18 has 19 of 25 and HEAD is at 05:33 UTC that day, a forecast for seven commits places six on March 18 and one on March 19. Asking for March 19 alone fails. Forecast again without bounds to see the earliest available dates. After rewriting history, check the live calendar because removed commits may still count.

Use `--day` to include today. A `--week` must have ended. Suppose it is 19:22 UTC on December 31, HEAD was authored at 18:55:42 UTC and the profile shows 43 of 50. The following forecast fits seven new commits between 18:55:43 and 18:59:59 UTC. Asking for eight reports `item 8 of 8` and the ceiling.

```sh
maintainer github contribution push --day 2026-12-31:50 --forecast 7
```

If no working second has elapsed after HEAD, retry at 05:00 UTC or once another second is available within the window. After 18:59:59 UTC, the window can still have unused seconds after HEAD. When the ceiling is reached, forecast again on the next eligible day. An incomplete calendar or uncertain month boundary means GitHub's count could not be verified. Check the profile and retry once the data settles. A forecast reserves nothing. While today's window is growing, a later preview can choose different seconds.

For a batch that fills one day and continues on the next, supply both ceilings.

```sh
maintainer github contribution push --day 2025-12-28:25 --day 2025-12-29:25 --forecast 3
```

With 23 contributions on each day and one Sunday commit ahead, the three `Forecast` timestamps fall on Sunday, Monday and Monday. The first push includes the existing commit. `Days` shows the expected totals. If the list does not fit, the forecast stops at the first item without a slot and returns the prefix that fits. It reserves nothing.

Ask `maintainer:contribute` to publish the list within the specified limits. The agent shows the forecast and proceeds autonomously, grouping dependent changes and confirming each push before starting the next group. Each actual date can shift within the permitted range.

Each date has a hard ceiling on profile activity. Maintainer schedules each commit with a reproducible shift of less than an hour and less than each remaining contribution’s share of the time left. It counts each outgoing commit once on its UTC author day. It does not query repository contribution counts. Repeat `--day` for UTC dates through today or use `--week 2025-12-28:25` for all seven days of a completed Sunday week. Dates cannot overlap. Maintainer chooses a time from 05:00 up to 19:00 UTC after the remote and outgoing author times. It sets both commit dates. For example, three commits might fall at 05:10:42, 05:41:06 and 06:24:56 UTC. With the same counts, bounds, history and elapsed window, the forecast matches successive commits. Near closing time the gap can shrink to one second. Forecast again if the calendar or outgoing range changes.

For example, with 23 contributions on Sunday and two outgoing Sunday commits, `Days` shows `Ahead` 2 and `Expected` 25. The new commit goes to Monday if there is room. With 24 already on Sunday the two outgoing commits alone exceed 25, so the index stays untouched.

Review the diff and the whole outgoing range. To authorize a commit and push, repeat the command with `--apply` before `--`. When ahead, also supply `--include-ahead` with the reviewed full HEAD SHA. Omit both the message and the paths to publish only existing commits. Hooks and configured signing still run. If the remote or counts change after the commit, the local commit can remain ahead.

### Run CI once for a group of commits

To keep a series local until the complete change can pass CI, use `--local` for each item. It reads GitHub, counts every outgoing commit and creates one commit with normal hooks and signing. It never pushes or reserves a slot. Omitting both `--local` and `--apply` previews a change. The two flags are mutually exclusive.

For example, keep a command, its wiring, tests and documentation together. Run from the checkout root with a clean index and the changes ready in the named files. Stop on any error.

```sh
maintainer github contribution push --week 2025-12-28:25 --local -m 'feat: add lookup' -- lookup.go
maintainer github contribution push --week 2025-12-28:25 --local -m 'feat: register lookup' -- main.go
maintainer github contribution push --week 2025-12-28:25 --local -m 'test: cover lookup' -- lookup_test.go
maintainer github contribution push --week 2025-12-28:25 --local -m 'docs: explain lookup' -- README.md
```

Each successful call returns `committed locally` and its `LocalSHA`. Review the entire outgoing range and save the last verified SHA in `tested_sha`. Run the required checks on that exact revision in a clean checkout. Once they pass, send all four commits without creating a fifth.

```sh
maintainer github contribution push --week 2025-12-28:25 --apply --include-ahead "$tested_sha"
```

The result is one branch update. Workflow triggers decide which checks run. If two commits land on Sunday and two on Monday, confirmation requires the calendar count to increase by two on **each** day. When commit signing is enabled, every outgoing signature must verify.

A file lock covers the calendar read, Git operation and confirmation for commands sharing the same state directory. Other machines, manual pushes and GitHub activity bypass it. An unrelated increase of one can match a pending contribution before it arrives. A larger increase stops the command. Keep other publishers idle. If another project fills Sunday before you push, the command stops and your four commits stay local. Inspect the conflict before deciding how to proceed. Existing commits keep their dates. If releasing requires an atomic branch and tag push, stop after local checks and use your release process.

### Edge cases

| Observation | Decision |
| --- | --- |
| Behind, diverged, unknown remote tip, staged work or unfinished Git operation | Stop before staging. Inspect both tips and integrate manually. |
| Fork | Git checks the default branch. Maintainer does not query fork status. A push to a fork may succeed without increasing the calendar, leaving confirmation pending. |
| Author email belongs to another account | Git can publish the commit, but confirmation stops if the calendar does not advance. Check the author email and the calendar before another push. |
| Multiple commits ahead | Count each on its UTC author day. Reject merges, co-authors, a different author email, a nonzero UTC offset or any date without a ceiling. |
| Another local writer or cleanup holds the lock | Stop immediately. Retry inspection after it finishes. |
| Another project has an outstanding push on this account | Resolve the earlier push before choosing a new slot. Two cooperating projects that each send one commit on the same date advance the shared forecast from 20 to 21 to 22. |
| Previous counts disagree with GitHub | After confirmation, two consecutive readings of a higher total let the forecast use it. `Adjustments` explains the change, for example 18 → 19, so two more commits give 21. Decreases and unstable totals that persist for the retry budget (up to one minute) require inspection with `prune`. A pending push still needs separate confirmation. |
| Missing data, ambiguous month boundary, overshoot or regression during confirmation | Stop. Compare the reported reason, expected and observed counts, and remote SHA. |
| Accepted push with delayed counts | Wait for the forecast calendar count on **every** affected date, including the last push. Poll after 5, 8, 12, 15 and 15 seconds at most, within 60 seconds including reads. |
| Lost response or missing event | Keep the expected SHA and counts. Never send again automatically. |

### Check or clear a forecast

```sh
maintainer github contribution push --check
maintainer github contribution prune
```

The first command checks the calendar from any directory after Git has acknowledged the push. If Git lost the response, run it at the original checkout root on the published branch. The remote tip must match the saved SHA. Even a preview can confirm it. After timeout a later check gets one fresh observation. The second command prints the saved account state. Read the `ResetID` field from the JSON or extract it with `maintainer github contribution prune | jq -r '.ResetID'`. This fingerprint covers the whole saved account state. An empty value means there is nothing to discard. A stale value cannot clear newer observations. Only after independently checking all senders, commits and counts should the owner run `maintainer github contribution prune --discard RESET_ID`. It forgets all dates for this account without changing Git or GitHub.

The [local service](/service/) removes records aged 24 hours or more during its hourly sweep of `~/.local/state/maintainer/contribute`. Manual deletion, expiry and discard remove evidence. The next call starts from live counts. A late event can then exceed a ceiling. Check any uncertain publication independently before continuing.

The lock covers cooperating processes sharing the same home. Keep other machines and manual publishers idle. GitHub reports totals. An unrelated event can mask a missing one, and the final check cannot prevent an outside publication. Optional tracing with `MAINTAINER_CONTRIBUTE_OTLP=1` sends operation timings to your configured OTLP HTTP collector.

## Useful boundaries

- A GitHub token is required when reading the live calendar, even for a public profile. The CLI queries the token owner's calendar rather than taking a username.
- For the calendar readers, an input error exits with `2` before any request: an unknown subcommand or flag, an argument outside the command's grammar or in the future, or a missing token.
- `snapshot` takes one year, while `histogram` accepts year, month, or day. `lookup` and `suggest` accept date anchors and week spans.
- The `suggest` schedule is fixed at 05:00–19:00 UTC.
- Use `maintainer github contribution <command> --help` for the grammar and examples of each command.
