# Tasks: gate-branch-msg-635

## 1. Approval

- [x] 1.1 Owner approves the proposal: "Approve #635 proposal at sha256:09e62a9e1309", relayed verbatim by the coordinator (t6s) on 2026-12-07; D1 option (a).

## 2. Implementation

- [x] 2.1 D1 (`design.md` D1 (a)): `requires` takes the branch and prints it in the no-rule and strict=false lines (premise: `internal/review/gate_github.go:227`, `:253` hard-code `main`). Accept: on GitHub with default branch `trunk`, a no-rule case prints `no rule in force on trunk requires` and a strict=false case prints `a head behind trunk could merge`, neither prints `on main`/`behind main`; mutation restoring `main` gives `detection`.
- [x] 2.2 D1 (a): `giteaProtection` takes the branch and prints it in the no-rule, unverified-warning and strict=false lines (premise: `internal/review/gate_gitea.go:216`, `:221`, `:224`). Accept: the same two cases on Gitea, plus an unreadable-protection case on `trunk` naming `behind trunk`; mutation restoring `main` gives `detection`.
- [x] 2.3 Spec delta; `task verify` and `ateam doctor --check` green; evidence recorded here. Generated checks: not needed (a string parameter threaded through, no grammar, law or history). Gate files changed: `internal/review/gate_github.go`, `internal/review/gate_gitea.go`, `internal/review/gate_test.go`.
  Evidence at `168ce51`: `task verify` exit 0 (after `npm ci` in `ui/`); `ateam doctor --check` exit 0 (warnings only: hook binary build and shared read/write token). Tests: three `TestGateGitea` cases on default branch `trunk` (check not required; up-to-date setting off; Gitea branch protection unreadable), each asserting the exact line with `trunk` in place of `main`, so a line still saying `main` fails. Mutations (`task mutate:check`, overlay), each restoring one hard-coded `main`, all `detection`: GitHub no-rule line, GitHub strict=false line, Gitea no-rule line, Gitea unverified warning, Gitea strict=false line. Generated checks: not used (one string threaded through, no grammar, law or history). The spec delta is applied to `openspec/specs/harness/spec.md` at archive (task 3.1).

## 3. Close

- [x] 3.1 After the approving review record: apply the spec delta to `openspec/specs/harness/spec.md`, archive this change in a document-only commit, then ask the owner for `Gate files` approval at the live head, and arm auto-merge when the coordinator says so. Approving record: codex (gpt-6-astra, medium) at `85da8a3`, APPROVE (PR #693 comment 7484574567); spec delta applied and change archived in this commit.
