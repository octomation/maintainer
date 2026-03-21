---
code: MAIN-220
id: I_kwDOE2M9Zc8AAAABuwplRg
databaseId: 7432987974
number: 629
url: https://github.com/octomation/maintainer/issues/629
title: "github: contribution: choose weekly targets from a yearly set"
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
createdAt: 2027-01-01T16:30:15Z
updatedAt: 2027-01-01T17:18:48Z
lastEditedAt: 2027-01-01T17:18:47Z
closedAt: 2027-01-01T17:17:54Z
---

# github: contribution: choose weekly targets from a yearly set

## Motivation

A fixed minimum of 25 reopens weeks already level at 15 and leaves weeks at 30 or 50 untouched even when the owner wants to bring both to 60. The annual histogram shows how often each count occurs, but cannot tell which levels the owner wants to keep. Make the choice predictable across sessions, including a new week with no activity.

## PoC

For a year with 168 days at 15, 127 at 25, 42 at 30, 21 at 50 and 7 at 60, choose 15, 25 and 60 as the desired levels. Start with time left after HEAD in a week level at 25 followed by a week level at 30.

```sh
maintainer github contribution histogram 2023
maintainer github contribution push --forecast 2
```

Leave the first week alone. Show the first eligible day in the second week going from 30 to 32 of 60 and explain why 60 was chosen.

## Acceptance criteria

- [x] Let the owner specify a set of daily targets for each UTC year. Explain the choice for empty, mixed, full and over-target weeks and at New Year. For years without a set, use the higher of 5 and the weekly peak. An empty week starts at 5. Reject invalid settings before writing.
- [x] Pick the smallest allowed level covering the weekly profile peak. With 15, 25 and 60, start empty weeks at 15, keep peaks of 15 and 25, and bring peaks of 30 and 50 to 60. Never promote a full week just to fit the batch.
- [x] Forecast from HEAD and check every earlier eligible day from the remote tip against the same rule, even with explicit bounds. Reject a December jump when a March slot remains. Keep reviewed ceilings and count unpublished commits once.
- [x] Verify forecast, preview, local commit and publication against a local remote. If another project takes the last reviewed slot, block the push without raising the limit or moving the commit.
- [x] Show how to choose limits using the histogram, explain the effective target in the forecast and document safe replay in CLI help, the guide and maintainer:contribute.

## Out of scope

Inferring the owner's preferences from frequencies alone, changing standalone suggestions or Git aliases, reserving slots between projects ([[MAIN-213]]) and rewriting history.
