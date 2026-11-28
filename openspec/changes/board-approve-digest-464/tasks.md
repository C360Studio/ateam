# Tasks: board-approve-digest-464

## 1. Approval

- [x] 1.1 Owner approves the proposal.

## 2. Implementation

- [x] 2.1 Server compares the shown digest (premise: `approveRequest` at `internal/web/server.go:738-741` carries only change and branch; `handleOpenSpecApprove` reads the three files at `head` (`:825-832`) and passes them to `state.ApproveEdits` (`:841`) without comparing them with anything the board showed). Accept: `approveRequest` gains `Digest`; an empty digest is 400 with zero forge calls; after the read, `state.ApprovalDigest(proposal, design)` differing from it is 409 "… push or pull, refresh, then approve again" with no write; the existing `ErrForgeConflict` 409 uses the same tail; tests in `internal/web/` for match, mismatch and missing, with `task mutate:check` detection for the dropped comparison and the dropped empty check.
- [x] 2.2 Board sends the digest (premise: `approveChange(headers, change, branch)` at `ui/src/lib/dashboard.ts:69-79` posts `{change, branch}`; `createApprovals.approve` at `:106-110` and `approve()` at `ui/src/routes/+page.svelte:209-210`, called at `:863`, pass no digest; `row.change.approval.current` is in the payload, `ui/src/lib/board.ts:86`). Accept: the body is `{change, branch, digest}`; `ui/src/lib/dashboard.test.ts:103-106` asserts it; `task ui:check` and `task ui:test` green.
- [ ] 2.3 Harness spec delta applied at archive; `task verify`, `ateam doctor --check`, `ateam bench --selftest`.

## 3. Review round 1

- [x] 3.1 Pair the shown text with its digest (premise: `ScanOpenSpecQueue` computes `Approval.Current` from one read of `proposal.md`, `internal/state/openspec.go:451,472`, while `ScanWorktreeChanges` re-read it for `Proposal`, `:507`, so a save between the reads showed new text under the old digest; review record https://github.com/C360Studio/ateam/pull/498#issuecomment-7245209749). Accept: the scan keeps the bytes it digested and `ScanWorktreeChanges` returns them; a FIFO-ordered regression edits `proposal.md` mid-scan and asserts the shown text and digest stay paired; `task mutate:check` detection with the second read restored.

## 4. Close

- [ ] 4.1 After the approving review record: archive this change in a document-only commit, then arm auto-merge when the coordinator says so.
