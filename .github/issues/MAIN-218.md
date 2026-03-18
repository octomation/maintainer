---
code: MAIN-218
id: I_kwDOE2M9Zc8AAAABuVDwTw
databaseId: 7404056655
number: 627
url: https://github.com/octomation/maintainer/issues/627
title: "github: contribution: reconcile external calendar changes before forecasting"
issueType: Bug
labels: []
assignees:
  - kamilsk
milestone: null
parent: null
issueFields: {}
state: OPEN
stateReason: null
duplicateOf: null
createdAt: 2026-12-31T06:13:11Z
updatedAt: 2026-12-31T06:13:11Z
lastEditedAt: null
closedAt: null
---

# github: contribution: reconcile external calendar changes before forecasting

## Problem

[what breaks, whom it affects and how — one or two sentences.]

## PoC

```bash
$ [the command or steps that show the defect]
```

## Expected behavior

[what should happen.]

## Acceptance criteria

- [ ] [a checkable result: the same PoC gives the expected behavior.]

## Out of scope

[what this task does not do.]
## Motivation

A confirmed contribution in another repository can leave a saved profile count behind GitHub. In v0.6.4 a forecast for two commits waited until the deadline even though the day had six free slots. Moving the batch to another date hides the discrepancy and changes the user's plan.

## PoC

Start with a confirmed profile count of 18 on March 18, 2026 and no pending publication. Publish one eligible commit outside the executor in another repository. Once GitHub consistently reports 19, use a checkout with no outgoing commits and room in the working day.

```sh
maintainer github contribution prune
maintainer github contribution push --day 2026-03-18:25 --forecast 2
```

The saved count is 18. Expect a forecast of 19 → 21 of 25 on March 18, with no manual reset.

## Acceptance criteria

- [ ] Distinguish a verified external increase after a confirmed publication from a pending or uncertain push. Show the previous and observed counts and the reason for any adjustment.
- [ ] Recalculate remaining capacity from the verified count, including outstanding local commits once. Revalidate before publication. If the day filled up, report the affected items without moving them outside approved dates.
- [ ] Never infer delivery from a count alone, erase pending evidence, resend an uncertain push or discard unrelated history. Keep forecast read-only with respect to Git and the remote.
- [ ] Test a stable external increase, delayed and conflicting observations, a decrease, a pending SHA, a full day and a concurrent change before publication. When unresolved, stop within a bounded time with the date, counts and recovery instructions.
- [ ] Explain safe recovery in the guide and `maintainer:contribute`, including when the owner must intervene.

## Out of scope

Coordinating multiple agents through the service ([[MAIN-213]]) or automatically resetting account state.
