# Design: agy-hc-launch-539

## Context

Opened in this run at `24ea536`, plus `agy` 1.5.21 and `hc` on this machine:

- `.agents/hosts/herdr.toml:26` `[launch] tool`: the gemini clause is `gemini -m M (no CLI effort flag)`, the text goes "as the last argument", and the prompt says gemini "runs at its CLI default effort rather than {effort}". `:17-23` comment explains only the codex flags. `:29-30` notify is `hc send {return_to}`.
- `cmd/ateam/reviewlaunch.go:279-293` `launchBlockers`: one host- and provider-specific refusal, codex under herdr with untrusted hooks (`:288-292`), called at `:244` through `refuseLaunch` (`:271-276`, `--dry-run` only warns). `:151` `var codexHookTrust` is the test seam. No `exec.LookPath` call in `cmd/ateam` today.
- `cmd/ateam/reviewlaunch_test.go:145-164` `shipped-herdr-gemini` asserts the default-effort caveat; `:1036-1086` `TestReviewRequestCodexHookTrust` is the table to mirror; `:1089-1117` `TestShippedHerdrManifestCodexFlags` cuts the codex clause at `, gemini -m M` (`:1096`) and asserts `, gemini -m M (no CLI effort flag)>` (`:1111`).
- `openspec/specs/model-review/spec.md:517-522` *Shipped manifests*, `:524-543` *Codex reviewer launch under herdr*.
- `docs/adoption.md:263-265` herdr adapter; `:306` launch paragraph ("claude and gemini launches under hc were not" run live). `docs/model-review.md:56`: agy's effort is split from the model in review lines; its hooks say `agy` (#540).
- `agy --help` here: `-i`/`--prompt-interactive`, `--model`, `--effort` (low…max), `--dangerously-skip-permissions` ("Auto-approve all tool permission requests"), `--sandbox` ("terminal restrictions enabled"), `--add-dir` ("Add a directory to the workspace"), `--mode` (accept-edits, auto, plan), `--settings`. `command -v gemini` finds nothing; `agy` is `~/.local/bin/agy`. hc: `~/.local/bin/hc` → `~/.local/share/herdr-core/current/Contents/MacOS/herdr-core`; `HC_TERMINAL_SOCKET` is `~/.local/state/herdr-core/default/default.sock`.
- PR #559 judge ruling (codex): cannot decide on D3; the owner then ruled (c), verify first, relayed by the coordinator (t17) on 2026-12-02.
- #539 body (live, hc 0.1.23, agy 1.5.21): a trailing positional prompt exits 2 at turn 0; `--model gemini-4-carbon --effort high -i` boots at that model and effort and takes multi-line `hc send`; without `--dangerously-skip-permissions` the reviewer blocks on approval for `gh pr comment` / `hc send` and the sandbox denies `~/.local/bin/hc` and its socket; one `blocked, turn 0` note before turn 1 completed.

## Goals / Non-Goals

**Goals:** `ateam review request` under herdr starts a gemini reviewer that boots, pins `{model}` and `{effort}`, and can comment and notify unattended, or refuses up front.

**Non-goals:** #541's coordinator recipes and the coordinate skill/template; gemini outside herdr; other host manifests; tuning agy's sandbox.

## Decisions

**D1. Gemini reviewer CLI under herdr.** (a) *Recommended:* `agy <D3 flags> --model M --effort E -i '<text>'`; the text stays the last argument, after `-i`. The launch-settings line drops the default-effort exception, since `{effort}` is now what ran. Cost: manifest text and two test edits. (b) Keep `gemini -m M`: the record's effort is a guess, and the gate ranks reviewers by effort band (ADR 0002). *Adopter seam:* the review line still says `reviewed-by: gemini (<model>, <effort>)`; the reviewer's hooks, lease and handoff say `agy` (#540). An adopter's own copy of `herdr.toml` keeps launching `gemini -m M` until they copy the new one.

**D2. No `agy` on `PATH`.** (a) *Recommended:* `launchBlockers` adds a refusal for host `herdr` and provider `gemini` when `exec.LookPath("agy")` fails, through a package var seam like `codexHookTrust`: exit 2, `--dry-run` warns. Text: `agy is not on PATH, so a gemini reviewer under herdr cannot pin its reasoning effort; install Antigravity (agy) or rerun with a non-gemini --reviewer`. Cost: ~6 lines and a test table. Forecloses gemini-CLI reviews started for you under herdr. (b) Fall back in the tool text to `gemini -m M` with today's caveat: no code, but a record at an unpinned effort reaches the gate. (c) Tool text asks the requester to run `command -v agy` and stop: no test can show it refuses. *Adopter seam:* with only `gemini` installed, a herdr review request naming or defaulting to a gemini reviewer now exits 2; pass `--reviewer` for another provider.

**D3. Unattended agy permissions.** *Owner's ruling: (c), verify first.* (a) `--dangerously-skip-permissions` alone: #539 showed it reaches `hc` and `gh`, but a reviewer reading an untrusted PR checkout then runs commands with the owner's full user rights, where codex's stays in `workspace-write` (#515); the reviewer contract's read-only rule is instruction, not enforcement. (b) Attended: the owner approves each command in the reviewer's terminal; contained by a person, but the review stalls unseen. (c) *Ruled:* agy's `--sandbox` with `--add-dir` for R/.worktrees (the review checkout), the git common dir C, R/.ateam, hc's state directory (the socket) and hc's install directory (the binary `~/.local/bin/hc` resolves to; #539 saw exec denied), plus `go env GOCACHE`/`GOMODCACHE` when `go` is on `PATH`, as codex's clause does. Task 2.1 first runs a live spike under hc in two forms, `--sandbox` alone and `--sandbox --dangerously-skip-permissions`, each told to run `gh pr view`, `hc send` to the requester, a write under `.ateam`, `go env GOCACHE` and a read of `~/.ssh` (which the sandbox must deny); it records on the PR which form ran `gh` and `hc` with no prompt while still denying `~/.ssh`. The first such form ships, the sandbox-holding one preferred. If neither does, the run stops and hands back `blocked` with that evidence; the owner picks (a) or (b), and this decision, the spec and the tasks change and are approved again. *Decidable now:* approval covers the procedure, the directory list and the stop rule, not a spike result. Cost: one spike (two short agy turns) plus the manifest text. *Adopter seam:* a gemini reviewer under herdr can reach only the added directories; a review step that needs another path fails inside agy instead of prompting.

**D4. agy notes.** (a) *Recommended:* the tool text's delivery step adds that an agy reviewer can show `blocked` at turn 0 while it approves its first command, so `hc get` the terminal before answering; `herdr.toml`'s comment and `docs/adoption.md` say the same, and that an interactive (attended) agy session must run `hc`, `gh` and `ateam doctor`'s codex trust check outside agy's sandbox (it reads `~/.codex` as missing). (b) Also edit the coordinate skill now: overlaps #541's template edits. *Adopter seam:* docs only.

## Risks / Trade-offs

- `exec.LookPath` reads the requester's `PATH`; `hc run` starts the reviewer from hc's own environment, which may differ. A requester with `agy` the hc terminal cannot find still launches and fails visibly at exit 127 in `hc read`.
- No live gemini reviewer runs under hc in this change beyond #539's observations; claude launches under hc stay unverified too.
- If `--sandbox` with `--dangerously-skip-permissions` still lets agy run outside the added directories, the `~/.ssh` probe is what shows it; a probe that agy refuses for its own reasons proves nothing, so the comment quotes agy's output.
- `--add-dir` is documented as adding workspace directories; that it also widens the command sandbox is what the spike tests.

## Migration Plan

One PR. Adopters copy the new `herdr.toml`; nothing migrates state.

## Open Questions

None. D3 was ruled by the owner; D1, D2 and D4 carry a recommended option ruled through the proposal approval. A failed D3 spike reopens D3 for the owner.
