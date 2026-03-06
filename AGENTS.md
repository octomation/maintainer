# Agent guide

## Features

A larger feature goes from its issue to the code to the user guide.

- **The issue comes first.** Before you implement it, its issue in
  `.github/issues/MAIN-N.md` states the expected behavior, the limits and the
  acceptance criteria. When the requirements change, update the issue before
  the code. The issue sets the requirements: don't rewrite it to fit a defect
  or a limit of the implementation.
- **The guide finishes it.** A feature is done when `docs/content/` describes
  it for users: what it does, how to use it, and an example of the result.
  Update the command's page or add one; mention only the flags and limits
  needed to use it, and check the examples against the code and `--help`. The
  guide changes in the product commit ([ground rules](#ground-rules)); what a
  guide may claim is in
  [docs/README.md](docs/README.md#keep-the-release-accurate).
- A guide stands on its own: no development history, implementation plans,
  test reports, internals or promises of unreleased behavior.

## Hub frontend

The pages of the local service live in `web/` (Preact, TypeScript, Vite; the
built `web/dist` is committed and embedded in the binary). Their look is a
contract: [web/DESIGN.md](web/DESIGN.md) holds the tokens and the component
rules, in the design.md format, and `npx @google/design.md lint web/DESIGN.md`
must report no errors. Change a token there before the code, keep both themes
and the 390 px layout, and run `make web-check` before handing over;
[web/README.md](web/README.md) explains the layout of the sources.

## Local services

`maintainer` is a local service. It listens on loopback only, on `127.0.0.1` and
`::1`, and answers at `http://maintainer.localhost:17841/`; `brew services` runs
it as the user, without root.

## Issues and the board

The issues are mirrored in `.github/issues/` and laid out on the board
[🏗 Platform](.github/roadmap/MAIN-P1.md) by the `projects:maintainer` skill.
Its columns are Backlog, To do, In progress, Done and Won't do; the rule under
each says which `state` and `stateReason` it takes, and `maintainer.py lint`
checks them.

- A new issue goes to Backlog, or to To do once it is picked for the near
  work.
- Taking an issue into work moves its card to In progress.
- A closed issue moves to Done when completed and to Won't do when not
  planned: `maintainer.py boards publish MAIN-P1 --closed --yes` places the
  closed ones by those rules, in the file and on GitHub.
- A new card is `maintainer.py boards add MAIN-P1 --column "<column>"
  --cards MAIN-<n> --yes` in the file. `add` refuses a card already on the
  board, so any other move cuts the card's line from its column and puts it
  at the end of the new one, ticked (`- [x]`) once the issue is closed, and
  `maintainer.py lint` checks it. Then `maintainer.py boards publish MAIN-P1
  --cards MAIN-<n> --yes` puts the card in that column on GitHub, or names a
  conflict when the card moved there after the last `boards`: look at it
  before `--force` overwrites it. The file goes with the commit that changes
  the issue's state, or with the next sync of the mirror.

## Releasing

A release is a curated note plus a signed tag. A stable release also publishes
the agent skill to the [octolab/skills](https://github.com/octolab/skills)
catalog. A prerelease (`vX.Y.Z-rcN`) is a release too: it has its own note and
tag and is frozen once published. GoReleaser publishes it as a prerelease that
never becomes *Latest* and leaves the tap as it is, and the catalog keeps
stable releases only. Pipeline mechanics, secrets and hooks
are in [.github/workflows/README.md](.github/workflows/README.md); docs
conventions are in [docs/README.md](docs/README.md#keep-the-release-accurate).

### Ground rules

- The agent brings the shells, the maintainer fires: the agent prepares each
  step in full and hands over one command; the maintainer reviews it, commits,
  tags and pushes. Nothing else waits for him.
- A change is a series of commits planned up front, each bound to its issue
  (`, issue #N` while it is in progress, `, closes #N` on the commit that
  finishes it). The agent stages one self-contained commit at a time, writes
  its message to a file outside the repository and gives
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
  do the agent skills in `skills/maintainer/` and `skills/review/`;
  `go test ./skills` keeps their examples and command reference in step with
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
  and the configuration, migrates them, checks that the running hub and the
  commands work on the result, and removes the backup once the owner
  confirms.

### Before you start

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
- `doctor` is green: it mints the tap, skill, module and installer catalog
  tokens from the OctoLab Releaser App, which proves the App can publish to
  each. If the App, its
  installations, the `OCTOLAB_RELEASER_*` secrets or `doctor.yml` changed
  since its last run, run it again:
  `make workflow-doctor REASON="before vX.Y.Z"` dispatches it on `main` and
  waits for the result; `REASON` is optional.
- `ci` in `octolab/skills` is green, and its `catalog.json` registers
  `maintainer`: the publish action refuses an invalid catalog and an
  unregistered tool.
- `make doctor` has no `fail`.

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
([MAIN-125](.github/issues/MAIN-125.md)). Existing Cask users need the
one-time move in the
[service guide](docs/content/service.md#move-from-the-cask). Published notes
keep their original Cask commands.

### 1. Changelog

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

[Inspect your checkouts →](/status/)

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
  `If you use the agent skill, [replace it](/agents/#keep-it-in-step) with the new binary’s copy.`
- A release that changes the service also says, in a bullet or the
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
- `skills/maintainer/SKILL.md` and `skills/review/SKILL.md`: `metadata.version`
  is the tag without `v`; `tool-version-range`, the `compatibility` line and
  the ranges in the skill's text become `>=0.Y.Z <0.(Y+1).0` before 1.0, `>=X.Y.Z <(X+1).0.0` after,
  and the exact tag without `v` for a prerelease, such as `=0.3.0-rc1`.
  `make release-check` rejects another version, `go test ./skills` mismatched
  ranges.

```sh
grep -rn 'X\.Y\.W' README.md docs/README.md docs/content docs/public skills  # only old notes, cards and "since" facts may remain
go test ./skills
node .github/scripts/release.mjs render vX.Y.Z --site-url https://maintainer.octolab.org/ --out "$(mktemp -d)/notes.md"
(cd docs && TARGET=static SITE_URL=https://maintainer.octolab.org/ npx next build)
```

Check the sidebar: All releases first, then version groups with the new note;
no prerelease note in it.

### 2. Social preview image

`docs/public/og.png` shows the version at the bottom left. Patch only the
changed characters of the label, don't regenerate the image or resize or
requantize it: work on an untouched RGB copy at native resolution.
Coordinates are pixels from the top left as (x, y, width, height); the label
geometry is in [docs/README.md](docs/README.md#social-preview-image).

- The label is monospaced, close to Overpass Mono at about 40 px, weight 450,
  `#4d7c0f`, on the baseline y=768. Its editing box is (97, 735, 141, 37), six
  cells of about 23.5 px: the boundaries are x=97, 121, 144, 168, 191, 215,
  238, so the cells alternate 24 and 23 px; don't step by a fixed 24 px.
- Cover each changed cell with background copied from the clean donor strip
  (260, 735, 141, 37) at the same rows: for the cell (x, 735, w, 37), copy
  (260 + x - 97, 735, w, 37). The background is textured; keep unchanged cells.
- Copy a new glyph from the untouched label when it is there, with its
  antialiased fringe, shifted by whole cells (two cells are 47 px) at the same
  y, through a foreground mask that keeps the destination paper. Otherwise
  draw it at the baseline in the font above, rendered at 4× and downsampled
  as a patch, after matching an existing `0` or `1` on a scratch crop: the
  lettering was generated, the font name is an approximation.
- A longer version extends the editing box by whole cells into the blank
  space to the right; update the coordinates here and in docs/README.md.

Compare the label at 4× and diff the images: only the editing box may change.
With Pillow, `before.png` being the untouched original:

```python
from PIL import Image, ImageChops
a = Image.open("before.png").convert("RGB")
b = Image.open("docs/public/og.png").convert("RGB")
assert a.size == b.size == (1733, 908)
diff = ImageChops.difference(a, b)
bounds = diff.getbbox()
assert bounds is not None, "No version change"
x0, y0, x1, y1 = bounds
assert 97 <= x0 < x1 <= 238 and 735 <= y0 < y1 <= 772, bounds
outside = diff.copy()
outside.paste((0, 0, 0), (97, 735, 238, 772))
assert outside.getbbox() is None
for name, im in [("before", a), ("after", b)]:
    im.crop((85, 725, 255, 782)).resize((680, 228), Image.Resampling.NEAREST).save(name + "-label-4x.png")
print("Only the version label changed:", bounds)
```

Save the result as RGB PNG (`optimize=True, compress_level=9`). The site is
the only user of this file: the binary does not embed it and
`maintainer service` does not serve it, so there is no second copy to update.

A prerelease doesn't change the image. Regenerate it in full only when the
wordmark, the slogan, the monospaced line or the brand colors change: with
Codex `gpt-6-astra` at `high` effort and image generation, from the prompt in
[docs/README.md](docs/README.md#social-preview-image). Then post-process it
to 1733×908 RGB as described there, measure the label again, and update the
coordinates in both files and `width`, `height` and `alt` in
`docs/app/[[...mdxPath]]/page.jsx` if they changed.

### 3. Tag annotation

Follow the previous tag, `git tag -l --format='%(contents)' vX.Y.W`:

```text
vX.Y.Z — Slogan.

One or two sentences on what the release does, wrapped
at 72 columns.

- lowercase imperative bullets without trailing periods

Release notes: docs/content/changelog/vX.Y.Z.md
```

Same scope as the note. Write it to `.agents/release/vX.Y.Z/annotation.txt`:
`.agents/` is not tracked, so it never reaches a commit.

### 4. Tag, check, push

For a prerelease, record the stable channels first:

```sh
gh release view --json tagName -q .tagName
gh api repos/octolab/homebrew-tap/contents/Formula/maintainer.rb -q .sha
```

Then the maintainer runs one line, which the agent hands over with the
release commit:

```sh
git tag -s vX.Y.Z -F .agents/release/vX.Y.Z/annotation.txt && git tag -v vX.Y.Z && make clean-check CHECKS=release-check TAG=vX.Y.Z && git push --atomic origin main vX.Y.Z
```

Run it on `main` with the release commit checked out: `make release-check`
checks the tag against the branch you are about to push, as the `pre-push`
hook does, together with tidy modules and the GoReleaser config.
`clean-check` runs it on a clean worktree of the tag, so the tree may hold
uncommitted work that is not part of the release.

`git tag -v` must report a good signature from a key GitHub knows for your
email: `cd` checks that GitHub verifies the tag before anything is published,
and the catalog publishes only from a verified tag.

If the push lock is set (`remote.origin.pushurl` is `no_push`), lift it for
this push only and set it again afterwards.

Never push the tag separately. A tag pushed by mistake can be deleted only
before the GitHub release exists; after that, ship the next patch.

### 5. After the push

The agent runs this section by itself once the push is done, the upgrade of
this Mac included, and reports what it saw.

```sh
gh run watch --exit-status "$(gh run list -w cd.yml -c "$(git rev-parse 'vX.Y.Z^{commit}')" -L 1 --json databaseId -q '.[0].databaseId')"
gh release view vX.Y.Z --json name,isPrerelease,assets -q '.name, .isPrerelease, .assets[].name'
gh api 'repos/octolab/homebrew-tap/commits?per_page=1' -q '.[] | .commit.verification.verified, .commit.message'
gh api repos/octolab/skills/commits/maintainer--vX.Y.Z -q '.commit.verification.verified, .commit.message'
gh run list -R octolab/skills -w ci.install.yml -b maintainer--vX.Y.Z -L 1
```

- `cd` is green; for a prerelease, its skill job is skipped. If `gh run watch`
  says the run is not found, `cd` hasn't started yet: run the line again.
- The release has the note's title and body, four archives and
  `checksums.txt`.
- A stable release: the Formula commit for vX.Y.Z in the tap is verified,
  signed as the App. After the first release with the service, delete
  `Casks/maintainer.rb` from `octolab/homebrew-tap` as a separate reviewed
  change ([MAIN-125](.github/issues/MAIN-125.md)): GoReleaser does not delete
  the old Cask.
- A prerelease: `isPrerelease` is `true`,
  `gh release view --json tagName -q .tagName` still names the previous stable
  release, and the Formula has the recorded `sha`.
- Every channel delivers vX.Y.Z, checked by `maintainer version`,
  `maintainer fetch --help`, `maintainer status --help` and
  `maintainer service run --help`, not by a successful download alone: the
  archives, the installer
  `curl -sSf https://install.octolab.org/maintainer | sh -s -- -b <dir> vX.Y.Z`
  (for a stable release the `install` job has rewritten it: its first lines
  name install-action, not godownloader),
  `go install go.octolab.org/toolset/maintainer@vX.Y.Z` (and `@latest` for a
  stable release) outside a checkout, and Homebrew:
  `brew update && brew upgrade --formula octolab/tap/maintainer && maintainer version`.
- On macOS, after `brew services restart octolab/tap/maintainer`,
  `curl -fsS http://maintainer.localhost:17841/status -o /dev/null -w '%{http_code}'`
  prints `200` on the release commit.
- A stable release only: the catalog tag `maintainer--vX.Y.Z` points at a
  verified commit, and `ci (install)` there is green for that tag. The
  skill job's step "Compare the catalog with the release binary" passed: it
  read `plugins/maintainer/skills/` at that tag back and proved that the
  catalog holds exactly the skills of the release binary, with the digests
  `maintainer skill info --json` gives.
- A stable release only: the catalog plugins are updated, then
  `maintainer skill status --agent claude-code,codex --exact` passes:

  ```sh
  claude plugin marketplace update octolab && claude plugin update maintainer@octolab
  codex plugin marketplace upgrade octolab && codex plugin add maintainer@octolab
  ```

  The skill comes from the catalog, not from `maintainer skill install`; `ci`
  checks that install on every change. A copy that `status` reports next to
  the plugin is a leftover: remove it, the agent would load both.
- The site shows the new changelog page and release band once `cd.docs`
  finishes for the release commit.
- The change of the release works with the installed binary on this Mac, on
  the owner's real checkouts and state where it touches them.
- Criteria ticked by the release commit go to GitHub
  (`maintainer.py sync --only <N> --yes`); the server fields it brings back
  and the board moves are the next `chore(project): sync the mirror …`
  commit.
- What the owner has to see himself, such as the hub in a browser, goes to
  [.github/self-control.md](.github/self-control.md).

### When `cd` fails

- **Before the GitHub release exists** (the tag checks, tests or the build;
  `gh release view vX.Y.Z` finds no release): nothing is published. Delete
  the tag with `git push --delete origin vX.Y.Z && git tag -d vX.Y.Z`, fix the
  cause on `main` or in your signing setup, and go back to step 4.
- **A prerelease reached a stable channel** (*Latest* or the tap changed):
  restore the previous stable release as *Latest* and the Formula, then
  file an issue before the next candidate.
- **Only the skill job failed**: the release and the tap are out and stay.
  Fix the cause, for example the App's installation on `octolab/skills` or
  the tool's entry in its `catalog.json`, and run the failed job again:
  `gh run rerun <run-id> --failed`.
- **The catalog compare failed after `maintainer--vX.Y.Z` exists**: the
  catalog tag is frozen like the release. Read the step's errors first. If
  the compare itself could not run (the token, the network, the GitHub API),
  run the failed job again: `gh run rerun <run-id> --failed`. If the catalog
  holds a missing, an extra or a different skill, the publication was wrong:
  leave the tag, file an issue and ship the fix in the next patch.
- **Anything else after the release exists**: it is frozen; ship the fix in
  the next patch.

### 6. Self-control and cleanup

[.github/self-control.md](.github/self-control.md) holds the checks that
outlive a session: each item says when to look, what proves it and what to do
if it fails. The agent adds the checks a release leaves open, removes an item
once it is proven or filed as an issue, and keeps the follow-ups that still
need one. The file is public: no private paths, notes, secrets or names of
agent sessions. Its changes go with the commit they belong to, or with the
next `chore(project): sync the mirror …` commit.

The drafts of a release live in `.agents/release/vX.Y.Z/` (plan, note,
annotation, migration). After the checks of step 5 the agent removes them,
its scratch services, builds and test folders, and any backup the owner has
confirmed.

<!-- hub:presentation v1 -->
### How the hubs present this project

The OctoLab hubs (Go modules, skills, the Homebrew tap, install scripts) build this project's card from what this repository publishes. Nothing is written by hand in the hubs, so keep these in order.

Once:

- **Repository description** — one line, `<emoji> <what it is>.` Every hub shows it.
- **Website** — the https address of the project's site, if it has one.
- **Topics** — declare the axes with topics of the form `<axis>--<value>`: one `kind--<kind>` (a template repository needs none: the Template flag says it), one `theme--<theme>`, at most one `family--<family>`, optionally one `series--<slug>` within that family, and `status--<status>` when the project is not active. An archived project is declared by the Archived flag. The prefixes `kind--`, `theme--`, `family--`, `series--`, `status--` are reserved. Values are open; the ones in use today are:
  - kinds: `cli`, `app`, `action`, `service`, `library`, `research`, `catalog`, `template`, `site`
  - themes: `agents`, `dev-workflow`, `knowledge`, `productivity`, `go-toolkit`, `platform`
  - families: `octolab`, `tact`, `sparkle`, `hugs`, `lifeos`
  - statuses: `experimental`, `legacy`
- **Project guides** — `.github/hugs.json` may hold `{"guides":{"human":"docs/","agent":"docs/agents/"}}`. Supply either path or both, relative to the HTTPS website. Remove or adapt this file when creating a project from a template. Activate guides or series only once every target showcase accepts them.
- **README** — open it with `# Name` and a paragraph about the project before the first subheading. The hubs take the title from that heading and the description from that paragraph. For them to get both: the heading is a `#` line, not `<h1>` and not an underlined title, and not a generic word (`Tool`, `Service`, `Module`, `Library`, `Template`, `Project`); the paragraph stands outside a quote, is not set wholly in bold or italics, and is at most 400 characters. A quote, badges and a bold line in the header are fine, but none of them becomes the description.
- **`docs/public/thumb.png`** — PNG, 2400×1260 or 1200×630, at most 2 MiB. Use the same file as the site's `og:image`.
- **`docs/public/icon.svg`** — a square mark, at most 64 KiB, no scripts and no external references.

For every release:

- If the project publishes a GitHub release, title it `<tag> — Slogan.` with a slogan of at most 48 characters, the same as the heading of the release note. The hubs show the slogan as "what is new". A project released by a tag alone needs nothing here.
- Before creating the tag, run `command: check` of every hub action this repository uses and fix what it refuses; read its warnings.
- The release publishes to every hub this repository uses in one run: `cd.yml` calls `.github/workflows/cd.hub.yml` after the release is built. The `check` steps run in CI on every pull request and push to `main`.

Between releases the hubs do not follow this repository: a change of the description, website or topics reaches them only when the project publishes again. To update the cards without a new release, run the `Hubs` workflow (`.github/workflows/cd.hub.yml`) by hand; an empty tag means the latest stable release.
<!-- /hub:presentation -->

<!-- hub:brew v1 -->
### Homebrew tap

`cd.hub.yml` publishes this project's Formula or Cask to the Homebrew tap that `catalog-repository` names with `octomation/brew-action` (`command: publish`) after the release is built, on stable tags only; on a prerelease tag it does nothing. The card in the tap holds facts only: the site of the tap (Hugs) makes the page and the `brew` commands from them.

- GoReleaser writes the package file: `brews` (or `homebrew_casks`) with `skip_upload: true`. The release job keeps `dist/homebrew` as the artifact `homebrew`; the `brew` job of `cd.hub.yml` downloads it and passes the file as the `formula` (or `cask`) input. Every `url` downloads an asset of the tag's GitHub release, and its `sha256` is that asset's checksum.
- A service: the Formula's `service do` block (from `service:` of the `brews` entry), with its address `http://<name>.localhost:<port>/` in `caveats`, or the `service-url` input. Set `service-open` only when the address alone shows nothing (such as `<binary> service open`).
- The axes must agree with the package: `kind--service` for a Formula with a `service do` block, `kind--app` for a Cask with an `app`. `check` runs locally with zero network calls from `event-file` (or `repository-file`) and refuses a mismatch when given the package file (`package-checked: true`).
- The `link` step writes the link of this channel to `.hub-links/brew.json`: the tap, the name, the tag, Formula or Cask and whether it runs a service, read from `.goreleaser.yml` at the tag. The job `links` merges the files of every channel into one list (`jq -s . .hub-links/*.json`), and `publish` keeps the links of the other showcases as its neighbours. Nothing to set by hand.
- To publish again without a release (a new description, topics, neighbours), run the `Hubs` workflow by hand with the tag, or empty for the latest: the run has no artifact, and `publish` takes the package file of that version from the tap. An older tag writes only its entry in the tap's history.
- When `publish` is refused because the tap does not admit this repository, its message carries the command for an owner of the tap's organization (`PUB_BREW`, keyed by the repository id). Once it has run, rerun the failed job. A name another repository holds in the tap is refused by the tap itself: choose another name.
<!-- /hub:brew -->

<!-- hub:install v1 -->
### Install script

The release publishes this project's `install.sh` to the install hub with `octomation/install-action`: the job `install` of `.github/workflows/cd.hub.yml` (`command: publish`), after the step `Link install` wrote the facts of the card for the other hubs (`.hub-links/install.json`). The hub serves the script from its own site.

- Keep `.goreleaser.yml` at `version: 2`, with one archive layout from release to release. The action makes the script from `.goreleaser.yml` at the tag and checks every archive against the assets and the checksums file of the published release: keep the checksums file in the release.
- Set inputs only when needed, the same in `check`, `link` and `publish`: `since` (the oldest release the script installs), `version-command` (one of the binaries and plain arguments that print the version, such as `<binary> version`), `notice` (one line the hub shows by the command).
- `check` runs in CI (`hub-check`) with zero network calls from `event-file` (`${{ github.event_path }}`), parsing `.goreleaser.yml` directly without `cue` or catalog reads; `PUB_INSTALL` admission and `ownership.yml` stay enforced by `publish` and `vet`. To execute `version-command` locally against a snapshot build, run `goreleaser release --snapshot --clean`, then `npx -y github:octomation/install-action#c1f6e7e84fda32832e4e9ea0ec20ddca15bcd870 verify-dist --dist dist --path . # v0.6.0` with the same inputs.
- Publishing a released tag again (the `Hubs` workflow by hand, with the tag; empty is the latest stable release) rewrites the record from the repository as it is now; an older tag adds its version to the hub's history and leaves the current script as it is.
- When `publish` is refused because the hub does not admit this repository, its message carries the command for an owner of the hub's organization (`PUB_INSTALL`, one key per repository, whatever installers it publishes). Once it has run, rerun the failed job. When it is refused because the installer name is held by another repository in the hub's `ownership.yml`, set the input `name` to another name, or ask a maintainer of the hub to move the line.
<!-- /hub:install -->

<!-- hub:skills v1 -->
### Agent skills

This project's agent skills are published to the skills hub with `octomation/skills-action`: the `skills` job of `.github/workflows/cd.hub.yml` publishes the released tag, the step `Link skills` there tells the other channels of the release what this one publishes, and the `Check skills` step of the CI job `hub-check` checks every pull request. The hub serves the skills as a Claude Code plugin marketplace and shows a card per tool.

- Keep the skill in `skills/<tool>/SKILL.md`, extra skills in `skills/<name>/`; `metadata.version` equals the release tag without `v`, and `metadata.tool-version-range` names the tool versions the skill works with.
- Give every skill `metadata.summary`: one line of at most 160 characters for people, next to the description for agents; and `metadata.platforms` (`macos linux windows`, separated by spaces): the tool's platforms for the main skill, the same or fewer for an extra skill.
- The inputs of the channel (`extra-skills`, `platforms`, `embedded` with `binary`, `mcp`, `guide`) are the same in `Check skills` and the `skills` job, and `extra-skills` in `Link skills` too; change them everywhere. `catalog-repository` names the hub in `Link skills` and the `skills` job; `Check skills` takes `event-file: ${{ github.event_path }}` and makes zero network calls; `publish` writes only to a hub whose `hugs.json` is of the type `skills`.
- A release that was published keeps its skills: to change them, release a new version. Running `Hubs` by hand with the tag of the version the hub holds writes its card again from the repository and the release and keeps the published skills; with an older tag the hub published, it writes that version's file in the history of the hub and leaves the card and the skills, and an older version the hub never published is refused. Either run may also write this repository's line for the plugin name in the hub's `ownership.yml`.
- When `publish` is refused because the hub does not admit this repository, its message carries the command for an owner of the hub's organization (`PUB_SKILLS`, one key per repository, whatever tools and skills it publishes). Once it has run, rerun the failed job. When it is refused because the plugin name, the tool, is held by another repository in the hub's `ownership.yml`, name the tool otherwise, or ask the hub's maintainer to move the line; the first publication claims a free name. An extra skill may share its name with a skill of another plugin.
<!-- /hub:skills -->

<!-- hub:vanity v1 -->
### Go module showcase

`octomation/vanity-action` publishes this Go module to the vanity showcase `octolab/vanity` from `.github/workflows/cd.hub.yml`: the step `Link vanity` gives the other channels of the release the module's facts (its path and its packages main), the job `vanity` publishes the stable tag with the facts of the other channels. The showcase serves the import path on its site and shows a card and a page per version.

- Keep `go.mod` at the repository root with a module path under the host of the showcase's site, and tag releases `vX.Y.Z`, annotated and signed; from v2 on the module path ends in `/vN`. A prerelease tag, or a release marked a draft or a prerelease, is skipped. A module outside that host is skipped with a warning.
- Set inputs only when needed, the same in the regions `hub:link:vanity`, `hub:publish:vanity` and `hub:check:vanity`: `name` (the module's name in the showcase when it is not the repository name: kebab-case segments joined by `/`, such as `ecosystem/tablo`) and `packages` (`all`, `root`, or `auto`: all in a public repository, the root only otherwise).
- A command lives in the module root or in `cmd/<name>`: the card lists those packages named `main`, and every package of the module, as the entry does. The site of the showcase makes the page and the commands from them.
- Before every tag, run `check` with that tag: `gh api repos/octomation/maintainer | npx --yes github:octomation/vanity-action#d4f69ef39b6f3463c762a035594d705ad144cdd1 check --repository-file - --tag vX.Y.Z --packages all # v0.5.0`. `check` makes zero network calls from local JSON inputs (`event-file` or `repository-file`); CI runs it on every pull request and push to `main` with `event-file: ${{ github.event_path }}` and the next local patch; that run is in addition, not instead.
- To update the card without a release, run the `Hubs` workflow by hand: the same tag is published again, the card and its version file follow what GitHub tells now. An older tag adds or fixes the file of that version only.
- When `publish` is refused because the showcase does not admit this repository, its message carries the command for an owner of the showcase's organization (`PUB_VANITY`, one key per repository, whatever modules it publishes). Once it has run, rerun the failed job. When it is refused because the module name belongs to another repository in the showcase, set the input `name` to another name.
<!-- /hub:vanity -->
