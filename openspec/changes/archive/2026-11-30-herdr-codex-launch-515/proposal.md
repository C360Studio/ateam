# Proposal: herdr-codex-launch-515
Approved-by: Coby Leuschke (2026-11-30) sha256:5d1d5aa071fc

## Track

`design`: it touches a gate file (`.agents/hosts/herdr.toml`) and adds a spec Requirement. This PR merges last in the milestone and needs your gate-change approval at its live head, asked for last.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **A codex reviewer started in a herdr pane runs without asking you to approve each step.** Its launch text gives codex the sandbox and approval settings the first live run needed: no approval prompts, network on, and write access to the shared git directory, the worktrees folder, the state cache and, where Go is installed, Go's caches. Anything the sandbox still blocks fails back to the reviewer instead of waiting for you.
- **A review request that would start codex in a checkout whose hooks you have not trusted stops before opening a pane.** It names that checkout and tells you to open codex there once and approve its hooks, or to pick a reviewer that is not codex. Today the reviewer starts, its prompt is lost behind the trust dialog, and it sits idle.
- **The whole codex-under-herdr path gets one live review launch from this branch before it is marked ready, after the other three fixes of the milestone have merged into it.** This session runs in Enjoy, not herdr, so you start that launch from a herdr pane (one paid codex review run); its result goes on the pull request. The other option is unit tests only, leaving the first live run to the next real review.

## Why

#515, from the first live herdr review launch (ateam v0.4.10, herdr 0.9.5, codex-cli 0.172.0, C360Studio/semsource#486). With codex's defaults the review asked the owner before nearly every step (a detached worktree writes the shared `.git`, `gh` needs the network, notify needs the herdr socket). In a fresh worktree codex shows a hooks-trust dialog; herdr reports the agent ready and accepts the prompt, which is lost.

## What Changes

1. `.agents/hosts/herdr.toml`: the codex flags in `[launch] tool` (design D1).
2. `cmd/ateam/reviewlaunch.go`: with the herdr host and a codex reviewer, `review request` exits 2 when `bootstrap.CodexHookTrust` reads `untrusted` (design D2).
3. Spec delta: one ADDED Requirement in `model-review`. Docs: `docs/adoption.md` herdr paragraph.

## Scope & Non-Goals

- **In-bounds:** `.agents/hosts/herdr.toml`, `cmd/ateam/reviewlaunch.go` and its tests, `docs/adoption.md`, this change.
- **Non-goals:** the codex prompt prefix (#514); the notify command and `--from` (#516); Enjoy and T3 Code launches; a per-repository extra-directories setting; resending a lost prompt.

## Definition of Done

- Tests with `task mutate:check` detections: the trust refusal (exit 2, names the checkout, no tool text), its `--dry-run` warning, and no refusal for a trusted checkout, a non-codex reviewer, or a non-herdr host; the shipped `herdr.toml` launch text names each codex flag.
- One live herdr codex review launch from this branch, started by the owner in a herdr pane, recorded on the PR.
- `task verify`, `ateam doctor --check`, `ateam bench --selftest` green; owner gate-change approval at the live head; change archived per the Close rule.
