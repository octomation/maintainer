---
code: MAIN-M3
id: MI_kwDOE2M9Zc4BFBVP
databaseId: 18093391
number: 3
url: https://github.com/octomation/maintainer/milestone/3
title: "M3: See your work in one place"
state: OPEN
openIssueCount: 3
closedIssueCount: 4
dueOn: null
createdAt: 2026-09-26T09:14:44Z
updatedAt: 2026-12-31T11:31:37Z
closedAt: null
---

# M3: See your work in one place

You can see checkout status and mirrored issues across repositories and owners in one local hub.

**What you got**

- `maintainer service run` serves the hub at `http://maintainer.localhost:17841/`, and on macOS Homebrew runs it in the background as your user. With the default access settings, use `maintainer service open` to see your data in the browser. [[MAIN-151]] [[MAIN-125]]
- You can search the local issue mirrors together, even offline. [[MAIN-155]]
- `/status` shows the checkouts grouped by their state. [[MAIN-156]]
- `/inbox` lists mirrored issues with filters, groups and a full page for each. [[MAIN-157]]
- `/tablo` groups mirrored issues from multiple repositories on one board. [[MAIN-158]]

**Done when** on a real collection, the status table matches the CLI, editing a label changes only that label in the local mirror, and the board columns and milestone counts match the files. The hub shipped in v0.3.0. On v0.6.5 the table matched all 173 checkouts, an Inbox edit changed only the impact label, and the milestone filter returned all seven issues. Search exceeded 100 ms [[MAIN-156]] and one card appeared in Backlog because two boards disagreed [[MAIN-158]]. The upgrade from a v0.2.x Formula still needs verification [[MAIN-125]].

## Issues

- [x] [[MAIN-53]] — tools: experimental: investigate cli dashboard for GitHub
- [ ] [[MAIN-125]] — release: homebrew: ship one formula with the service and retire the cask
- [x] [[MAIN-151]] — service: serve maintainer locally at maintainer.localhost
- [x] [[MAIN-155]] — service: hub: runtime for the pages at maintainer.localhost
- [ ] [[MAIN-156]] — service: status: the checkout table in the browser
- [x] [[MAIN-157]] — service: inbox: the issues of the collection as a mail app
- [ ] [[MAIN-158]] — service: tablo: the issues of the collection as a kanban board
