# 4. Tag, check, push

For a prerelease, record the stable channels first:

```sh
gh release view --json tagName -q .tagName
gh api repos/octolab/homebrew-tap/contents/Formula/maintainer.rb -q .sha
```

After the owner commits, verify the intended changes with `git show HEAD`
and run `make clean-check` on that commit. Stop on a failed check.
Only then hand the owner this command on main:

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

If `remote.origin.pushurl` is `no_push`, use the verified fetch URL in
place of `origin` for this one owner-approved push. Keep the lock intact.

Never push the tag separately. A tag pushed by mistake can be deleted only
before the GitHub release exists; after that, ship the next patch.

## 5. After the push

The agent runs this section by itself once the push is done, including the upgrade of
this Mac for a stable release, and reports what it saw.

```sh
gh run watch --exit-status "$(gh run list -w cd.yml -c "$(git rev-parse 'vX.Y.Z^{commit}')" -L 1 --json databaseId -q '.[0].databaseId')"
gh release view vX.Y.Z --json name,isPrerelease,assets -q '.name, .isPrerelease, .assets[].name'
# Stable only
gh api 'repos/octolab/homebrew-tap/commits?path=Formula/maintainer.rb&per_page=1' -q '.[] | .commit.verification.verified, .commit.message'
gh api repos/octolab/skills/commits/maintainer--vX.Y.Z -q '.commit.verification.verified, .commit.message'
gh run list -R octolab/skills -w ci.install.yml -b maintainer--vX.Y.Z -L 1
```

- `cd` is green; for a prerelease, the entire hub job is skipped. If `gh run watch`
  says the run is not found, `cd` hasn't started yet: run the line again.
- The release has the note's title and body, four archives and
  `checksums.txt`.
- A stable release: the Formula commit for vX.Y.Z in the tap is verified,
  signed as the App. Check install, skills, vanity and both changelog jobs.
  Inspect each link step even if the workflow succeeded. A skipped or failed
  link can leave a permanent gap in an announcement.
- Stable only: wait for each destination's own deployment. Verify the tag,
  date, source SHA, note link and matching PNG in both repositories under
  `history/maintainer/`. Check the new entry on changelog.octolab.org and
  both languages of kamil.samigullin.info. Confirm that all four distribution
  cards link back to the public changelog. Check the previous entry too.
- Compare the downloaded assets with `checksums.txt` and the release
  attestation (`gh release verify vX.Y.Z`). Wait for publication to finish
  before treating missing files or a pending attestation as a failure.
- A prerelease: `isPrerelease` is `true`,
  `gh release view --json tagName -q .tagName` still names the previous stable
  release, and the Formula has the recorded `sha`.
- For both kinds of release verify checksums before running an archive
  for the host platform. In a scratch directory test the explicit tag with
  `go install go.octolab.org/toolset/maintainer@vX.Y.Z` and a temporary
  GOBIN. Check each resulting binary by absolute path with `version`,
  `fetch --help`, `status --help` and `service run --help`.
- For a candidate leave the installed stable service and plugins alone.
  Check that the install, vanity and skills hubs still advertise the
  previous stable version. Test candidate behavior in isolation.
- Stable only: repeat the checks for `@latest`, the installer
  `curl -sSf https://install.octolab.org/maintainer | sh -s -- -b <dir> vX.Y.Z`
  and `brew update && brew upgrade --formula octolab/tap/maintainer`.
  Check the module on the vanity site. After
  `brew services restart octolab/tap/maintainer`, verify HTTP 200 at
  `http://maintainer.localhost:17841/status` and the running commit.
- Stable only: verify the catalog commit and install run above. From
  the release checkout run `node .github/scripts/release.mjs skill --catalog maintainer--vX.Y.Z --binary <absolute-path>`
  to compare the catalog with the release binary.
- A stable release only: the catalog plugins are updated, then
  `maintainer skill status --agent claude-code,codex --exact` passes:

  ```sh
  claude plugin marketplace update octolab && claude plugin update maintainer@octolab
  codex plugin marketplace upgrade octolab && codex plugin add maintainer@octolab
  ```

  The skill comes from the catalog, not from `maintainer skill install`; `ci`
  checks that install on every change. A copy that `status` reports next to
  the plugin is a leftover: verify ownership and preserve local edits before retiring it with permission.
- The site shows the new changelog page and, for stable releases, the new release band once `cd.docs`
  finishes for the release commit.
- Stable only: the change works with the installed binary on this Mac, on
  the owner's real checkouts and state where it touches them.
- Criteria ticked by the release commit go to GitHub
  (`maintainer.py sync --only <N> --yes`); the server fields it brings back
  and the board moves are the next `chore(project): sync the mirror …`
  commit.
- What the owner has to see himself, such as the hub in a browser, goes to
  `.github/self-control.md`.

## When `cd` fails

- **Before the GitHub release exists** (the tag checks, tests or the build;
  `gh release view vX.Y.Z` finds no release): nothing is published. Have the owner confirm and delete
  the tag with `git push --delete origin vX.Y.Z && git tag -d vX.Y.Z`, fix the
  cause on `main` or in your signing setup, and go back to step 4.
- **A prerelease reached a stable channel** (*Latest* or the tap changed):
  coordinate with the owner to restore the previous stable release as *Latest* and the Formula, then
  file an issue before the next candidate.
- **Missing announcement job**: an immutable release locks its tag name.
  Deleting it cannot free that name. Check which records are absent, fix the
  workflow on main, run doctor and verify the links against the released
  tag. Run `gh workflow run cd.hub.yml --ref main -f tag=vX.Y.Z` once.
  This refreshes the distribution cards and fills missing announcements.
  It cannot overwrite a published announcement. Check that brew reused the
  matching Formula from the tap if the manual run reports no build artifact.
- **A hub job failed**: check brew, install, skills, vanity and each
  changelog matrix row individually. Preserve successful publications. Check the App
  installation, admission variable and permissions for the affected hub.
  After fixing a transient failure, rerun failed jobs with
  `gh run rerun <run-id> --failed`. A manual `cd.hub.yml` run uses
  existing packages in the tap and cannot recover a missing first upload.
  Never retag a published release to retry a hub.
- **The catalog compare failed after `maintainer--vX.Y.Z` exists**: the
  catalog tag is frozen like the release. Read the comparison errors first. If
  the compare itself could not run (the token, the network, the GitHub API),
  repeat the read-only catalog comparison. If the catalog
  holds a missing, an extra or a different skill, the publication was wrong:
  leave the tag, file an issue and ship the fix in the next patch.
- **Anything else after the release exists**: it is frozen; ship the fix in
  the next patch.

## 6. Self-control and cleanup

`.github/self-control.md` holds the checks that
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
