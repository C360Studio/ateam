# Tasks: codex-launch-update-567

## 1. Approval

- [ ] 1.1 Proposal and design approved.
  Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 D1 `.agents/hosts/herdr.toml:31` and `.agents/hosts/herdr-cli.toml:27` (gate files): in the codex clause, after `-c model_reasoning_effort=E`, add `-c check_for_update_on_startup=false`. Accept: `TestShippedHerdrManifestCodexFlags` (`cmd/ateam/reviewlaunch_test.go:1135`) wants it in both codex clauses and `strings.Count(tool, "check_for_update_on_startup") == 1` (not in the claude or gemini clause); `task mutate:check` `detection` with the flag removed from one manifest (cp + SHA-256, non-Go file).
- [ ] 2.2 Spec delta `specs/model-review/spec.md`: MODIFIED *Codex reviewer launch under herdr*, scenario *Shipped codex flags* names the update check off. `task spec:check`, `task test:spec`.
- [ ] 2.3 D3 live check: in a scratch hc terminal in this worktree, run codex 0.172.0 with the herdr app's codex flags and a one-line task; `hc read` shows the task answered and `codex --version` still prints 0.172.0. Quote the pane lines in the PR. If codex updates anyway, stop and hand off `question`.
- [ ] 2.4 `task verify`, `ateam doctor --check`, `ateam bench --selftest`; `scripts/gate-files.sh <pr>` output quoted in the handoff.

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit, hand off `holding`; on the coordinator's message merge `main`, then ask for the owner's `gate-change-approved` at the live head, and arm auto-merge when the coordinator says so.
