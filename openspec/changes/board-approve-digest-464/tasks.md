# Tasks: board-approve-digest-464

## 1. Approval

- [ ] 1.1 Owner approves the proposal. Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 Server compares the shown digest (premise: `approveRequest` at `internal/web/server.go:738-741` carries only change and branch; `handleOpenSpecApprove` reads the three files at `head` (`:825-832`) and passes them to `state.ApproveEdits` (`:841`) without comparing them with anything the board showed). Accept: `approveRequest` gains `Digest`; an empty digest is 400 with zero forge calls; after the read, `state.ApprovalDigest(proposal, design)` differing from it is 409 "… push or pull, refresh, then approve again" with no write; the existing `ErrForgeConflict` 409 uses the same tail; tests in `internal/web/` for match, mismatch and missing, with `task mutate:check` detection for the dropped comparison and the dropped empty check.
- [ ] 2.2 Board sends the digest (premise: `approveChange(headers, change, branch)` at `ui/src/lib/dashboard.ts:69-79` posts `{change, branch}`; `createApprovals.approve` at `:106-110` and `approve()` at `ui/src/routes/+page.svelte:209-210`, called at `:863`, pass no digest; `row.change.approval.current` is in the payload, `ui/src/lib/board.ts:86`). Accept: the body is `{change, branch, digest}`; `ui/src/lib/dashboard.test.ts:103-106` asserts it; `task ui:check` and `task ui:test` green.
- [ ] 2.3 Harness spec delta applied at archive; `task verify`, `ateam doctor --check`, `ateam bench --selftest`.

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit, then arm auto-merge when the coordinator says so.
