# Design: herdr-cli-host-558

## Context

Opened in this run at `24ea536`, plus herdr v0.9.5's source (`gh api repos/herdrdev/herdr/tarball/v0.9.5`, commit `7573e82`) and its release metadata:

- `cmd/ateam/reviewlaunch.go:59-79` `detectHost`: `ATEAM_HOST`, `T3CODE_THREAD_ID`, `HC_TERMINAL_ID` → `herdr` (`:65`, `return_to` `:76`), `ENJOY_MCP_ENDPOINT`, else `cli`. `:288` refuses an untrusted codex reviewer only for `host == "herdr"`. `:535` notify takes the reviewer's own session from the same function. `loadHostManifest` (`:85`) maps host `h` to `.agents/hosts/h.toml`; `hostName` (`:53`) allows hyphens.
- `.agents/hosts/herdr.toml`: the hc launch (#537). `git show 24ea536^:.agents/hosts/herdr.toml`: the 0.9.5 manifest #551 replaced: `herdr pane split --pane {return_to} --direction right --no-focus --env ATEAM_ROLE=review`, `herdr agent start review-pr-{pr} --kind {agent} --pane <new pane id> -- <flags>`, `herdr agent prompt <new pane id> '<prompt> … --from <new pane id> …'`; notify `["herdr","agent","prompt","{return_to}"]`.
- herdr 0.9.5 source: usage lines `src/cli/pane.rs:725` (`pane split … --env KEY=VALUE … --no-focus`), `src/cli/agent.rs:291` (`agent start <name> --kind KIND --pane ID [-- <agent-args...>]`, no prompt argument), `:780` (`agent prompt <target> <text>`). `src/pane.rs:118-135` strips outer `TMUX*`, `ZELLIJ*`, `WEZTERM_PANE`, `KITTY_WINDOW_ID` and others from a new pane but not `HC_*`; `:184-219` sets `HERDR_ENV=1` and `HERDR_PANE_ID`/`HERDR_WORKSPACE_ID`/`HERDR_TAB_ID`. So a herdr pane inside an hc terminal carries both `HERDR_PANE_ID` and the outer `HC_TERMINAL_ID`.
- `internal/state/state.go:628-630` lease field `hc_terminal_id`; caller checks `:748`, `:772` and `internal/state/writerstatus.go:104` via `isCallerHcTerminal` (`:779`); written at `:1524`; pickup prints `(hc terminal <id>)` at `:3211`. Pre-#551 (`git show 24ea536 -- internal/state/state.go`) the same sites used `herdr_pane_id` under `HERDR_ENV=1`.
- `ResolveEnvSessionID` (`internal/state`) reads `ATEAM_SESSION_ID`, `CLAUDE_SESSION_ID`, `CLAUDE_CODE_SESSION_ID`, `CODEX_SESSION_ID`, `GEMINI_SESSION_ID`, `ANTIGRAVITY_CONVERSATION_ID`; without one, ownership falls to terminal id, then PID.
- Docs naming only the app: `docs/adoption.md:116` (dependency row: "herdr 0.9.5 … is not supported"), `:263-265` (herdr section), `:296` (host table), `:306` (manifest paragraph); `.agents/skills/pickup/SKILL.md:27`; `.agents/skills/coordinate/SKILL.md:18` = `internal/bootstrap/templates.go:413`; `.agents/skills/review-pr/SKILL.md:35` = `templates.go:606` ("herdr's launch prompt names your terminal as `--from`"); `docs/hook-flow.md:51`.
- Specs: `harness` *Host launch manifest* (`:1035`, scenario *Detection order*: "`HERDR_ENV=1` alone selects `cli`"), *Optional herdr app terminal identity in the writer lease* (`:1661`, "SHALL ignore `HERDR_ENV`, `HERDR_PANE_ID`"), *Handoff releases only the caller's writer lease* (`:919`); `model-review` *Reviewer notify commands name the host* (`:498`), *Codex reviewer launch under herdr* (`:524`).
- Release: v0.9.5, 2026-10-14. `herdr.dev/latest.json` lists a `sha256` per asset, `herdr.dev/install.sh` (150 lines, read in full; sha256 `bf83668c…`) verifies the download against it and installs to `~/.local/bin`. GitHub's asset digests agree: `herdr-macos-x86_64` `5fb0a908ec7f6745e3e245738b06bfad56c46391c391ab3c0955fbead01f1369`, `herdr-macos-aarch64` `fb77c2232a05a8035421382c894392f4174e4e38a18e48af3dd0290157c3a7e2`. So the issue's "herdr publishes no checksums" is not right: it publishes them, but no signature. This Mac is `arm64`, and `herdr` is not installed. `hc` 0.1.23 is.

## Goals / Non-Goals

**Goals:** inside a herdr 0.9.5 pane, `ateam review request` detects the host, launches a reviewer that notifies back, and the lease names the pane; the app host is unchanged.

**Non-goals:** the 0.9.5 plugin, `herdr_workspace_id`, `herdr worktree create` claim text, agy under the CLI, #541's coordinator recipes, any edit to `.agents/hosts/herdr.toml`.

## Decisions

**D1. Host name and detection.** (a) *Recommended:* new host `herdr-cli` (`.agents/hosts/herdr-cli.toml`), selected when `HERDR_ENV == "1"` and `HERDR_PANE_ID` is non-empty, checked after `T3CODE_THREAD_ID` and **before** `HC_TERMINAL_ID`; `return_to` is `HERDR_PANE_ID`. Reason: herdr keeps the outer `HC_TERMINAL_ID` in its panes (`src/pane.rs:118-135`), so with both set the agent sits in the herdr pane, and `hc send` to the outer terminal would type into herdr's TUI. Requiring the pane id keeps herdr's plugin processes and pane-less launches (`OmitPane`, `src/pane.rs:216`) on `cli`. Cost ~6 lines + test rows. (b) The app wins when both are set (the issue's default): misroutes notify for a herdr pane inside an hc terminal, the only nesting the source shows. (c) One `herdr` host with a manifest that branches by version: manifests cannot branch, so this needs new placeholders and code. *Adopter seam:* nothing to set in a pane; `ATEAM_HOST` still overrides. If hc's daemon was first started inside a herdr pane, its terminals may inherit `HERDR_*` (unverified); `ATEAM_HOST=herdr` fixes that.

**D2. CLI launch manifest.** (a) *Recommended:* `herdr-cli.toml` = the pre-#551 `herdr.toml` body unchanged (three calls: `pane split --env ATEAM_ROLE=review`, `agent start`, `agent prompt` naming `--from <new pane id>`; codex `-a never -s workspace-write` with network and the shared `--add-dir`s, no `--no-daemon`, which is an hc flag; gemini `-m M` with the CLI-default-effort caveat), with a header naming it the CLI's host. Cost: one file plus test rows. (b) An hc-style one-call launch: `agent start` takes no prompt (`src/cli/agent.rs:291`), so no such form exists. *Adopter seam:* copy `herdr-cli.toml`; without it the launch is printed.

**D3. Writer-lease pane identity.** (a) *Recommended:* add `HerdrPaneID string \`json:"herdr_pane_id,omitempty"\`` beside `hc_terminal_id`, set only when `HERDR_ENV == "1"`, matched in the three caller checks, printed `(herdr pane <id>)`; when both ids are set, pickup names the pane (innermost, as D1). Cost ~12 lines. Without it a codex shell's CLI or MCP handoff, which has no session id, falls back to the short-lived PID, and the different-writer warning cannot say which pane to check. (b) Skip it: smaller, but loses both. (c) Also restore `herdr_workspace_id`: display only; #537 dropped its app equivalent. *Adopter seam:* `ateam state writer --json` gains an optional `herdr_pane_id`.

**D4. Codex trust refusal.** (a) *Recommended:* refuse an untrusted codex reviewer under `herdr` or `herdr-cli` (`reviewlaunch.go:288`): #515 found the lost prompt under herdr 0.9.5. (b) App only: reopens #515 on the CLI.

**D5. Live check and install.** (a) *Recommended:* only on the owner's yes in the developer session, download `herdr-macos-aarch64` v0.9.5 from the GitHub release into a scratch directory, check its sha256 against both `latest.json` and GitHub's digest, put it on `PATH` only for the test shell, and smoke-run inside a herdr pane: `ateam review request --dry-run` (host `herdr-cli`, `return_to`), the three launch calls with a claude reviewer, and `ateam review notify` reaching the requesting pane. Intel is checked by digest only. Remove the binary afterwards. (b) `install.sh`: verifies the same digest but writes to `~/.local/bin` beside `hc`. (c) No live run: rests on the source reading above. *Adopter seam (docs):* verify with `shasum -a 256 herdr-macos-x86_64` against `latest.json`'s `sha256."macos-x86_64"` or `gh release view v0.9.5 -R herdrdev/herdr --json assets`; both come from the publisher, so they prove the transfer, not who built the binary.

## Risks / Trade-offs

- Not run on Intel; the launch text was never run end to end under 0.9.5 before #551 either (adoption.md then: "not been run live (#299)").
- PR #559 edits `herdr.toml` and `model-review` *Reviewer notify commands name the host*; textual conflicts only.

## Migration Plan

One PR. Adopters on Intel Macs copy `.agents/hosts/herdr-cli.toml`; no state migrates; old leases decode unchanged.

## Open Questions

None beyond D1–D5; each needs the owner's ruling through the proposal approval and carries a recommended option.
