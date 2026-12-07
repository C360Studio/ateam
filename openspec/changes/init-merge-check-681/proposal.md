# Proposal: init-merge-check-681
Approved-by:
Judged-by: codex (gpt-6-astra, medium) sha256:97788c736532

## Track

`quick`: it adds no Requirement (one scenario on the existing `harness` Requirement *Doctor checks the verify target*, beside the #618 scenario it extends), touches one capability, adds no exported surface (`ateam review gate` already exists and the generated protocol already names it), and touches no gate file, boot path or durability path (`internal/bootstrap/templates.go` and a test in `internal/bootstrap`).

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **D1. The generated `merge:check+review` rows cite `ateam review gate`, not `scripts/merge-check.sh`** (recommended). An adopter's `AGENTS.md` and `.agents/rules-index.md` then name, in their Where column, a command they have instead of a file `ateam init` never writes. The `AGENTS.md` row keeps its second citation, `.agents/protocol.md`. The other option ships `scripts/merge-check.sh` from `ateam init`: one more file to keep in step, for a script that today only runs `ateam review gate` (`internal/review/gate.go`).
- **D2. The new test allows exactly one `scripts/` path in generated text, `scripts/gate-files.sh`** (recommended), because every generated mention of it is already conditional on the script existing ("a repository without `scripts/gate-files.sh` has no gate files"). The other option rewrites those mentions too, which #681 did not report and which would change the gate-file wording three contracts share.

## Why

#681, noted in the reviews of PR #668: a fresh `ateam init` (reproduced at `65640c6`) writes `scripts/merge-check.sh` once in `AGENTS.md` and once in `.agents/rules-index.md`, both in the Where column of the `merge:check+review` row, and writes no `scripts/` directory. The #618 change left this out of scope because it is not a task target.

## What Changes

1. `internal/bootstrap/templates.go`: `agentsMergeCheckRow` and `indexMergeCheckRow` cite `ateam review gate` in place of `scripts/merge-check.sh` (D1). The aip swap (`reviewrecord.go`) replaces these rows whole, so it needs no change.
2. A test that runs `InitRepo` and fails on any `scripts/<path>` in the written files other than `scripts/gate-files.sh` (D2), and a scenario on *Doctor checks the verify target*.

## Scope & Non-Goals

- **In-bounds:** the files above, this change's spec delta.
- **Non-goals:** this repository's own `AGENTS.md` and rules-index rows (they cite the script this repository has); the generated `scripts/gate-files.sh` wording (D2); shipping any script from `ateam init`.

## Definition of Done

- The test fails on today's templates and passes after; a mutation restoring `scripts/merge-check.sh` in one row shows `detection`.
- `task verify` and `ateam doctor --check` green; change archived per the Close rule.
