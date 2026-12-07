# Design: cli-help-468

Drafted by claude (opus, medium) with the `design` skill, as the developer run for #468.

## Context

Opened at `59afa83` in this session; help behaviour reproduced with a fresh build.

- `cmd/ateam/main.go:686`: `_ = fs.Bool("check", …)`; `:781-784` returns 1 whenever `passed` is false, so `doctor` and `doctor --check` exit alike.
- Callers of doctor: `.github/workflows/ci.yml:60` and `.gitea/workflows/ci.yml:60` run `doctor --check`; `.agents/skills/preflight/SKILL.md:17` names `--check`; `Taskfile.yml:30` (`task doctor`, not in `verify`) runs plain `doctor`. Docs: `AGENTS.md:73` and `openspec/specs/harness/spec.md:16` say doctor "fails `--check`"; `docs/adoption.md:33` says the same for hook latency and the verify target.
- `cmd/ateam/main.go:32-35` handles top-level help only; `:83-97` usage omits `version`, the `review` subcommands, `hook --agent`, and `next`, `queue-check`, `read-handoff`, `prune`, `writer` on the `state` line. `:174-194` `stateUsage` omits `sync --forge` (`:472`).
- Flag sets in `cmd/ateam/main.go` (13) and `review.go` (5), `reviewlaunch.go` (2) return 1 or 2 on any parse error, `flag.ErrHelp` included (e.g. `:107`, `:474`, `:689`, `:802`, `:849`).
- `cmd/ateam/main.go:53-54`: `mcp` ignores its arguments and serves. `:611-633`: `task` passes `--help` to `taskrunner.Run` as a target.
- `cmd/ateam/review.go:22-56`: `review` with no args prints usage (exit 2); `--help` falls to `unknown review command` (exit 1).
- `internal/review/gatecmd/gatecmd.go:27-75`: resolves the forge (`:44`) before reading args; `--awaiting` only as `args[0]` (`:65`); `args[1:]` after the number ignored (`:70-72`). Callers: `.github/workflows/merge-check.yml:67` and `.gitea/workflows/merge-check.yml:64` (`review gate --awaiting "$PR_NUMBER"`), `scripts/merge-check.sh:11` (`review gate "$@"`). `merge-check.yml` builds the base branch's binary (`gatecmd.go:32-35`).
- `internal/mutate/mutate.go:74-75`: flag output goes to `io.Discard`, so `--help` prints only `flag: help requested` (exit 2).
- Already gone: `ateam bench` (#565, `cmd/ateam/main_test.go:62`), `state herdr open-pane` (#537, `git log -S open-pane`).

## Goals / Non-Goals

Goals: one doctor exit rule that matches the docs; help that prints and exits 0 with no side effect on every subcommand; `review gate` arguments read the same in any order. Non-goals: a CLI framework, new doctor checks, the `Taskfile.yml` doctor target.

## Decisions

### D1. Doctor exit status

- **(a) Recommended:** plain `doctor` prints the report and exits 0; `--check` exits 1 on a violation. Cost: one line. Blast radius: none in this repository (every gate passes `--check`). Forecloses nothing; `passed` and `violations` stay in the JSON.
- **(b)** Both exit 1; document `--check` as accepted and redundant. Cost: docs and help only. Forecloses an advisory doctor run, and leaves a flag that does nothing.
- Adopter seam: a repository whose script runs plain `ateam doctor` as a gate stops failing on violations; it must add `--check`. Doing nothing leaves the report printed but the exit 0. Release notes name it.

### D2. Help on every subcommand

- **(a) Recommended:** `-h`, `--help`, `help` as the first argument of every command and subcommand print usage and exit 0 before any state read, forge call, task run or server start; every flag set returns 0 on `flag.ErrHelp`. One small helper in `cmd/ateam` (`parseFlags`) replaces the repeated parse-and-return, so the rule lives in one place. Cost: about 20 call sites, mechanical. Blast radius: exit codes on `--help` only.
- **(b)** Fix only the issue's named commands (`review`, `review gate`, `task`, `mcp`, `mutate`). Cheaper, but `hook`, `doctor`, `init`, `serve`, `test-spec` and `state sync` keep exiting 1 or 2 after printing help, the same defect.
- Adopter seam: none; no script reasonably depends on `--help` failing.

### D3. `review gate` arguments (gate file)

- **(a) Recommended:** parse with a flag set (`--awaiting` anywhere, `--help`), allow at most one positional pull request number, exit 2 with usage otherwise; all before the forge lookup. Cost: ~15 lines in `gatecmd.go`. Blast radius: the merge check. Its CI call passes one flag and one number, which (a) reads as today; this PR's own `Merge check` runs the base binary, so the new parser is first exercised by the next PR.
- **(b)** Help only; leave `--awaiting` position-bound and trailing arguments ignored. Smaller gate diff, but a mistyped `task merge:check -- 12 13` keeps silently checking #12.
- Adopter seam: an adopter calling `review gate` with extra arguments starts getting exit 2; the gate's own documented calls are unaffected.

## Risks / Trade-offs

- D3 changes the merge check's parser: a mistake there could misjudge a PR. Mitigated by tests on each argument shape and by the base-binary rule above.
- D1 is a quiet behaviour change for adopters using plain doctor as a gate.

## Migration Plan

Ship in one release; the adoption guide's doctor row and the release notes state D1.

## Open Questions

- D1, D2, D3: owner ruling needed; recommended (a) for each, accepted by approving the proposal.
