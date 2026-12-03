# Tasks: merge-check-default-base-604

## 1. Approval

- [x] 1.1 Owner approves the proposal and design: approved in the developer session 2026-12-03 at sha256:b3e86e65bd50, recommended options D1-D3 (a).

## 2. Implementation

- [ ] 2.1 Filter both forges' `merge-check.yml` to the default branch (premise: `.github/workflows/merge-check.yml:10-11`, `.gitea/workflows/merge-check.yml:10-11` list no `branches:`). Accept: `mergeCheckWorkflowViolations` requires `branches: [main]`; a sensitivity case dropping it fails; mutation of the rule shows `detection`.
- [ ] 2.2 Same for both `gate-files.yml` under D2 (a) (premise: `.github/workflows/gate-files.yml:12-15`). Accept: `TestGateFilesWorkflowTrigger` (`internal/bootstrap/gatefiles_test.go:204`) requires it, and a sensitivity case removing it is reported.
- [ ] 2.3 Gate reads base and default branch from the pull request and fails a mismatch before `upToDate` (premise: `internal/review/gate.go:296`; `gate_github.go:258-283`, `gate_gitea.go:233-252` decode no `base`). Accept: a gate test on each forge with base `release` and default `main` fails naming both; mutation removing the comparison shows `detection`.
- [ ] 2.4 `upToDate` reads the default branch by name (premise: `gate_github.go:183`, `gate_gitea.go:138` hardcode `main`). Accept: a gate test with default `trunk` reads `rules/branches/trunk` (GitHub) and `/branches/trunk` (Gitea) and passes; the existing `main` fakes (`gate_test.go:204`, `:404`, `:689`) keep passing.
- [ ] 2.5 Spec delta applied; `task verify`, `ateam doctor --check`, `ateam bench --selftest` green; evidence recorded here.

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit, ask the owner for the gate approval last, then arm auto-merge when the coordinator says so.
