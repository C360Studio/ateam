# Tasks: gate-files-coverage-466

## 1. Approval

- [x] 1.1 Owner approves the proposal and design.

## 2. Implementation

- [x] 2.1 Merge `main` after each of PR #500 (#455), PR #501 (#456), PR #502 (#457) and PR #503 (#467) lands, and rebuild `specs/harness/spec.md` from `main`'s two Requirements each time (premise: a MODIFIED delta copies the whole Requirement). Accept: `go test ./internal/review/... ./cmd/ateam/` green on each merge; the delta differs from `main` only by this change's edits.
- [x] 2.2 New package `internal/review/gatecmd` with `Run` (from `reviewGate`, `requiredChecks`, `gateForge`) and `Token` (from `reviewToken`); `cmd/ateam/review.go:30-31` dispatches to `gatecmd.Run`, `:352` calls `gatecmd.Token` (D1; premise: `cmd/ateam/review.go:156-246,448-478`, `internal/state` imports `internal/review`). Accept: `TestGateForgeSelection` and `TestRequiredChecks` move unchanged in behaviour and pass; `ateam review gate` output unchanged; a `gate-files.sh` case for `internal/review/gatecmd/gatecmd.go` fails without the label.
- [x] 2.3 `ATEAM_REQUIRED_CHECKS` adds `Gate files` (`.github/workflows/merge-check.yml:106`) and `Gate files / Gate files (pull_request)` (`.gitea/workflows/merge-check.yml:105`); `gatefiles_test.go:268-269` pins them (D2). Accept: `TestMergeCheckWorkflowPinned` and its sensitivity case pin the new values (`internal/bootstrap/mergecheck_test.go:1127-1128,1147,1169`); the gate's per-check rule is unchanged and `gate_test.go`'s "a listed check not required" case already fails a missing listed check on both forges; mutation of each pin `detection`.
- [x] 2.4 `.github/workflows/gate-files.yml:13` adds `edited`; `gatefiles_test.go:214` pins it and the twin pair at `:283-284` is dropped (D3). Accept: `TestGateFilesWorkflowTrigger` and `TestGiteaWorkflowsTwinGitHub` pass and fail on removing `edited`.
- [x] 2.5 `harness` spec delta (D4): the `Gate files` trigger list and retarget rerun, an AND that the CLI entry lives under `internal/review/`, the Gitea twin line, `.claude/skills/review-pr/` in the document-only clause once #503 lands, and the pinned `ATEAM_REQUIRED_CHECKS`. Accept: `task spec:check` strict ok with `node_modules/.bin/openspec`; each Requirement body under 500 characters.
- [x] 2.6 `task verify`, `ateam doctor --check`, `ateam bench --selftest`; mutation results recorded in the PR.

## 3. Close

- [ ] 3.1 After the approving review record: merge `main`, archive this change in a document-only commit, hand off `holding`, and arm auto-merge when the coordinator says so; ask the owner for `gate-change-approved` on the live head last.
