# Tasks: cli-help-468

## 1. Approval

- [ ] 1.1 Owner approves the proposal and design.
  Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 D1: read `--check` and exit 1 only with it (premise: `cmd/ateam/main.go:686`, `:781-784`). Accept: in a temp repo with no `Taskfile.yml` (a verify-target violation), `doctor` exits 0 with `"passed": false` and `doctor --check` exits 1; mutation ignoring the flag gives `detection`.
- [ ] 2.2 D2: `parseFlags` helper returning 0 on `flag.ErrHelp`, used by every flag set in `cmd/ateam` (premise: the parse sites listed in design Context); `-h|--help|help` first-argument handling for `review` (`review.go:22`), each review subcommand, `task` (`main.go:611`), `mcp` (`main.go:53`), `version`; `mutate` prints its flags (`internal/mutate/mutate.go:75`). Accept: table test over every command and subcommand asserting exit 0 and usage text, with `task --help` running no target and `mcp --help` not serving; mutation dropping the `ErrHelp` branch gives `detection`.
- [ ] 2.3 D3: flag-set parsing in `gatecmd.Run` before the forge lookup (premise: `internal/review/gatecmd/gatecmd.go:44`, `:65-72`). Accept: `--awaiting 7` and `7 --awaiting` both set awaiting with PR 7; `7 8` and `--bogus` exit 2 with usage and no forge call; `--help` exits 0; mutation reverting to first-argument-only gives `detection`.
- [ ] 2.4 Usage text: top-level lists `version [--json]`, each `review` subcommand, `hook --agent`, and every `state` subcommand; `stateUsage` lists `sync [--forge github|gitea]` (premise: `main.go:83-97`, `:174-194`). Accept: test that every `case` in `run` and `runState` appears in its usage.
- [ ] 2.5 `docs/adoption.md:33` doctor row and spec delta; `task verify` and `ateam doctor --check` green; evidence recorded here.

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit, then ask the owner's gate-file approval and arm auto-merge on the coordinator's message.
