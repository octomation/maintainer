---
code: MAIN-207
id: I_kwDOE2M9Zc8AAAABjs9S9Q
databaseId: 6690919157
number: 588
url: https://github.com/octomation/maintainer/issues/588
title: "fetch: show the previous path when adopt replaces a recorded checkout"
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
createdAt: 2026-11-30T07:10:16Z
updatedAt: 2026-11-30T07:10:16Z
lastEditedAt: null
closedAt: null
---

# fetch: show the previous path when adopt replaces a recorded checkout

## Motivation

A pinned checkout that moves to a new place shows up in the plan as a plain `adopt` with only the new path. The state still records the old path, and the planner adopts the checkout because the recorded path differs from the pin, but the plan does not say so. The line reads like a new checkout was found, and the owner cannot tell a move of their own from something unexpected without reading the state file.

Example: the owner moves a checkout from `~/Projects/Notes` to `~/Archive/Notes` and changes its pin in `fetch.toml`. The next `fetch` prints only

```text
  = adopt      owner/notes                  → ~/Archive/Notes
               + fetch remote-tracking refs
```

and nothing in the output mentions `~/Projects/Notes`.

## PoC

```bash
$ maintainer fetch
  = adopt      owner/notes                  → ~/Archive/Notes
               was ~/Projects/Notes (pin changed)
               + fetch remote-tracking refs
```

## Acceptance criteria

- [ ] When `adopt` replaces a state record whose path differs from the new one, the plan names the previous path, in the text output and in `--format json`.
- [ ] An `adopt` of a repository with no record yet prints as before, without that line.
- [ ] The paths are shown in the same form as the other lines of the plan (`<root>` and `~` shortening).
- [ ] The fetch guide in `docs/content/` explains the line.

## Out of scope

Moving pinned checkouts on disk, or any change to when `adopt` is planned.
