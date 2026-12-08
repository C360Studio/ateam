# Tasks: gitea-required-needs-735

## 1. Approval

- [x] 1.1 Owner approved `proposal.md` and `design.md` at sha256:9e877f21fa1a (2026-12-08), recommended options.

## 2. Workflow and test

- [x] 2.1 Test first (premise `internal/bootstrap/mergecheck_test.go:921,1018-1094,1448-1541`): require each `requiredNeeds` entry read once as `<job>=${{ needs.<job>.result }}`, reject `needs.*`, add an empty-result set, and flip the sensitivity case at `:1089` so the `join` form is the violation. Accept: the current `ci.yml` fails the test naming the `join` read. Done: `needsFilter`, `labelledNeedRead` and an empty-result set; new sensitivity cases (needs.* read, unlabelled, read twice, a needed job unread, empty result accepted). At main's `ci.yml` both `TestCIWorkflowPinned` and `TestGiteaWorkflowsTwinGitHub` fail naming the `join` read and `verify=${{ needs.verify.result }} 0 times`.
- [x] 2.2 Both `ci.yml` per D1a (gate files; premise `.github/workflows/ci.yml:79-94`, `.gitea/workflows/ci.yml:81-96`). Accept: `TestCIWorkflowPinned`, `TestCIWorkflowPinnedSensitivity` and `TestGiteaWorkflowsTwinGitHub` pass. Done: both files read `RESULTS: verify=${{ needs.verify.result }}` and compare `${r#*=}`; the shared comment block names #735, so the twin swaps are unchanged. The three tests pass. Add `adoption=${{ needs.adoption.result }}` when #734 merges.
- [x] 2.3 Mutation evidence (`cp` + SHA-256 on `.github/workflows/ci.yml`, a non-Go file): drop the `verify` pair; restore `join(needs.*.result, ' ')`; make the loop accept an empty value. Each reported `detection`/`survivor`/`invalid`/`inconclusive`, restored and checksummed. Done: `.github/workflows/ci.yml` sha256 45ff9ae6…7440 before and after. M1 `RESULTS: success` → "reads verify=… 0 times" and "exits 0 for verify=failure" (`detection`); M2 `join(needs.*.result, ' ')` restored → "needs.* filter empty" (`detection`); M3 loop skips an empty value → "exits 0 for verify=" (`detection`).

## 3. Spec and evidence

- [ ] 3.1 Apply this change's delta to `openspec/specs/harness/spec.md:704,713` in the archive commit (repository practice, e.g. fea1555). Accept: `task spec:check` passes.
- [ ] 3.2 Gitea run per D2. Accept: `Required` succeeds with the stub job at `run: true` and does not with it at `run: false`, both `needed job results:` lines recorded with versions.
- [ ] 3.3 GitHub `Required` green at the PR head; `task verify` and `ateam doctor --check` green.

## 4. Close

- [ ] 4.1 Archive this change after the approving review record.
