# Tasks: usage-hold-808

## 1. Approval

- [x] 1.1 Owner approves `proposal.md`.

## 2. Implementation

- [x] 2.1 `internal/usage`: mark a host not installed, kept out of the JSON (premise `internal/usage/usage.go` `readAll` builds the three hosts; `codexSessionsDir` in `codex.go` and `claudeProjectsDir` in `transcripts.go` already resolve the two movable folders). A folder that cannot be checked, or an unknown home folder, counts as installed. Accept: a table over command, folder and reading for each service, with `CLAUDE_CONFIG_DIR` and `CODEX_HOME` set and unset; mutants dropping each sign are `detection`.
- [x] 2.2 `cmd/ateam/usage.go` `formatUsage` leaves those hosts out, and prints one line when all are out; help text (premise: it prints a line for every host). Accept: literal expected output for one out, an installed unknown host, and none installed with exit 0; `--json` lists all three and gains no field.
- [x] 2.3 `.agents/skills/coordinate/SKILL.md`: the usage check as a new Host Capacity step before *Hold and name*, the reviewer rule in step 3, the owner's override, the message-me-after-reset line and the owner message block (premise: Host Capacity has five steps, none reading usage; step 4 fixes four parts). Accept: `internal/bootstrap/coordinator_test.go` holds the shipped wording; its literals for the changed sentences are updated. Reviewer rule (judge ruling, PR #815 comment 7871948994): Preview the same review request with `--dry-run`. For `same-session`, use the provider and model from the retained reviewer's latest review record. For a fresh launch, check the selected fresh route. Check again before a separate `--fresh` fallback. If the service or applicable model group cannot be identified, do not hold for usage. The wording check covers a retained reviewer whose limit is spent while the fresh candidate has room (held), and the reverse (not held).
- [x] 2.4 `docs/daily-use.md` (step 6, section 7 and its diagram), `docs/hosts.md` and the README command row.
- [x] 2.5 `task verify` and `ateam doctor --check` green; real `ateam usage` output, mutation evidence and the generated-checks decision recorded here.
- [x] 2.6 Review round 1 (PR #815 comment 7872265089): a `--reviewer-session` request whose send fails launches a fresh reviewer in the same call (premise `cmd/ateam/reviewlaunch.go`, `rereview` returning `unreachable`), on a service nobody checked. The skill pins the kept run with the existing `--reviewer` on the real request, and checks the run named by any returned launch text before following it. The judged reviewer rule, the proposal and the spec delta are unchanged. Accept: the shipped wording test holds both sentences; a failed send with a different first fresh candidate starts, or returns text for, the kept run only, for a command and a tool launch; a send that arrives starts nothing.

### Evidence

- 1.1: judged, not owner-approved: codex (gpt-6.3-astra, medium) Yes at `sha256:a29b275ed3d6` under hold-my-beer, PR #815 comment 7871985788.
- 2.1 and 2.2: `TestNotInstalled`, `TestFormatUsage` and `TestUsageNoServiceInstalled`. Mutants (`ateam mutate`, overlay; claude, opus, medium), all `detection`: the reading, the command and the folder sign each dropped; a folder that cannot be checked, and an unknown home folder, read as not installed; the wrong Antigravity command; the mark never set; the mark put in the JSON; the line still printed; nothing printed when none is installed.
- 2.3: `TestInitShipsUsageHold` holds the shipped wording, with the reviewer rule word for word and both directions. It proves the text ships, not that a coordinator follows it.
- 2.5: every `task verify` step passes, run as parallel groups rather than through the one target, on a clean tree; `ateam doctor --check` passes. Real output is in the PR #815 description.
- 2.6: `TestReviewRequestPinnedRereview` and `TestInitShipsUsageHold`. Mutants, all `detection`: the fallback ignores `--reviewer`, for a command and for a tool launch; a delivered send goes on to a launch.
- Generated checks: not used. Three yes-or-no signs decide one answer with no law or history; the table names each sign alone and none, for every service.

## 3. Close

- [x] 3.1 After the approving review record, merge `main`, then archive this change in a document-only commit.
