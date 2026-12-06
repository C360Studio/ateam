# Tasks: approval-digest-specs-602

## 1. Approval

- [ ] 1.1 Hold: OPEN-Q proposal awaits owner approval. Owner approves `proposal.md` and `design.md` (and this change's spec delta).

## 2. Implementation

- [ ] 2.1 Digest (premise: `internal/state/approval.go:69-85` hashes `proposal.md` and `design.md` only; `:204` `ApproveEdits` calls it). Accept: `ApprovalDigest` takes the spec files per D1 (a); a literal-digest test proves a change without deltas keeps today's digest, and new literals cover one and two deltas, CRLF, and order; mutation dropping the spec loop shows `detection`.
- [ ] 2.2 Local scan and stale report (premise: `internal/state/openspec.go:456-475` reads only two files; `approval.go:136` `staleSource` inspects only two). Accept: `spec-check` fails naming an edited, added or deleted `specs/<cap>/spec.md` (committed and uncommitted cases), via `TestCheckOpenSpecApprovalStates`.
- [ ] 2.3 Commit status (premise: `internal/state/commitstatus.go:288-302` `git show`s two files). Accept: a spec delta changed at the head after approval yields `approval stale: <id>`; test in the commit-status suite.
- [ ] 2.4 Board approve (premise: `internal/web/server.go:836-871` reads three files; `internal/state/forgefiles.go:34-45` has no listing). Accept: `ForgeFiles.List` on GitHub and Gitea with fakes; the handler hashes and guards spec files (409 on a differing or moved delta); tests on both fakes.
- [ ] 2.5 Archive check (premise: design Risks). Accept: record whether `openspec archive` rewrites a moved delta file, and that the digest of an archived change equals its approved digest in a test or a quoted run.
- [ ] 2.6 Text (premise: `.agents/protocol.md:30`, `internal/bootstrap/templates.go:294`, `AGENTS.md:84`, `docs/adoption.md:24` and `:190`, `docs/daily-use.md:39` name only `proposal.md` and `design.md`). Accept: each says the digest also covers the change's spec deltas; parity and `AGENTS.md` size checks pass.
- [ ] 2.7 Re-approval (premise: this change has `specs/harness/spec.md`, so 2.1 changes its own digest). Accept: after 2.1, hand off `blocked` for the owner's `Approved-by:` at the digest `spec-queue` prints; `spec-check` green with it.
- [ ] 2.8 `task verify`, `ateam doctor --check`, `ateam bench --selftest`; PR body carries the D4 release-note line; quote `scripts/gate-files.sh <pr> <sha>` in the handoff.

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit, hand off `holding`, and arm auto-merge when the coordinator says so.
