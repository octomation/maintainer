---
code: MAIN-M4
id: MI_kwDOE2M9Zc4BQf9n
databaseId: 21102439
number: 4
url: https://github.com/octomation/maintainer/milestone/4
title: "M4: Count days as your profile does"
state: OPEN
openIssueCount: 1
closedIssueCount: 2
dueOn: null
createdAt: 2026-12-29T12:13:05Z
updatedAt: 2026-12-29T12:14:09Z
closedAt: null
---

# M4: Count days as your profile does

When you plan commits across time zones, a review near midnight can change which day looks quiet. Use your GitHub profile’s calendar as the reference for daily counts in the terminal.

**What you get after upgrading**

- Since v0.4.0, reviews, opened issues and pull requests, and created repositories count on their UTC date. Commits keep the date they carry. [[MAIN-159]]
- Since v0.4.1, a review made late in the UTC day counts on the next run, even if the account has already crossed midnight. [[MAIN-160]]
- Since v0.6.1, a month that used GitHub’s calendar while still open is fetched again after it closes, so newly dated reviews can move to the correct day. [[MAIN-168]]

**Still open**

- Count each contribution once at month boundaries even if GitHub uses different time zones for requests in the same run. Keep cached runs fast. [[MAIN-160]]

**Done when** `lookup` counts reviews on their profile day, includes all of today and neither drops nor duplicates contributions at month boundaries. If a contribution cannot be assigned to a year, the command must report the uncertainty.

**Known limits**

If GitHub omits dates, the commands use GitHub's calendar for the whole affected month and warn if it includes reviews. An issue opened in a browser near midnight may appear a day off. Changes that leave a month's total unchanged may require clearing the cache.

## Issues

- [x] [[MAIN-159]] — github: contribution: count the days as the profile does, wherever the account is
- [ ] [[MAIN-160]] — github: contribution: lose no contribution at the edges of the monthly slices
- [x] [[MAIN-168]] — github: contribution: fetch again a month cached while it was open
