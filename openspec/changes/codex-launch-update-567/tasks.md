# Tasks: codex-launch-update-567

## 1. Approval

- [ ] 1.1 Proposal and design approved.
  Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 D1 `.agents/hosts/herdr-cli.toml:27` (gate file): in the codex clause, after `-c model_reasoning_effort=E`, add `-c check_for_update_on_startup=false`; the header comment gains one line naming #567 and why the herdr app needs no flag. Accept: `TestShippedHerdrManifestCodexFlags` (`cmd/ateam/reviewlaunch_test.go:1135`) wants the flag in the `herdr-cli` codex clause, `strings.Count(tool, "check_for_update_on_startup") == 1` there and `0` in `herdr`; `task mutate:check` `detection` with the flag removed (cp + SHA-256, non-Go file).
- [ ] 2.2 Spec delta `specs/model-review/spec.md`: MODIFIED *Codex reviewer launch under herdr*. `task spec:check`, `task test:spec`.
- [ ] 2.3 D3 live check per `design.md` D3 (a): scratch `CODEX_HOME` with a copy of the 0.172.0 release and a seeded `version.json`; control run without the flag shows the update screen, run with it does not; no keys sent; scratch processes killed and the folder removed; `~/.codex/packages/standalone/current` target and the installed binary's sha256 unchanged. Quote the pane lines in the PR. If the control shows no update screen, stop and hand off `question`.
- [ ] 2.4 `task verify`, `ateam doctor --check`, `ateam bench --selftest`; `scripts/gate-files.sh <pr>` output quoted in the handoff.

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit, hand off `holding`; on the coordinator's message merge `main`, then ask for the owner's `gate-change-approved` at the live head, and arm auto-merge when the coordinator says so.
