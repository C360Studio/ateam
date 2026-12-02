# Tasks: codex-launch-update-567

## 1. Approval

- [ ] 1.1 Proposal and design approved.

## 2. Implementation

- [x] 2.1 D1 `.agents/hosts/herdr-cli.toml:27` (gate file): in the codex clause, after `-c model_reasoning_effort=E`, add `-c check_for_update_on_startup=false`; the header comment gains one line naming #567 and why the herdr app needs no flag. Accept: `TestShippedHerdrManifestCodexFlags` (`cmd/ateam/reviewlaunch_test.go:1135`) wants the flag in the `herdr-cli` codex clause, `strings.Count(tool, "check_for_update_on_startup") == 1` there and `0` in `herdr`; `task mutate:check` `detection` with the flag removed (cp + SHA-256, non-Go file).
  Done: flag and a four-line header note in `herdr-cli.toml`; test asserts it in the `herdr-cli` codex clause only (count 1 there, 0 in `herdr`). Mutation (cp + SHA-256 `46b18226…5c6e` restored): flag dropped from `herdr-cli.toml` fails `herdr-cli` at `reviewlaunch_test.go:1171,1175` → `detection`; flag added to `herdr.toml` fails `herdr` at the same lines → `detection`; baseline and after-run pass.
- [x] 2.2 Spec delta `specs/model-review/spec.md`: MODIFIED *Codex reviewer launch under herdr*. `task spec:check`, `task test:spec`.
- [x] 2.3 D3 live check per `design.md` D3 (a): scratch `CODEX_HOME` with a copy of the 0.172.0 release and a seeded `version.json`; control run without the flag shows the update screen, run with it does not; no keys sent; scratch processes killed and the folder removed; `~/.codex/packages/standalone/current` target and the installed binary's sha256 unchanged. Quote the pane lines in the PR. If the control shows no update screen, stop and hand off `question`.
  Done 2026-12-02 in hc terminals `codex567-ctl` and `codex567-fix` (copy of release `0.172.0-aarch64-apple-darwin`, sha256 `f30a9971…6bc6`, under a `mktemp -d` `CODEX_HOME`, `version.json` = `0.173.0`, now; herdr-cli's codex flags, no task argument, no `--no-daemon`). Control: `Update available · 0.172.0 → 0.173.0` / `› 1. Update now (runs \`sh -c '…install.sh…'\`)` / `2. Skip` / `3. Skip until next version` / `enter continue · esc skip`. Fix: no update screen; `Welcome to Codex` sign-in screen. No keys sent; both killed, no process named the scratch home, folder removed. Owner install before = after: `current` → `0.172.0-aarch64-apple-darwin`, binary sha256 `f30a99714dc984876864239ef60563949b1e21421a7c9180422f51fd39186bc6`, `~/.codex/version.json` sha256 OK, `codex --version` 0.172.0.
- [ ] 2.4 `task verify`, `ateam doctor --check`, `ateam bench --selftest`; `scripts/gate-files.sh <pr>` output quoted in the handoff.

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit, hand off `holding`; on the coordinator's message merge `main`, then ask for the owner's `gate-change-approved` at the live head, and arm auto-merge when the coordinator says so.
