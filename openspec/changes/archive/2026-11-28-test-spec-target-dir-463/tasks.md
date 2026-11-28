# Tasks: test-spec-target-dir-463

## 1. Approval

- [x] 1.1 Owner approves the proposal.

## 2. Implementation

- [x] 2.1 Skip `target` only as Cargo output (premise: `internal/testspec/check.go:86-87` returns `filepath.SkipDir` for any directory named `target` beside `.git`, `node_modules` and the rest; the only fixtures exercising it are `target/debug/build/gen.rs` and `firmware/pilot/target/release/gen.rs` in `TestRustInlineAndIntegrationTests`, `internal/testspec/rust_test.go:51-52`, neither with `CACHEDIR.TAG` nor a sibling `Cargo.toml`). Accept: an uncited `internal/target/target_test.go` is reported `missing spec citation`; a `target` holding `CACHEDIR.TAG` and a `target` beside `Cargo.toml` are still skipped (the Rust fixtures gain one of each); `task mutate:check` detection for the name-only skip and for each of the two recognition terms removed.
- [x] 2.2 Protocol attribution paragraph (`.agents/protocol.md:79`) and its template copy (`internal/bootstrap/templates.go:316`) say "Cargo's `target/` output (a `target` holding `CACHEDIR.TAG` or beside a `Cargo.toml`) is skipped at any depth".
- [x] 2.3 Test-attribution spec delta applied at archive; `task verify`, `ateam doctor --check`, `ateam bench --selftest`.

## 3. Close

- [x] 3.1 After the approving review record: archive this change in a document-only commit, then arm auto-merge when the coordinator says so.
