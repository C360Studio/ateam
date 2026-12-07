# Design: debt-triggers-624

Drafted by the design skill in the developer run: claude, opus 5.5 (`claude-opus-5-5`), medium effort (ADR 0003's architect default is frontier/high; not routed by `.agents/review-policy.json`). Every `file:line` below was opened at `d54584a`.

## Context

- The scanner reads one line per note: `internal/state/shortcut.go:105-133` matches the marker line, and `splitLimit` (`:137-157`) splits at the first comma outside `()`/`[]`, else the first comma; with none, the trigger is `"not specified"` (`:123`). Continuation lines are never read.
- `ateam state debt` (`cmd/ateam/main.go:248-256`) prints the JSON from `ScanShortcuts` and exits 0; nothing warns. The MCP `debt` action (`internal/mcpserver/server.go:421-423`) prints the cached list.
- `not specified` (semicolon or no comma): `internal/review/gate_github.go:21`, `internal/state/commitstatus.go:488`, `internal/state/forge.go:331`, `:632` (wrapped; its comma is on line 2), `:669`, `:859`, `internal/state/openspec.go:478`. The issue's four `internal/bench` notes went with #565 (directory removed).
- Half-sentence triggers (wrapped, or a consequence after the first comma): `internal/bootstrap/codextrust.go:55` ("so an edit that revoked trust"), `internal/state/forgefiles.go:414` ("not in the commit, so one added between"), `internal/review/gate.go:303` ("so it judges the branch named"; not in the issue, same class), `internal/state/state.go:2418` (trigger starts with the consequence "so a fast-forward merge…").
- A workaround, not a condition: `internal/hook/hook.go:192` ("switch Ponytail mode via ateam state mode or /ponytail skill in agy").
- The board's Approve route: `internal/web/server.go:796` carries "require ATEAM_API_TOKEN here if an agent is seen calling it"; `validateMutationRequest` (`:194-216`) lets a loopback-addressed request through without a token (`authorizeAPIRequest`, `:128-155`); the one log line (`:899`) prints change, branch, login, `r.RemoteAddr` and error. `RemoteAddr` is loopback for the owner's browser and a local agent alike, so the trigger cannot fire. Tests: `internal/web/approve_test.go`.
- Worth acting on (issue): `forge.go:669` (open lists stop at 1000, no caveat), `state.go:2418` (prune can read an older branch as merged).
- Concurrent work in `shortcut.go`: PR #685 (#471) and PR #691 (#623 D9). This change leaves that file alone.

## Goals / Non-Goals

- Goals: every note's marker line parses into a limit and a condition someone can observe; `state debt` warns on the missing-condition case; the Approve trigger can fire (or the owner reverses the ruling).
- Non-goals: reading continuation lines in the scanner; detecting a half-sentence trigger; the MCP `debt` action; fixing the two limits named "worth acting on".

## Decisions

**D1. Rewrite the notes, not the scanner (recommended).** (a) Rewrite each marker line to `<limit>, <when to upgrade>`, moving consequences into parentheses or a following plain comment line. Cost: comment-only edits in 12 places, two of them gate files (needs `gate-change-approved` at the last head). Forecloses nothing. (b) Teach the scanner to join continuation lines. Cost: a parser change in a file two open PRs edit, still leaves the semicolon cases, and changes what adopters' existing notes report. Adopter seam: none for (a); adopters' own notes are unaffected.

Each rewrite keeps the limit's words; the new condition is the one the note already implied (for example `forge.go:859`: "every card copies its milestone's description, keep one per milestone if open issues reach the hundreds"). Two notes had no condition at all and get one: `openspec.go:478` "…, thread one through when a caller of the scan holds a context"; `hook.go:192` "…, read the prompt here once Antigravity's PreInvocation stdin carries it".

**D2. Warn in `state debt` (recommended a).** (a) After printing the JSON, `runStateDebt` prints `ateam state debt: warning: <file>:<line>: shortcut has no revisit trigger; write "<the limit>, <when to upgrade>"` per `not specified` item; exit 0. Cost: about 6 lines and a test. (b) Exit 1 when any is found. Blast radius: scripts and adopters with old notes start failing; nothing in `task verify` runs it today, so (b) gains no gate without a `Taskfile.yml` (gate file) change. Adopter seam: under (a) an adopter sees warnings on stderr and nothing else changes.

**D3. The Approve trigger — OWNER QUESTION (recommended b).** Who hits it: the owner approving from the board; an agent on the same machine could call the same route without a token.
(a) Require `ATEAM_API_TOKEN` for `POST /api/openspec/approve` even on loopback. Cost: ~5 lines plus tests; the owner must set a token in the board's profile menu before Approve works; reverses the 2026-11-10 ruling. An agent that can read the serve process's environment can still find the token.
(b) Add `browser=<true|false>` to the existing log line at `server.go:899`, true when the request carries `Sec-Fetch-Site` (every current browser sends it on fetch; curl and agent HTTP clients do not), and rewrite the note to "…, require ATEAM_API_TOKEN here once this route's log shows browser=false". Cost: ~3 lines plus a test. Forecloses nothing; a caller can forge the header, so it detects a careless agent, not a determined one.
(c) No code; rewrite the note to "…, require ATEAM_API_TOKEN here if an `approve <id> via ateam serve` commit appears that the owner did not make". Cost: none; depends on someone reading the commit log.
Adopter seam: (a) changes every adopter's board approve; (b) and (c) change nothing they see.

**D4. The two limits worth acting on stay shortcuts (recommended).** (a) Give them readable conditions here; the coordinator or owner files follow-ups if wanted. (b) Fix them here: paging open lists through 1000 and recording a branch's fork point are each their own change with tests. Adopter seam: none for (a).

## Risks / Trade-offs

- D1 is comment-only, but two files are gate files, so the PR waits for the owner's `gate-change-approved` at its last head.
- `forge.go:331` sits in the tea fallback PR #687 (#508) rewrites; whichever merges second resolves a one-line conflict.
- D2's warning is advisory: a new semicolon note still passes `task verify`.

## Migration Plan

None.

## Open Questions

- **D3 (owner ruling needed):** require the token for Approve (a), log whether the caller looked like a browser and key the note on it (b, recommended), or a commit-log condition with no code (c).
