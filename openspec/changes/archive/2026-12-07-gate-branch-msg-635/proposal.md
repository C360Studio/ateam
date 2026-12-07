# Proposal: gate-branch-msg-635
Approved-by: Coby Leuschke (2026-12-07) sha256:09e62a9e1309

## Track

`design`: the change touches `internal/review/`, a gate file (protocol § 2 Clarify trigger). It changes failure text only; no verdict changes. See `design.md`.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **The merge check's rule lines name the branch it checked** (D1). In a repository whose default branch is not `main` (for example `trunk`), a `Merge check` that fails because no rule requires the check, or because the rule lets a head behind the branch merge, now says `trunk` where it says `main` today. On both GitHub and Gitea, and also in Gitea's warning that the up-to-date rule is unverified. Pass and fail stay exactly as they are; only the wording changes. The other option fixes only the four lines the issue lists and leaves the Gitea warning saying `main`.

## Why

#635, follow-up N1 from the review of #626: after #626 the gate reads the default branch's rules by name, but four failure lines still hard-code `main`, so an adopter on `trunk` is told to fix a branch they do not have.

## What Changes

1. `internal/review/gate_github.go`: `requires` takes the checked branch and prints it in its no-rule and strict=false lines.
2. `internal/review/gate_gitea.go`: `giteaProtection` takes the checked branch and prints it in its no-rule, strict=false and unverified-warning lines.
3. `internal/review/gate_test.go`: the `trunk` scenario gains a no-rule case and a strict=false case on both forges asserting `trunk` and no `main`.
4. The `harness` Requirement *Merge gate judges only the default branch* gains a scenario for the failure text.

## Scope & Non-Goals

- **In-bounds:** the three files above (all gate files) and this change's spec delta.
- **Non-goals:** any verdict, exit code or read; workflow `branches: [main]` filters; other lines that already print the branch.

## Definition of Done

- Both new test cases fail against today's code and pass after (`task mutate:check`, `detection`).
- `task verify` and `ateam doctor --check` green; `Gate files` approved by the owner last; change archived per the Close rule.
