# Tasks: gate-branch-msg-635

## 1. Approval

- [x] 1.1 Owner approves the proposal: "Approve #635 proposal at sha256:09e62a9e1309", relayed verbatim by the coordinator (t6s) on 2026-12-07; D1 option (a).

## 2. Implementation

- [ ] 2.1 D1 (`design.md` D1 (a)): `requires` takes the branch and prints it in the no-rule and strict=false lines (premise: `internal/review/gate_github.go:227`, `:253` hard-code `main`). Accept: on GitHub with default branch `trunk`, a no-rule case prints `no rule in force on trunk requires` and a strict=false case prints `a head behind trunk could merge`, neither prints `on main`/`behind main`; mutation restoring `main` gives `detection`.
- [ ] 2.2 D1 (a): `giteaProtection` takes the branch and prints it in the no-rule, unverified-warning and strict=false lines (premise: `internal/review/gate_gitea.go:216`, `:221`, `:224`). Accept: the same two cases on Gitea, plus an unreadable-protection case on `trunk` naming `behind trunk`; mutation restoring `main` gives `detection`.
- [ ] 2.3 Spec delta; `task verify` and `ateam doctor --check` green; evidence recorded here. Generated checks: not needed (a string parameter threaded through, no grammar, law or history). Gate files changed: `internal/review/gate_github.go`, `internal/review/gate_gitea.go`, `internal/review/gate_test.go`.

## 3. Close

- [ ] 3.1 After the approving review record: apply the spec delta to `openspec/specs/harness/spec.md`, archive this change in a document-only commit, then ask the owner for `Gate files` approval at the live head, and arm auto-merge when the coordinator says so.
