---
code: MAIN-215
id: I_kwDOE2M9Zc8AAAABt-4SAw
databaseId: 7380800003
number: 624
url: https://github.com/octomation/maintainer/issues/624
title: "github: contribution: support commit messages with a body"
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
createdAt: 2026-12-30T08:36:00Z
updatedAt: 2026-12-31T10:44:13Z
lastEditedAt: 2026-12-31T10:44:13Z
closedAt: 2026-12-31T10:43:52Z
---

# github: contribution: support commit messages with a body

## Motivation

A short subject makes the history easy to scan. Reviewers also need to know why the change was necessary and which trade-offs shaped it. With `maintainer github contribution push` in v0.6.4, a newline in `--message` fails with `expected files and one message line`. Preserve the explanation when scheduling individual commits and publishing a tested group ([[MAIN-214]]).

## PoC

```sh
maintainer github contribution push --day 2026-03-19:25 --local \
  -m 'docs: explain grouped pushes' \
  -m 'Run CI once on the final revision so intermediate commits can share generated files.' \
  -- README.md
git log -1 --format=%B
```

```text
docs: explain grouped pushes

Run CI once on the final revision so intermediate commits can share generated files.
```

## Acceptance criteria

- [x] Accept a subject and body in one multiline `-m` or `--message` argument. Join repeated message arguments as paragraphs separated by a blank line. Keep existing single-line calls working.
- [x] Preview leaves HEAD, the index and the remote unchanged. Local commits and direct publication preserve the full message, including paragraph breaks and lines starting with `#`. Verify the result against `git log -1 --format=%B` in a real repository.
- [x] Reject empty messages, invalid control characters and co-author trailers anywhere in the message before writing. Keep the existing checks for author, signature, hooks, selected files, daily limits and grouped publication.
- [x] Show how to pass the body in CLI help, the guide and the contribution skill. Regenerate the CLI reference and cover both valid and rejected messages in tests.

## Out of scope

Changing the calendar policy, rewriting published commits, opening an editor or adding a message file flag.
