---
code: MAIN-219
id: I_kwDOE2M9Zc8AAAABuhe7pg
databaseId: 7417084838
number: 628
url: https://github.com/octomation/maintainer/issues/628
title: "github: contribution: push rejects today's available slots after a same-day commit"
issueType: Bug
labels: []
assignees:
  - kamilsk
milestone: null
parent: null
issueFields: {}
state: CLOSED
stateReason: COMPLETED
duplicateOf: null
createdAt: 2026-12-31T19:31:04Z
updatedAt: 2027-01-01T16:04:14Z
lastEditedAt: 2027-01-01T16:04:14Z
closedAt: 2027-01-01T16:02:34Z
---

# github: contribution: push rejects today's available slots after a same-day commit

## Problem

After a bot publishes to the default branch, `maintainer:contribute` can block the next release until midnight UTC. In v0.6.5, `suggest` finds room after the latest commit, but `push --forecast` reports no slot without reading the profile for that day. This breaks the Git-based planning workflow in [[MAIN-217]].

## PoC

Freeze the clock at `2026-12-31T19:22:46Z`. Use a default branch aligned with its remote, with HEAD authored at `2026-12-31T18:55:42Z`. Set the profile counts for December 27–31 to 24, 25, 50, 50 and 43 respectively.

```sh
maintainer github contribution suggest --target 25 git/3
maintainer github contribution push --forecast 1
maintainer github contribution push --forecast 7 --day 2026-12-31:50
```

The suggestion shows 43 → 50. The first forecast reports `no slot at or after 2026-12-31T18:55:43Z`. The second requires a past UTC day. Advancing only the clock to `2027-01-01T00:00:00Z` makes all seven commits fit on December 31.

## Expected behavior

Allow the elapsed part of the current UTC day when the profile count can be verified. The first forecast should show 43 → 44 of 50. Seven commits fit between 18:55:43 and 18:59:59 UTC. An eighth has no slot.

## Acceptance criteria

- [x] Reproduce the example with a fixed clock. Inferred bounds and an explicit day agree on the date, ceiling and capacity for one, seven and eight items. Identify the first unscheduled item.
- [x] Cover a clock inside working hours, before opening and after closing. Author times increase strictly after the parent, stay within working hours and never exceed the current time. Preserve the earliest eligible day when a batch spans yesterday and today.
- [x] With unchanged inputs, forecast, preview, local commits and publication agree. Count existing outgoing commits once. Preserve explicit limits, the pre-push calendar check and post-push confirmation.
- [x] Test UTC midnight and month and year boundaries. Refuse publication with a specific reason when the count is uncertain, changes unexpectedly or the day is full.
- [x] Update CLI help, the contributions guide and `maintainer:contribute` so users can distinguish unavailable time, exhausted capacity and an unverifiable calendar, and know when to retry.

## Out of scope

Changing the weekly target, extending working hours, allowing future author times or rewriting published history.
