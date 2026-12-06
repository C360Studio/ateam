# Proposal: remove-bench-565
Approved-by: Coby Leuschke (2026-12-06) sha256:1c758f50a330

## Track

`design`: it removes two spec capabilities (`benchmark-experiments`, `benchmark-reports`) and modifies `harness`, removes the exported `ateam bench` command and the board's `/api/benchmarks`, changes the Definition of Done text `ateam init` writes for adopters, and edits a gate file (`Taskfile.yml`, a gate file since #607). See `design.md`.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **`ateam bench` is deleted outright** (D1). After upgrading, a repository whose Taskfile still runs `ateam bench --selftest` fails with "unknown command" until that step is removed; the release notes say so. The other options keep a stub for one release that either fails with a pointer to the notes or passes silently.
- **Both benchmark spec capabilities go, not only the experiments one** (D2). The report-export capability describes only `ateam bench export`, so it has nothing left to govern. The other option leaves a spec with no code behind it.
- **ATeam stops calling itself a lab** (D3). `AGENTS.md`, the README, the adoption guide, the protocol and the text `ateam init` writes call it an opinionated, Go-first harness, and say that use across the repositories that adopt it is the evidence for what works. The other option keeps the word "lab" and drops only the measuring claim.
- **The shortcut scanner keeps skipping folders named `benchmarks`** (D4). An adopter's own `benchmarks/` folder stays unscanned, as today. The other option scans it, which can surface new shortcut lines in adopting repositories on upgrade.
- **Because `Taskfile.yml` is a gate file, you approve the final head last** (gate-file rule, not a choice): after the approving review and the archive commit, the developer asks for `gate-change-approved: <sha>` in its own session.

## Why

Owner decision 2026-12-02 on #565. `ateam bench --selftest` is a Definition of Done gate in every adopting repository yet checks only ateam's own fixtures; v0.6.0 authorized no live runs (#95, #28, #59, #16 closed as not planned). `internal/bench` is about 15,700 lines, roughly a quarter of the repository's Go.

## What Changes

1. Delete `internal/bench`, `benchmarks/`, `cmd/ateam/bench.go` and its test, the `bench` subcommand and help line, `task bench:selftest`, `task bench:report-check` and the `verify` step.
2. Delete `/api/benchmarks`, the dashboard `benchmarks` field and the board's self-test panel and types.
3. Rewrite identity and Definition of Done text in this repository's instructions and docs and in `internal/bootstrap` templates; drop one rule row from `AGENTS.md` and `.agents/rules-index.md` (and their templates) and `internal/bench` from the mutation-check row.
4. `ateam init` stops appending `benchmarks/runs/` to `.gitignore`; existing lines stay.
5. Spec deltas: remove both benchmark capabilities; replace the `harness` positioning Requirement with one that drops the lab and benchmark wording.

## Scope & Non-Goals

- **In-bounds:** the files `design.md` § Context lists.
- **Non-goals:** `internal/mutate` and `task mutate:check`; archived OpenSpec changes; ADR 0002's historical note; the board's seed data and tests that use "benchmark" as sample text; the token-accounting follow-up (#273, #326, #327); `.github/` and `.gitea/` workflows (CI calls only `task verify`).

## Definition of Done

- `go build ./...` has no `internal/bench` import; `ateam bench` exits 1 as an unknown command; `task --list` shows no `bench:` task.
- `ateam init` into an empty directory writes no `ateam bench` text and no `benchmarks/runs/` line, shown by a bootstrap test, with a mutation restoring the line giving `detection`.
- `task verify` and `ateam doctor --check` green; release-note text for adopters in the PR body; the last commit carrying the usage parsers named in #565's closing comment; the owner's gate approval; change archived per the Close rule.
