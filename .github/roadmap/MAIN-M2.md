---
code: MAIN-M2
id: MI_kwDOE2M9Zc4Ae1gM
databaseId: 8083468
number: 2
url: https://github.com/octomation/maintainer/milestone/2
title: "M2: Keep your checkouts in step"
state: CLOSED
openIssueCount: 0
closedIssueCount: 30
dueOn: null
createdAt: 2022-06-15T10:13:13Z
updatedAt: 2026-12-29T12:15:15Z
closedAt: 2026-12-29T12:15:15Z
---

# M2: Keep your checkouts in step

When you work across many repositories, you can spot local changes offline and review a plan to refresh the whole workspace from GitHub. Your local branches and working files stay intact.

**What you got**

- `status` lists uncommitted work, branches ahead or behind and push locks across the workspace, offline, and sums them up in one line. [[MAIN-92]] [[MAIN-143]]
- `fetch` plans clones, moves, remote updates and fetches, and changes your checkouts only with `--apply`. [[MAIN-92]] [[MAIN-136]]
- A renamed or transferred repository is moved to its new path instead of cloned again. [[MAIN-92]] [[MAIN-150]]
- Checkouts already on disk are adopted in place, and a pin can keep a checkout outside the tree. [[MAIN-129]] [[MAIN-145]]
- `--owner` and `--profile` narrow the whole run, and the config is checked against a published schema. [[MAIN-133]] [[MAIN-149]]
- Clones and moves cannot write through a symlink or into another checkout. An interrupted clone is reported as a conflict and never adopted. [[MAIN-144]] [[MAIN-146]] [[MAIN-148]]
- An agent skill for the commands ships inside the binary. [[MAIN-154]]

**Done when** you can review and apply a refresh plan, then inspect local changes without losing a branch or a file. Delivered in v0.2.0 and v0.2.1. Seen in use on 2026-10-19: on a collection of 164 checkouts from 8 owners, `status` found 82 with uncommitted work, 2 with a push lock and 4 inactive duplicates.

## Issues

- [x] [[MAIN-39]] — org: review and classify issues
- [x] [[MAIN-92]] — github: setup: add command to manage all available projects and repositories
- [x] [[MAIN-123]] — fetch: prevent destructive clone reconciliation for occupied targets
- [x] [[MAIN-124]] — fetch: treat an empty upstream as a successful no-op
- [x] [[MAIN-127]] — ci/cd: verification: restore reliable CI and local gates
- [x] [[MAIN-129]] — fetch: adopt: keep adoption of a pinned checkout additive
- [x] [[MAIN-130]] — status: inspection: detect renames the same way in every count
- [x] [[MAIN-131]] — command: exit codes: enforce the documented codes for usage errors
- [x] [[MAIN-132]] — docs: workspace: publish the fetch and status workflows
- [x] [[MAIN-133]] — fetch: selection: honor owners, profiles and adoption filters
- [x] [[MAIN-134]] — fetch: discovery: isolate repository failures and respect rate limits
- [x] [[MAIN-135]] — fetch: remote: change only the origin URL when updating a remote
- [x] [[MAIN-136]] — fetch: apply: refresh successfully reconciled checkouts in the same run
- [x] [[MAIN-137]] — fetch: state: honor config selection and preserve uncertain records
- [x] [[MAIN-138]] — org: release: prepare v0.2.0
- [x] [[MAIN-139]] — release: publishing: keep prereleases out of stable channels
- [x] [[MAIN-140]] — release: publishing: write the tap through the OctoLab Releaser App
- [x] [[MAIN-141]] — status: inventory: preserve distinct checkouts and useful errors
- [x] [[MAIN-142]] — status: inspection: recompute counters when a row is inspected again
- [x] [[MAIN-143]] — status: overview: summarize the inventory and preserve the selection
- [x] [[MAIN-144]] — workspace: safety: enforce boundaries and report scan obstructions
- [x] [[MAIN-145]] — workspace: paths: resolve pins only with sufficient context
- [x] [[MAIN-146]] — fetch: state: write the state file without following a planted link
- [x] [[MAIN-147]] — fetch: worktrees: keep linked worktrees usable and read them as Git does
- [x] [[MAIN-148]] — fetch: clone: do not adopt an interrupted clone as a checkout
- [x] [[MAIN-149]] — fetch: config: reject unknown keys and keep a CUE schema next to the config
- [x] [[MAIN-150]] — fetch: identity: preserve checkout identity through repository changes
- [x] [[MAIN-152]] — release: homebrew: keep the Formula without a deprecation
- [x] [[MAIN-153]] — fetch: config: reject a broken per-repository path template and report it per repository
- [x] [[MAIN-154]] — skill: ship an agent skill for the maintainer CLI and publish it to octolab/skills
