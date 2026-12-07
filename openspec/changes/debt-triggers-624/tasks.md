# Tasks: debt-triggers-624

## 1. Approval

- [ ] 1.1 Owner approves the proposal and design.
  Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 D1: rewrite the seven `not specified` notes (premise: `internal/review/gate_github.go:21`, `internal/state/commitstatus.go:488`, `internal/state/forge.go:331`, `:632`, `:669`, `:859`, `internal/state/openspec.go:478`). Accept: `ateam state debt` shows a condition for each.
- [ ] 2.2 D1: rewrite the half-sentence and workaround notes (premise: `internal/bootstrap/codextrust.go:55`, `internal/state/forgefiles.go:414`, `internal/review/gate.go:303`, `internal/state/state.go:2418`, `internal/hook/hook.go:192`). Accept: each `revisit_trigger` in `ateam state debt` is a whole condition.
- [ ] 2.3 D2: `runStateDebt` warns per `not specified` item on stderr (premise: `cmd/ateam/main.go:248-256`). Accept: test with one note with and one without a comma: stdout JSON lists both, stderr names only the second's `<path>:<line>`, exit 0; mutation dropping the warning gives `detection`.
- [ ] 2.4 D3 as ruled (premise: `internal/web/server.go:796`, `:899`). Under (b): test that the log line says `browser=true` with `Sec-Fetch-Site` and `browser=false` without; mutation gives `detection`.
- [ ] 2.5 `task verify` and `ateam doctor --check` green; `ateam state debt` shows no `not specified` and no warning; evidence recorded here.

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit, then wait for the coordinator's message to release the PR; ask the owner for `gate-change-approved` at the live head last.
