# Proposal: codex-trust-linked-worktrees-529
Approved-by: Coby Leuschke (2026-12-01) sha256:19009bcf1e3b

## Track

`quick`: it adds no Requirement (it modifies *Doctor reports Codex project hook trust*), touches one capability (`harness`), adds no exported surface reachable from an adopting repository (`bootstrap.CodexHookTrust` keeps its signature; only the status it returns in a linked worktree changes), and touches no gate file, boot path or durability path. `cmd/ateam/reviewlaunch.go` is not edited: its herdr refusal reads the same function.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **A linked worktree reads `trusted` when the main checkout's keys are there** (recommended). After this, in a linked worktree of a checkout whose codex hooks you approved, `ateam doctor` reports `codex_hook_trust: trusted` with no warning, and `ateam review request` under herdr launches a codex reviewer instead of exiting 2. The main checkout comes from the worktree's `.git` file and `commondir`, read by `mainCheckout` (`internal/bootstrap/bootstrap.go:1077`), which doctor's binary advice already uses; no `git` subprocess. The other option is your #529 comment's: ask `codex app-server` `hooks/list` for the checkout and refuse unless every project hook is `enabled` and `trusted`. It is authoritative and also catches an approval an edit revoked (`modified`) and a missing config, but doctor would start codex on every run (including `task verify` and CI, where there is none) and depend on the app-server protocol. I would file it as a follow-up that replaces the `codextrust.go` presence-only shortcut, not fold it in here.
- **Either path counts, per event** (recommended): an event is trusted when its key exists under this checkout's `.codex/hooks.json` or the main checkout's. Codex 0.172.0 keys a linked worktree to the main checkout (your `hooks/list` probe), but a key under the worktree's own path, as an older codex may have written, still counts. The other option is the main checkout only, in a linked worktree.
- **The warning text stays as it is** (recommended): it names the missing events and this checkout's path and says to run `codex` here and approve. In a linked worktree that approval lands under the main checkout's key, which now counts, so the advice still works. The other option is to also name the main checkout's path in a linked worktree.
- **Proof is a unit test with a real `git worktree add`** (recommended), plus, if you approve codex hooks in ateam's main checkout before review, one `ateam doctor` from this branch in this worktree recorded on the PR. On this machine `~/.codex/config.toml` trusts only bbstack's main checkout and no ateam path, so without your approval that live run is named skipped. I write nothing to `~/.codex/config.toml` and touch no other repository.

## Why

#529 and its second report (boxbotix/bbstack#126): `CodexHookTrust` (`internal/bootstrap/codextrust.go:17-66`) looks for keys under the worktree's own path only, so a linked worktree of a trusted checkout reads `untrusted`; doctor warns and, since #515, `ateam review request` under herdr refuses the codex reviewer (`cmd/ateam/reviewlaunch.go:285-289`), although codex shows no dialog there.

## What Changes

1. `CodexHookTrust` looks for each event's key under this checkout's `.codex/hooks.json` and, when `mainCheckout` names a different checkout, under the main checkout's.
2. `TestCodexHookTrust`: its case *only the main checkout trusted, seen from a worktree* (a fake sibling path, not a real worktree) becomes a real linked worktree that reads `trusted`; a linked worktree with neither path trusted reads `untrusted` naming the worktree's path; a worktree whose `commondir` cannot be read falls back to its own path.
3. Spec delta: *Doctor reports Codex project hook trust* (`harness`) counts the main checkout's keys in a linked worktree. `docs/adoption.md:97` and `:288` stop saying every worktree needs its own approval.

## Scope & Non-Goals

- **In-bounds:** `internal/bootstrap/codextrust.go`, `internal/bootstrap/codextrust_test.go`, `openspec/specs/harness/spec.md` (via this change's delta), `docs/adoption.md`.
- **Non-goals:** the `hooks/list` check and hash comparison (follow-up); symlinked checkouts (still matched as written, #311 OQ2); `reviewlaunch.go` and `.agents/hosts/herdr.toml`; the `model-review` requirement (*Codex reviewer launch under herdr* reads trust through this function and its wording holds).

## Definition of Done

- The linked-worktree test passes and `task mutate:check` shows detection with the main-checkout lookup removed.
- `task verify`, `ateam doctor --check`, `ateam bench --selftest` green; change archived per the Close rule.
