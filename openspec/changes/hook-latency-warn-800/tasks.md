# Tasks: hook-latency-warn-800

## 1. Approval

- [ ] 1.1 Owner approves `proposal.md`.
  Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 Warning only (premise `cmd/ateam/main.go:733-748` `hookLatencyFindings`, `:781-787` violation append). Accept: `TestHookLatencyFindings` shows no violation at any reading, a warning above 10 ms, and the ceiling named above 100 ms; a mutant restoring the violation is `detection`.
- [ ] 2.2 CI guard comments (premise `internal/hook/hook_test.go:282-288`, `:1685-1690`). Accept: `go test ./internal/hook -run 'TestHookLatencyBudget|TestSessionStartLatencyWithLeasedFinishedWorktrees'` passes.
- [ ] 2.3 Words (premise `AGENTS.md:75`, `.agents/rules-index.md:25`, `.agents/protocol.md:41`, `.agents/README.md:51`, `internal/bootstrap/templates.go:216,267`, `docs/adoption.md:33`, `docs/daily-use.md:107`, `docs/hook-flow.md:55`). Accept: `grep -rn 'fails .--check. .>100ms\|100ms. .--check. ceiling\|100ms .--check. limit\|.--check. fails above 100ms'` outside archives finds nothing; `ateam doctor --check` passes (rule rows match).
- [ ] 2.4 Spec delta for *Lifecycle hook normalization under 10ms* (premise `openspec/specs/harness/spec.md:9-55`). Accept: `task spec:check`, `task test:spec`. Done in the proposal commit.

## 3. Close

- [ ] 3.1 `task verify`, `ateam doctor --check`; archive this change.
