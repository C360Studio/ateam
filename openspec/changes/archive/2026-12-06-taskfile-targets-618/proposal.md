# Proposal: taskfile-targets-618
Approved-by:
Judged-by: codex (gpt-6-astra, medium) sha256:6ec97590446a

## Track

`quick`: it adds no Requirement (one scenario on the existing `harness` Requirement *Doctor checks the verify target*), touches one capability, adds no exported surface (no command, flag, file or setting: the `ateam` commands it names already exist), and touches no gate file, boot path or durability path (`internal/bootstrap/templates.go`, its tests, `README.md` and this repository's copies of the generated text).

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **D1. The generated instructions name the `ateam` command, not this repository's `task` alias** (recommended). An adopter who follows the Quick start gets text whose every command runs: `task spec:check` becomes `ateam state spec-check`, `task spec:queue` becomes `ateam state spec-queue`, `task test:spec` becomes `ateam test-spec`, `task mutate:check -- …` becomes `ateam mutate …`, `task merge:check -- <pr>` becomes `ateam review gate <pr>`, and the rules-index row citing `task test:unit` cites `task verify`. `task verify` stays, since doctor already requires it. The other options: doctor fails until the adopter defines all six targets (more setup for every adopter, for aliases they never asked for), or the README sample lists six targets (a longer Quick start that still drifts from the text).
- **D2. The Quick start sample `verify` target carries the three `ateam` lines** the Rust example already has (`ateam state spec-check`, `ateam test-spec`, `ateam doctor --check`) under the adopter's own check (recommended), so the generated `AGENTS.md` row saying what `task verify` runs is true for the sample. The other option leaves the sample at one placeholder line.
- **D3. This repository's own `AGENTS.md`, protocol, skills and contracts keep their `task` aliases** (recommended): this repository defines every target, and its Taskfile is a gate file. Only text a test requires to match the template changes with it.

## Why

#618, from the whole-repository review at `review/whole/2026-12-03-17fb68e` (reproduced): after `ateam init` plus the README's Taskfile, `ateam doctor --check` passes, yet the generated files name `task spec:check` (7 times), `task mutate:check` (6), `task spec:queue` (5), `task merge:check` (5), `task test:spec` (4) and `task test:unit` (1). The generated preflight skill's `task test:spec` fails with `unknown task target "test:spec"`, exit 1.

## What Changes

1. `internal/bootstrap/templates.go`: each of those 28 mentions names the `ateam` command (D1).
2. `README.md` Quick start: the sample `verify` target gains the three `ateam` lines (D2).
3. A test that runs `InitRepo` and fails on any `task <name>` in the written files other than `verify`, and on a README sample missing the three lines; a scenario on *Doctor checks the verify target*.

## Scope & Non-Goals

- **In-bounds:** the files above, their tests, any repository copy a parity test binds to a changed template, this change's spec delta.
- **Non-goals:** `Taskfile.yml` (a gate file); this repository's own `task` mentions (D3); shipping `scripts/merge-check.sh` to adopters; doctor checking any target besides `verify`.

## Definition of Done

- The test above fails on today's templates and passes after; a mutation restoring one `task test:spec` shows `detection`.
- `task verify` and `ateam doctor --check` green; change archived per the Close rule.
