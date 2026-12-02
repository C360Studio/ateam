# Tasks: clean-merge-554

## 1. Approval

- [ ] 1.1 Owner approves the proposal and design. Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 D1 `internal/review/gate.go:885-889` (gate file): the merge's overlap loop fails only on a shared name that `gateIsDoc` calls code; update the doc comment at `:875`. Accept: `TestGateGitea` (`internal/review/gate_test.go:595`) gains "merge of main touching a PR spec file, then the archive" (GitHub exit 0, no content commit; Gitea unchanged) and "merge of main touching a shared contract" (`.agents/contracts/developer.md`, exit 1); "merge of main touching a changed file" (`:631`) still fails. `task mutate:check` reports `detection` with the condition removed.
- [ ] 2.2 D1 `internal/state/commitstatus.go:620` and the comment at `:572`: the same rule with `statusIsDoc`. Accept: `TestRecordStillCurrent` (`internal/state/commitstatus_test.go:170`) gains a git-built #554 case (merge of `main` changing a spec file, then a docs commit changing it) that wants `true`; "merge of main touching a PR file" still wants `false`. `task mutate:check` reports `detection`.
- [ ] 2.3 Spec delta `specs/harness/spec.md`: MODIFIED *Merge gate and CI workflow enforcement* (code files; new scenario *Archive after a clean main merge*) and *Informational commit statuses on the PR head* (code files). `docs/adoption.md:197`, `docs/daily-use.md:85`: "code files". Accept: `task spec:check`, `task test:spec`; new tests cite the scenario's requirement.
- [ ] 2.4 Run `task verify`, `ateam doctor --check` and `ateam bench --selftest`; quote the `scripts/gate-files.sh <pr>` output in the handoff.

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit and hand off `holding`. On the coordinator's message, merge `main`, ask for the owner's `gate-change-approved` at the live head, and arm auto-merge when the coordinator says so.
