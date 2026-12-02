# Tasks: codex-trust-hooks-list-552

## 1. Approval

- [ ] 1.1 Owner approves the proposal and design.
  Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 D1, D3, D4 in `internal/bootstrap/codextrust.go`: a function (context, root) that, with no early return on `HookSources` (design D3 boundary), runs `codex app-server` with a 5 s deadline, sends `initialize`, `initialized`, `hooks/list {"cwds":[<abs root>]}`, reads newline-delimited JSON until the reply with id 2, and applies D3 to every listed hook (any `source`), identifying ateam hooks with `isAteamHook` and `hasFlag(--event)` (`internal/bootstrap/bootstrap.go:974-979`); any D1 failure returns `CodexHookTrust(root)`. Premise: probe output in `design.md` Context. Accept: `codextrust_test.go` table with a fake `codex` script on `PATH` replaying the recorded 0.172.0 lines (trusted; modified; untrusted; `enabled: false`; a team's own untrusted hook; `Stop` missing; ateam events only at `source: "user"`; events split across project and user; a non-ateam command on `Stop` only; empty list; JSON-RPC `-32600`; `errors` non-empty; a hook without `trustStatus`; no `codex`; a fake that never replies, with the deadline shortened in the test) and literal expected status and warnings; `task mutate:check` `detection` for each D3 condition, for the fallback removed, and for a `HookSources` early return added back. The partial-file case runs on a real `InitRepo` checkout whose `.codex/hooks.json` has `Stop` removed (so `HookSources` names no file), with the fake replaying codex's three-event list from the design probe.
- [ ] 2.2 `cmd/ateam/reviewlaunch.go:158` points `codexHookTrust` at 2.1 (`launchBlockers` passes `context.Background()` or the request's context); `:296-297` appends the warnings to the refusal. Accept: `TestReviewRequestCodexHookTrust` (`cmd/ateam/reviewlaunch_test.go:1081`) gains a case whose stub returns a `modified` warning and asserts it in stderr, and a case with no stub (the real function) on an `InitRepo` checkout with `Stop` removed from `.codex/hooks.json` and the fake `codex` on `PATH`, under herdr: exit 2 naming `turn-end`.
- [ ] 2.3 `codextrust.go:48-49` shortcut reworded for doctor only (D2); spec delta `specs/model-review/spec.md`; `docs/adoption.md:97`, `:312`. Accept: `task spec:check`, `task test:spec`.
- [ ] 2.4 Live `ateam review request --dry-run` under herdr in this worktree, output on the PR, or named skipped with the reason.
- [ ] 2.5 `task verify`, `ateam doctor --check`, `ateam bench --selftest`; quote `scripts/gate-files.sh <pr>` output in the handoff.

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit, hand off `holding`, and arm auto-merge only on the coordinator's message.
