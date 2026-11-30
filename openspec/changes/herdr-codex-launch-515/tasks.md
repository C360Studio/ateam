# Tasks: herdr-codex-launch-515

## 1. Approval

- [ ] 1.1 Owner approves the proposal and design.
      Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 Trust refusal (D2). Premise: `cmd/ateam/reviewlaunch.go:233-245`, `internal/bootstrap/codextrust.go:17-66`. Accept: host herdr, codex reviewer, checkout whose codex hooks read `untrusted` → exit 2 naming the checkout, `codex`, and `--reviewer`, no tool text; `--dry-run` → same line on stderr, exit 0; `trusted`, a claude reviewer, or host enjoy → no refusal; `task mutate:check` detection on the condition.
- [ ] 2.2 Manifest flags (D1). Premise: `.agents/hosts/herdr.toml:14`. Accept: a test reads the shipped manifest and finds `-a never`, `-s workspace-write`, `sandbox_workspace_write.network_access=true`, and the `--add-dir` roots in the codex clause; the claude and gemini clauses unchanged; the comment block names #515.
- [ ] 2.3 Spec delta (this change's `specs/model-review/spec.md`), `docs/adoption.md` herdr paragraph; `task verify`, `ateam doctor --check`, `ateam bench --selftest`.
- [ ] 2.4 After #518 and #520 merge: merge `main`, keep their `{prompt}` and finish-line edits on `herdr.toml:14`, rerun 2.2's test.
- [ ] 2.5 One live herdr codex review launch from this branch, recorded on the PR, or named as skipped with the reason.

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit; on the coordinator's message merge `main`, then ask the owner for gate-change approval at the live head, last.
