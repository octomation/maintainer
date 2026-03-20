---
name: release
description: >-
  Prepare, verify or recover a stable release or release candidate of octomation/maintainer or tact-app/reminders. Use for maintainer:release, release notes, signed tag handoff and post-release checks in either repository.
license: MIT
compatibility: >-
  Requires the target checkout, Git, gh, Go, Node.js and the release tools listed in the repository.
metadata:
  author: octomation
  version: "0.6.5"
  tool: maintainer
  tool-version-range: ">=0.6.5 <0.7.0"
  summary: Prepare and verify stable releases and candidates of maintainer and Tact Reminders.
  platforms: macos linux
---

# Releasing maintainer and Tact Reminders

Use the target checkout’s release instructions. Confirm the repository, target tag and current phase before acting. Resolve all repository paths from its root and reference links from this skill. Replace vX.Y.Z with the full target tag, including any candidate suffix. If the tag already exists, inspect the release and workflow before resuming. Never repeat a push on assumption.

Check `git remote get-url origin` in the target checkout. For
`tact-app/reminders`, use the [Reminders procedure](references/reminders.md)
with the [ground rules](#ground-rules). For any other repository outside
these two, consult its own release guide.

## octomation/maintainer

1. [Prepare the candidate and note](references/prepare.md). Check the working tree, previous stable tag, channel health and release scope. For a candidate keep the published stable version everywhere except skill metadata and compatibility text.
2. [Prepare the artifacts](references/artifacts.md). Patch the image for stable releases only. Prepare the annotation for both kinds. Record the commit, tag and completed checks in the ignored release directory.
3. [Hand over and verify](references/publish.md). Wait for the owner to commit, verify HEAD and rerun clean checks on the final commit before handing over the signing and push command. Resume after the owner pushes. Follow the failure section if publication stops.

Each release has a curated note and a signed tag. Check six destinations
for a stable release. The four distribution jobs publish the Formula,
installer, plugin and Go module. Two separate changelog jobs announce it on
changelog.octolab.org and kamil.samigullin.info. A green run covers only
the jobs that exist. Check the [workflow before tagging](references/prepare.md#stable-release-destinations).
A candidate (`vX.Y.Z-rcN`) gets a separate GitHub prerelease and never
becomes *Latest*. Skip distribution and both announcements for candidates.
Read `.github/workflows/README.md` for the pipeline and
`docs/README.md#keep-the-release-accurate` for the guide.

## Ground rules

- Prepare one command per handoff. The owner reviews, commits, signs tags
  and pushes. Check the resulting commit or tag before the next step.
- A change is a series of commits planned up front, each bound to its issue
  (`, issue #N` while it is in progress, `, closes #N` on the commit that
  finishes it). The agent stages one self-contained commit at a time, writes
  its message under `.agents/release/vX.Y.Z/messages/` and gives
  `git contrib < <file>`: `type(scope): summary`, then, when it helps, a body
  wrapped at 72 columns. An intermediate state the working tree no longer has
  is staged from blobs (`git hash-object -w` and `git update-index
  --cacheinfo`), leaving the tree as it is. Tests and linters run on the end
  state, not on each commit.
- What can be verified mechanically the agent does without asking: the checks
  before the release, the release commit, the note, the image and the tag
  annotation, the checks after the push with the upgrade of this Mac, the
  issue mirror and the board, `.github/self-control.md`
  and the cleanup. It asks only for decisions: scope, wording the owner cares
  about, a criterion to change.
- Product changes first, release commit last: `chore(release): prepare vX.Y.Z`.
  A guide that explains new behavior changes with the product commit, and so
  do the agent skills in `skills/*/`.
  In maintainer, `go test ./skills` keeps their examples and command reference in step with
  the CLI, `go generate ./skills` rewrites the reference, and
  `python3 skills/testdata/review/test_review.py` tests the review script.
- The CLI is the source of truth for what the docs, the notes and the skill
  claim.
- A published release is frozen: its tag, annotation, image and catalog entry
  stay as tagged. Its note may still get pictures or wording that keep it true
  to the tag. A missed fix ships in the next patch, or in the next candidate
  before the final tag.
- A release that changes stored data, configuration or URLs ships with the way
  to move to it, and the agent moves this Mac with it: it backs up the data
  and the configuration, migrates them with permission, checks that the service and the
  commands work on the result, and removes the backup once the owner
  confirms.
