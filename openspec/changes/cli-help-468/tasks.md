# Tasks: cli-help-468

## 1. Approval

- [x] 1.1 Owner approves the proposal and design.

## 2. Implementation

- [x] 2.1 D1: read `--check` and exit 1 only with it (premise: `cmd/ateam/main.go:686`, `:781-784`). Accept: in a temp repo with no `Taskfile.yml` (a verify-target violation), `doctor` exits 0 with `"passed": false` and `doctor --check` exits 1; mutation ignoring the flag gives `detection`. Done: `doctorExit` (`cmd/ateam/main.go`); `TestDoctorExit` (literal table plus a temp dir without `Taskfile.yml`); mutation `if !passed` (flag ignored): `detection`.
- [x] 2.2 D2: `parseFlags` helper returning 0 on `flag.ErrHelp`, used by every flag set in `cmd/ateam` (premise: the parse sites listed in design Context); `-h|--help|help` first-argument handling for `review` (`review.go:22`), each review subcommand, `task` (`main.go:611`), `mcp` (`main.go:53`), `version`; `mutate` prints its flags (`internal/mutate/mutate.go:75`). Accept: table test over every command and subcommand asserting exit 0 and usage text, with `task --help` running no target and `mcp --help` not serving; mutation dropping the `ErrHelp` branch gives `detection`. Done: `isHelp`, `parseFlags`, `parseExit` in `cmd/ateam/main.go` at all 20 flag sets; `state` answers help for its flagless subcommands only (`stateFlagSubcommands`), so `state handoff -h` still lists its flags; `TestHelpExitsZeroWithNoEffect` (35 commands x `-h`/`--help`/`help`, exit 0, usage, empty directory, no `merge-check:` line), `TestHelpNamesFlags`, `TestParseArgsHelpListsFlags` (`internal/mutate`). Mutations: dropping the `ErrHelp` branch of `parseExit`: `detection`; widening the `state` intercept to flag subcommands: `detection`; dropping `PrintDefaults` in mutate: `detection` (a first run was `survivor`, since the usage line already named the asserted flags; the test now asserts `-runs`, `-timeout`, `-seed`).
- [x] 2.3 D3: flag-set parsing in `gatecmd.Run` before the forge lookup (premise: `internal/review/gatecmd/gatecmd.go:44`, `:65-72`). Accept: `--awaiting 7` and `7 --awaiting` both set awaiting with PR 7; `7 8` and `--bogus` exit 2 with usage and no forge call; `--help` exits 0; mutation reverting to first-argument-only gives `detection`. Done: `parseArgs` in `internal/review/gatecmd/gatecmd.go`; `TestParseArgs` (10 literal cases), `TestRunArgumentsBeforeForge`. Mutations: `--awaiting` only before the number: `detection`; trailing arguments ignored: `detection`. Generated checks: not used; the parser is a single pass over at most a few tokens with four outcomes per token, and the table covers each outcome in each position.
- [x] 2.4 Usage text: top-level lists `version [--json]`, each `review` subcommand, `hook --agent`, and every `state` subcommand; `stateUsage` lists `sync [--forge github|gitea]` (premise: `main.go:83-97`, `:174-194`). Accept: test that every `case` in `run` and `runState` appears in its usage. Done: `printUsage` and `stateUsage`; `TestUsageNamesEveryCommand` (literal lists).
- [x] 2.5 `docs/adoption.md:33` doctor row and spec delta; `task verify` and `ateam doctor --check` green; evidence recorded here. Done: `docs/adoption.md` doctor row. `task verify` exit 0 on a clean tree and `./bin/ateam doctor --check` exit 0 (no violations) at `afcc7fc`, and again after merging `main` at `5dfd979`.

## 2a. Review round 1 (REQUEST CHANGES, https://github.com/C360Studio/ateam/pull/686#issuecomment-7487268587)

- [x] 2.6 Help after the `task` selectors: `task list` and `task run` followed by `-h`, `--help` or `help` print usage and exit 0 before listing or running a target (premise: `cmd/ateam/main.go:661-680` checked only `args[0]`). Accept: `{"task","list"}` and `{"task","run"}` in the `TestHelpExitsZeroWithNoEffect` table; `TestTaskHelpRunsNoTarget` with a Taskfile whose `help` target touches a marker, plus activation showing `task run echo help` still runs `echo` with `help` forwarded. Done: mutation disabling the selector branch: `detection`.

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit, then ask the owner's gate-file approval and arm auto-merge on the coordinator's message.
