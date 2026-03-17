---
code: MAIN-214
id: I_kwDOE2M9Zc8AAAABturvrg
databaseId: 7363817390
number: 621
url: https://github.com/octomation/maintainer/issues/621
title: "github: contribution: group local commits at CI boundaries"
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
createdAt: 2026-12-29T16:36:13Z
updatedAt: 2026-12-29T16:36:14Z
lastEditedAt: null
closedAt: null
---

# github: contribution: group local commits at CI boundaries

## Motivation

A small change can need several commits before generated files, CLI wiring and tests agree. Pushing each intermediate state triggers redundant CI runs and can expose a broken revision. Keep the commits separate and publish the tested group once.

## Evidence from the first series

Nine signed commits reached main through eight confirmed pushes. The first push carried two commits. On March 16 the profile rose from 21 to 25, on March 17 from 15 to 20. The local release commit was held for atomic publication with its tag. All eight CI runs failed. Intermediate revisions exposed unused helpers and import formatting drift. One coverage run also measured a 101.75 ms hub query against the 100 ms threshold. Five local repetitions passed without changing that threshold. On [the last revision](https://github.com/octomation/maintainer/actions/runs/52560722977) both Go jobs failed the install assertion, which still expected three skills after the fourth shipped. Grouping alone cannot catch a stale check. Rehearse installation into an empty home as part of the boundary checks.

## Scope

Extend [[MAIN-212]] with `github contribution push --local`. Keep the default preview. Make `--local` and `--apply` mutually exclusive so an omitted write flag defaults to preview. With `--local`, check one change and its outgoing range, choose its UTC time and create a verified local commit. Preserve author checks, signing, hooks, path selection, the account lock and daily limits. Never send a ref or create a push receipt in local mode. The next invocation counts the resulting Git history again. A local commit reserves no capacity on GitHub.

The agent forecasts the list and marks CI boundaries before writing. Keep related commits together until their combined state can pass required checks. Verify the exact committed tree, then publish only the approved outgoing range. An explicit request for four commits in one push sets one boundary after the fourth commit. Respect release workflows that require a tag and branch to move together.

## Acceptance criteria

- [ ] Preview and invalid combinations leave HEAD, index and remote unchanged. A local write needs files and a message and counts every outgoing commit. Only publication requires the reviewed full HEAD SHA. Recheck outgoing signatures when signing is configured.
- [ ] Four local commits across two dates produce no remote updates, no speculative counter changes and no pending receipt. One explicit send checks the whole range, confirms the SHA and both counters on both dates and triggers one branch update.
- [ ] Exercise interruption, stale HEAD, signing and hook failures, another project consuming capacity, a moved remote, a busy account, partial counts and an uncertain grouped push. No silent retry, redate, reset or capacity increase.
- [ ] Verify all four bundled skills for both agents with the actual CI installation assertion in an isolated home.
- [ ] Teach the agent how to choose, test, publish and report CI boundaries. Include examples in the CLI reference and guide.

## Out of scope

Persistent plans, distributed reservations, automatic history rewriting, skipping hooks and creating release tags.
