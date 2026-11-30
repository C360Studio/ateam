# Proposal: per-agent-review-prompt-514
Approved-by: Coby Leuschke (2026-11-30) sha256:113916ad74be

## Track

`quick`: it adds no Requirement (it modifies *Review request spec*), touches one capability (`model-review`), adds no exported surface (the existing `prompt` field changes value for a codex reviewer), and touches no gate file, boot path or durability path. The code change is in `cmd/ateam/reviewlaunch.go`, not `internal/review/` or `.agents/hosts/`, so this PR does not need to merge last.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **Codex gets `$review-pr <n>`; claude and gemini keep `/review-pr <n>`** (recommended). After this, a codex reviewer started by any host manifest that substitutes `{prompt}` (Enjoy, T3 Code, herdr) runs the review skill instead of answering `Unrecognized command '/review-pr'`. Gemini reads `/review-pr` from `.gemini/commands/review-pr.toml`, so it stays. Antigravity gets no form: the policy accepts only claude, codex and gemini as reviewer agents (`internal/review/policy.go:256-258`). The other option is a per-agent prompt table in each host manifest, which edits gate files and repeats the table three times.
- **The prompt follows the run the launch would use, with or without a manifest** (recommended): the `--reviewer` run, else the first eligible run, else `/review-pr <n>` when none is eligible. So a `manual` request's printed `prompt` already fits the first eligible reviewer. The other option adds a `prompt` to each `eligible` entry, which edits `internal/review/` (a gate file) and makes this PR merge last.
- **The harness scenario *Placeholder inside an argument* stays as written** (recommended). Its example, `--prompt=/review-pr <n>`, tests that a placeholder inside an argument is not split, and still holds for a claude or gemini reviewer. The other option rewrites it too, which touches a second capability and moves this change to the `design` track.
- **Unit tests prove it; no live codex launch here** (recommended). The issue's live run already showed codex accepts `$review-pr 486`; a live launch through herdr belongs to #515 and #516, which fix the other two gaps in that path. The other option is one live codex review launch from this branch, a paid review run.

## Why

#514, found in the first live herdr review launch (ateam v0.4.10, herdr 0.9.5, codex-cli 0.172.0). `reviewRequest` builds `Prompt: fmt.Sprintf("/review-pr %d", pr)` (`cmd/ateam/reviewlaunch.go:206`) whatever reviewer it picks. Codex runs repository skills from `.agents/skills/` as `$name`, rejects `/review-pr` as an unknown command, and goes idle with no review and no notify, so the requester waits forever.

## What Changes

1. `reviewRequest` sets `spec.Prompt` from the reviewer agent the launch would use: the `--reviewer` run's provider, else `spec.Eligible[0].Agent`, else none; `$review-pr <n>` for codex, `/review-pr <n>` otherwise. `chooseReviewer` (`:384`) picks the same run, so `{prompt}` at `:246` and the printed `prompt` agree.
2. Tests: a codex `--reviewer`, a codex first-eligible run, a claude and a gemini reviewer, and no eligible run, each checking the printed `prompt` and the expanded `{prompt}`.
3. `docs/adoption.md:294` names the per-agent prompt; the spec delta modifies *Review request spec*.

## Scope & Non-Goals

- **In-bounds:** `cmd/ateam/reviewlaunch.go`, `cmd/ateam/reviewlaunch_test.go`, `docs/adoption.md`, this change's spec delta.
- **Non-goals:** host manifests and the semsource herdr workaround (#515); the notify host and re-review message (#516, same file: this edit stays at the `spec` literal); the re-review text, which never carries the prompt; Antigravity.

## Definition of Done

- The new tests pass and `task mutate:check` shows a detection with the codex branch removed.
- `task verify`, `ateam doctor --check`, `ateam bench --selftest` green; change archived per the Close rule.
