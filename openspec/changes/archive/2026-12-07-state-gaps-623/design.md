# Design: state-gaps-623

Drafted by the read-only design role: provider `anthropic`, model `claude-opus-5-5`, reasoning effort as set by the
launching host (not reported to this run). Scope: D5, the boot-path decision. D1–D4 and D6–D9 need no design.

## Context

Every claim below was opened in this run, at `f154953` plus the working-tree edits to this change.

- `internal/state/state.go:1665` `Load` has two branches that read the lease:
  - missing state cache: `:1673-1675` sets `st.Writer` only when `ReadWriterLease` returns no error.
  - existing cache: `:1701` clears `st.Writer`, and `:1702-1704` sets it the same way.
  Both drop the error, so a corrupt or unreadable `.ateam/writer.json` leaves `st.Writer == nil`, the same as no lease.
- `state.go:1457-1470` `ReadWriterLease` returns `nil, nil` for a missing file and an error for a read or JSON failure.
- `state.go:654-656` `State.Writer` is persisted. `TaskLeaseError` is a `json:"-"` string, already used as precedent:
  `internal/state/tasklease.go:121-128` `loadTaskLease` keeps the task-lease read error, and `:131-133` prints
  `WARNING: task lease file unreadable (...)` in pickup. Both `Load` branches already call `loadTaskLease`
  (`state.go:1676`, `:1705`).
- `internal/state/writerstatus.go:88-91` `CompetingWriter` returns nil when `st.Writer` is nil.
- `state.go:3262` `BuildPickupSummary` prints the writer block and the different-writer warning at `:3300-3323` only
  when `st.Writer` is set, then calls `writePickupTaskLease` at `:3325`. Callers: `cmd/ateam/main.go:273` (pickup),
  `internal/hook/hook.go:174` (session-start), `internal/mcpserver/server.go:358`, `:585`, `internal/web/server.go:324`.
- `internal/hook/hook.go:139` calls `state.Load` before dispatch and returns its error, failing the hook.
  - session-start: `:174` renders the summary, then `:175-177` calls `WriteWriterLease` when not read-only, a session
    ID is known, and `CompetingWriter(st) == nil`.
  - before-prompt `:190` and turn-end `:313` call `refreshWriterLease` (`:122-126`), which writes when not read-only
    and `CompetingWriter(st) == nil`.
- `state.go:1526-1560` `WriteWriterLease` writes through `writeWriterLeaseStruct` (`:1640-1664`): a temp file renamed
  over `writer.json` (`:1659`). The rename replaces the entry whatever the old file's contents or permissions.
- `openspec/specs/harness/spec.md:1641-1643` *Session start takes the writer lease from the lease itself*: another
  live writer blocks the write at session-start, before-prompt and turn-end; it says nothing on an unreadable lease.

**Today, session-start overwrites an unreadable lease.** With a corrupt `writer.json`, `st.Writer` is nil, so
`CompetingWriter` is nil and session-start (`hook.go:175-177`), before-prompt and turn-end (`:122-126`) replace it
with this session's lease, silently. On a default-branch checkout (`hook.go:154`) or with no session ID, nothing
writes and the bad file stays. If `.ateam/` is not writable the write fails and its error is discarded.

## Goals / Non-Goals

- Goal: pickup and session-start say that the writer lease could not be read, and why.
- Non-goals: changing who owns the lease, whether hooks overwrite it, `Load`'s error contract, retries, a second
  lease read, and the three other `ReadWriterLease` callers (`state.go:823`, `:1430`), which only resolve identity.

## Decisions

### D5. What `Load` does with an unreadable writer lease

- **(a) Keep the error in a non-persisted field and warn (recommended).** Add `WriterLeaseError string json:"-"`
  next to `TaskLeaseError`. Both `Load` branches set it from the one `ReadWriterLease` call they already make, and
  `BuildPickupSummary` prints `WARNING: writer lease unreadable: <error>` beside the writer block.
  - Cost: one field, two assignments, one `Fprintf`, tests for both branches.
  - Blast radius: the summary text on its five callers; nothing persisted; `Load` never fails on it.
  - Forecloses nothing: (b) or (c) can still be added later.
  - Behaviour kept: session-start still overwrites the bad file right after printing the warning (`hook.go:174-177`),
    so the warning shows once and the next `Load` reads the new lease. This is a diagnostic only. It does not stop
    the overwrite and does not tell the user whether another session was really writing.
- **(b) Fail `Load`.** Cost: small code, but `hook.go:139` returns the error, so every hook event (session-start,
  before-prompt, pre-compact, turn-end), pickup, MCP and the board stop on one bad cache file until someone deletes it.
  Forecloses best-effort loading, which `loadTaskLease` (`tasklease.go:120`) states as the rule for lease files.
- **(c) Treat an unreadable lease as another live writer.** `CompetingWriter` would return non-nil, so no hook writes
  the lease. Cost: a sentinel lease or a new branch in `CompetingWriter`, and it changes the spec Requirement above.
  Forecloses self-healing: the file never gets rewritten, so every later session warns and runs without a lease
  until a person deletes it. It also hides the session from routing that reads the lease (#534).

**Adopter seam.** Nothing to configure. A developer who never opens this file sees one new `WARNING:` line in pickup
or session-start when `writer.json` cannot be read, then none after the next session-start rewrites the lease. Doing
nothing keeps today's behaviour: the bad file reads as no other writer and is silently replaced.

**Hook latency (<10ms).** (a) adds no I/O: `Load` already reads the file once per branch. The only work is keeping
an error string and, on the failure path, one formatted line. No measurable cost; `ateam doctor` still times the hook.

### D1–D4, D6–D9

Covered by `proposal.md` and `tasks.md` 2.1–2.4 and 2.6–2.9; none touches a boot path, so no design beyond those.

## Risks / Trade-offs

- The warning names an error but not whether another session was live. A concurrent writer whose lease was corrupt
  can lose it to this session's overwrite, exactly as today. (c) would prevent that and trade it for a permanent block.
- `<error>` is `err.Error()` unsanitised, as for the task lease (`tasklease.go:125`). OS errors carry the file path.
- Spec: D5 adds no Requirement; the delta adds the scenario *Unreadable lease* to *Session start takes the writer lease
  from the lease itself* (added by the developer after this draft), and task 2.5's acceptance test checks it.

## Migration Plan

None. The field is `json:"-"`, so old and new caches read alike; rolling back removes the line.

## Open Questions

None.
