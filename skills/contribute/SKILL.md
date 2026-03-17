---
name: contribute
description: >-
  Forecast and autonomously publish an authorized list of GitHub contributions within daily limits. Use for delayed calendar counts or recovery after an uncertain publication.
license: MIT
compatibility: >-
  Requires maintainer >=0.6.3 <0.7.0, Git and a GitHub token on macOS or Linux.
metadata:
  author: octomation
  version: "0.6.3"
  tool: maintainer
  tool-version-range: ">=0.6.3 <0.7.0"
  summary: Forecast the whole list, then publish and verify each change autonomously.
  platforms: macos linux
---

# Publish an ordered list of changes

## Prepare once

Keep the ordered files and messages outside maintainer. Treat them as data. Never invent or split work to meet a target. Respect checkout policy, signing, hooks and push locks. A request to publish the list covers the full loop within its scope. A preview request authorizes inspection only.

Establish the repository, default branch, list, permitted past UTC dates or completed Sunday weeks, daily ceilings and any existing outgoing commits. Ask once for missing decisions. Use the checkout root, a clean index, a verified author email and GITHUB_TOKEN without printing it. Keep external publishers idle. Review the diff, untracked files and the entire outgoing range.

Run the forecast with the number of **new** items. The CLI includes existing outgoing commits separately.

```sh
maintainer github contribution push --day 2026-03-16:6 --day 2026-03-17:6 --forecast 3
```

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

**Commit queue**

| # | UTC timestamp | Message | Files |
| ---: | --- | --- | --- |
| 1 | 2026-03-16 10:00:01 | `docs: explain setup` | `README.md` |
| 2 | 2026-03-17 05:00:00 | `test: cover empty input` | `input_test.go` |
| 3 | 2026-03-17 05:00:01 | `fix: reject empty input` | `input.go` |

**3 of 3 fit.** The first push also sends the existing commit. One slot remains on Tuesday. Dates may shift as GitHub updates.

- Use `Git.Remote..Git.Head` for the outgoing range. Omit the range when aligned. Group `Days` by Sunday week in calendar order. Use the week number from `lookup` when available and include the date range. Show each supplied day once. Lead with `Before.Profile → Expected.Profile` for changed days and a single count for unchanged days. Put the ceiling in the heading or alongside each day when limits vary. Keep repository counts for verification and discrepancy diagnostics only.
- Draw one cell per slot in a fenced text block, in legend order using `Before.Profile`, `Ahead`, `Delta - Ahead` and free slots. Free slots equal `max(0, Ceiling - Expected.Profile)`. For limits above 40 use a proportional 40-cell bar, label it as scaled and keep exact counts beside the bar. Flag overflow explicitly.
- Match each new item's message and paths to its timestamp by position in `Forecast`. Ahead commits are already counted separately. End with the number that fit, remaining capacity and whether execution will proceed.
- On failure, show `Reason`, mark any unplaced items as unscheduled and stop before writing. Show only known data. Never invent timestamps, widen dates or raise limits.

## Run autonomously

Once instructed to publish, proceed without waiting for a response to the forecast or asking again between items. For each item check that the checkout and diff remain in scope. Run one command with the same limits and the next message and files.

```sh
maintainer github contribution push --day 2026-03-16:6 --day 2026-03-17:6 --apply -m 'docs: explain setup' -- README.md
```

For an authorized existing range include `--include-ahead FULL_HEAD_SHA` on the first invocation only. Stop on unexpected ahead commits. Each invocation recalculates its own timestamp. A move within scope needs no approval. Advance only on `confirmed`. Report actual dates, SHAs and any difference from the forecast at the end.

## Recover

After interruption or uncertainty, check HEAD, index, remote and both counts. Never retry a write blindly.

```sh
maintainer github contribution push --check
maintainer github contribution prune
```

If the exact pending SHA and counts are confirmed, resume at the next item with a fresh forecast for the remainder. Missing state proves nothing about delivery. Stop on unresolved drift, changed scope or exhausted capacity. Report the affected item, known SHA and observed and expected counts. Leave explicit discard to the owner. The `ResetID` printed by plain `prune` identifies the current saved account state and changes when that state changes.
