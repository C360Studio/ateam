# Tasks: repo-root-sync-621

## 1. Approval

- [ ] 1.1 Owner approves the proposal and design. Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 D1: `findRepoRoot` walks up for `.git` first, then for `AGENTS.md`, else returns the start directory (premise: `cmd/ateam/main.go:828-843` stats `AGENTS.md` first). Accept: in a temp tree `root/.git` + `root/services/api/AGENTS.md`, from `root/services/api` it returns `root`; with a `.git` file (linked worktree) it returns that directory; with no `.git` anywhere it returns the `AGENTS.md` directory; mutation restoring the `AGENTS.md`-first order gives `detection`.
- [ ] 2.2 D2: `runStateSync` rejects a `--forge` other than `github` / `gitea` (trimmed, any case) with exit 2 and a stderr line naming both, before `state.Refresh` (premise: `main.go:469-496`, `internal/state/forge.go:141-147` returns `nil, nil`). Accept: `--forge typo` and `--forge local` exit 2 and leave `.ateam/state.json` absent in a fresh temp repo; `--forge GitHub` passes validation; mutation dropping the check gives `detection`.
- [ ] 2.3 D3: remove the `/api/handoff` route and `handleHandoff` (premise: `internal/web/server.go:101`, `:594-648`); drop their cases from `server_test.go:69-98` and `restored_ui_test.go:68`. Accept: `POST /api/handoff` answers 404 and writes no handoff; mutation re-registering the route gives `detection`.
- [ ] 2.4 D4: `Load` on a parse failure writes the bytes once to `.ateam/state.json.corrupt-<sha256[:12]>`, prints one stderr line naming it, and returns the default state (premise: `internal/state/state.go:1681-1684`; `state_test.go:278` probe 3 asserts today's refusal and is updated). Accept: after a hook event and an `Update` on a corrupt cache, the side copy holds the exact corrupt bytes, `state.json` parses, and a second `Load` of the same bytes writes no second copy; mutation skipping the copy gives `detection`.
- [ ] 2.5 D5: unknown `/api/*` answers 404 JSON (`server.go:114-123`); `refreshWriterLease` returns without a session id (`internal/hook/hook.go:122-127`); the MCP loop skips any request without an `id` (`internal/mcpserver/server.go:130`); doctor's `violations` is `[]` when empty (`main.go:691,768`). Accept: one test each with a literal expected value.
- [ ] 2.6 Spec delta applied at archive; `task verify` and `ateam doctor --check` green; evidence and the generated-check decision recorded here.

## 3. Close

- [ ] 3.1 After the approving review record: apply the spec delta to `openspec/specs/harness/spec.md`, archive this change in a document-only commit, and arm auto-merge when the coordinator says so.
