# Tasks: mcp-stale-binary-535

## 1. Approval

- [x] 1.1 Owner approves the proposal (`Approved-by: Coby Leuschke (2026-12-01) sha256:125f49931af8`, recommended options).

## 2. Implementation

- [ ] 2.1 Move the go.mod line scan to `state.IsAteamCheckout`; `bootstrap.IsAteamCheckout` (`internal/bootstrap/bootstrap.go:1211`) delegates, so its callers in `internal/bootstrap` and `internal/hook` are not edited. Premise: `internal/bootstrap` imports `internal/state`, so the reverse import is a cycle.
- [ ] 2.2 Gate the `HEAD` block of `PopulateMCPProvenance` (`internal/state/state.go:2386-2402`) on `IsAteamCheckout(root)`; the disk-binary comparison above it is unchanged. Accept: foreign `go.mod` (and none) with no `./bin/ateam` → empty `MCPStaleTarget` for `module`, `dev`, `unknown`, a commit; ateam `go.mod` → the existing `TestPopulateMCPProvenanceAndRegisterMCPProcess` cases still warn (they gain an ateam `go.mod`); foreign `go.mod` with a `./bin/ateam` of another build → target is the disk build; `task mutate:check` `detection` with the guard removed.
- [ ] 2.3 Spec delta (this change's `specs/harness/spec.md`).
- [ ] 2.4 `task verify`, `ateam doctor --check`, `ateam bench --selftest`.

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit, hand off `holding`, and arm auto-merge when the coordinator says so.
