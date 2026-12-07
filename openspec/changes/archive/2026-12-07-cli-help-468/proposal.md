# Proposal: cli-help-468
Approved-by: Coby Leuschke (2026-12-07) sha256:dab5b0179297

## Track

`design`: the change touches gate files (`cmd/ateam/review.go`, `internal/review/gatecmd/gatecmd.go`) and adds a `harness` Requirement. Design: `design.md`.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **Plain `ateam doctor` stops failing; only `ateam doctor --check` fails** (D1, recommended (a)). Today both exit 1 on any violation, so the `--check` flag does nothing while the help, `AGENTS.md` and the adoption guide say only `--check` fails. After the change, plain doctor prints the same report and exits 0, and `--check` exits 1 on a violation. CI and the preflight skill already pass `--check`, so no gate here changes. An adopting repository that runs plain `ateam doctor` as a gate stops failing until it adds `--check`. Option (b): keep both failing and document the flag as a no-op.
- **Asking any subcommand for help prints its usage and exits 0, doing nothing else** (D2, recommended (a)). `-h`, `--help` and `help` stop being read as a pull request number, a task name, or an unknown command, and stop exiting 1 or 2; `ateam review gate --help` stops calling the forge, `ateam task --help` stops running a task, and `ateam mcp --help` stops starting the server. Option (b): fix only the commands the issue names, leaving the other flag-parsing commands exiting 1 or 2 on `--help`.
- **The merge check's command rejects arguments it does not use** (D3, recommended (a)). `ateam review gate` accepts its probe flag before or after the pull request number and exits 2 with usage on a second number or an unknown flag, instead of reading the flag as a number or ignoring the rest. The CI workflows' one call reads the same either way. Option (b): leave its argument handling as it is and fix only its help.

## Why

#468, from the 2026-11-28 whole-repository review. Reproduced at `59afa83`: `doctor --check` is parsed into `_` (`cmd/ateam/main.go:686`); `ateam review --help` exits 1 with `unknown review command "--help"`; `review gate --help` contacts the forge and fails on `'--help' is not a positive integer`; `task --help` runs a task named `--help`; `mutate --help` exits 2 without listing flags; `hook`, `doctor`, `init`, `serve` and `state sync` exit 1 after printing their flags. The top-level usage omits `version`, the `review` subcommands, `hook --agent` and five `state` subcommands; `state --help` omits `sync --forge`.

## What Changes

1. `cmd/ateam/main.go`: doctor exit per D1; help handling per D2 for `hook`, `mcp`, `task`, `doctor`, `init`, `serve`, `mutate`, `test-spec`, `version` and the `state` subcommands; top-level and `state` usage list every subcommand and flag.
2. `cmd/ateam/review.go`, `cmd/ateam/reviewlaunch.go`: `review --help` and each review subcommand's help per D2.
3. `internal/review/gatecmd/gatecmd.go`: help before any forge call (D2) and argument checks (D3).
4. `internal/mutate/mutate.go`: `--help` lists the flags.
5. `docs/adoption.md` doctor row: plain doctor reports, `--check` fails.
6. Spec delta: one `harness` Requirement, *Command-line help and doctor exit status*.

## Scope & Non-Goals

- **In-bounds:** the files above and this change.
- **Non-goals:** `ateam bench` and `state herdr open-pane`, both already removed (#565, #537); changing what doctor checks; the `Taskfile.yml` `doctor` target (a gate file; it becomes advisory, as its description already says); a CLI framework.

## Definition of Done

- Tests with literal expected exit codes and output for each help path, doctor with and without `--check`, and each `review gate` argument case, each shown able to fail by `task mutate:check` (`detection`).
- `task verify` and `ateam doctor --check` green; owner's gate-file approval at the live head; change archived per the Close rule.
