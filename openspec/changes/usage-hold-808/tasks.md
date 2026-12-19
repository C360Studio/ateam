# Tasks: usage-hold-808

## 1. Approval

- [ ] 1.1 Owner approves `proposal.md`. Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 `internal/usage`: mark a host not installed, kept out of the JSON (premise `internal/usage/usage.go` `readAll` builds the three hosts; `codexSessionsDir` in `codex.go` and `claudeProjectsDir` in `transcripts.go` already resolve the two movable folders). A folder that cannot be checked, or an unknown home folder, counts as installed. Accept: a table over command, folder and reading for each service, with `CLAUDE_CONFIG_DIR` and `CODEX_HOME` set and unset; mutants dropping each sign are `detection`.
- [ ] 2.2 `cmd/ateam/usage.go` `formatUsage` leaves those hosts out, and prints one line when all are out; help text (premise: it prints a line for every host). Accept: literal expected output for one out, an installed unknown host, and none installed with exit 0; `--json` lists all three and gains no field.
- [ ] 2.3 `.agents/skills/coordinate/SKILL.md`: the usage check as a new Host Capacity step before *Hold and name*, the `--dry-run` read in step 3, the owner's override, the message-me-after-reset line and the owner message block (premise: Host Capacity has five steps, none reading usage; step 4 fixes four parts). Accept: `internal/bootstrap/coordinator_test.go` holds the shipped wording; its literals for the changed sentences are updated.
- [ ] 2.4 `docs/daily-use.md` (step 6, section 7 and its diagram), `docs/hosts.md` and the README command row.
- [ ] 2.5 `task verify` and `ateam doctor --check` green; real `ateam usage` output, mutation evidence and the generated-checks decision recorded here.

## 3. Close

- [ ] 3.1 After the approving review record, merge `main`, then archive this change in a document-only commit.
