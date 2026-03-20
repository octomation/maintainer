---
code: MAIN-216
id: I_kwDOE2M9Zc8AAAABuLLi2g
databaseId: 7393698522
number: 625
url: https://github.com/octomation/maintainer/issues/625
title: "github: contribution: vary the intervals between scheduled commits"
issueType: Feature
labels: []
assignees:
  - kamilsk
milestone: null
parent: null
issueFields: {}
state: CLOSED
stateReason: COMPLETED
duplicateOf: null
createdAt: 2026-12-30T19:27:23Z
updatedAt: 2026-12-31T10:44:16Z
lastEditedAt: 2026-12-31T10:44:16Z
closedAt: 2026-12-31T10:43:53Z
---

# github: contribution: vary the intervals between scheduled commits

## Motivation

A batch scheduled by `maintainer:contribute` can put every commit one second after its predecessor even when hours remain in the day. Give author timestamps the bounded variation users get from `github contribution suggest` ([[MAIN-118]]) while keeping the forecast useful for reviewing a batch ([[MAIN-214]]).

## PoC

With HEAD authored at 05:00:02 UTC on 2026-11-25, 28 contributions counted that day and no outgoing commits, preview six changes with v0.6.4.

```sh
maintainer github contribution push --day 2026-11-25:50 --forecast 6
```

The forecast and six successive local commits gave 05:00:03, 05:00:04, 05:00:05, 05:00:06, 05:00:07 and 05:00:08 UTC. Expect varied gaps within the same day, with the count still moving from 28 to 34.

## Acceptance criteria

- [x] Apply bounded jitter by default in the CLI and the contribution skill. As in `suggest`, limit the offset by the time left in the daily window and the remaining contributions. Leave room for the rest of a batch that fits.
- [x] With unchanged inputs, the forecast, preview, successive `--local` commits and direct publication agree on author times. Verify against `git log --format=%aI`. Publishing an existing range preserves its timestamps.
- [x] Keep whole-second UTC timestamps strictly increasing after HEAD and any outgoing commits. Respect approved dates, working hours and daily ceilings. At a tight boundary, shrink the jitter to zero if necessary. Report an unavailable slot before writing when the batch cannot fit.
- [x] Cover varied gaps with controlled randomness, a nearly full day, the last seconds of a window, rollover to an approved day and resuming a partial batch. Tests must be repeatable.
- [x] Update the guide and `maintainer:contribute` examples to show varied intervals and explain when a changed calendar requires a fresh forecast.

## Out of scope

Delaying execution with sleeps, changing GitHub polling or retry intervals, changing daily limits or rewriting existing commits.
