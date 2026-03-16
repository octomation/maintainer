---
code: MAIN-212
id: I_kwDOE2M9Zc8AAAABtpsnOA
databaseId: 7358588728
number: 619
url: https://github.com/octomation/maintainer/issues/619
title: "skills: plan and verify GitHub contribution batches with maintainer:contribute"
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
createdAt: 2026-12-29T12:34:56Z
updatedAt: 2026-12-29T12:34:57Z
lastEditedAt: null
closedAt: null
---

# skills: plan and verify GitHub contribution batches with maintainer:contribute

## Motivation

An owner with a batch of meaningful changes needs to see how they fit the GitHub contributions calendar before authorizing any writes. A successful push can appear in the repository count before the profile catches up, or vice versa. Starting another commit in that gap can overshoot the approved daily limit.

## How it should work

Ship `maintainer:contribute` with a Go implementation that uses the typed logic behind `github contribution lookup`, `suggest`, `snapshot` and `diff`. Use standard Git with the user's hooks and signing settings. Avoid dependencies on shell aliases, Python, a historical binary version or parsing display output.

### Plan before writing

- Discover the account, repositories, checkouts, origins, default branches, HEADs, authorship, permissions and work in progress. Identify changes that belong together, including both sides of renames. Propose an ordered series with messages and expected trees using a temporary index. Leave unrelated work untouched. Ask the owner about ambiguous ownership, dates or authority before proceeding.
- Inspect past UTC days and completed weeks keyed by Sunday date. Compare plausible targets for each week against the usual distribution, peaks, eligible author times, available changes and owner limits. Recommend the smallest target that meets the owner's objective with the fewest unnecessary contributions. Explain tradeoffs and outliers. A peak grants no permission to increase a ceiling. The target passed to `suggest` is a floor and can rise to the weekly maximum. Enforce the approved daily ceiling independently.
- Show counts, ceilings, deficits, skipped days, assigned changes, remaining capacity and unplaced work. For example, two eligible days at 8 and 9 with a ceiling of 10 have three slots. Offer a prefix of three out of four changes, or show one unused slot if only two changes exist. Never pad, repeat, change dates or raise limits to exhaust a plan.
- Bind explicit owner approval for commit and push to a versioned plan digest covering identities, refs, starting SHAs, trees, messages, UTC dates, baselines, ceilings and step limit. Default to a read-only plan and respect checkout rules. Stop for review on drift. Require the owner to rule out pending and competing publications. GitHub aggregates cannot attribute an increment to a SHA.

### Execute and recover

- Allow one unconfirmed step per account across local invocations. Before commit check the authenticated account, linked author email, non-fork default branch, Git operation state, index, local and remote tips, timestamp and fresh profile and repository counts for that UTC day. Reject incomplete or uncertain data, including month boundaries covered by [[MAIN-160]]. Refresh baselines on day changes.
- Verify the single parent, tree, author, message, signature policy and both UTC timestamps. Recheck the plan, refs and counters immediately before pushing only that direct child, conditional on the exact old SHA. Exclude tags and other refs.
- After push, require the exact remote SHA and **both** counts at baseline +1, including on the final step. Persist each counter's high-water mark. Wait 5 seconds initially and between completed reads. Adapt the next step's first wait within 5–30 seconds using 85% of the first successful wait or elapsed confirmation time after a miss. Bound all sleeps, reads, child processes and final SHA check by one monotonic 60-second budget from push return.
- Persist intent before side effects in a private local journal keyed by digest and ordinal. A lost push response, timeout, jump, regression, unavailable data or uncertain outcome blocks the next commit. Show phase, day, SHA, expected and observed counts and a safe next action. Never automatically retry a push.
- Support status, pause, resume, reconcile and report by plan ID. Single-step and continuous execution share a checkpoint. Pause prevents the next step. Resume reuses a verified local commit. After a possible push, reconcile only observes and updates the journal once. Require explicit evidence and owner confirmation of non-publication before releasing an uncertain SHA.

## Acceptance criteria

- [ ] The packaged skill and guide demonstrate a dry run, alternative weekly targets, a binding approval and a stop with residual work. Fixtures cover sparse weeks, peaks, year boundaries, missing data, future dates, author constraints, a higher suggested floor and exhausted work.
- [ ] With a fake clock, simulated GitHub and temporary bare remotes, either counter can lag. A jump, regression, partial response, changed ref or 60-second stall blocks further commits. No approved ceiling is exceeded by the executor.
- [ ] Fault injection around journal writes, commit and push covers a full disk, hook and signing failures, lost replies, restarts, duplicate requests and UTC written as `Z` or `+00:00`. Preserve the user's index and unrelated work. No duplicate commit, automatic resend or reset deadline.
- [ ] A private rotating log and OpenTelemetry spans distinguish transport, sleep and observed lag per counter. Report sample size, p50/p95, throughput, repeat reads, stops, remaining work and telemetry gaps. OTLP is opt-in with bounded attributes and no secrets, paths, emails or commit text. Collector failure does not interrupt safe execution.
- [ ] Compare sequential and bounded parallel independent reads on the same replay. Demonstrate lower elapsed time without dropping checks. Enable single-step and continuous writes separately with owner approval.

## Out of scope

Generating activity to fill gaps, bypassing repository policy, coordinating multiple queued agents or guaranteeing attribution in the presence of unrelated GitHub events.
