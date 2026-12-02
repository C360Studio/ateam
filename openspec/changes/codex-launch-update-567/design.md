# Design: codex-launch-update-567

## Context

Opened in this run at `e9b15dd`, plus the installed codex-cli 0.172.0 (`~/.local/bin/codex` → `~/.codex/packages/standalone/releases/0.172.0-aarch64-apple-darwin/bin/codex`, a standalone install):

- `.agents/hosts/herdr.toml:31` `[launch] tool`: `hc run --bg … <agent CLI …>` with the task as the last argument; codex clause `codex --no-daemon -m M -c model_reasoning_effort=E -a never -s workspace-write -c sandbox_workspace_write.network_access=true --add-dir …`; then `hc read` confirms the task arrived and answers a dialog with `hc keys`.
- `.agents/hosts/herdr-cli.toml:27`: `herdr pane split`, `herdr agent start … --kind {agent} … -- <flags>`, `herdr agent prompt`; codex clause as above without `--no-daemon`. No read-back step: this is the path #567 hit (herdr 0.9.5 CLI, codex 0.172.0 → 0.173.0).
- `.agents/skills/coordinate/SKILL.md:18` (= `internal/bootstrap/templates.go:413`): developer and judge launches under the app take "the model and effort flags `herdr.toml`'s `[launch]` gives that agent's reviewer", and under the CLI "follow `herdr-cli.toml`'s three calls". So both pick up a manifest flag with no skill edit.
- `cmd/ateam/reviewlaunch_test.go:1135` `TestShippedHerdrManifestCodexFlags`: slices each manifest's codex clause and lists required substrings; `strings.Count(tool, "-a never") != 1` keeps unattended flags out of the other clauses.
- `internal/bench/codex.go:37`: the benchmark runner already passes `check_for_update_on_startup=false` to codex.
- `openspec/specs/model-review/spec.md:525` *Codex reviewer launch under herdr*, scenario *Shipped codex flags*.
- codex 0.172.0 binary strings: `check_for_update_on_startup` is a top-level `ConfigToml` key (beside `project_root_markers`, `disable_paste_burst`); the TUI prints `Update available!` and `Updating Codex via \``; separately, the standalone package keeps `~/.codex/packages/standalone/auto-update-version` (holds `0.172.0-aarch64-apple-darwin`) and the app-server daemon reads `auto_update`/`update_interval` from its `settings.json`. `codex --help` lists `update` ("Update Codex to the latest version") and `--no-daemon`. `codex update --help` takes `-c`. No such `settings.json` exists on this machine; `~/.codex/config.toml` sets nothing about updates.
- Enjoy (`.agents/hosts/enjoy.toml`) and T3 Code (`t3code.toml:35`) start codex threads through their own app servers, with no ateam-written codex argv.

## Goals / Non-Goals

**Goals:** a codex agent launched by a herdr manifest, or by the coordinator from one, takes its first task even when a newer codex is out.

**Non-goals:** detecting a launched agent that exited and resending (any cause); Enjoy and T3 Code; codex's daemon updater; #568.

## Decisions

**D1. How to keep the update out of the launched pane.** (a) *Recommended:* add `-c check_for_update_on_startup=false` to both manifests' codex clause. Cost: two argv words, one test row. Blast radius: codex launched through these manifests only; a codex the owner starts by hand still checks. Forecloses nothing: (c) can still be added later for other exits. (b) Run `codex --version` (or `codex update`) before the launch, as the issue suggests: `--version` does not reach the TUI's startup check, so it would not trigger the update; `codex update` would, but it changes the owner's install on every launch and adds a step the requesting agent must run and wait on. (c) After the prompt, read the pane (`hc read`, `herdr pane read`) and, when the agent has exited, restart once and resend: catches every early exit, but it is new tool text in two gate files, depends on matching a shell prompt in pane text, and risks a duplicate task when the read is early; the hc manifest already reads back for dialogs. *Adopter seam:* an adopter who copied an older manifest keeps the lost-prompt risk until they copy the new one; nothing else to set.

**D2. Who updates codex.** (a) *Recommended:* the owner, by `codex update` or an interactive start; launched agents run the installed version. (b) Launch with updates on and accept the lost task: the #567 failure. A stale codex can lack a model name the policy routes to; the launch then fails visibly at start, not silently after the prompt.

**D3. Live check.** (a) *Recommended:* on this Mac (codex 0.172.0 installed, 0.173.0 released per #567), start one codex with the hc manifest's codex flags and a one-line task in a scratch hc terminal in this worktree; `hc read` must show the task answered, then `codex --version` must still print 0.172.0. If codex updates anyway, the owner's codex moves to the latest release (what its next interactive start would offer) and the change stops with a `question` handoff, because then the standalone updater, not the TUI check, is the cause and D1 is wrong. (b) No live run: rests on the binary strings and the benchmark's use of the key, and cannot tell which updater fired in #567. The herdr CLI path is not run live (no herdr 0.9.5 here); its argv is the same codex clause.

## Risks / Trade-offs

- #567 does not say whether the TUI check or the standalone updater exited codex; D3 is what tells them apart. A control run without the flag is not planned: it would update the owner's codex to prove the failure #567 already shows.
- A future codex may rename the key; `-c` with an unknown key is accepted silently, so the flag would stop working without an error. The test pins the text, not codex's behaviour.

## Migration Plan

One PR. Adopters copy the two manifests; no state migrates.

## Open Questions

None beyond D1–D3; each carries a recommended option and is ruled by the proposal approval.
