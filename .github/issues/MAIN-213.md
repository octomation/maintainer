---
code: MAIN-213
id: I_kwDOE2M9Zc8AAAABtpuX8g
databaseId: 7358617586
number: 620
url: https://github.com/octomation/maintainer/issues/620
title: "service: coordinate GitHub contribution batches across local agents"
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
createdAt: 2026-12-29T12:36:27Z
updatedAt: 2026-12-29T17:46:52Z
lastEditedAt: 2026-12-29T17:46:52Z
closedAt: null
---

# service: coordinate GitHub contribution batches across local agents

## Motivation

Two agents working in separate repositories or worktrees can both see the same free slot on the GitHub contributions calendar. A delayed counter can then let both proceed. Extend the Go executor from [[MAIN-212]] so agents can plan in parallel while one local service controls admission, publication and confirmation.

## Local phase

Run one coordinator per OS user in `maintainer service`. Share its interprocess lock and durable record of unresolved outcomes with standalone execution. Import outstanding local work before admitting new steps. A managed client waits or stops if the service disappears. It must never fall back to a standalone push.

### Queue and protocol

- Expose a versioned local API under `/api/v1/contribute` over an owner-checked Unix socket with mode `0600` in a private directory. Same-user clients are trusted participants. Keep browser cookies and public pages outside the write path. Show queue position, depth, current step, wait reason, progress, observations and ETA in the hub. Provide owner controls through the protected channel.
- Register immutable plans and separate owner approval by digest and step limit. Support claim, prepared, status, pause, resume, reconcile and report. Agents cannot approve themselves. Persist idempotency keys, versions and results. Identical retries return the prior result, changed payloads conflict.
- Acquire one transactional slot per GitHub host and viewer node ID before allowing a commit. Lock the repository ID and ref in the same transaction. Recheck the baseline and remaining daily capacity at admission. Block stale or overlapping plans for review. Keep the slot until Git delivery and the profile calendar increment on each affected day are confirmed under the same deadline and ceiling rules as [[MAIN-212]].
- Bound queues per account and client. Allow one active claim per agent. Serve ready requests FIFO and rotate plans after each step. Return `202` for accepted work, `429` with `Retry-After` at capacity, `409` for conflicts and `503` when unavailable. Respect GitHub rate limits, use jitter for repeated reads only and let unrelated accounts proceed.

### Publication and recovery

- Bind plan digest and step ordinal to account, repository, ref, parent, UTC day, baseline and a monotonically increasing claim epoch. The agent commits in an owner-registered checkout with normal hooks and signing. Accept only a checkout ID and prepared SHA. Resolve the canonical path, Git common directory, worktree, branch and origin locally. Reject arbitrary paths and commands.
- Only the coordinator pushes. Verify the epoch, Git object, sole parent, tree, author, timestamps, message, signing policy and fresh counts before publishing the exact SHA conditional on its parent. Check credentials, SSH agent and pre-push hooks under the service environment. Stop with diagnostics if unavailable.
- Journal the intent transactionally. Reject stale executors. Expire a preparation only after excluding publication. A timeout, expired lease or dead parent cannot free a possibly published step. GitHub cannot enforce a local epoch. On restart first exclude surviving push processes, then reconcile the remote ref and the daily profile counts with persisted observations and deadline. Never resend an uncertain push. Return the stored confirmation after a lost response.

## Acceptance criteria for one machine

- [ ] Simulated GitHub and local remotes cover two agents in different repositories on one account, two worktrees, competing authors on one ref and a second service instance. At most one unverified step exists per account. Another account progresses during a stall.
- [ ] Load tests demonstrate bounded admission, fair rotation, backpressure and no duplicate allocation of the last daily slot. A stale claim, disconnected client, missing approval, invalid checkout or failed service cannot bypass the queue.
- [ ] Inject crashes at preparation, SHA acceptance, push and confirmation. Test duplicate requests, a surviving child, a full journal disk and a restart with a pending standalone step. No duplicate commit or push occurs. The owner can pause admissions and drain or reconcile existing obligations.
- [ ] Private logs and linked OpenTelemetry traces cover client and service. Measure queue depth, wait p50/p95, oldest pending age, active slots, remaining budget, stale claims, rejections and observed confirmation lag. Flag overshoot, uncertainty and concurrent publication. Test bounded metric attributes, redaction and collector outage.
- [ ] Document the trust boundary, external writers, service setup and recovery. Validate observation-only operation before enabling two writers with explicit owner approval. Rollback stops new claims and preserves unresolved work.

## Future phase across a tailnet

Keep distributed operation outside local acceptance. Elect one authenticated service leader across machines and synchronize the entire executor queue through it, including approvals, ordering, claims, epochs, checkpoints, deadlines and pending push evidence. Transfer durable state before promotion. Define a quorum or equivalent exclusive leadership mechanism and fence the previous publisher to prevent split brain. A tailnet connection alone cannot confer authority.

Without a proven leader, stop new commits and pushes on every machine. On leadership change, exclude old senders and reconcile all unfinished pushes against GitHub before resuming affected queues. If exclusivity or the outcome cannot be proven, stay paused for owner review. Future tests must cover partitions, leader loss during push, handover, replay and a stale leader rejoining.
