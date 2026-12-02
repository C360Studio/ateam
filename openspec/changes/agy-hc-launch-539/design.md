# Design: agy-hc-launch-539

## Context

Opened in this run at `24ea536`, plus `agy` 1.5.21 and `hc` on this machine:

- `.agents/hosts/herdr.toml:26` `[launch] tool`: the gemini clause is `gemini -m M (no CLI effort flag)`, the text goes "as the last argument", and the prompt says gemini "runs at its CLI default effort rather than {effort}". `:17-23` comment explains only the codex flags. `:29-30` notify is `hc send {return_to}`.
- `cmd/ateam/reviewlaunch.go:279-293` `launchBlockers`: one host- and provider-specific refusal, codex under herdr with untrusted hooks (`:288-292`), called at `:244` through `refuseLaunch` (`:271-276`, `--dry-run` only warns). `:151` `var codexHookTrust` is the test seam. No `exec.LookPath` call in `cmd/ateam` today.
- `cmd/ateam/reviewlaunch_test.go:145-164` `shipped-herdr-gemini` asserts the default-effort caveat; `:1036-1086` `TestReviewRequestCodexHookTrust` is the table to mirror; `:1089-1117` `TestShippedHerdrManifestCodexFlags` cuts the codex clause at `, gemini -m M` (`:1096`) and asserts `, gemini -m M (no CLI effort flag)>` (`:1111`).
- `openspec/specs/model-review/spec.md:517-522` *Shipped manifests*, `:524-543` *Codex reviewer launch under herdr*.
- `docs/adoption.md:263-265` herdr adapter; `:306` launch paragraph ("claude and gemini launches under hc were not" run live). `docs/model-review.md:56`: agy's effort is split from the model in review lines; its hooks say `agy` (#540).
- `agy --help` here: `-i`/`--prompt-interactive`, `--model`, `--effort` (low…max), `--dangerously-skip-permissions`, `--sandbox`, `--add-dir`, `--settings`. `command -v gemini` finds nothing; `agy` is `~/.local/bin/agy`.
- #539 body (live, hc 0.1.23, agy 1.5.21): a trailing positional prompt exits 2 at turn 0; `--model gemini-4-carbon --effort high -i` boots at that model and effort and takes multi-line `hc send`; without `--dangerously-skip-permissions` the reviewer blocks on approval for `gh pr comment` / `hc send` and the sandbox denies `~/.local/bin/hc` and its socket; one `blocked, turn 0` note before turn 1 completed.

## Goals / Non-Goals

**Goals:** `ateam review request` under herdr starts a gemini reviewer that boots, pins `{model}` and `{effort}`, and can comment and notify unattended, or refuses up front.

**Non-goals:** #541's coordinator recipes and the coordinate skill/template; gemini outside herdr; other host manifests; tuning agy's sandbox.

## Decisions

**D1. Gemini reviewer CLI under herdr.** (a) *Recommended:* `agy --dangerously-skip-permissions --model M --effort E -i '<text>'`; the text stays the last argument, after `-i`. The launch-settings line drops the default-effort exception, since `{effort}` is now what ran. Cost: manifest text and two test edits. (b) Keep `gemini -m M`: the record's effort is a guess, and the gate ranks reviewers by effort band (ADR 0002). *Adopter seam:* the review line still says `reviewed-by: gemini (<model>, <effort>)`; the reviewer's hooks, lease and handoff say `agy` (#540). An adopter's own copy of `herdr.toml` keeps launching `gemini -m M` until they copy the new one.

**D2. No `agy` on `PATH`.** (a) *Recommended:* `launchBlockers` adds a refusal for host `herdr` and provider `gemini` when `exec.LookPath("agy")` fails, through a package var seam like `codexHookTrust`: exit 2, `--dry-run` warns. Text: `agy is not on PATH, so a gemini reviewer under herdr cannot pin its reasoning effort; install Antigravity (agy) or rerun with a non-gemini --reviewer`. Cost: ~6 lines and a test table. Forecloses gemini-CLI reviews started for you under herdr. (b) Fall back in the tool text to `gemini -m M` with today's caveat: no code, but a record at an unpinned effort reaches the gate. (c) Tool text asks the requester to run `command -v agy` and stop: no test can show it refuses. *Adopter seam:* with only `gemini` installed, a herdr review request naming or defaulting to a gemini reviewer now exits 2; pass `--reviewer` for another provider.

**D3. Unattended agy permissions.** (a) *Recommended:* `--dangerously-skip-permissions`, verified in #539: every tool call is approved and agy's Seatbelt sandbox no longer blocks `hc`, its socket or `gh`. Cost: none in code. Blast radius: a reviewer reading an untrusted PR's checkout runs commands with the owner's full user rights, where codex's reviewer stays in `workspace-write` (#515); the reviewer contract's read-only rule is instruction, not enforcement. (b) Attended, no flag: the owner approves each blocked command in the reviewer's terminal; safe, but the review stalls unseen until hc's `blocked` note is acted on. (c) `--sandbox` with `--add-dir` for hc's install and state directories: not run here; whether it also stops the approval prompts is unknown, so it would need a live check first. *Adopter seam:* run gemini reviews only where that trust is acceptable, or pass `--reviewer` for codex.

**D4. agy notes.** (a) *Recommended:* the tool text's delivery step adds that an agy reviewer can show `blocked` at turn 0 while it approves its first command, so `hc get` the terminal before answering; `herdr.toml`'s comment and `docs/adoption.md` say the same, and that an interactive (attended) agy session must run `hc`, `gh` and `ateam doctor`'s codex trust check outside agy's sandbox (it reads `~/.codex` as missing). (b) Also edit the coordinate skill now: overlaps #541's template edits. *Adopter seam:* docs only.

## Risks / Trade-offs

- `exec.LookPath` reads the requester's `PATH`; `hc run` starts the reviewer from hc's own environment, which may differ. A requester with `agy` the hc terminal cannot find still launches and fails visibly at exit 127 in `hc read`.
- No live gemini reviewer runs under hc in this change beyond #539's observations; claude launches under hc stay unverified too.
- D3 widens what an unattended reviewer can do; see D3 (b)/(c).

## Migration Plan

One PR. Adopters copy the new `herdr.toml`; nothing migrates state.

## Open Questions

None beyond D1–D4; each carries a recommended option and is ruled through the proposal approval. D3 is the one with a security trade-off.
