# Tasks: mcp-stale-binary-535

## 1. Approval

- [x] 1.1 Owner approves the proposal (`Approved-by: Coby Leuschke (2026-12-01) sha256:125f49931af8`, recommended options).

## 2. Implementation

- [x] 2.1 Move the go.mod line scan to `state.IsAteamCheckout`; `bootstrap.IsAteamCheckout` (`internal/bootstrap/bootstrap.go:1211`) delegates, so its callers in `internal/bootstrap` and `internal/hook` are not edited. Premise: `internal/bootstrap` imports `internal/state`, so the reverse import is a cycle.
- [x] 2.2 Gate the `HEAD` block of `PopulateMCPProvenance` (`internal/state/state.go:2386-2402`) on `IsAteamCheckout(root)`; the disk-binary comparison above it is unchanged. Accept: foreign `go.mod` (and none) with no `./bin/ateam` → empty `MCPStaleTarget` for `module`, `dev`, `unknown`, a commit; ateam `go.mod` → the existing `TestPopulateMCPProvenanceAndRegisterMCPProcess` cases still warn (they gain an ateam `go.mod`); foreign `go.mod` with a `./bin/ateam` of another build → target is the disk build; `task mutate:check` `detection` with the guard removed.
  Evidence: `TestMCPStaleWarningChecksOnlyTheAteamCheckout` (nine cases). `task mutate:check` on `internal/state/state.go` (SHA-256 `71a1e4df…f55c`, unchanged after): guard forced true → `detection` (`MCPStaleTarget="60388bb", want ""`); guard forced false → `detection` (`want "60388bb"`). Generated checks not used: the guard is one boolean over go.mod kind (ateam / foreign / absent) × disk binary (absent / differing) × MCP label (`module`, `dev`, `unknown`, commit, at HEAD); the nine examples reach each branch of the HEAD block on both sides of the guard, and `IsAteamCheckout`'s parser keeps its seven-case `TestBuildProvenanceChecksOnlyTheAteamCheckout`.
- [x] 2.3 Spec delta (this change's `specs/harness/spec.md`).
- [x] 2.4 `task verify`, `ateam doctor --check`, `ateam bench --selftest`.
  Evidence at 1c9e93b: `task verify` exit 0 on a clean tree; `go run ./cmd/ateam doctor --check` exit 0, `violations: null` (warnings are local: go-run provenance, stale v0.4.11 MCP processes, codex trust, shared token, hook latency 11.7 ms under the 100 ms ceiling); `go run ./cmd/ateam bench --selftest` passed.

## 3. Close

- [x] 3.1 After the approving review record: archive this change in a document-only commit, hand off `holding`, and arm auto-merge when the coordinator says so.
