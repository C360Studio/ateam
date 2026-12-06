# Proposal: lease-pid-place-470
Approved-by:
Judged-by: codex (gpt-6-astra, medium) sha256:21fff5698d59

## Track

design: the shared ownership predicate also changes session-start identity fallback; no new exported API or gate file is planned. See `design.md`.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **A process number proves ownership of the writer lease only when the lease was written on this machine and in this container** (recommended, D1). When a session with no session id hands off, it today releases a lease whose recorded process number happens to equal its own, even when that lease came from another machine or container sharing the checkout. After this change such a lease is kept, exactly as `ateam state writer` already reports it (`unknown`). The same check decides which agent and session a starting session takes from the lease, so such a session no longer borrows the other machine's agent or session id. The other option leaves it as is.
- **A lease that records no machine name no longer matches by process number** (recommended, D2). Leases written by an ateam older than the one that records the machine, or on a system whose machine name cannot be read, stop being released by a handoff that has only a process number to go on; they are still released by session id or terminal, and they still go stale after 10 minutes without refresh. The other option treats a missing machine name as "here", which reopens the collision for every old lease.

## Why

#470 (from the whole-repository review): `isCallerActiveWriterLease` and `ownsWriterLease` (`internal/state/state.go:730-781`) accept a bare PID match without checking `host` or `pid_ns`, while `classifyWriterLease` and `CompetingWriter` (`internal/state/writerstatus.go:46-115`) treat such a PID as proving nothing. So `writer` says `unknown` while `SaveHandoffReleasingLease` deletes the lease. Reach: a PID collision across containers or hosts sharing one checkout.

## What Changes

1. The PID branch of `isCallerActiveWriterLease` also requires `leaseElsewhere(lease) == ""`. `ownsWriterLease`, `ResolveActiveSessionID`, `CallerLeaseCheckouts` and the other callers read ownership through it, so they all follow.
2. Tests: other-host and other-namespace leases carrying the caller's PID are not owned and survive a handoff; the PID-matching test leases record this process's place.
3. A test that a foreign-place lease with the caller's PID does not set the resolved agent or session id (the session-start fallback).
4. `harness` spec delta: the Requirement says "client/own PID recorded in this host and PID namespace", plus one scenario.

## Scope & Non-Goals

- **In-bounds:** `internal/state/state.go`, `internal/state/lease_test.go` and any test whose PID-only lease must now record its place; this change's spec delta.
- **Non-goals:** the session-id and terminal branches (a session id or herdr pane is not a per-host number); `classifyWriterLease` and `CompetingWriter`, which already check the place; the MCP server's own `leaseElsewhere` (`internal/mcpserver/server.go:315`), which is a different check on checkouts.

## Definition of Done

- A lease from another host or PID namespace carrying the caller's PID is not owned and stays byte-identical through a handoff, shown by tests with a mutation of the new condition giving `detection`.
- `task verify`, `ateam doctor --check`, `ateam bench --selftest` green; change archived per the Close rule.
