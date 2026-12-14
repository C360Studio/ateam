# Proposal: hook-latency-warn-800
Approved-by:
Judged-by: codex (gpt-6.3-astra, medium) sha256:f3ed852d7089

## Track

`quick`: no design trigger applies. It changes one scenario of one existing Requirement (harness), turns one doctor failure into a warning, adds no Requirement, setting, flag or exported surface, and touches no gate file (no workflow or `Taskfile.yml` edit), boot path or durability path.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **A slow hook is reported, never failed.** When the measured hook time passes 100 ms, `ateam doctor` keeps warning and its warning says the 100 ms ceiling was passed, but `ateam doctor --check`, and with it `task verify`, no longer fails on it, in every repository including ateam's own. SemEngine's verify stops failing on load alone. This is the owner's ruling on #800, restated.
- **ateam's speed guard is the two timing tests it already runs in CI** (recommended). The unit tests that time the hook (prompt and turn-end events, and session start with many worktrees) already fail CI above 100 ms; they keep doing so and the spec now names them as the guard. Nothing in the workflows changes, so no owner gate-files approval is needed. Alternative: add a CI step that fails when doctor's measured `hook_latency_us` passes 100 ms; it times the real checkout as doctor did, but edits `.github/workflows/ci.yml` (a gate file) and brings back the load flake on a busy runner.

## Why

#800: in SemEngine `task verify` failed six times in 12 days on this one line, with every other gate passing, because ordinary load from parallel agent lanes pushes a 64–71 ms reading over 100 ms. Owner decision 2026-12-14 on #800, in the owner's words: "Warning only in --check, with a speed guard in ateam's CI (recommended)". The per-repository `.agents/ateam.json` ceiling the issue body asked for is not built. This revisits #241's "one number" non-goal: there is now no failing number for adopters.

## What Changes

1. `cmd/ateam/main.go`: `hookLatencyFindings` returns only a warning; above 100 ms its text names the ceiling. `runDoctor` adds no latency violation.
2. `cmd/ateam/main_test.go` `TestHookLatencyFindings`: no reading yields a violation; a reading over 100 ms warns and names the ceiling.
3. `internal/hook/hook_test.go`: the two timing tests' comments say they are ateam's CI guard, not "the same gate as doctor".
4. Words that say "fails `--check` >100ms": `AGENTS.md`, `.agents/rules-index.md`, `.agents/protocol.md`, `.agents/README.md`, adopter templates (`internal/bootstrap/templates.go:216,267`), `docs/adoption.md`, `docs/daily-use.md`, `docs/hook-flow.md`, and the harness spec.

## Scope & Non-Goals

- **Non-goals:** the `.agents/ateam.json` setting; profiling why a branch worktree reads 64–71 ms (separate, per the owner); changing the 10 ms target or the timing tests' 100 ms bound; any workflow or `Taskfile.yml` edit.

## Definition of Done

- `TestHookLatencyFindings` passes and a mutant restoring the violation above 100 ms fails it.
- `task verify` and `ateam doctor --check` green; no remaining text says latency fails `--check`; change archived per the Close rule.
