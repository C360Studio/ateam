# Tasks: gate-file-list-607

## 1. Approval

- [ ] 1.1 Owner approves the proposal and design.
  Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 `scripts/gate-files.sh:24`: add `Taskfile\.yml` and `cmd/ateam/review\.go` (anchored, exact). Accept: `TestGateFilesCheck` (`internal/bootstrap/gatefiles_test.go:105`) cases for each without the label (exit 1, path printed) and for `Taskfile.yml.bak`-style near misses (exit 0); the Gitea twin `:347` one case.
- [ ] 2.2 Move `DetectForge`, `ParseGitRemote`, `sshRemoteRe` (`internal/state/forge.go:62-130`) and `ReadToken`, `WriteToken`, `firstEnv`, token env names (`internal/state/token.go:13-33`) to `internal/review/`; keep one-line wrappers in `internal/state`; `internal/review/gatecmd/gatecmd.go:106`, `:117` call `internal/review/` and its package comment `:5-6` says so. Accept: moved tests pass in `internal/review`; `go build ./...`; `grep -n 'state\.' internal/review/gatecmd/gatecmd.go` shows no forge-detection or token call.
- [ ] 2.3 Rule text: `AGENTS.md:91`, `.agents/rules-index.md:42`, protocol § 4 *Gate files* (`.agents/protocol.md:95`, reworded to name the paths in backticks); ADDED Requirement *One gate-file list* in `harness`; once PR #626 has merged, MODIFIED scenario *Gate-file changes wait for the owner* (`openspec/specs/harness/spec.md:517`, `:525`) to cite it. Accept: `task spec:check`, `ateam doctor --check` (AGENTS.md size and row parity) green.
- [ ] 2.4 Parity test in `internal/bootstrap/gatefiles_test.go`: the regex alternatives equal the backticked set in each copy of 2.3. Accept: removing one name from the script (`cp` + SHA-256) and from `AGENTS.md` each fails it: `detection` both.
- [ ] 2.5 `task verify`, `ateam doctor --check`, `ateam bench --selftest` green.

## 3. Close

- [ ] 3.1 Archive this change after the approving review record.
