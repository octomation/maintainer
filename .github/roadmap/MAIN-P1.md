---
code: MAIN-P1
id: PVT_kwDOAuheaM4ABq6c
fullDatabaseId: "437916"
number: 1
url: https://github.com/orgs/octomation/projects/1
owner:
  id: MDEyOk9yZ2FuaXphdGlvbjQ4NzgyOTUy
  login: "octomation"
  type: Organization
title: "🏗 Platform"
shortDescription: "OctoLab Platform development."
public: true
closed: false
createdAt: 2022-05-07T06:25:58Z
updatedAt: 2027-01-01T16:33:15Z
closedAt: null
---

# 🏗 Platform

> # 🏗 OctoLab Platform
>
> Inventory development for internal ecosystem and automation.

![Image](https://user-images.githubusercontent.com/1165416/167242144-47241efe-a94e-4884-a3ae-7d24000c41bd.png)

## Backlog

> state: OPEN

- [ ] [[MAIN-19]] — transition entity
- [ ] [[MAIN-31]] — command: github backup repository
- [ ] [[MAIN-77]] — github: contribution: snapshot and diff must support multiple date input
- [ ] [[MAIN-78]] — github: contribution: tips and tricks, daily snapshot
- [ ] [[MAIN-79]] — github: contribution: extend suggest command by stats
- [ ] [[MAIN-88]] — git: stats: provide local-based statistics
- [ ] [[MAIN-91]] — github: cli: support extension mechanism
- [ ] [[MAIN-101]] — github: contribution: resolve all related to the scope todos
- [ ] [[MAIN-102]] — github: contribution: support preset for suggestion
- [ ] [[MAIN-103]] — github: contribution: calculate contrib to define better day for commits
- [ ] [[MAIN-105]] — linear: generate client
- [ ] [[MAIN-112]] — template: go new support
- [ ] [[MAIN-116]] — maintainance: sync with the go-tool template
- [ ] [[MAIN-119]] — insights: deps: fetch data from deps.dev
- [ ] [[MAIN-25]] — add possibility to compare configuration of repos
- [ ] [[MAIN-128]] — fetch: remotes: configure upstream for forks and check remote consistency
- [ ] [[MAIN-207]] — fetch: show the previous path when adopt replaces a recorded checkout
- [ ] [[MAIN-194]] — pages: help keep custom-domain GitHub Pages sites under the owner's control
- [ ] [[MAIN-213]] — service: coordinate GitHub contribution batches across local agents
- [ ] [[MAIN-203]] — skills: review: read the GitHub security alerts in security mode
- [ ] [[MAIN-206]] — workspace: publish the layout as a versioned contract for other tools
- [ ] [[MAIN-209]] — github: protection: presets of branch protection and rulesets, apply and watch drift
- [ ] [[MAIN-211]] — release: check hub admission before the tag and publish the tap through brew-action

## To do

> state: OPEN

- [ ] [[MAIN-44]] — github: contribution: refactor command and view
- [ ] [[MAIN-45]] — github: contribution: extend support lookup for a month
- [ ] [[MAIN-48]] — ci/cd: tools: test act for local development
- [ ] [[MAIN-125]] — release: homebrew: ship one formula with the service and retire the cask
- [ ] [[MAIN-156]] — service: status: the checkout table in the browser
- [ ] [[MAIN-158]] — service: tablo: the issues of the collection as a kanban board

## In progress

> state: OPEN

- [ ] [[MAIN-50]] — command: separate command structure and command execution
- [ ] [[MAIN-51]] — di: define service provider to inject it into command for lazy service initialization
- [ ] [[MAIN-160]] — github: contribution: lose no contribution at the edges of the monthly slices
- [ ] [[MAIN-220]] — github: contribution: choose weekly targets from a yearly set

## Done

> state: CLOSED · stateReason: COMPLETED

- [x] [[MAIN-35]] — define tool config
- [x] [[MAIN-33]] — provide github access token by command flag
- [x] [[MAIN-34]] — disable hub subcommands
- [x] [[MAIN-36]] — command: github contribution lookup doesn't work well with now()
- [x] [[MAIN-20]] — contribution chart
- [x] [[MAIN-26]] — implement github contribution lookup command
- [x] [[MAIN-38]] — github: contribution: lookup shows incorrect scope for 1 week with now ts
- [x] [[MAIN-41]] — github: contribution: lookup forward/backward
- [x] [[MAIN-39]] — org: review and classify issues
- [x] [[MAIN-30]] — org: prepare release v0.1.0
- [x] [[MAIN-6]] — issue with modules without go files on the root
- [x] [[MAIN-29]] — implement github contribution histogram command
- [x] [[MAIN-43]] — github: contribution: expand heat map by merging with neighbors
- [x] [[MAIN-24]] — use contributions chart for git at suggestion
- [x] [[MAIN-42]] — deps: up go-github to v45.0.0
- [x] [[MAIN-40]] — github: contribution: extend heat map by .From(), .To(), and .Range()
- [x] [[MAIN-27]] — implement github contribution snapshot command
- [x] [[MAIN-28]] — implement github contribution diff command
- [x] [[MAIN-46]] — github: contribution: show datetime on the right side of lookup
- [x] [[MAIN-47]] — org: define milestones
- [x] [[MAIN-49]] — deps: up go-github to v45.1.0
- [x] [[MAIN-54]] — ci/cd: invalid workflow file: .github/workflows/cd.yml#L38
- [x] [[MAIN-55]] — ci/cd: rename coverage to report
- [x] [[MAIN-56]] — github: contribution: support --short for suggest
- [x] [[MAIN-57]] — github: contribution: refactor logic of suggest command
- [x] [[MAIN-58]] — github: contribution: add --auto flag to suggest command
- [x] [[MAIN-59]] — github: contribution: prevent caching of github contribution calendar
- [x] [[MAIN-60]] — github: contribution: replace --weeks by /weeks argument format for suggest
- [x] [[MAIN-61]] — text: replace -> by →
- [x] [[MAIN-62]] — deps: up github.com/google/go-github to v45.2.0
- [x] [[MAIN-63]] — github: contribution: highlight suggested day
- [x] [[MAIN-64]] — github: api: switch to graphql
- [x] [[MAIN-65]] — github: contribution: lookup has problem with timezone
- [x] [[MAIN-66]] — github: contribution: lookup doesn't show last week on Sunday
- [x] [[MAIN-67]] — github: contribution: suggest doesn't work on last week with Sunday
- [x] [[MAIN-68]] — github: contribution: invalid suggestion for edge case with zero
- [x] [[MAIN-70]] — github: contribution: refactor diff command
- [x] [[MAIN-71]] — pkg: file: register encoders for specific formats
- [x] [[MAIN-72]] — github: contribution: bad suggestion with Sunday shift
- [x] [[MAIN-73]] — github: contribution: suggest command has regression with weeks arg
- [x] [[MAIN-74]] — internal: pkg: remove golden package
- [x] [[MAIN-75]] — github: contribution: suggest shows future
- [x] [[MAIN-76]] — github: contribution: support strict ISO 8601 format as input date
- [x] [[MAIN-80]] — github: labels: remove scope
- [x] [[MAIN-82]] — deps: up go-github to v46.0.0
- [x] [[MAIN-83]] — deps: up go-github top v47.0.0
- [x] [[MAIN-84]] — github: contribution: invalid suggestion for past
- [x] [[MAIN-85]] — deps: up go-github to v47.1.0
- [x] [[MAIN-86]] — deps: up go-github to v48.0.0
- [x] [[MAIN-87]] — deps: up go-github to v48.2.0
- [x] [[MAIN-90]] — github: contribution: lookup call throw panic
- [x] [[MAIN-92]] — github: setup: add command to manage all available projects and repositories
- [x] [[MAIN-94]] — github: contribution: invalid suggestion for specific date
- [x] [[MAIN-95]] — ci/cd: fix broken build
- [x] [[MAIN-96]] — github: contribution: lookup command is corrupted
- [x] [[MAIN-97]] — github: contribution: suggest works incorrectly after refactoring
- [x] [[MAIN-99]] — github: contribution: suggest use incorrect center
- [x] [[MAIN-100]] — github: contribution: incorrect shows stats for future
- [x] [[MAIN-104]] — github: contribution: refactor histogram command
- [x] [[MAIN-106]] — github: contribution: suggest for cmm
- [x] [[MAIN-110]] — github: contribution: edge case for contrib suggestion
- [x] [[MAIN-111]] — github: contribution: broken heatmap
- [x] [[MAIN-113]] — github: contribution: simplify arguments format
- [x] [[MAIN-114]] — github: up google/go-github to v55.0.0
- [x] [[MAIN-115]] — github: contribution: html markup was changed
- [x] [[MAIN-117]] — github: contribution: suggest doesn't work properly in headless mode
- [x] [[MAIN-118]] — github: suggestion: reduce jitter
- [x] [[MAIN-120]] — ci/cd: Continuous integration healthcheck doesn't work properly
- [x] [[MAIN-121]] — github: contributions: GitHub changed a way to provide data
- [x] [[MAIN-37]] — deps: up go-github to v44.1.0
- [x] [[MAIN-129]] — fetch: adopt: keep adoption of a pinned checkout additive
- [x] [[MAIN-133]] — fetch: selection: honor owners, profiles and adoption filters
- [x] [[MAIN-134]] — fetch: discovery: isolate repository failures and respect rate limits
- [x] [[MAIN-137]] — fetch: state: honor config selection and preserve uncertain records
- [x] [[MAIN-144]] — workspace: safety: enforce boundaries and report scan obstructions
- [x] [[MAIN-145]] — workspace: paths: resolve pins only with sufficient context
- [x] [[MAIN-139]] — release: publishing: keep prereleases out of stable channels
- [x] [[MAIN-127]] — ci/cd: verification: restore reliable CI and local gates
- [x] [[MAIN-130]] — status: inspection: detect renames the same way in every count
- [x] [[MAIN-132]] — docs: workspace: publish the fetch and status workflows
- [x] [[MAIN-135]] — fetch: remote: change only the origin URL when updating a remote
- [x] [[MAIN-138]] — org: release: prepare v0.2.0
- [x] [[MAIN-140]] — release: publishing: write the tap through the OctoLab Releaser App
- [x] [[MAIN-155]] — service: hub: runtime for the pages at maintainer.localhost
- [x] [[MAIN-157]] — service: inbox: the issues of the collection as a mail app
- [x] [[MAIN-151]] — service: serve maintainer locally at maintainer.localhost
- [x] [[MAIN-131]] — command: exit codes: enforce the documented codes for usage errors
- [x] [[MAIN-136]] — fetch: apply: refresh successfully reconciled checkouts in the same run
- [x] [[MAIN-141]] — status: inventory: preserve distinct checkouts and useful errors
- [x] [[MAIN-142]] — status: inspection: recompute counters when a row is inspected again
- [x] [[MAIN-143]] — status: overview: summarize the inventory and preserve the selection
- [x] [[MAIN-146]] — fetch: state: write the state file without following a planted link
- [x] [[MAIN-147]] — fetch: worktrees: keep linked worktrees usable and read them as Git does
- [x] [[MAIN-148]] — fetch: clone: do not adopt an interrupted clone as a checkout
- [x] [[MAIN-149]] — fetch: config: reject unknown keys and keep a CUE schema next to the config
- [x] [[MAIN-150]] — fetch: identity: preserve checkout identity through repository changes
- [x] [[MAIN-152]] — release: homebrew: keep the Formula without a deprecation
- [x] [[MAIN-153]] — fetch: config: reject a broken per-repository path template and report it per repository
- [x] [[MAIN-154]] — skill: ship an agent skill for the maintainer CLI and publish it to octolab/skills
- [x] [[MAIN-159]] — github: contribution: count the days as the profile does, wherever the account is
- [x] [[MAIN-162]] — makefile: remove the makefile build command
- [x] [[MAIN-163]] — cli: drop the proxy command, the unused mocks and the boilerplate feature
- [x] [[MAIN-161]] — go: vanity: remove the go vanity command
- [x] [[MAIN-183]] — github: token: take the token only from the environment
- [x] [[MAIN-184]] — service: hub: serve data only to the account that runs it
- [x] [[MAIN-185]] — ci: actions: pin external actions to a commit
- [x] [[MAIN-186]] — tools: env: keep a stored token for one account
- [x] [[MAIN-187]] — fetch: config: do not read configuration from the working directory
- [x] [[MAIN-177]] — github: contribution: take the token only from GITHUB_TOKEN in the environment
- [x] [[MAIN-188]] — skills: review: ship the review skill with the agent plugin
- [x] [[MAIN-182]] — service: hub: give every control a 44 px touch target below 600 px
- [x] [[MAIN-181]] — service: hub: keep the Filter menu inside a 390 px window
- [x] [[MAIN-180]] — fetch: discovery: discover the owners listed next to the wildcard
- [x] [[MAIN-179]] — fetch: verbosity: make each offered level add output
- [x] [[MAIN-178]] — service: config: accept the same repository matches as service.cue
- [x] [[MAIN-176]] — github: contribution: print the lookup table on stdout
- [x] [[MAIN-175]] — fetch: state: prune only the records of the selected owners and profiles
- [x] [[MAIN-174]] — service: inbox: count only the selected issues in a group header
- [x] [[MAIN-173]] — service: hub: keep F, P, E and Escape working on the full issue page
- [x] [[MAIN-172]] — service: hub: show the repository tree once the catalog loads again
- [x] [[MAIN-171]] — skill: status: report unknown compatibility for a pseudo-version binary
- [x] [[MAIN-170]] — status: inspection: keep one slow checkout from holding the whole run
- [x] [[MAIN-169]] — service: hub: keep the last good version of an issue after a refused triage
- [x] [[MAIN-168]] — github: contribution: fetch again a month cached while it was open
- [x] [[MAIN-167]] — fetch: pins: make an unconfirmed pin a conflict of its repository
- [x] [[MAIN-166]] — fetch: scan: recognise sparse and partial checkouts of tracked repositories
- [x] [[MAIN-165]] — status: root: scan the folder of a symlinked working directory
- [x] [[MAIN-164]] — fetch: config: write a template that loads in the format of the config path
- [x] [[MAIN-210]] — skills: ship cli, review and release in the maintainer plugin
- [x] [[MAIN-204]] — install: install from install.octolab.org/maintainer
- [x] [[MAIN-214]] — github: contribution: group local commits at CI boundaries
- [x] [[MAIN-212]] — github: contribution: gate each push against the calendar with maintainer:contribute
- [x] [[MAIN-215]] — github: contribution: support commit messages with a body
- [x] [[MAIN-216]] — github: contribution: vary the intervals between scheduled commits
- [x] [[MAIN-217]] — github: contribution: derive the forecast from the Git suggestion by default
- [x] [[MAIN-218]] — github: contribution: reconcile external calendar changes before forecasting
- [x] [[MAIN-1]] — import go code from vanity project
- [x] [[MAIN-12]] — fetch current state of labels of all repositories
- [x] [[MAIN-122]] — github: contribution: incorrect week number
- [x] [[MAIN-123]] — fetch: prevent destructive clone reconciliation for occupied targets
- [x] [[MAIN-124]] — fetch: treat an empty upstream as a successful no-op
- [x] [[MAIN-126]] — github: contribution: calendar counts are read from an inconsistent source
- [x] [[MAIN-13]] — label presets
- [x] [[MAIN-17]] — extend gh tool
- [x] [[MAIN-18]] — update github client
- [x] [[MAIN-189]] — fetch: state: refuse an unknown profile in state prune
- [x] [[MAIN-190]] — fetch: root: scan the folder of a working directory reached through a symlink
- [x] [[MAIN-191]] — skills: maintainer: tell the plugin copy from the binary copy and state what skill status checks
- [x] [[MAIN-192]] — skills: maintainer: give the token, anchor and exits of the contribution commands
- [x] [[MAIN-193]] — skills: maintainer: cover the configuration keys, exit codes and verbose output that users need
- [x] [[MAIN-195]] — skills: install: name only the skills and agents that the run set up
- [x] [[MAIN-196]] — skills: review: ignore only the folder of private reports, not .agents/
- [x] [[MAIN-197]] — build: dist: keep bin/install when godownloader is missing
- [x] [[MAIN-198]] — fetch: plan: name the path of a scan conflict that has no repository
- [x] [[MAIN-199]] — service: checkouts: run one more collection for refreshes during a collection
- [x] [[MAIN-200]] — service: hub: close the issue page without a duplicate history entry
- [x] [[MAIN-201]] — skills: review: say how to treat a large target, test fixtures and Excluded
- [x] [[MAIN-202]] — skills: review: write reports to .github/reports/ and .agents/reports/
- [x] [[MAIN-205]] — status: bound git status of a slow checkout and show its counts as unknown
- [x] [[MAIN-22]] — update github client
- [x] [[MAIN-23]] — sync with latest template
- [x] [[MAIN-3]] — import go code from makefiles project
- [x] [[MAIN-7]] — remove double new lines
- [x] [[MAIN-8]] — big picture: labels
- [x] [[MAIN-219]] — github: contribution: push rejects today's available slots after a same-day commit

## Won't do

> state: CLOSED · stateReason: NOT_PLANNED, DUPLICATE

- [x] [[MAIN-4]] — how to warmup godoc and vanity url
- [x] [[MAIN-14]] — add dry-run option for github labels
- [x] [[MAIN-15]] — extend octolab preset by other repositories
- [x] [[MAIN-16]] — org: prepare release v0.2.0
- [x] [[MAIN-21]] — improve vanity support
- [x] [[MAIN-32]] — command: labels classify issue
- [x] [[MAIN-52]] — tools: experimental: integrate slides and describe v0.1.x using it
- [x] [[MAIN-53]] — tools: experimental: investigate cli dashboard for GitHub
- [x] [[MAIN-69]] — boilerplate: fetch latest changes from go-tool before publishing v0.1.0
- [x] [[MAIN-81]] — makefile: build: allow include recursively
- [x] [[MAIN-89]] — git: config: contribution since
- [x] [[MAIN-93]] — github: contribution: invalid suggestion for 2022 year
- [x] [[MAIN-98]] — github: contribution: suggest and lookup paniced on Sunday
- [x] [[MAIN-107]] — go: vanity: build from git submodules and go.work instead of modules.yml
- [x] [[MAIN-108]] — go: rename: command to rename current module and others
- [x] [[MAIN-109]] — github: contribution: incorrect suggest for today
- [x] [[MAIN-10]] — template: automate sync with upstream
- [x] [[MAIN-11]] — integrate markdown parser
- [x] [[MAIN-2]] — implement doctoc
- [x] [[MAIN-5]] — integrate or implement embedmd
- [x] [[MAIN-9]] — research: automate update golangci-lint config
