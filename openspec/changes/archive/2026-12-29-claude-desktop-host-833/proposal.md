# Proposal: claude-desktop-host-833
Approved-by: Coby Leuschke (2026-12-29) sha256:f1e5c02d46d4

## Track

`design`: it adds the gate file `.agents/hosts/claude-desktop.toml` and changes the `harness` Requirement *Host launch manifest*. See `design.md`.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **ateam recognises the Claude desktop app as a host by itself** (D1). A review request there finds the app and the session to report back to with nothing set by hand. Every host recognised today still wins when both are present.
- **A Codex reviewer runs in the background of the session that asked for it, not in its own sidebar session** (D2). The app can start only Claude sessions. You see the reviewer's output in the requesting session, and that session continues when the reviewer finishes. Closing the session ends the review.
- **On this host only Codex reviewers are started** (D2). A Gemini reviewer still has to be started by hand.
- **The coordinator starts each developer as its own session in the app** (D3). When the app does not let it start one unasked, it puts the prompt in its message to you, so a long unattended run may wait for a click. Enjoy and herdr remain the choice for those.
- **It is documented as supported but less exercised, not run daily** (D4), until you say otherwise.
- **The live check starts one real developer session in your app, and only once you say yes** (D5).
- **This adds a host before v1** although the current rule parks new hosts under `Under consideration` when a judge places them. You asked for this one directly, so it goes ahead without a milestone.

## Why

#833: the desktop app can start, message and wake Claude sessions, but ateam treats it as a plain terminal, so reviews are not launched and `/coordinate` hands every prompt to the owner.

## What Changes

1. `detectHost` selects `claude-desktop` and its session id from the app's two environment variables.
2. New `.agents/hosts/claude-desktop.toml`.
3. The `coordinate` skill and its template name the host, its launch and its wake-up.
4. `docs/hosts.md`: support level, detection row, limits. Spec delta for detection order.

## Scope & Non-Goals

- **Non-goals:** the app's cloud or SSH sessions; Gemini or Claude reviewers; the app's own worktrees and its `use_worktree` option; the writer lease naming the app session; `ateam init` writing host manifests (#832).

## Definition of Done

- Detection tests cover the app alone, each variable missing, each existing host present as well, and `ATEAM_HOST`; `task mutate:check` reports `detection` on the new case.
- The shipped-manifest test covers the new file; `task verify` and `ateam doctor --check` pass.
- One codex review round trip and one developer wake-up run live (D5), recorded on the pull request.
- The owner's `gate-change-approved` at the final head; change archived per the Close rule.
