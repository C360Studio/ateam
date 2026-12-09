# Tasks: verify-fresh-checkout-757

## 1. Approval

- [ ] 1.1 Owner approves the proposal.
  Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 Per the decision, add the fresh-checkout step to `.agents/skills/review-pr/SKILL.md` and `.agents/skills/preflight/SKILL.md` (premise: `Taskfile.yml` `verify` runs `test:spec` before any `ui:*` task and nothing in it installs dependencies). Accept: in a new worktree with no `ui/node_modules`, the documented step then `task verify` passes on the first run.
- [ ] 2.2 `task verify` and `ateam doctor --check` green; evidence recorded here.

## 3. Close

- [ ] 3.1 After the approving review record, archive this change in a document-only commit.
