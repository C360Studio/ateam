# Tasks: review-prefix-clean-721

## 1. Approval

- [ ] 1.1 Owner approves the proposal and design.
  Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 D1: `review notify --host <host>`, precedence `--host` > `ATEAM_HOST` > detection, value checked against `hostName`; `notifyCommand` prints `<ateam> review notify --host <host>`; the `cli` stderr hint names `--host` (premises: `cmd/ateam/reviewlaunch.go:571-573`, `:580-640`, `:53`). Accept: table tests in `cmd/ateam/reviewlaunch_test.go` for flag-only, flag over env, env-only, invalid flag value (exit 2), and the expanded `{notify}` and re-review text; mutation dropping the flag precedence gives `detection`.
- [ ] 2.2 D2, D3: `review gate --required-checks <list>` and `--required-checks=<list>`; precedence flag > `ATEAM_REQUIRED_CHECKS`; empty, separator-only or missing value exits 2; `Usage` updated (premises: `internal/review/gatecmd/gatecmd.go:27`, `:37-53`, `:103`). Accept: `parseArgs` table tests with literal expected lists; mutation swapping precedence and one accepting an empty value each give `detection`. Generated checks: not needed; the grammar is one value flag beside the existing order-free arguments, and the table names each combination (flag before/after PR, with `--awaiting`, both forms, empty, missing).
- [ ] 2.3 Docs: `docs/hosts.md:55` and `:69` (notify form), `docs/adoption.md:256` (usage), `:261` (flag beside the variable), `:328` (`ateam_command` row). Accept: `task verify`.
- [ ] 2.4 Spec deltas applied and cited by the new tests; `task verify` and `ateam doctor --check` green; evidence recorded on the PR.

## 3. Close

- [ ] 3.1 After the approving review record: apply the spec deltas to `openspec/specs/`, archive this change in a document-only commit, then ask the owner for `gate-change-approved` at the live head, and arm auto-merge when the coordinator says so.
