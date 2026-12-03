# Tasks: merge-check-default-base-604

## 1. Approval

- [x] 1.1 Owner approves the proposal and design: approved in the developer session 2026-12-03 at sha256:b3e86e65bd50, recommended options D1-D3 (a).

## 2. Implementation

- [x] 2.1 Filter both forges' `merge-check.yml` to the default branch (premise: `.github/workflows/merge-check.yml:10-11`, `.gitea/workflows/merge-check.yml:10-11` list no `branches:`). Accept: `mergeCheckWorkflowViolations` requires `branches: [main]`; a sensitivity case dropping it fails; mutation of the rule shows `detection`.
- [x] 2.2 Same for both `gate-files.yml` under D2 (a) (premise: `.github/workflows/gate-files.yml:12-15`). Accept: `TestGateFilesWorkflowTrigger` (`internal/bootstrap/gatefiles_test.go:204`) requires it, and a sensitivity case removing it is reported.
- [x] 2.3 Gate reads base and default branch from the pull request and fails a mismatch before `upToDate` (premise: `internal/review/gate.go:296`; `gate_github.go:258-283`, `gate_gitea.go:233-252` decode no `base`). Accept: a gate test on each forge with base `release` and default `main` fails naming both; mutation removing the comparison shows `detection`.
- [x] 2.4 `upToDate` reads the default branch by name (premise: `gate_github.go:183`, `gate_gitea.go:138` hardcode `main`). Accept: a gate test with default `trunk` reads `rules/branches/trunk` (GitHub) and `/branches/trunk` (Gitea) and passes; the existing `main` fakes (`gate_test.go:204`, `:404`, `:689`) keep passing.
- [x] 2.5 Spec delta applied; `task verify`, `ateam doctor --check`, `ateam bench --selftest` green; evidence recorded here.
  Evidence at `b25edbc`: `task verify` exit 0; `ateam doctor --check` exit 0; `ateam bench --selftest` exit 0. Mutations (`ateam mutate`, overlay): `pull.Base != pull.Default` → `false` in `gate.go` → `detection` (TestGateGitea/base_is_not_the_default_branch, both forges); `rules/branches/` + branch → `main` in `gate_github.go` → `detection` and `/branches/` + branch → `/branches/main` in `gate_gitea.go` → `detection` (TestGateGitea/default_branch_not_named_main). Workflow files (cp + SHA-256, restored and checksums matched): dropping `branches: [main]` from `.github/workflows/merge-check.yml` fails TestMergeCheckWorkflowPinned and from `.gitea/workflows/gate-files.yml` fails TestGateFilesWorkflowTrigger → `detection`. Generated checks: not used; the base/default comparison is one equality on two strings, covered by the equal (main/main, trunk/trunk) and unequal (release/main) examples on both forges. The spec delta is applied to `openspec/specs/harness/spec.md` at archive (task 3.1).

## 3. Review round 1 (REQUEST CHANGES at 4f0042e)

- [x] 3.1 R1: malformed pull request base on both forge readers (premise: `gateBaseJSON.ok`, `internal/review/gate.go`, called from `gate_github.go` and `gate_gitea.go` `pullRequest`; every earlier fixture served a well-formed base). Accept: `TestGateBaseShape` covers base, ref, repo and default_branch omitted, null and empty, on GitHub and Gitea, in the full check and the awaiting probe, each exit 2 with the shape message; mutations `ok()` → `true` (panics: nil pointer dereference), ref-empty check dropped, default_branch-empty check dropped → `detection`.
- [x] 3.2 N1 filed as #635 (GitHub and Gitea up-to-date failure lines still say `main`).

## 4. Close

- [x] 4.1 After the approving review record: archive this change in a document-only commit, ask the owner for the gate approval last, then arm auto-merge when the coordinator says so.
