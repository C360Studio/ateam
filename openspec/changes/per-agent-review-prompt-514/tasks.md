# Tasks: per-agent-review-prompt-514

## 1. Approval

- [ ] 1.1 Owner approves the proposal.
  Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 Build the prompt from the reviewer agent (premise: `cmd/ateam/reviewlaunch.go:206` hard-codes `/review-pr %d`; `chooseReviewer` at `:384` takes `--reviewer`, else `eligible[0]`; `{prompt}` expands at `:246`). Accept: codex `--reviewer` or codex first-eligible prints `prompt` `$review-pr <n>` and expands `{prompt}` to it; claude and gemini reviewers and an empty `eligible` give `/review-pr <n>`; `task mutate:check` detection with the codex branch removed.
- [ ] 2.2 `docs/adoption.md:294` names the per-agent prompt.
- [ ] 2.3 `task verify`, `ateam doctor --check`, `ateam bench --selftest`.

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit, hand off `holding`, and arm auto-merge when the coordinator says so.
