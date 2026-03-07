# Prepare a release

`git fetch` and reconcile `main` with `origin/main`, then:

```sh
for w in ci cd.docs tools doctor; do gh run list -w "$w.yml" -b main -L 1; done
gh run list -R octolab/skills -w ci.yml -b main -L 1
make doctor
(cd docs && npm ci)
make web-check
```

- The latest `ci` and `cd.docs` runs on `main` are green.
- `tools` is green, or fails only on govulncheck advisories in `tools/` that
  have no fixed version (`Fixed in: N/A`): `cd` installs the tools but doesn't
  scan them.
- Require green runs of `doctor` and `ci` in the project and `ci` in
  `octolab/skills`. After changes to the App, its installations, secrets,
  token action or doctor workflow, run
  `make workflow-doctor REASON="before vX.Y.Z"` on the updated main.
- `make doctor` has no `fail`.

## Stable release destinations

Reminders v0.1.1 passed CI and CD with both announcements missing.
Inspect the workflows at the exact commit to tag. Stop before signing
if any of the following is missing.

- Verify the four distribution jobs in `.github/workflows/cd.hub.yml`
  (brew, install, skills, vanity). Check the changelog matrix separately.
  It must include both `octolab/changelog` and `octopot/kamil.samigullin.info`.
  Link the public changelog once, then pass the merged links to both jobs.
  Use the [Reminders workflow](https://github.com/tact-app/reminders/blob/0e50daa69a97bf5bef3473c0682c61f7958ccaa9/.github/workflows/cd.hub.yml)
  as a working example. Check the generated job location after running connect.
- Confirm doctor mints six tokens and checks admission by repository ID,
  including `PUB_CHANGELOG` in both organizations. Inspect individual results.
- Run the pinned changelog action's check on the exact stable note and
  `docs/public/thumb.png` (2400×1260, at most 2 MiB). Run it in CI and in
  CD before publication. Verify the notes URL uses
  `https://maintainer.octolab.org/changelog/{tag}/`. Check the square
  `icon.svg`, README introduction and both guide URLs on the built site.
  Use the same preview for the site and hubs.

## Candidate checks

Read the hub sections of AGENTS.md and the pinned check steps in
`.github/workflows/ci.yml`. Run the checks applicable to the tag (CI skips skills for prereleases),
using the same inputs and repository metadata. Compare the skill names and
order with `maintainer skill info --json` from the candidate build.
Resolve refusals before tagging. Inspect warnings and record any waiver.

On the candidate commit, with `GITHUB_TOKEN` set:

```sh
make clean-check
```

It runs `make verify`, `make go-integration-test` and
`make release-config-check` on a clean worktree of `HEAD`, with the pinned
tools of this tree, so uncommitted work, such as another session's, neither
blocks the checks nor slips into them. GoReleaser is not one of those tools:
`make release-config-check` runs the `goreleaser` on `PATH`. A failure stops
the release until its cause is fixed or the owner accepts it as unrelated to
the release.

`make release-config-check` accepts exactly the GoReleaser `brews`
deprecation and nothing else: `brews` ships the CLI and the macOS service as
one Formula, and the Cask is no longer published
(`.github/issues/MAIN-125.md`). Existing Cask users need the
one-time move in the
`docs/content/service.md#move-from-the-cask`. Published notes
keep their original Cask commands.

## 1. Changelog

The note covers everything that changed since the last stable release, not
only the issues of the milestone, and a final note after candidates also
counts from that stable tag. Read the whole range before writing:

```sh
base="$(git describe --tags --abbrev=0 --exclude='*-rc*')"
git log --oneline "$base"..HEAD
git diff --stat "$base"..HEAD -- . ':!docs' ':!tools' ':!.github/issues' ':!.github/roadmap' ':!.github/reports' ':!.github/reviews' ':!AGENTS.md'
```

Go through every product change the second command lists: the code, the
hub pages, the agent skill, the release channels, and each dependency the
binary ships with (`go.mod`, `web/package.json` outside `devDependencies`),
whose own release notes say whether users see a difference. Only what
users get goes into the note; tooling, CI, docs and the mirror stay out,
however large.

Add the note’s UTC date to `docs/note-dates.json` for a stable release or candidate. Keep it separate from the eventual GitHub publication timestamp.

Write `docs/content/changelog/vX.Y.Z.md`; it becomes the GitHub release:

```md
---
title: vX.Y.Z — Slogan.
description: "One sentence on what changed for the user."
---

# vX.Y.Z — Slogan.

Lead paragraph: what the release does, in terms of commands and results.

## A section per user-facing change

- Short, concrete bullets.

<!-- Link “Inspect your checkouts →” to /status/ -->

## Known limitations

- What the release does not do yet, in user terms.

**Upgrade:** with Homebrew, run `brew update` followed by `brew upgrade --formula octolab/tap/maintainer`. With the install script, pass the tag: `sh -s -- -b ~/.local/bin vX.Y.Z`. With Go, run `go install go.octolab.org/toolset/maintainer@vX.Y.Z`. For a manual installation, use a [vX.Y.Z release archive](https://github.com/octomation/maintainer/releases/tag/vX.Y.Z). Run `maintainer version` to check the installed version.
```

- English; a short slogan ending with a period. v0.1.0, "Find your rhythm",
  predates the rule and stays as published.
- Only what users get: behavior and the compatibility of configuration, state
  and pins, no docs, tools or CI/CD. Explain jargon in user terms; no
  comparisons to release candidates.
- Links are site-relative with a trailing slash. Markdown and HTML, no MDX.
- After v0.2.1, end the **Upgrade:** paragraph with
  `If you use the agent skill, replace it with the new binary’s copy.` Link “replace it” to `/agents/#keep-it-in-step`.
- A stable release that changes the service also says, in a bullet or the
  **Upgrade:** paragraph, to run `brew services restart octolab/tap/maintainer`.

A prerelease note, `vX.Y.Z-rcN.md`, is short and self-contained: what to try,
what to report, and links only to pages that are already on the site, not to
the final note. Add it to `changelog/_meta.js` with `display: 'hidden'` and
give it no card. Of the list below, a prerelease changes only the
`SKILL.md` of each skill: the current version elsewhere stays the stable
one.

Then, in the same release commit:

- `changelog/_meta.js`: the new entry on top, `'vX.Y.Z': 'vX.Y.Z — Slogan.'`.
- `changelog/index.mdx`: a new card `vX.Y.Z · LATEST`; the previous one
  becomes `· STABLE`.
- `docs/content/index.mdx`: description, release pill, release band, scope note.
- The current version in `README.md` (the pinned install script example),
  `docs/README.md`, `docs/content/quickstart.md` and the guides, catalog tags
  such as `maintainer--vX.Y.Z` included. In the content table of
  `docs/README.md`, the new note gets its own row.
- `skills/*/SKILL.md`: `metadata.version`
  is the tag without `v`; `tool-version-range`, the `compatibility` line and
  the ranges in the skill's text become `>=0.Y.Z <0.(Y+1).0` before 1.0, `>=X.Y.Z <(X+1).0.0` after,
  and the exact tag without `v` for a prerelease, such as `=0.3.0-rc1`.
  `make release-check` rejects another version, `go test ./skills` mismatched
  ranges.

```sh
grep -rn 'X\.Y\.W' README.md docs/README.md docs/content docs/public skills  # only old notes, cards and "since" facts may remain
go test ./skills
node .github/scripts/release.mjs render vX.Y.Z --site-url https://maintainer.octolab.org/ --out "$(mktemp -d)/notes.md"
(cd docs && TARGET=static SITE_URL=https://maintainer.octolab.org/ npm run build)
```

Check the sidebar: All releases first, then version groups with the new note;
no prerelease note in it.
