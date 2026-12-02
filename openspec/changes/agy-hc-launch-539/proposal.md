# Proposal: agy-hc-launch-539
Approved-by:
Judged-by: codex (gpt-6-astra, high) sha256:b45b6f9f89ba

## Track

`design`: it touches the gate file `.agents/hosts/herdr.toml` and adds a `model-review` Requirement. See `design.md`.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **A Gemini reviewer started inside the herdr app runs in Antigravity at the model and effort the review gate ranks** (D1). Today it starts the plain Gemini CLI, which cannot set an effort, so the reviewer's record names an effort it may not have run at. Antigravity takes the task with its interactive-prompt flag, so the reviewer stays in its terminal for another turn.
- **When Antigravity is not installed, a Gemini review request inside the herdr app is refused instead of falling back** (D2). The refusal says to install Antigravity or name another reviewer; a dry run only warns. Someone with only the plain Gemini CLI can no longer get a Gemini review started for them inside the app.
- **The Antigravity reviewer stays inside Antigravity's command sandbox, opened only to the checkout, git, ateam's cache and the herdr app, if a live test first shows it can then comment and notify without stopping for approval** (D3, the owner's ruling). If no sandboxed form works, the work stops and comes back to you with the evidence, to choose between letting it run every command unprompted outside the sandbox or approving its commands yourself.
- **The herdr notes explain two Antigravity quirks** (D4): a "blocked" note in the reviewer's first turn can be Antigravity approving its own first command, so check the terminal before answering it; and an interactive Antigravity session must run `hc`, `gh` and codex trust checks outside its sandbox.

## Why

#539: under hc, `agy` exits 2 on a bare trailing prompt and needs `-i`; `agy --model M --effort E` pins effort where `gemini -m M` cannot; unattended `agy` needs `--dangerously-skip-permissions` to reach `hc` and `gh`; and `agy` can emit a transient `blocked, turn 0`. The shipped herdr manifest launches `gemini -m M` with a caveat that the effort is not pinned.

## What Changes

1. A live spike under hc of `agy --sandbox` with `--add-dir` for the checkout, git, `.ateam` and hc's directories, recorded on the PR; it decides whether this change ships or hands back.
2. `.agents/hosts/herdr.toml`: the gemini clause becomes the sandboxed `agy … --model M --effort E -i '<text>'` form the spike proved; the default-effort caveat goes; the delivery check names the turn-0 `blocked` blip; the header comment explains the flags.
3. `ateam review request` refuses (exit 2; `--dry-run` warns) a gemini reviewer under herdr when `agy` is not on `PATH`.
4. `docs/adoption.md` herdr paragraphs; a `model-review` spec Requirement.

## Scope & Non-Goals

- **In-bounds:** `.agents/hosts/herdr.toml`, `cmd/ateam/reviewlaunch.go` and its test, `docs/adoption.md`, this change's spec delta.
- **Non-goals:** coordinator developer and judge launch recipes for claude, codex and agy (#541, including the coordinate skill and its template); the standalone `gemini` CLI outside herdr; Enjoy and T3 Code manifests; an unsandboxed or attended agy launch (D3 (a)/(b)), which needs a new ruling.

## Definition of Done

- Spike: a PR comment showing a sandboxed agy reviewer under hc ran `gh` and `hc send` with no approval prompt, and the sandbox still denied a path outside the added directories; otherwise the run hands back `blocked` with that evidence.
- Tests: the shipped herdr manifest's gemini clause holds `agy --sandbox`, `--add-dir` for each spiked directory and `--model M --effort E -i`, and no `gemini -m M` or CLI-default-effort caveat; the codex clause is unchanged; under herdr a gemini reviewer with no `agy` on `PATH` exits 2 naming `agy` and `--reviewer` with no output or command, `--dry-run` warns and exits 0, and `agy` present, another reviewer or another host launch as today. `task mutate:check` `detection` on the `agy` check.
- `task verify`, `ateam doctor --check`, `ateam bench --selftest` green; the owner's `gate-change-approved` at the final head; change archived per the Close rule.
