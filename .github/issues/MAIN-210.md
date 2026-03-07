---
code: MAIN-210
id: I_kwDOE2M9Zc8AAAABtW4BQA
databaseId: 7338852672
number: 610
url: https://github.com/octomation/maintainer/issues/610
title: "skills: ship cli, review and release in the maintainer plugin"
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
createdAt: 2026-12-28T17:51:14Z
updatedAt: 2026-12-29T10:43:33Z
lastEditedAt: 2026-12-29T10:43:33Z
closedAt: null
---

# skills: ship cli, review and release in the maintainer plugin

## Motivation

Release instructions exceed the project instruction budget. Load them on demand and give the CLI wrapper a name that describes its job.

## PoC

Run `maintainer skill info --json` and select `maintainer skill show --skill release` for the release procedure.

## Acceptance criteria

- [ ] The maintainer plugin and binary agree on cli, review and release. The plugin and catalog tag retain the maintainer name. Explain migration from the old skill.
- [x] Check the CLI recipes against the command tree and review instructions against the report script. Review both with Antigravity in at most three rounds.
- [x] Move the release procedure to release, cover stable and candidate releases, and review it with Antigravity. Keep AGENTS.md below 32 KiB.
- [x] Cover tact-app/reminders in the shared release skill, including its two binaries, vault checks and landing preview.

## Publication dependency

Coordinate HUGS-104 (octolab/hugs v0.3.1) and SKLA-7 (octomation/skills-action v0.6.1). Check, link and publish take `tool: maintainer` and `skills: cli review release`. The first skill supplies the main digest and description. Retire the old extra-skills input in one step.

Use the released skills-action v0.6.1 and Hugs v0.3.1 to keep the primary skill independent of the plugin name. Verify check, link and publish with the same three names and compare the published digests with the binary. Do not rename the plugin or change previous catalog tags.

[skills-action#2](https://github.com/octomation/skills-action/issues/2) kept the original main skill and added optional skills to preserve existing plugins, source paths and digests. [Catalog issue #4](https://github.com/octolab/skills/issues/4) applied it to maintainer. A [Hugs bundle](https://github.com/octolab/skills/tree/main/plugins/hugs) is a separate unversioned plugin assembled from published copies. It adds its own index skill. The maintainer plugin must retain its release provenance and match the binary byte for byte.

Verify the new version and a replay of an older tag. In both cases the plugin stays maintainer and its catalog ref stays maintainer--vX.Y.Z. A standalone install by skill name must select the maintainer plugin path to avoid collisions.

## Out of scope

Publishing a release or defining the contribution procedure.
