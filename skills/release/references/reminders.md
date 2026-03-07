# Release Tact Reminders

Run from `tact-app/reminders`. Follow the [ground rules](../SKILL.md#ground-rules)
and the hub sections in the target AGENTS.md. The service is `reminders`.
Its client `remindersctl` embeds the skills and serves MCP. Keep the
index free during parallel work. Use a disposable vault and ephemeral
loopback ports. Keep personal vaults out of tests and repository files.

## Prepare

Fetch and reconcile main with origin/main. Check the latest main runs for
`ci.yml`, `cd.docs.yml`, `tools.yml` and `doctor.yml`, plus `ci.yml` in
octolab/skills. Require green runs, except tools advisories with no fix.
After App or permission changes run `make workflow-doctor REASON="before vX.Y.Z"`.
Check admission and run each hub check with the pinned CI inputs and event
metadata. Resolve refusals and inspect warnings. The skills list is
`cli sync` with `binary: remindersctl`, embedded and MCP enabled.

```sh
make doctor
make docs-check
base="$(git describe --tags --abbrev=0 --exclude='*-rc*' 2>/dev/null || git rev-list --max-parents=0 HEAD)"
git log --oneline "$base"..HEAD
git diff --stat "$base"..HEAD
```

Review the service, dashboard, CLI, MCP, skills, distribution and shipped
dependencies since the last stable release. Document any migration of vault
Markdown, configuration or URLs. Rehearse on disposable data. Back up the
vault and configuration before any authorized migration, verify both
binaries and the service, and keep backups until the owner confirms.

## Note and artifacts

Write `docs/content/changelog/vX.Y.Z.md` following the previous release and
`docs/README.md`. Give the front matter title and heading the same
`vX.Y.Z — Slogan.` with a short English slogan ending in a period. Include a
description, user-visible changes, limits and upgrade instructions. Use
site-relative links with trailing slashes and plain Markdown or HTML.
Include the service restart, both version checks and the skill replacement
link `/agents/#keep-them-in-step`. Leave development history out.

Update `skills/cli/SKILL.md` and `skills/sync/SKILL.md` together.
Set version without v. Set tool-version-range and matching text to
`>=0.Y.Z <0.(Y+1).0` before 1.0 or `>=X.Y.Z <(X+1).0.0` afterwards.
For a candidate use the exact range such as `=0.2.0-rc1`. Write a short
candidate note covering what to try and report. Only stable notes become
site pages. Keep all stable pins and the preview unchanged for candidates.

For stable releases update README.md, docs/README.md, quickstart and guides,
including `reminders--vX.Y.Z`. The site derives its changelog and landing pill
from the notes. Add the article publication date to `noteDates` in
`docs/scripts/discovery.mjs` for the site and RSS. Check remaining old
versions in docs, skills and README.

```sh
go test ./skills ./cmd/remindersctl
node .github/scripts/release.mjs render vX.Y.Z --site-url https://reminders.octolab.org/ --out "$(mktemp -d)/notes.md"
TARGET=static SITE_URL=https://reminders.octolab.org/ ./Taskfile docs npm run build
```

For stable releases serve the new landing and run `docs/scripts/social-preview.mjs`
as described in docs/README.md. Compare `docs/public/thumb.png` (2400×1260)
against the previous screenshot. Only the version pill should change unless
the landing changed. Follow [tag annotation](artifacts.md#3-tag-annotation)
for both stable and candidate releases.

## Validate and hand over

With GITHUB_TOKEN set run `make clean-check` and `make test-browser`.
The former covers verify, docs, integration, distribution and release config
on clean HEAD. Only the known GoReleaser brews deprecation is expected.
Test a new vault and service restart, the real CLI, MCP and dashboard,
and apply and undo an Ask Tact proposal with a signed-in provider.
Record any unavailable manual check in .github/self-control.md.

Hand over the release commit separately. Verify HEAD and rerun clean checks
before the [signed tag and atomic push](publish.md#4-tag-check-push).
For candidates record Latest and the SHA of `Formula/reminders.rb` in
octolab/homebrew-tap before tagging. Use the shared tag command unchanged.

## Verify after the owner pushes

Watch cd.yml for the tag commit, verify the note, four archives and checksums.txt.
Test the host archive and `go install go.octolab.org/tact/reminders/cmd/...@vX.Y.Z`
outside the checkout with temporary GOBIN. Check both absolute paths with
`reminders version`, `remindersctl version` and `remindersctl --help`.
For a candidate verify prerelease status, unchanged Latest and Formula,
and that the four distribution hubs still serve the stable release.
Neither changelog should announce a candidate. Leave installed
plugins and the stable service alone.

For stable releases verify the signed Formula commit, installer, vanity
go-import tag and catalog version. Test Go @latest and the tagged installer
in a scratch directory. Verify the signed octolab/skills commit and green
ci.install.yml for `reminders--vX.Y.Z`. Compare with the release client.

Check both announcement jobs in cd.hub.yml, the records and images in
`octolab/changelog` and `octopot/kamil.samigullin.info`, and the live entries
after both deployments. For a missed announcement, check admission with
doctor, then dispatch cd.hub.yml from main with the published tag. This
also refreshes the four distribution cards. Preserve the release and tag.

```sh
curl -sSf https://install.octolab.org/reminders | sh -s -- -b <dir> vX.Y.Z
node .github/scripts/release.mjs skill --catalog reminders--vX.Y.Z --binary <absolute-path-to-remindersctl>
brew update && brew upgrade --formula octolab/tap/reminders
brew services restart octolab/tap/reminders
curl -fsS http://reminders.localhost:17843/ -o /dev/null -w '%{http_code}'
remindersctl list
claude plugin marketplace update octolab && claude plugin update reminders@octolab
codex plugin marketplace upgrade octolab && codex plugin add reminders@octolab
remindersctl skill status --agent claude-code,codex --exact
```

Require HTTP 200 and matching revisions in the dashboard and CLI. Verify
the installed binaries and the changelog and release pill after cd.docs.
Preserve local edits before retiring any standalone skills with permission.
Use [failure recovery](publish.md#when-cd-fails) with the reminders Formula
and catalog tag. Preserve published tags. Track manual browser notifications
and Apple Reminders round trips in .github/self-control.md. Follow
[cleanup](publish.md#6-self-control-and-cleanup) after verification.
