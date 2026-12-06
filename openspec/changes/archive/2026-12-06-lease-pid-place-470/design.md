# Design: lease-pid-place-470

Drafted by claude (opus, medium) with the read-only design skill, from the judge ruling on PR #652 (codex gpt-6-astra, medium).

## Context

Every claim below was opened in this session at `4816b3a`.

- `isCallerActiveWriterLease` (`internal/state/state.go:730-758`): with no caller session it accepts the caller's terminal (`:751`) and then a bare PID equal to the client or own PID (`:754-756`). It never reads `lease.Host` or `lease.PIDNamespace`.
- `ownsWriterLease` (`state.go:763-781`) calls it first (`:764`), so its own PID line (`:778`) is reached only after the predicate already accepted; the handoff release reads it at `state.go:1501`, and `CallerLeaseCheckouts` at `internal/state/checkout.go:84`.
- The same predicate also decides identity, not only release:
  - `ResolveActiveAgentForSession` (`state.go:812-838`, predicate at `:824`) picks the lease's agent. It runs on the hook boot path: `internal/hook/hook.go:151` for every event, including `session-start` (`hook.go:158-188`), and `:233`, `:368`; on the CLI at `cmd/ateam/main.go:272`, `:310`, `:368`; in MCP at `internal/mcpserver/server.go:352`, `:564`; and in the state loader at `state.go:1362`, `:1378`.
  - `ResolveActiveSessionID` (`state.go:1419-1431`, predicate at `:1427`) adopts the lease's session id; callers `state.go:1361`, `cmd/ateam/main.go:271`, `:309`, `:367`.
  - The handoff session fallback (`state.go:1051`) and `hasExplicitOrInferredAgent` (`state.go:1222`).
- The place check already exists: `leaseElsewhere` (`internal/state/writerstatus.go:72-83`) returns "no host recorded", "other host" or "other pid namespace", and `WriteWriterLease` records the place on every write (`state.go:1545`). `classifyWriterLease` (`writerstatus.go:51-56`) and `CompetingWriter` (`writerstatus.go:107`) consult it before any PID liveness check (history: `git log -S leaseElsewhere` → #287/#286 in `03c58d1`).

## Goals / Non-Goals

- **Goal:** a PID proves the caller only where `leaseElsewhere` says the PID means something, for every caller of the shared predicate, so release and identity agree with `ateam state writer`.
- **Non-goals:** the session-id and terminal branches; any new machine-identity mechanism; the MCP server's unrelated checkout-level `leaseElsewhere` (`internal/mcpserver/server.go:315`).

## Decisions

### D1. Where the place check goes

- **(a) Recommended: in the PID branch of `isCallerActiveWriterLease`** (`state.go:754`): `return leaseElsewhere(lease) == "" && (lease.PID == ResolveClientPID() || lease.PID == os.Getpid())`. Cost: one condition. Blast radius: release (handoff, `CallerLeaseCheckouts`) and identity fallback (agent at session-start and every hook, adopted session id) all stop trusting a foreign PID. Forecloses nothing; `ownsWriterLease:778` stays reachable only through it.
- **(b) Only in `ownsWriterLease`.** Same cost; fixes release only. Session-start would still adopt a foreign lease's agent and session id, so the handoff it then writes is attributed to the other host's session while `writer` says `unknown`. Forecloses agreement between identity and release.
- **Adopter seam:** a developer who never opened this file sees no API change. A caller with no session id whose only tie to a lease was a PID from another host or container now resolves its agent from the branch prefix (or `agent`) and adopts no session id; doing nothing keeps today's behaviour for every lease written here.

### D2. A lease that records no host

- **(a) Recommended: no PID match** (`leaseElsewhere` already returns "no host recorded"). Leases from an ateam older than #284 (`4736fac`, which began recording the place), or written where `os.Hostname` fails, are released only by session id or terminal; they read `unknown` within the TTL and `stale` after 10 minutes without refresh.
- **(b) Treat a missing host as "here".** Needs a special case beside `leaseElsewhere`, and reopens the collision for every old lease. Forecloses the reuse.
- **Adopter seam:** a session whose hooks refresh its lease rewrites it with the place on its next prompt (`refreshWriterLease`, `internal/hook/hook.go:123-127`) unless `CompetingWriter` holds it off, so only an idle old lease is affected.

## Risks / Trade-offs

- `pid_ns` is empty off Linux and `os.Hostname` can repeat across containers, so two same-named macOS containers still compare as one place: the existing limit of `processPlace` (`writerstatus.go:25-30`), unchanged here.
- Boot-path change: on a foreign-place PID collision, `session-start` context names a different agent than today. That is the fix, and `CompetingWriter` already warned for that lease.

## Migration Plan

None. The next lease write records the place; no file format changes.

## Open Questions

None needs a ruling beyond D1 and D2; the judge confirmed both recommended options.
