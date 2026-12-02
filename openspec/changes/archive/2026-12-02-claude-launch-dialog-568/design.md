# Design: claude-launch-dialog-568

Drafted by claude (opus, high), following the read-only design skill, from #568. Line numbers are at `e9b15dd`.

## Context

- `.agents/hosts/herdr-cli.toml:27` `[launch] tool`: `herdr pane split …`, then `herdr agent start review-pr-{pr} --kind {agent} --pane <new pane id> -- <agent flags>`, then `herdr agent prompt <new pane id>` with the task. There is no read-back step. This is the path #568 hit (herdr 0.9.5 CLI, ateam v0.4.11): the text landed in Claude Code's input box while it showed its startup notices, `agent prompt` returned success, and nothing was submitted. It is a gate file (`scripts/gate-files.sh`, protocol § 4).
- `.agents/hosts/herdr-cli.toml:9-13`: herdr 0.9.5 starts an agent only in a pane at a shell prompt, and "arguments after -- go to the selected agent's own CLI".
- `.agents/hosts/herdr.toml:31` (herdr app): `hc run --bg … <agent CLI> … with this text as the last argument`, then `hc read` to confirm. The task never goes through the input box, so the herdr app is not affected. This session was started that way (`HC_TERMINAL_ID=t2n`) and its task arrived submitted.
- `claude --help` (Claude Code 2.1.334 here): `Usage: claude [options] [command] [prompt]`, with `prompt  Your prompt`. A positional prompt is submitted by Claude Code at startup; it is not typed into the box.
- `.agents/skills/coordinate/SKILL.md:18` (mirrored in `internal/bootstrap/templates.go:413`): "herdr CLI `herdr pane split`, `agent start`, then `agent prompt`" and "follow `herdr-cli.toml`'s three calls … with the prompt below as the task". So the coordinator's developer and judge launches copy the manifest.
- `cmd/ateam/reviewlaunch_test.go:806-823` (`shipped-herdr-cli`): pins `herdr agent start review-pr-42 --kind ` and `herdr agent prompt <new pane id> with this text`.
- `openspec/specs/model-review/spec.md:523`, scenario *Shipped manifests*: "sends the prompt with `herdr agent prompt`".
- `docs/adoption.md:268`: the herdr CLI section (notify via `herdr agent prompt`). It does not describe the launch steps.
- Sibling #567 / PR #572 (design track, awaiting approval at `119bbec`): it edits the codex clause of the same `herdr-cli.toml:27` line and of `herdr.toml:31`. Its non-goals exclude a post-prompt pane check and #568.

## Goals / Non-Goals

**Goals:** a claude agent launched under the herdr CLI gets its first task submitted, even while Claude Code shows startup notices. This covers reviewers and the developers and judges the coordinator starts.

**Non-goals:** codex and gemini under the herdr CLI (#515 and #567 cover codex's ways of losing the prompt). The herdr app, which already passes the task as an argument. Notify and wake-up sends to an agent that is already running. Enjoy and T3 Code.

## Decisions

**D1. How a claude agent under the herdr CLI receives its first task.**
- **(a) Recommended:** for claude only, the manifest passes the task as claude's last argument after its `--model`/`--effort` flags on `herdr agent start`, and skips `herdr agent prompt`. Claude Code submits a positional prompt itself, so no keystroke can be swallowed by a notice. The herdr app's manifest already relies on this. Cost: one clause in `herdr-cli.toml:27` and one test row. Blast radius: claude under the herdr CLI only. Forecloses nothing: (b) can still be added for other agents. Unknown: whether `herdr agent start` passes a long quoted argument through intact. D3 checks it.
- **(b)** Read-back, as the issue suggests: after `agent prompt`, run `herdr agent read <pane>`, and if the box still holds the task and the agent is idle, press Enter once. Cost: more tool text for every agent, plus a herdr 0.9.5 key-send command that this repository does not name yet. It depends on matching screen text: a greyed Claude Code prompt suggestion reads the same as typed text in a pane read, so a wrong read could submit a suggestion or send the task twice. Herdr's readiness signal already misreported once, for codex (#515, archived design D2-B).
- **(c)** Both (a) and (b). This doubles the text and keeps (b)'s risks for a path that (a) already closes.
- *Adopter seam:* an adopter who copied the older manifest keeps the stalled-prompt risk until they copy the new one. There is nothing to configure.

**D2. The coordinate skill's herdr CLI wording.**
- **(a) Recommended:** change "`agent start`, then `agent prompt`" and "three calls" in `SKILL.md:18` and `templates.go:413` so the text defers to the manifest's calls. For example: "follow `herdr-cli.toml`'s calls", with `agent prompt` named only for agents the manifest does not start with their task. Cost: a few words in two mirrored files. Blast radius: coordinator launch text.
- **(b)** Leave the skill unchanged: it already says to follow the manifest. But "three calls … then `agent prompt`" tells a coordinator to send the task a second time to a claude that already has it.
- *Adopter seam:* `ateam init` writes the template, so adopters get the new wording on the next init or upgrade.

**D3. Live check.**
- **(a) Recommended:** herdr 0.9.5 is not installed on this Mac (`which herdr` is empty). *Download authorization:* the developer downloads nothing until the owner says yes in this developer session (`dev-568-claudedlg`); approving the proposal or a relayed yes is not that yes. On it, download the v0.9.5 macOS asset into the session scratch directory only, and compare its sha256 with `gh release view v0.9.5 -R herdrdev/herdr --json assets` (`docs/adoption.md:268`) before running it; a mismatch stops the check. Run it in a scratch hc terminal in this worktree, and start one claude (`--model haiku --effort low`) with a one-line task that contains a single quote, as its last argument through `herdr agent start`. Then `herdr agent read` must show the task answered. *Representativeness:* only a claude started through herdr 0.9.5 `agent start` and read through `agent read` counts; an hc or direct-`claude` fallback is not a pass. This proves the argument and its quoting survive herdr; it cannot force an update notice. If the owner says no, or herdr cannot be driven from an hc terminal, the change stops and hands off `question`.
- **(b)** The owner checks on the next real herdr CLI launch. This costs no download, but on the Intel Mac mini the pane cannot be watched by hand (#568).
- **(c)** No live run. This rests on `claude --help` and on the herdr app's own argument launch.

## Risks / Trade-offs

- If `herdr agent start` types the agent command into the pane's shell instead of running it directly, a task with shell-special characters must survive two levels of quoting. D3 tests one single quote. Review prompts today contain none, but the coordinator's developer prompt does (`'developer handoff for #<n> …'`).
- (a) does not fix a dialog that holds Claude Code before its first turn. It fixes only the lost Enter. A claude stopped at a trust dialog still waits, as it does today under the herdr app.

## Migration Plan

One PR. Adopters copy `herdr-cli.toml` and re-run init for the skill. No state migrates.

## Open Questions

- **Q1 (owner ruling): D1.** Recommended: (a), the task as claude's argument.
- **Q2 (owner ruling): D2.** Recommended: (a), defer the skill's wording to the manifest.
- **Q3 (owner ruling): D3.** Recommended: (a), a live herdr 0.9.5 check from a verified download.
