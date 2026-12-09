# Tasks: verify-fresh-checkout-757

## 1. Approval

- [x] 1.1 Owner approves the proposal.

## 2. Implementation

- [x] 2.1 Per the decision, add the fresh-checkout step to `.agents/skills/review-pr/SKILL.md` and `.agents/skills/preflight/SKILL.md` (premise: `Taskfile.yml` `verify` runs `test:spec` before any `ui:*` task and nothing in it installs dependencies). Accept: in a new worktree with no `ui/node_modules`, the documented step then `task verify` passes on the first run.
- [x] 2.2 `task verify` and `ateam doctor --check` green; evidence recorded here.
  Evidence at 2929681 (claude, opus, medium), in the new worktree `.worktrees/claude-verify-fresh-checkout` with no `ui/node_modules` (`ls` reported No such file): `npm ci --prefix ui` exit 0, then the first `task verify` exit 0 (every step through `ui:build` and the clean-tree check); `go run ./cmd/ateam doctor --check` exit 0 (one advisory: shared forge token). Generated checks: not needed, prose-only change with no parser, law or history.

## 3. Close

- [x] 3.1 After the approving review record, archive this change in a document-only commit.
