---
code: MAIN-206
id: I_kwDOE2M9Zc8AAAABjg5XhQ
databaseId: 6678271877
number: 584
url: https://github.com/octomation/maintainer/issues/584
title: "workspace: publish the layout as a versioned contract for other tools"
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
createdAt: 2026-11-29T11:41:29Z
updatedAt: 2026-11-29T11:41:29Z
lastEditedAt: null
closedAt: null
---

# workspace: publish the layout as a versioned contract for other tools

## Motivation

Other tools of the same owner need the workspace layout that `fetch.toml` describes. harness, the Claude Code and Codex session harness, names a session's project by it: since harness v0.2.0, `harness init` reads `~/.config/maintainer/fetch.toml` directly (`[workspace] root` and `path`, the `path` of every `[[repos]]` entry) to propose its project rules. That file is maintainer's own format, with no version and no promise to anyone; a change of its shape breaks harness quietly. maintainer should publish the layout as a contract other tools can depend on, and harness should read only that: [lifeosm/harness#18](https://github.com/lifeosm/harness/issues/18).

## PoC

```bash
$ maintainer workspace --format json
{"contract": "maintainer-workspace@1",
 "roots": [{"path": "~/Development", "layout": "{{.Visibility}}/{{.Owner}}/{{.Repo}}"}],
 "checkouts": [{"path": "~/Development/contrib/golang/tools", "kind": "fork"},
               {"path": "~/.dotfiles", "kind": "pinned"}]}
```

## Acceptance criteria

- [ ] The form is decided before code: a command with `--format json`, or a versioned file maintainer writes, with the contract's name and version, and what a consumer may rely on.
- [ ] The output gives each workspace root with its layout in the template syntax of `fetch.toml`, and each checkout whose path does not follow the layout (forks under `contrib/`, pinned paths), with its kind.
- [ ] Paths keep `~` as `fetch.toml` writes them; nothing secret is printed.
- [ ] A change of the shape bumps the contract's version; the docs say how a consumer should treat an unknown version.
- [ ] `docs/content` describes the contract, and lifeosm/harness#18 is told when it ships.

## Out of scope

Reading other tools' configs from maintainer; repository identities from GitHub; anything harness does with the layout.
