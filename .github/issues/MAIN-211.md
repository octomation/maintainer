---
code: MAIN-211
id: I_kwDOE2M9Zc8AAAABkJSDfQ
databaseId: 6720619389
number: 589
url: https://github.com/octomation/maintainer/issues/589
title: "release: check hub admission before the tag and publish the tap through brew-action"
issueType: Feature
labels:
  - "scope: docs"
  - "scope: code"
  - "scope: test"
  - "impact: medium"
  - "effort: medium"
assignees:
  - kamilsk
milestone: null
parent: null
issueFields: {}
state: OPEN
stateReason: null
duplicateOf: null
createdAt: 2026-12-01T12:44:22Z
updatedAt: 2026-12-29T11:53:29Z
lastEditedAt: 2026-12-29T11:53:29Z
closedAt: null
---

# release: check hub admission before the tag and publish the tap through brew-action

## Motivation

A stable release publishes a Formula, an installer, a module, an agent plugin and two announcements. An admission failure discovered after the immutable GitHub release leaves part of that release unavailable. Catch it before signing and check again before publication. Let the owner retry a single publisher without rebuilding the release.

## How to verify

Run `make workflow-doctor REASON="before the next stable release"` on the candidate workflow. Check each destination with the same App identity used for publication. Use test fixtures for refusal and retry scenarios. Do not revoke live access or republish a historical tag to test a failure.

## Acceptance criteria

- [x] CI checks the repository metadata, guides, icon, preview, release note and ordered skill list with the pinned hub actions. The check, link and publish steps agree on the tool and skill names.
- [x] Repository Doctor checks admission by repository ID and owner/name with a separate App token for each of octolab/homebrew-tap, octolab/install, octolab/skills, octolab/vanity, octolab/changelog and octopot/kamil.samigullin.info. Missing or unreadable grants and stale names fail the check.
- [ ] Before signing a stable tag, the local release procedure must reject missing, failed or stale admission evidence for the candidate. A successful secrets check alone is insufficient. Identify the destination and required grant without exposing tokens.
- [ ] Stable CD repeats admission before building or publishing the release. Test a denied destination, an unreadable variable and a stale name. No release or publisher runs on failure. A prerelease can ship without access to the stable channels and leaves all six unchanged.
- [ ] A refusal gives the owner actionable steps to repair the affected grant. Test that the instructions preserve unrelated publishers and require explicit owner action.
- [x] GoReleaser builds the Formula with `skip_upload: true`. The release retains the `homebrew` artifact. The separate brew job publishes the Formula and its catalog record through brew-action. The other publishers consume the shared links independently.
- [x] A stable release reaches all six destinations. Verify the signed Formula and plugin commits, the plugin digests against the binary, the installer, module, both announcements and their links and thumbnails. Check that the preceding version remains available.
- [ ] Demonstrate that a failed brew publication can be retried from the retained artifact without rerunning GoReleaser, recreating the GitHub release or invoking successful publishers. Document the retry and the fallback when the artifact expires.

## Verification evidence

[Doctor](https://github.com/octomation/maintainer/actions/runs/52507887005) checked the six grants. [CI](https://github.com/octomation/maintainer/actions/runs/52511871173) and [v0.6.3 delivery](https://github.com/octomation/maintainer/actions/runs/52511871130) exercised the successful path. The [release procedure](https://github.com/octomation/maintainer/blob/v0.6.3/skills/release/references/publish.md) covers post-publication checks.

## Out of scope

Changing organization grants, modifying the hubs or their actions, and rolling the workflow out to other repositories.
