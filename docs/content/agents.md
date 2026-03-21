---
title: Use with coding agents
description: Install the maintainer skills for Claude Code or Codex, keep them in step with the binary, or get them from the OctoLab catalog.
---

# Teach your agent maintainer

maintainer ships four skills for Claude Code, Codex and other coding agents. With the CLI skill, an agent shows you the `fetch` plan and applies it only when you agree, reads conflicts in the plan instead of trusting exit code `0`, checks your `fetch.toml` with `fetch config validate`, uses `status` offline to find uncommitted and unpushed work, and never prints your tokens.

Run `maintainer skill info` to see the names in your binary. In v0.6.6, `cli` guides everyday commands, [review](#write-review-reports) covers reports, `release` guides stable releases and candidates for maintainer and Tact Reminders, and `contribute` guides [calendar pushes](/contributions/#check-a-calendar-push). For example, `maintainer skill show --skill release` prints the release checklist and links to the detailed steps.

## Install it from the binary

```sh
maintainer skill install --agent claude-code
maintainer skill install --agent codex
```

Each skill goes into its own folder under `~/.claude/skills` (or `$CLAUDE_CONFIG_DIR/skills`) for Claude Code or `~/.agents/skills` for Codex. Add `--project` to install under the current directory. To install just the CLI guide, pass `--skill cli` or the name shown by your binary. This works offline without a token.

If another tool already uses a folder named `review`, `release` or `contribute`, a default installation skips it with a note. A conflict with the CLI guide or an explicitly selected skill fails the installation and leaves the other tool’s folder intact.

If you use the [catalog plugin](#or-get-it-from-the-octolab-catalog), don't install from the binary as well: the agent would load both copies.

Start a new session. Ask for `/cli` in Claude Code or `$cli` in Codex. When migrating a standalone installation, check the former `maintainer` folder for local edits and move it outside the skill search path after verifying the new installation. The installer leaves the old folder in place. The text output of `skill install` and `skill status` warns about standalone copies of the old skill. For a plugin, update through the plugin manager.

## Keep it in step

If you installed the [catalog plugin](#or-get-it-from-the-octolab-catalog), update it through its plugin manager. For standalone copies installed from the binary, run:

```sh
brew upgrade --formula octolab/tap/maintainer
maintainer skill install --agent claude-code,codex --replace
```

`--replace` only replaces a copy that maintainer installed and nobody changed since. Directories from other installers, symbolic links, and edited copies are left alone, with an explanation.

To see what your agents load, run:

```sh
maintainer skill status
```

It checks user and project copies of the bundled skills for Claude Code and Codex, the `maintainer` plugins of both agents, and the legacy Codex skill directory. It reports for each copy whether it is compatible with your binary and whether its content matches the binary’s skill; for copies installed by maintainer, it also detects edits. It warns when one agent loads more than one copy of a skill, notes missing and extra plugin skills, and skips standalone skills of other tools, including unrelated folders named `cli`.

A binary built from an untagged commit, whose version is `dev` or a pseudo-version such as `v0.6.2-0.20261126121749-fbe59efd127f`, sometimes with `+dirty` at the end, names no release: `skill status` reports `compatibility unknown` for each copy and does not fail on it.

It exits with `1` when a copy is incompatible or was edited after maintainer installed it. `--exact` also fails on content that differs from the bundled skills and on a plugin that does not hold exactly the binary’s skills. Use `maintainer skill status --agent claude-code,codex --exact` to require a matching CLI skill for both agents: without `--agent`, finding no copies is not an error. Missing optional skills outside a plugin produce a note. With `--agent`, add `--skill review` to require review instead of the CLI guide.

```text
$ maintainer skill status --agent claude-code
maintainer 0.6.6 ships the cli skill 0.6.6, sha256:…
maintainer 0.6.6 ships the review skill 0.6.6, sha256:…
maintainer 0.6.6 ships the release skill 0.6.6, sha256:…
maintainer 0.6.6 ships the contribute skill 0.6.6, sha256:…

Claude Code plugin: maintainer@octolab ~/.claude/plugins/cache/octolab/maintainer/0.6.6/skills/cli
  skill 0.6.6, compatible with this binary, same as this release, installed by another tool

Claude Code plugin: maintainer@octolab ~/.claude/plugins/cache/octolab/maintainer/0.6.6/skills/review
  skill 0.6.6, compatible with this binary, same as this release, installed by another tool

Claude Code plugin: maintainer@octolab ~/.claude/plugins/cache/octolab/maintainer/0.6.6/skills/release
  skill 0.6.6, compatible with this binary, same as this release, installed by another tool

Claude Code plugin: maintainer@octolab ~/.claude/plugins/cache/octolab/maintainer/0.6.6/skills/contribute
  skill 0.6.6, compatible with this binary, same as this release, installed by another tool
```

`maintainer skill show` prints the CLI guide. Use `--skill review` to read the review instructions. `maintainer skill info` lists versions and digests. `maintainer skill export -o <dir>` writes one folder per skill.

## Write review reports

The review skill writes one review report of a repository in a fixed form, in one of three modes: a code review asks whether you can release the code, an issue review whether the backlog states the truth, and a security review who can harm your users or your release channel. Each report has a table of findings with a severity and a verdict that follows from it, and the skill checks the form with its own script before it hands the report over. It takes the checks to run, the threat model and the issue codes from your project, and states the default it used where the project names none.

Ask for a review report, such as “write a code review report”, or for `maintainer:review` with the catalog plugin. With the binary’s copy, ask for `/review` in Claude Code or `$review` in Codex. The skill needs `python3` and Git; without an issue mirror in `.github/issues/`, it reads the state of your GitHub issues with a signed-in `gh`.

A security review also reads what GitHub already found in the repository: open Dependabot, code scanning and secret scanning alerts, and draft security advisories. It checks whether your product ships the vulnerable code, and a dismissed alert counts as your decision while its reason holds. Without a signed-in `gh` with access to these alerts, the report marks its gates `partial`; draft advisories need admin access to the repository.

Code and issue reports go to `.github/reports/`. A security report is private: it goes to `.agents/reports/`, and the skill refuses to write it there unless Git ignores the folder, so add `.agents/reports/` to `.gitignore` or `.git/info/exclude` first. You publish a private report yourself once each of its findings is closed: the skill prints the command that moves it to `.github/reports/`.

The skill reads only these two folders.

## Or get it from the OctoLab catalog

The [octolab/skills](https://github.com/octolab/skills) catalog holds the skills of the latest stable maintainer release in one plugin, `maintainer`, next to the skills of other OctoLab tools: the plugin exposes `maintainer:cli`, `maintainer:review`, `maintainer:release` and `maintainer:contribute`. When upgrading from v0.6.2, change `maintainer:maintainer` to `maintainer:cli` in saved prompts.

| Agent | Install | Update |
| --- | --- | --- |
| Claude Code | `claude plugin marketplace add octolab/skills`, then `claude plugin install maintainer@octolab` | `claude plugin update maintainer@octolab` |
| Codex | `codex plugin marketplace add octolab/skills`, then `codex plugin add maintainer@octolab` | `codex plugin marketplace upgrade octolab`, then `codex plugin add maintainer@octolab` |
| Any, with the [skills CLI](https://skills.sh/) | `npx skills add octolab/skills/plugins/maintainer --skill cli -a claude-code -a codex -g` | `npx skills update` |

The plugin path selects the right copy if another plugin also calls a skill `cli`. The catalog follows the latest release. To pin the four skills to v0.6.6, run `npx skills add 'octolab/skills/plugins/maintainer#maintainer--v0.6.6' --skill cli --skill review --skill release --skill contribute`. A `#maintainer--v0.6.6` suffix on `claude plugin marketplace add` pins the whole catalog.

## When versions differ

The skill starts by running `maintainer version`. If your binary is outside the range the skill was written for, the agent stops relying on its recipes, reads the skill your binary carries with `maintainer skill show`, and tells you which side to update. Binaries older than v0.2.1 have no `maintainer skill` command; the agent falls back to `--help`.

The agent asks `maintainer skill status` where the skill comes from and updates it there: a plugin copy with the agent’s plugin manager, a copy from the binary with `maintainer skill install --replace`.

Keep one copy per agent. A plugin and a copy in `~/.claude/skills` both load in Claude Code, a plugin and a copy in `~/.agents/skills` both load in Codex, and the agent may follow the older one. `maintainer skill status` points out such duplicates.

## What the CLI skill does not do

The CLI skill never runs `fetch --apply` on its own: the agent shows you the plan and waits for your go-ahead. It does not push, merge, reset or delete checkouts, edit the state file, or remove push locks. It does not print or copy your tokens, and asks you to set `GITHUB_TOKEN` or a `token_file` yourself instead of passing a token on the command line. It runs the same commands you would, with your configuration and your limits.
