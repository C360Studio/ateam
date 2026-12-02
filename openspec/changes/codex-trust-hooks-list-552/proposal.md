# Proposal: codex-trust-hooks-list-552
Approved-by:
Judged-by: codex (gpt-6-astra, high) sha256:c70a6aa70296

## Track

`design`: it adds a subprocess dependency (`codex app-server`) on the `ateam review request` launch path, an adopter-visible behaviour, and the owner's D2 ruling decides whether a second capability (`harness`, doctor) changes. No gate file: `.agents/hosts/` and `internal/review/` are not edited. See `design.md`.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **Before starting a codex reviewer under herdr, ateam asks codex itself whether it trusts the checkout's hooks, and falls back to today's config-file check when codex cannot answer** (D1). After this, a hooks approval that a later edit revoked, or a folder codex was never told to trust, stops the launch instead of starting a reviewer stuck behind codex's trust dialog. If a future codex changes or drops the question, the check is no weaker than today.
- **Only the review launch asks codex; `ateam doctor` keeps reading the config file** (D2). Doctor runs on every `task verify` and in CI; asking codex there would start codex and write its state files on each run, to sharpen a warning that never fails the check. The cost: doctor can say trusted while the launch refuses; the refusal then quotes codex's own reason. The other option makes doctor ask codex too whenever codex is installed.
- **Every hook codex lists for the checkout must be on and approved, and all four ateam hook events must be among them, wherever they are configured** (D3). The launch always asks codex, even when the project hook file is incomplete, so a hook file that lost one ateam hook stops the launch instead of slipping through as unchecked. A team's own unapproved hook, a hook switched off in codex, or a checkout codex lists no hooks for, also stop it, each named. Hooks kept in your home-directory codex file count like project ones.
- **ateam waits up to five seconds for codex's answer** (D4). Codex answered in a fifth of a second here; past five seconds the launch uses the config-file check instead.

## Why

#552, the follow-up #529's approved proposal named: `CodexHookTrust` (`internal/bootstrap/codextrust.go:48-49` shortcut) reads trust by key presence, so an approval revoked by a `.codex/hooks.json` edit (codex: `modified`) reads `trusted`, and under herdr `ateam review request` launches a codex reviewer whose prompt is lost behind the dialog (#515). A missing config reads `not checked`, which never refuses.

## What Changes

1. `internal/bootstrap/codextrust.go`: a function that runs `codex app-server`, sends `initialize`, `initialized`, `hooks/list` for the checkout, applies D3, and falls back to `CodexHookTrust` per D1 and D4.
2. `cmd/ateam/reviewlaunch.go:158` points `codexHookTrust` at it; the refusal at `:296-297` appends codex's per-event reasons.
3. Spec delta: *Codex reviewer launch under herdr* (`model-review`) asks codex, with a *Codex cannot answer* scenario. `docs/adoption.md:97` and `:312` say the launch asks codex and doctor still checks presence.
4. The `codextrust.go` shortcut stays for doctor, reworded to name what replacing it would cost (D2).

## Scope & Non-Goals

- **In-bounds:** `internal/bootstrap/codextrust.go` and its test, `cmd/ateam/reviewlaunch.go` and `reviewlaunch_test.go`, this change's spec delta, `docs/adoption.md`.
- **Non-goals:** doctor asking codex (D2-b); recomputing codex's hash (D1-c); symlinked checkouts (#311 OQ2); `.agents/hosts/`; a long-lived app-server.

## Definition of Done

- Tests drive a fake `codex` on `PATH` replaying 0.172.0's recorded responses: all trusted, or ateam hooks at user scope → `trusted`; `modified`, `untrusted`, disabled, an ateam event missing, an empty list → `untrusted` with the event named; a real checkout whose hook file lost `Stop` → refused by `ateam review request`; JSON-RPC error, config errors, missing fields, no `codex`, a hang past the timeout → the config read. `task mutate:check` reports `detection` for each D3 condition and the fallback removed in turn.
- One live `ateam review request --dry-run` under herdr in this worktree recorded on the PR, or named skipped with the reason.
- `task verify`, `ateam doctor --check`, `ateam bench --selftest` green; change archived per the Close rule.
