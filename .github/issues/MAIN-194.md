---
code: MAIN-194
id: I_kwDOE2M9Zc8AAAABtoSV1A
databaseId: 7357109716
number: 618
url: https://github.com/octomation/maintainer/issues/618
title: "pages: help keep custom-domain GitHub Pages sites under the owner's control"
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
createdAt: 2026-12-29T11:18:41Z
updatedAt: 2026-12-29T11:18:41Z
lastEditedAt: null
closedAt: null
---

# pages: help keep custom-domain GitHub Pages sites under the owner's control

## Motivation

An owner with many sites on GitHub Pages loses track of which repository
serves which domain. When Pages is turned off or a repository is archived
while the DNS still points to GitHub, anyone can claim the domain and serve
their own site on it. On 2026-11-26 several of the owner's domains showed
scam sites this way. Finding the cause took a manual walk through the
organization's domain verification, the Pages settings of each repository,
the DNS records and the live responses.

maintainer already knows the owner's checkouts and accounts. It should also
know the sites they publish and say, in one run, what is missing for each
domain to be under the owner's control and published the same way: GitHub
Actions with GitHub Pages.

The intent is set by a working prototype: `pages.py audit` in the
`projects:maintainer` agent skill reads `~/.config/maintainer/pages.toml`
and checks, read-only, five layers per site: ownership, repository, Pages,
DNS and the live site.

## PoC

```bash
$ cat ~/.config/maintainer/pages.toml
owner = "octopot"

[[site]]
domain = "getlocation.net"

[[site]]
domain = "sparkle.wiki"
repo = "octopot/sparkle.md"
expect = "parked"

$ maintainer pages audit
✗ getlocation.net (octopot/getlocation.net)
   ✗ [Pages] Pages is off while DNS points to GitHub
       → enable Pages (Source: GitHub Actions) or remove the DNS records
· sparkle.wiki (octopot/sparkle.md), parked
15 sites · ok 97 · fail 13 · crit 0
```

## Acceptance criteria

- [ ] `pages.toml` sits next to `fetch.toml` and has a schema, checked the
      same way as `fetch.toml`: unknown keys are a usage error.
- [ ] One run reports, for each site, domain verification for the owner,
      the repository (exists, not archived, default branch, a deploy
      workflow), the Pages settings (source, custom domain, certificate,
      HTTPS), the DNS records GitHub recommends and the live response.
- [ ] A domain that GitHub serves from someone else's site, or that anyone
      could claim, is reported as critical; a parked site is checked for
      records still pointing to GitHub.
- [ ] Each finding names its fix, and exit codes separate clean, findings,
      usage errors and checks that could not run.
- [ ] The hub shows the same report.
- [ ] The user guide describes the command with an example of the result.

## Out of scope

- Changing anything on GitHub or at the DNS provider: the command only
  reads.
- Hosting other than GitHub Pages.
