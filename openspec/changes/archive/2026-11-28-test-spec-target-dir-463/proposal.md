# Proposal: test-spec-target-dir-463
Approved-by: Coby Leuschke (2026-11-28) sha256:0bfc84d6ae8d

## Track

`quick`: it modifies one existing test-attribution Requirement (the scope sentence plus one new scenario) and adds none, touches one capability, adds no exported surface, and touches no gate file or boot path. It only narrows what the checker skips, so it can report more missing citations, never fewer.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **A directory named `target` is skipped only when it is Cargo's build output.** Today `ateam test-spec` skips every `target` directory at any depth for Go, Vitest and Rust alike, so an uncited test in `internal/target/` passes the gate silently. After this, such a test fails `test:spec` and `task verify` like any other; a repository that has uncited tests under a non-Cargo `target` directory will see them reported.
- **How Cargo output is recognised** (recommended): a `target` directory holding `CACHEDIR.TAG` (Cargo writes it when it creates the directory) or sitting beside a `Cargo.toml`. It costs one or two file checks per `target` directory and keeps the walk out of large build trees. The other option is to skip `target` for `.rs` files only and walk into it for Go and Vitest, which needs no detection but walks every Cargo build tree on each run.

## Why

#463, from the whole-repository review at `review/whole/2026-11-28-7629666`. `internal/testspec/check.go:86-87` lists `target` with `.git` and `node_modules` as a name skipped everywhere, while the spec's scope names "Cargo `target`" only (scenario *Discovery scope and command contract*), and *Verification refuses missing attribution* says an unattributed test fails. Reproduced in the issue: an uncited `internal/target/target_test.go` gives `diagnostics (0)`.

## What Changes

1. The walk skips `target` only when it holds `CACHEDIR.TAG` or its parent holds `Cargo.toml`; any other `target` is walked like any directory.
2. Test-attribution spec delta: the scope sentence says what Cargo `target` means, and a new scenario covers a non-Cargo `target`.
3. The protocol's attribution paragraph and its `ateam init` template copy say "Cargo's `target/` output" instead of "`target/`".

## Scope & Non-Goals

- **In-bounds:** `internal/testspec/check.go`, its tests (`check_test.go`, the `target` fixtures in `rust_test.go`), the spec delta, `.agents/protocol.md` and `internal/bootstrap/templates.go`.
- **Non-goals:** shortcut-debt scanning, whose spec says `target` at any depth on purpose; a `CARGO_TARGET_DIR` under another name; the *Rust test declarations* Requirement's wording.

## Definition of Done

- Tests: the issue's repro (uncited `internal/target/target_test.go` reported); a `target` with `CACHEDIR.TAG` and one beside `Cargo.toml` still skipped; each shown able to fail with `task mutate:check`.
- `task verify`, `ateam doctor --check`, `ateam bench --selftest` green; change archived per the Close rule.
