---
code: MAIN-209
id: I_kwDOE2M9Zc8AAAABkmTn8g
databaseId: 6751053810
number: 591
url: https://github.com/octomation/maintainer/issues/591
title: "github: protection: presets of branch protection and rulesets, apply and watch drift"
issueType: Feature
labels:
  - "scope: code"
  - "type: feature"
assignees:
  - kamilsk
milestone: null
parent: null
issueFields: {}
state: OPEN
stateReason: null
duplicateOf: null
createdAt: 2026-12-02T17:42:35Z
updatedAt: 2026-12-02T17:42:36Z
lastEditedAt: null
closedAt: null
---

# github: protection: presets of branch protection and rulesets, apply and watch drift

## Motivation

The owner's repositories are protected each in its own way, set up by hand at different times: some have classic branch protection, some have rulesets (the hubs protect `refs/tags/*--v*`), most have nothing at all, private sites included. Nobody can say which repository has which protection without opening its settings, and a repository that should match its family drifts silently.

The need grows with automation: GitHub App tokens of the release workflows write into hubs and sites, and what such a token may change there is decided by rulesets (who may push, which paths, force pushes, tag updates). That decision should be a named preset applied the same way everywhere, not a set of clicks to repeat per repository.

maintainer already knows the workspace and its repositories by identity. It should hold a small set of protection presets, apply a preset to repositories from a reviewable plan, and report repositories that deviate from the preset they are supposed to follow. Comparing other settings of repositories is [[MAIN-25]]; this task is its protection part.

## PoC

```bash
$ maintainer github protection status
# preset          repository                         state
# release-hub     octolab/install                    ok
# release-hub     octolab/homebrew-tap               drift: tag rule allows deletion
# site            octopot/kamil.samigullin.info      missing: no ruleset on main
# —               octomation/changelog-action        no preset assigned

$ maintainer github protection apply site octopot/kamil.samigullin.info
# plan: create ruleset "main" (block force push, block deletion)
#       create push ruleset "paths" (bypass: repository admin)
# apply with --yes
```

## Acceptance criteria

- [ ] A preset is a declarative file with a CUE schema next to it, like the other configs of maintainer; unknown keys are errors. It covers branch and tag rulesets, push rulesets (file paths), bypass actors (roles, GitHub Apps) and, where a repository still uses it, classic branch protection.
- [ ] Each repository is assigned at most one preset in the workspace configuration; the assignment survives a transfer or a rename of the repository.
- [ ] `status` changes nothing on GitHub and names, per repository, its preset and every deviation: missing, extra or different rules, and protection it could not read. Lack of access is never shown as "no protection". A JSON mode gives the same result.
- [ ] `apply` shows a plan of the changes first and writes only with `--yes`; it moves classic branch protection to rulesets only when the preset says so, and never removes a rule the preset does not name without saying so in the plan.
- [ ] The presets the owner needs today are written down: hubs written by an App (tag rules, App as the writer), sites deployed on push, and plain projects.
- [ ] The guide in `docs/content/` explains presets, assignment, `status` and `apply`, and what the plan of GitHub (Free or Team) allows for private repositories.

## Out of scope

- Choosing the presets for every repository and applying them: the owner does that with the command.
- Other repository settings (features, merge settings): [[MAIN-25]].
- Organization-wide rulesets and secrets.
