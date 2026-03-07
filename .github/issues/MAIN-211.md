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
updatedAt: 2026-12-01T12:44:23Z
lastEditedAt: null
closedAt: null
---

# release: check hub admission before the tag and publish the tap through brew-action

## Motivation

A stable release publishes to four OctoLab hubs: the Formula to
octolab/homebrew-tap, the skills to octolab/skills, the module to
octolab/vanity and the installer to octolab/install. Who may publish there
moves into GitHub: an organization variable of octolab per publisher,
`PUB_<NAME>` = `<name>=<owner>/<repo>`, shared with the hubs that admit it,
and each octomation action reads it before it writes. A closed gate should
stop maintainer before the tag, not after the GitHub release is out, and say
exactly what opens it.

The tap is the only hub GoReleaser still writes to directly, so a tap commit
carries no record of the package and a rerun after a refusal would repeat
the whole release. octomation/brew-action publishes the Formula with its
record in one commit, after the gate, as a job of its own.

The release layer of maintainer is the reference that indexit, pulse,
reminders, harness, sushi and the templates copy.

## PoC

```console
$ make release-check TAG=v0.6.3
hubs: octolab/homebrew-tap does not admit maintainer=octomation/maintainer. The owner of octolab admits it: create the variable PUB_MAINTAINER = "maintainer=octomation/maintainer" … then open it to the hub (gh api -X PUT orgs/octolab/actions/variables/PUB_MAINTAINER/repositories/$(gh api repos/octolab/homebrew-tap -q .id)) …
hubs: node .github/scripts/release.mjs hubs --fix prints the calls; run them only with the owner's OK
$ node .github/scripts/release.mjs hubs --fix
gh api -X POST orgs/octolab/actions/variables -f name=PUB_MAINTAINER -f value=maintainer=octomation/maintainer -f visibility=selected
gh api -X PUT orgs/octolab/actions/variables/PUB_MAINTAINER/repositories/$(gh api repos/octolab/homebrew-tap -q .id)
```

## Acceptance criteria

- [ ] `.github/card.json` describes maintainer for every hub and passes
      `checkManifest` of the shared `hub-kit.mjs`, vendored byte for byte
      with its fixtures; a test checks the card, its icon and preview and the
      skills it names.
- [ ] `release.mjs hubs` finds the hubs from the octomation actions of
      `cd.yml` and checks the admission of each, with `HUB_TOKEN_<HUB>` in CI
      and `gh auth token` locally: a refusal fails with both calls, an API
      failure or a missing token is a warning, and so is a refusal for a
      prerelease tag (`--tag vX.Y.Z-rcN`), which publishes to no hub;
      `--fix` prints only the `gh api` calls.
- [ ] `make release-check` and `make doctor` run it; in `cd` a `preflight`
      job of its own names the hubs, mints a token from the App per hub
      without `permission-*` inputs (a missing installation fails), and
      checks the admission before the job that runs npm, Go and GoReleaser.
      A token that cannot read the gate fails a stable tag with the reason;
      `--fix` reads the variable first and never reuses a foreign one.
- [ ] GoReleaser `brews` keeps `skip_upload: true` with no token; the release
      job keeps `dist/homebrew` as an artifact, and a `brew` job (stable tags
      only) publishes `dist/homebrew/Formula/maintainer.rb` with
      octomation/brew-action@v0.1.0. `goreleaser-check.mjs` keeps them in
      step.
- [ ] skills-action v0.3.0, install-action v0.2.0 and vanity-action v0.2.0
      are pinned; the `install` job needs `brew` and `skill`.
- [ ] AGENTS.md has "A hub refused the publication", "When `cd` fails"
      treats the tap as a job of its own, and the checks after the push read
      the tap commit of brew-action with its trailers, `catalog/maintainer/`
      in every hub and the tags `maintainer--vX.Y.Z` in the tap and in
      octolab/install.
- [ ] The first stable release after the change publishes to all four hubs
      with a record each, and a rerun of the `brew` job does not run
      GoReleaser.

## Out of scope

Seeding the variables (the owner runs `seed-publishers.mjs`), the hubs and
the actions themselves, and the other projects of the shared layer: they
follow the adoption recipe next to the hub contract.
