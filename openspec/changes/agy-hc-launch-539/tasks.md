# Tasks: agy-hc-launch-539

## 1. Approval

- [ ] 1.1 Owner (or, under `hold_my_beer`, a judge) approves the proposal and design.
  Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 D1 `launchBlockers` (`cmd/ateam/reviewlaunch.go:279-293`): refuse provider `gemini` under host `herdr` with the design's text. Accept: a table test like `TestReviewRequestCodexHookTrust` (`reviewlaunch_test.go:1036-1086`): herdr + `--reviewer gemini:gemini-4-carbon:high` → exit 2, no output, no command, stderr names `codex --reviewer` and `ATEAM_HOST=cli`; herdr + a policy whose first eligible run is gemini, no `--reviewer` → exit 2; `--dry-run` → exit 0 with the warning; herdr + codex trusted or claude → exit 0, no warning; host `fake` + gemini → exit 0. `task mutate:check` `detection` with the provider test changed to `codex`, and with the host test dropped.
- [ ] 2.2 D2 `.agents/hosts/herdr.toml:17-26` (gate file): delete `, gemini -m M (no CLI effort flag)` and the `(except when provider is gemini, …)` exception; the comment says gemini reviewers are refused (#539). Accept: `shipped-herdr-gemini` (`reviewlaunch_test.go:145-164`) becomes a check that the tool names no `gemini -m` and no `CLI default effort`; `TestShippedHerdrManifestCodexFlags` (`:1089-1117`) cuts the codex clause at its closing `>` and still counts one `-a never`; the shipped-manifest checks (`:132-143`) pass.
- [ ] 2.3 D3 docs: `docs/adoption.md:265` (interactive agy under hc: sandbox denials, the turn-0 waiting status from the trust dialog or first approval, `hc read`), `:306` (gemini reviewers refused under herdr, the way out). Accept: text matches the code and manifest.
- [ ] 2.4 Spec delta (`specs/model-review/spec.md`): ADDED *Gemini reviewer refused under herdr*; the new tests cite it. `task spec:check`, `task test:spec`.
- [ ] 2.5 `task verify`, `ateam doctor --check`, `ateam bench --selftest`; `scripts/gate-files.sh <pr>` output quoted in the handoff.

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit, hand off `holding`; on the coordinator's message merge `main`, then ask for the owner's `gate-change-approved` at the live head, and arm auto-merge when the coordinator says so. When removing the worktree, also remove its entry from `~/.gemini/antigravity-cli/settings.json` `trustedWorkspaces` (added by the D3 spike) and say so in the closing handoff.
