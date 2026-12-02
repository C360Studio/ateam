# Design: codex-launch-update-567

## Context

Opened in this run at `e9b15dd`. The installed codex is a standalone 0.172.0 (`~/.local/bin/codex` → `~/.codex/packages/standalone/releases/0.172.0-aarch64-apple-darwin/bin/codex`). Its source is tag `rust-v0.172.0`, commit `fc3036d`, fetched with `gh api repos/openai/codex/tarball/rust-v0.172.0`; codex paths below are under `codex-rs/`.

- `.agents/hosts/herdr.toml:31`: `hc run --bg … <agent CLI …>` **with the task as the last argument**; codex clause `codex --no-daemon -m M -c model_reasoning_effort=E -a never -s workspace-write …`; then `hc read`.
- `.agents/hosts/herdr-cli.toml:27`: `herdr pane split`, `herdr agent start … --kind {agent} … -- <flags>` **with no task argument**, then `herdr agent prompt <pane> '<task>'`; codex clause without `--no-daemon`. This is #567's path (herdr 0.9.5 CLI, codex 0.172.0 → 0.173.0).
- `.agents/skills/coordinate/SKILL.md:18` (= `internal/bootstrap/templates.go:413`): under the app, developers and judges get their prompt "as the last argument"; under the CLI they "follow `herdr-cli.toml`'s three calls".
- `cmd/ateam/reviewlaunch_test.go:1135` `TestShippedHerdrManifestCodexFlags`: slices each manifest's codex clause and lists required substrings.
- `internal/bench/codex.go:37`: the benchmark runner passes `check_for_update_on_startup=false`.
- `openspec/specs/model-review/spec.md:525` *Codex reviewer launch under herdr*.
- codex `tui/src/lib.rs:1217-1235` (release builds): `skip_update_prompt` is true when `cli.prompt` is non-empty. Otherwise `run_update_prompt_if_needed` runs, and `RunUpdate` returns from the TUI with `update_action`, so codex exits to run the update. This runs before login (`:1336`), so a logged-out home still reaches it.
- codex `tui/src/update_prompt.rs:51-60,131,146-153`: the screen appears when `get_upgrade_version_for_popup` returns a version and an update action exists. It opens highlighted on `UpdateNow`. `Enter` selects the highlight, `1`/`2`/`3` pick an option outright, `j`/`k` move the highlight, and other keys are ignored. Typed task text is therefore consumed by the screen. A `1`, or `Enter` on the default, updates and exits; `2`, `3` or `Esc` continue with the task text lost.
- codex `tui/src/updates.rs:28,153`: both version lookups return `None` when `!config.check_for_update_on_startup`. `updates_cache.rs:10-20`: the cache is `<CODEX_HOME>/version.json` holding `latest_version`, `last_checked_at`, and `dismissed_version`. The background refresh runs only when the cache is older than 20 h.
- codex `tui/src/update_action.rs:29-60` with `install-context/src/lib.rs:291-335`: a binary under `<CODEX_HOME>/packages/standalone/releases/` is `Standalone`. Its update runs `sh -c 's=$(curl -fsSL https://chatgpt.com/codex/install.sh) && CODEX_NON_INTERACTIVE=1 eval "$s"'`.
- codex daemon: the TUI offers a daemon update only from its daemon menu (`tui/src/app/daemon_menu.rs:98,200`). The daemon's own `app-server-daemon/src/update_loop.rs` installs and restarts the daemon on a schedule, gated by `auto_update_enabled` in its `settings.json`. Neither sits on the startup path.

## Goals / Non-Goals

**Goals:** a codex launched through `herdr-cli.toml`, by `review request` or by the coordinator, receives the task herdr types in, even when a newer codex is out.

**Non-goals:** `herdr.toml`; detecting any agent that exited after the prompt; the daemon updater; Enjoy and T3 Code (their own app servers); #568.

## Decisions

**D1. Where the flag goes.** (a) *Recommended:* add `-c check_for_update_on_startup=false` to `herdr-cli.toml`'s codex clause only. The herdr app passes the task as an argument, which already skips the screen (`lib.rs:1217`). Cost: two argv words in one gate file, plus one test row. (b) Add it to both manifests as a guard against a future codex that stops skipping on a task argument. That costs a second gate-file line for a failure no source shows today; it forecloses nothing and can be added when one does. (c) After the prompt, read the pane and restart and resend on exit. That catches every early exit, but this failure mode leaves codex alive in the `2`/`3`/`Esc` case with the task eaten, so an exit check misses it. It also needs new tool text and shell-prompt matching. (d) Run `codex update` before each launch: this changes the owner's install on every launch. *Adopter seam:* an adopter on the herdr CLI copies `herdr-cli.toml`. Until then a codex reviewer there can lose its task whenever codex is out of date.

**D2. Who updates codex.** (a) *Recommended:* the owner, by `codex update` or an interactive start. Launched agents run the installed version. (b) Leave updates on and accept the lost task, which is #567. A stale codex that lacks a routed model fails visibly at start.

**D3. Live check.** (a) *Recommended:* an isolated reproduction under herdr-cli's codex argv. Copy `~/.codex/packages/standalone/releases/0.172.0-aarch64-apple-darwin/` into a scratch `X/packages/standalone/releases/`, so the copy detects as `Standalone` under `CODEX_HOME=X`. Write `X/version.json` with `latest_version` `0.173.0` and `last_checked_at` now, so codex makes no version fetch. In a scratch hc terminal in this worktree (hc only provides the terminal), run `env CODEX_HOME=X X/…/bin/codex` with `herdr-cli.toml`'s codex flags (`-a never -s workspace-write`, network, `--add-dir`s; no `--no-daemon`, no task argument). Control: without the flag, `hc read` must show the update screen. Fix: with the flag, `hc read` must show no update screen; a login screen is expected, since `X` has no credentials. No keys are sent to either run, so neither runs the install script. Afterwards kill every process whose command line names `X`, including any daemon it started, and remove `X`. Before and after, record the `current` link target and the installed binary's sha256, which must be unchanged. This shows that codex at herdr-cli's argv opens the screen and that the flag removes it. The herdr 0.9.5 keystrokes are not run, because herdr is not installed here; that link rests on `update_prompt.rs:131,146-153`. (b) Run herdr 0.9.5 end to end. That needs another herdr download on the owner's yes, plus credentials in the scratch home (copying `auth.json` risks rotating the owner's refresh token), or the owner's home, which risks the update. (c) Source evidence only: drops the control that ties the source reading to this binary.

## Risks / Trade-offs

- The screen eats the typed task even on `2`/`3`/`Esc`, so before this fix some launches under the herdr CLI may have started codex with no task and no exit. The flag covers that case too.
- A future codex may rename the key. `-c` with an unknown key is silent, so the test pins the text, not codex's behaviour. D3 is the behavioural check at 0.172.0.
- The daemon updater can still restart a daemon-attached session later (`update_loop.rs:441-505`). That is outside #567 and not changed here.

## Migration Plan

One PR. Adopters copy `herdr-cli.toml`; no state migrates.

## Open Questions

None beyond D1–D3. Each carries a recommended option and is ruled on by the proposal approval.
