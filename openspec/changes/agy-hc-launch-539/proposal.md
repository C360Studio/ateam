# Proposal: agy-hc-launch-539
Approved-by:
Judged-by: codex (gpt-6-astra, high) sha256:fff96d11430c

## Track

`design`: it touches the gate file `.agents/hosts/herdr.toml` and adds a `model-review` Requirement. See `design.md`.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **Inside the herdr app, a review request that would start a Gemini reviewer is refused, with a message saying how to get a review another way** (D1, following your ruling to drop the unattended Antigravity reviewer). The message names a codex reviewer, or printing the review prompt to start a Gemini or Antigravity reviewer by hand. A dry run only warns. Antigravity as a developer or coordinator is not affected: nothing here changes how it claims, works, hands off or coordinates.
- **The herdr launch recipe stops describing a Gemini reviewer** (D2). The shipped manifest no longer carries a Gemini command that ateam would refuse anyway, and says why instead. Because the manifest is a gate file, you approve this at the end.
- **The herdr notes explain what an interactive Antigravity session there runs into** (D3): its command sandbox blocks the herdr app, `gh` and the codex trust check, and its folder-trust dialog or first command approval shows as "blocked", so check the terminal before treating it as stuck.

## Why

#539 asked for `agy` gemini reviewers under hc. The PR #559 spike showed no sandboxed `agy` can run `gh` or reach hc's socket, and the owner then dropped the unattended agy reviewer. The shipped manifest still launches `gemini -m M`, which cannot pin the effort the gate ranks. An interactive agy session under hc still hits the sandbox and the trust dialog.

## What Changes

1. `ateam review request` refuses (exit 2; `--dry-run` warns) a gemini reviewer under host `herdr`, naming a codex `--reviewer` and `ATEAM_HOST=cli` to print the prompt.
2. `.agents/hosts/herdr.toml`: the gemini clause and its default-effort caveat go; the header comment says gemini reviewers are refused and why.
3. `docs/adoption.md` herdr paragraphs; a `model-review` spec Requirement.

## Scope & Non-Goals

- **In-bounds:** `cmd/ateam/reviewlaunch.go` and its test, `.agents/hosts/herdr.toml`, `docs/adoption.md`, this change's spec delta.
- **Non-goals:** any agy reviewer launch (dropped by the owner); agy as developer or coordinator (#540 covers its identity, #541 coordinator launches); gemini reviewers on other hosts; re-review of an existing gemini reviewer session (it sends a message, starts nothing).

## Definition of Done

- Tests: under herdr a gemini reviewer (default-chosen or `--reviewer`) exits 2 naming codex and `ATEAM_HOST=cli` with no tool text or command; `--dry-run` warns and exits 0; a codex or claude reviewer under herdr and a gemini reviewer under another host launch as today. The shipped herdr manifest names no gemini launch and keeps the claude and codex clauses. `task mutate:check` `detection` on the refusal.
- `task verify`, `ateam doctor --check`, `ateam bench --selftest` green; the owner's `gate-change-approved` at the final head; change archived per the Close rule.
