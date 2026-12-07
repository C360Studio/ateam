# Proposal: debt-triggers-624
Approved-by: coby (2026-12-07) sha256:f3fc4a09e1fe

## Track

`design`: the rewrite edits comments in two gate files (`internal/review/gate_github.go`, `internal/review/gate.go`), so the PR needs the owner's `gate-change-approved` at its last head. It edits one `harness` Requirement and adds none, and adds no exported surface.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **D1. Every shortcut note gets a revisit condition the scanner can read.** Today 7 of 25 notes list their trigger as "not specified" and 5 more show half a sentence or a workaround as their trigger, because the note used a semicolon, wrapped onto a second line or named no condition. After: each note's first line reads "limit, when to upgrade", so `ateam state debt` shows a real condition for every one. Comment-only; no behaviour changes.
- **D2. `ateam state debt` warns when a note has no revisit condition** (recommended (a)). After (a): one warning line per such note on stderr, naming its file and line; the JSON output and the exit status stay as they are. (b) fail the command instead: anyone scripting it, and any repository adopting ateam with older notes, would start failing.
- **D3. The board's Approve button: make its revisit condition observable** (owner question, recommended (b)). Today the note says to require the API token if an agent is seen calling Approve, but nothing can see that. (a) require the API token for Approve now: you must set a token before approving from the board, reversing your 2026-11-10 ruling. (b) the existing approval log line also says whether the caller looked like a browser, and the note says to require the token once a non-browser approval appears there. (c) change no code; the note points at approval commits you did not make.
- **D4. Two notes the review called worth acting on stay notes.** Open lists stopping at 1000 items, and prune reading an older branch as merged, get readable conditions here; fixing them is separate work you may file.

## Why

#624, from the 2026-12-03 whole-repository review: `ateam state debt` cannot say when 13 of its notes should be revisited, and one note's trigger cannot fire.

## What Changes

Comment rewrites in `internal/{review,state,bootstrap,hook,web}`; a stderr warning in `runStateDebt` (`cmd/ateam/main.go`) with a test; D3's choice in `internal/web/server.go`; one scenario added to *Inline shortcut inventory*.

## Scope & Non-Goals

- **Non-goals:** the scanner itself (`internal/state/shortcut.go`, changed by #471 and #623); the MCP `debt` action; detecting a misparsed trigger beyond "not specified"; fixing the limits D4 names.

## Definition of Done

- `ateam state debt` lists no `not specified` trigger and no half-sentence one; the warning has a test with mutation evidence.
- `task verify` and `ateam doctor --check` green; change archived per the Close rule.
