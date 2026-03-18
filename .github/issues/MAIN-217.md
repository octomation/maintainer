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
state: OPEN
stateReason: null
duplicateOf: null
createdAt: 2026-12-31T06:13:06Z
updatedAt: 2026-12-31T06:13:07Z
lastEditedAt: null
closedAt: null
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

- [ ] With no explicit bounds, the CLI and skill derive the first eligible UTC date and effective target from the Git suggestion, respecting HEAD, working hours and the profile calendar. A fresh session needs no prior conversation.
- [ ] Count outgoing commits once. Cover a full day, a week boundary with a different peak, a minimum above the weekly peak and a batch that cannot fit. Report any unscheduled items.
- [ ] Explicit dates and ceilings take precedence. Show inferred bounds before writing. Never expand explicit permissions or treat a forecast as approval to publish. Ask only for decisions that remain unresolved.
- [ ] Test the example and verify that preview and execution honor the forecast bounds. Document defaults and overrides in CLI help, the guide and the skill.

## Out of scope

Changing the weekly target rule, running arbitrary Git aliases or changing the interval policy in [[MAIN-216]].
