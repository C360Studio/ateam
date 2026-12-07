# Tasks: verdict-case-677

## 1. Approval

- [ ] 1.1 Owner approves the proposal. Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 D1 (a): one helper matches the `Verdict:` label case-sensitively; `recordVerdicts` and `gateFailedRecord` use it (premise: `internal/review/gate.go:1232`, `:1261` use `strings.EqualFold`). Accept: in `TestGateVerdict` on both forges, `Verdict: APPROVE` plus unfenced `  verdict: detection (...)` passes; `  verdict:   approve  ` alone fails with `has no Verdict: line`; a later comment naming `reviewed-by: codex` with only a lowercase `verdict:` line raises no not-a-record finding. Mutation restoring `EqualFold` gives `detection`.
- [ ] 2.2 One clause in `.agents/contracts/reviewer.md:21` and `internal/bootstrap/review.go:20`: the label is case-sensitive, so a tool's lowercase `verdict:` line is not a verdict. Accept: `ateam doctor --check` and the bootstrap template tests pass.
- [ ] 2.3 Spec delta; `task verify` and `ateam doctor --check` green; evidence recorded here. Generated checks: not needed (one prefix comparison; the examples cover upper, lower, fenced, quoted and mixed lines). Gate files changed: `internal/review/gate.go`, `internal/review/gate_test.go`.

## 3. Close

- [ ] 3.1 After the approving review record: apply the spec delta to `openspec/specs/harness/spec.md`, archive this change in a document-only commit, then ask the owner for `Gate files` approval at the live head, and arm auto-merge when the coordinator says so.
