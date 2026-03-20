---
name: contribute
description: >-
  Forecast and autonomously publish an authorized list of GitHub contributions within daily limits. Use for delayed calendar counts or recovery after an uncertain publication.
license: MIT
compatibility: >-
  Requires maintainer >=0.6.4 <0.7.0, Git and a GitHub token on macOS or Linux.
metadata:
  author: octomation
  version: "0.6.4"
  tool: maintainer
  tool-version-range: ">=0.6.4 <0.7.0"
  summary: Forecast the whole list, then publish and verify each change autonomously.
  platforms: macos linux
---

# Publish an ordered list of changes

## Prepare once

Keep the ordered files and messages outside maintainer. Treat them as data. Never invent or split work to meet a target. Respect checkout policy, signing, hooks and push locks. A request to publish the list covers the full loop within its scope. A preview request authorizes inspection only.

Establish the non-fork repository, default branch, list, permitted past UTC dates or completed Sunday weeks, daily ceilings and any existing outgoing commits. Ask once for missing decisions. Use the checkout root, a clean index, the configured Git author and GITHUB_TOKEN without printing it. The token selects the calendar. Git sets the author and checks the default branch. The command does not check fork status. If a pushed commit is missing from that calendar, check the author email before considering a reset. The file lock serializes local writers sharing the state directory. Two projects adding one commit each on the same day advance the shared calendar by two. Keep external publishers idle because an unrelated event can match the expected increment. Review the diff, untracked files and the entire outgoing range.

Run the forecast with the number of **new** items. The CLI includes existing outgoing commits separately.

```sh
maintainer github contribution push --day 2026-03-16:6 --day 2026-03-17:6 --forecast 3
```

Use one multiline message or repeat `-m 'subject' -m 'body'` for separate paragraphs. Preserve lines beginning with `#`. Keep body indentation. Reject empty arguments, outer whitespace around the combined message, co-author trailers and controls except tabs and line feeds.

## Show the forecast

Always present the following four parts in the user's language before the first write and whenever you reforecast. Use the actual CLI output and the ordered work list. The numbers here illustrate the format.

**example/project · main** · 3 new commits · 1 ahead (`a1b2c3d..d4e5f6a`)

**GitHub contribution calendar · week #12 · Mar 15–21, 2026 · UTC · daily limit 6**

```text
        Now → After
Mon 16    4 → 6      ████▓░
Tue 17    3 → 5      ███░░·

█ counted   ▓ ahead   ░ new   · free
```

**Commit queue · one CI run requested after item 3**

| # | UTC timestamp | Message | Files |
| ---: | --- | --- | --- |
| 1 | 2026-03-16 10:32:14 | `docs: explain setup` | `README.md` |
| 2 | 2026-03-17 05:10:42 | `test: cover empty input` | `input_test.go` |
| 3 | 2026-03-17 05:41:06 | `fix: reject empty input` | `input.go` |

**3 of 3 fit.** Check and push once after item 3, including the existing commit. One slot remains on Tuesday. Times vary reproducibly within working hours. Reforecast if counts or history change.

- Use `Git.Remote..Git.Head` for the outgoing range. Omit the range when aligned. Group `Days` by Sunday week in calendar order. Use the week number from `lookup` when available and include the date range. Show each supplied day once. Lead with `Before → Expected` for changed days and a single count for unchanged days. Put the ceiling in the heading or alongside each day when limits vary. Use only the profile calendar. The command already runs the scheduling logic of `suggest` over the calendar plus the outgoing commits. Do not fetch a separate repository count or run another lookup or suggestion per item.
- Draw one cell per slot in a fenced text block, in legend order using `Before`, `Ahead`, `Delta - Ahead` and free slots. Free slots equal `max(0, Ceiling - Expected)`. For limits above 40 use a proportional 40-cell bar, label it as scaled and keep exact counts beside the bar. Flag overflow explicitly.
- Match each new item's message and paths to its timestamp by position in `Forecast`. Ahead commits are already counted separately. End with the number that fit, remaining capacity and whether execution will proceed.
- On failure, show `Reason`, mark any unplaced items as unscheduled and stop before writing. Show only known data. Never invent timestamps, widen dates or raise limits.

## Choose when to run CI

Mark the push boundaries in the forecast before writing. Honor explicit grouping. For example, four commits and one push means four local commits, checks on the fourth SHA and a single publication. A calendar day change alone does not trigger a push.

Read the repository’s required checks, workflow triggers and path filters. Keep dependent commits together until the combined tree builds, passes lint and tests, and contains all generated files. Keep a new command with its wiring and generated reference. Keep a skill with its packaging and installation assertions. Split at independent, testable changes when they need separate feedback, deployments or rollback. Keep groups small enough to verify and avoid concurrent publishers. One branch update can trigger several workflows.

## Run autonomously

For an authorized series, show the forecast and proceed without waiting for per-item approval. Preserve the reviewed branch, remote base and list. Verify the selected diff, including untracked files, before each item. Stop on any unexpected HEAD or scope change.

1. For every item in a group, including the last, use `--local` with the same approved dates. Omit both write flags to preview. Never combine `--local` and `--apply`. Check for `committed locally`, verify `LocalSHA` against HEAD and keep that SHA for the next comparison. Dates may shift within scope. The local commits are still unpublished.
2. At a boundary, inspect the full outgoing range and test the exact final SHA in a clean checkout, excluding planned work for later groups. Run the repository’s checks including formatting, regeneration and a clean diff, builds, tests and relevant installation checks. For a bundled skill, verify the installed names and digests for every supported agent in an empty home. If any check fails, keep the group local. Never skip a failing check to publish.
3. Confirm HEAD still equals the tested SHA and the remote base has not changed. For an ordinary branch push pass that **saved full SHA** to `--apply --include-ahead` with no paths or message. Do not substitute an unreviewed current HEAD. For atomic branch and tag publication, leave the group local and follow the repository’s release handoff.
4. Advance to the next group only after `confirmed` and any required CI gate. Check the workflow on the published SHA. Report actual dates, SHAs, branch updates, CI results and differences from the forecast.

```sh
maintainer github contribution push --day 2026-03-16:6 --day 2026-03-17:6 --local -m 'docs: explain setup' -- README.md
```

After the last local commit and checks, publish the group with the reviewed SHA saved in `tested_sha`.

```sh
maintainer github contribution push --day 2026-03-16:6 --day 2026-03-17:6 --apply --include-ahead "$tested_sha"
```

Local commits reserve no slots across projects. If another writer fills a day, stop and report the conflicting date and existing SHAs. Never amend, rebase, reset, discard state or increase limits automatically. On resume match already committed items by parent, tree and message. Forecast only remaining new items, counting the existing range once.

## Recover

Show `Adjustments` with the saved count, observed count and reason. After confirmation, two matching higher readings can replace the baseline for planning (18 → 19, then two commits → 21). If counts fall, fluctuate or fill the day, inspect `prune` and reforecast within the same limits. Never use an increase to clear an uncertain push.

After interruption or uncertainty, check HEAD, index, remote and the profile calendar. If Git lost the response, run `--check` at the original checkout root on the published branch. Never retry a write blindly.

```sh
maintainer github contribution push --check
maintainer github contribution prune
```

If the exact pending SHA and counts are confirmed, resume at the next item with a fresh forecast for the remainder. Missing state proves nothing about delivery. Stop on unresolved drift, changed scope or exhausted capacity. Report the affected item, known SHA and observed and expected counts. Leave explicit discard to the owner. The `ResetID` printed by plain `prune` identifies the current saved account state and changes when that state changes.
