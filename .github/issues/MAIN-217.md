---
code: MAIN-217
id: I_kwDOE2M9Zc8AAAABuVDsfQ
databaseId: 7404055677
number: 626
url: https://github.com/octomation/maintainer/issues/626
title: "github: contribution: derive the forecast from the Git suggestion by default"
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
createdAt: 2026-12-31T06:13:06Z
updatedAt: 2026-12-31T10:44:18Z
lastEditedAt: 2026-12-31T10:44:18Z
closedAt: 2026-12-31T10:43:54Z
---

# github: contribution: derive the forecast from the Git suggestion by default

## Motivation

A new session of `maintainer:contribute` asks for UTC dates and daily ceilings even when the user's Git workflow already supplies a suggestion. Treating the configured minimum as a hard ceiling can leave an entire batch unscheduled.

## PoC

Use a fixture where HEAD falls on January 2, 2026, with time for two commits that day. The profile shows 42 contributions that Friday and a peak of 50 earlier in the week. With no outgoing commits, compare the configured suggestion and the forecast.

```sh
maintainer github contribution suggest --target 25 git/3
maintainer github contribution push --forecast 2
```

The suggestion targets 50. The forecast should place both commits on January 2 and show 42 → 44 of 50 without asking for dates or limits.

## Acceptance criteria

- [x] With no explicit bounds, the CLI and skill derive the first eligible UTC date and effective target from the Git suggestion, respecting HEAD, working hours and the profile calendar. A fresh session needs no prior conversation.
- [x] Count outgoing commits once. Cover a full day, a week boundary with a different peak, a minimum above the weekly peak and a batch that cannot fit. Report any unscheduled items.
- [x] Require strictly increasing Git author timestamps (UTC seconds) from the remote tip through every outgoing commit and every new item. Reject equal or decreasing timestamps, including a regression inside an otherwise ordered range.
- [x] Fill the earliest available working day after the parent timestamp before advancing. Check every intervening day against its Sunday week's peak with a floor of 25. Count outgoing and planned items once. Explicit bounds may restrict writes but cannot authorize a gap. Refuse the plan and identify the earliest missed date.
- [x] Apply both checks to forecast, preview, local commit, direct publication and existing outgoing ranges. Recheck the calendar before push. Cover March 18 (19 of 25) before March 19 and November 24 (40 of 50) before December 22. After rewriting history, read actual profile counts without subtracting removed commits.
- [x] Respect explicit dates and ceilings within these invariants. Show inferred bounds before writing. Never expand explicit permissions or treat a forecast as approval to publish. Ask only for decisions that remain unresolved.
- [x] Test the example and verify that preview and execution honor the forecast bounds. Document defaults and overrides in CLI help, the guide and the skill.

## Out of scope

Changing the weekly target rule, running arbitrary Git aliases or changing the interval policy in [[MAIN-216]].
