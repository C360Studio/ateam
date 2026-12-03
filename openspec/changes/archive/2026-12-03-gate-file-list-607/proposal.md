# Proposal: gate-file-list-607
Approved-by: Coby Leuschke (2026-12-03) sha256:85243264ac07

## Track

`design`: it changes `scripts/gate-files.sh` and the gate-file rule text, and moves code into `internal/review/`, all gate files (protocol § 4 *Gate files*), and adds a spec Requirement. It needs the owner's `gate-change-approved` before it can merge.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **D1. A change to the build recipe that the required check runs waits for your approval** (recommended), like a change to the workflows does today. Without it a pull request can drop a whole verification step from its own required check.
- **D2. A change to the command file that starts the merge check waits for your approval** (recommended), not only the merge-check code it calls.
- **D3. The two pieces of shared code the merge check uses to pick the forge and read its token move into the merge-check code** (recommended), so they are covered by the rule that already exists, instead of making every change to board syncing wait for you.
- **D4. The list of gate files is written once in the rules and checked by a test against the script** (recommended), so the script and the rules cannot drift apart again.

## Why

#607 (whole-repository review `review/whole/2026-12-03-17fb68e`, residual of #466): `Required` runs `task verify` (`.github/workflows/ci.yml:69`) as `Taskfile.yml:139` defines it, read from the pull request's own tree, so a pull request can drop a gate from its own `Required` without the owner label. `cmd/ateam/review.go:31-32` routes `review gate` to the gate, and `internal/review/gatecmd/gatecmd.go:106`, `:117` call `internal/state`'s forge detection and read token; none of them is a gate file.

## What Changes

1. `scripts/gate-files.sh:24`: add `Taskfile.yml` and `cmd/ateam/review.go`.
2. `DetectForge`, `ParseGitRemote` and `ReadToken` move to `internal/review/`; `internal/state` keeps thin wrappers for its own callers; `gatecmd` calls `internal/review/` directly.
3. `AGENTS.md`, `.agents/rules-index.md`, protocol § 4 and the harness spec name the same list; one test compares them with the script.
4. One ADDED Requirement in `harness`; tests for the new names.

## Scope & Non-Goals

- **In-bounds:** the files above, `internal/bootstrap/gatefiles_test.go`, the moved functions' tests, this change.
- **Non-goals:** gating every file `task verify` runs (Go tests, `revive.toml`, `ui/package.json`; design D1 option C); `cmd/ateam/main.go`'s `review` case (design D2); the event-head race (#593, PR #628); instruction files as code (#606, PR #629).

## Definition of Done

- The script and every rule text name the same list; the parity test fails when one name is dropped from the script (`cp` + SHA-256 mutation: `detection`) or from a rule text.
- `gate-files.sh` fixtures for `Taskfile.yml` and `cmd/ateam/review.go` exit 1 without the label.
- `task verify`, `ateam doctor --check`, `ateam bench --selftest` green; change archived after the approving record; owner's gate approval at the live head.
