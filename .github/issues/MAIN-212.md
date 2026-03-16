---
code: MAIN-212
id: I_kwDOE2M9Zc8AAAABtpsnOA
databaseId: 7358588728
number: 619
url: https://github.com/octomation/maintainer/issues/619
title: "github: contribution: gate each push against the calendar with maintainer:contribute"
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
createdAt: 2026-12-29T12:34:56Z
updatedAt: 2026-12-29T12:34:57Z
lastEditedAt: null
closedAt: null
---

# github: contribution: gate each push against the calendar with maintainer:contribute

## Motivation

An agent has an ordered list of file changes and messages. GitHub can count a push late, partially, or never. Other checkouts share the same profile. Decide when one change can be published using fresh Git and GitHub data, including commits that are already ahead.

## Scope

- Keep the work list outside Maintainer. Give `maintainer:contribute` one change at a time. The owner sets permitted days or weeks and daily ceilings. The Go command chooses the author time and checks the remote default branch before and after commit. Preview by default. A single publication request can authorize the entire list within these limits. Forecast the ordered items by UTC day before starting, then run the verified loop autonomously without per-item approval. Stop if the scope changes or delivery is uncertain.
- Serialize cooperating writers on this machine. Count every eligible outgoing commit on its UTC author day before choosing a new slot. Explain the Git range, counts, projected changes, limits and reason for each refusal. Refuse incomplete data, ambiguous authorship, behind or divergent histories and any overflow.
- Durably record the expected remote SHA and profile and repository increments by account and date before the network write. Confirm the last push too. Bound increasing read delays, attempts and elapsed time. Never resend on an unknown outcome. Support inspection and deliberate reset with `prune` after independent verification.
- Expire idle contribution state after 24 hours in the local service only once HTTP is ready. Never touch the work list or Git history. Document the limitations of aggregate counts, local locks, expired state and unrelated publications.

## Acceptance criteria

- [ ] Test aligned and ahead histories, per-day limits including a two-commit backlog, UTC boundaries, behind and divergent branches, hooks, signatures, changed tips and index preservation.
- [ ] Simulate immediate, delayed, partial, lost, excessive and regressing counts, unavailable data and lost push responses. Check exact SHA and both counts, bounded waiting and no duplicate publication.
- [ ] Exercise contention across agents, worktrees, repositories and dates, interruption, explicit prune, and safe service cleanup. A resumed agent recalculates the next date from current observations.
- [ ] Cover combinations with deterministic tests, local bare Git remotes and a documented edge-case matrix. Keep diagnostics and optional telemetry free of credentials.
- [ ] Ship the skill, CLI reference and user guide with examples of a series forecast, autonomous execution, recalculation and recovery using the ResetID printed by prune.

## Out of scope

Distributed coordination, the service queue in [[MAIN-213]], storing an agent's plan, manufacturing work to meet a target or overriding checkout policy.
