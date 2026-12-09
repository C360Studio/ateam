# Tasks: run-tokens-745

## 1. Approval

- [x] 1.1 Owner approves `proposal.md` and `design.md`. Done: owner "745: yes" at sha256:a34e5ee21470 (PR #762 comment 7559248446, relayed by the coordinator), after judge approval (comment 7559225358).

## 2. Readers

- [x] 2.1 Codex totals (D2): extend the scan at `internal/usage/codex.go:132-160` to keep each file's `session_meta` `cwd` and last `info.total_token_usage` with its timestamp; `null` `info` skipped; usage host result unchanged. Accept: existing `codex_test.go` green; new fixture test with literal totals. Done: `scanCodexFile` serves both readers; usage tests unchanged and green; `TestTokensRecordedFixtures`.
- [x] 2.2 Claude transcripts (D1, D6): new `internal/usage/transcripts.go` reading `assistant` usage under the projects folder (`$CLAUDE_CONFIG_DIR` or `~/.claude`), slug-prefix filtered, deduped by `message.id`, subagents included, unterminated last line skipped; `message.id`, `cwd`, counts and timestamps validated; damage with a readable `cwd` → unknown on that worktree, without one or an unopenable file → unknown on every worktree (D6); recorded 0 kept distinct from absent. Accept: fixture test with hand-derived sums and each damage case. Done: `internal/usage/transcripts.go`; `TestTokensRecordedFixtures`, `TestTokensDamage`, `TestTokensTornLastLineAndUnreadableFile`, `TestTokensRecordedZeroAndAbsent`. Cross-file deduplication in the report made a per-file one redundant (mutation survivor), so it was removed.
- [x] 2.3 Matching and memo (D3, D5): longest worktree path containing `cwd`; per-file memo keyed by size and modification time inside the `Reader` cache (premise `internal/usage/usage.go:47-79`). Path-component containment; Codex by initial `cwd`; all four hosts per worktree, Antigravity and Gemini CLI `unknown: per-run token source not implemented` (D4). Accept: nested-worktree, `/a/b` vs `/a/bc`, move-into-worktree, Codex moving after start, outside-every-worktree, mixed-host and changed-file-only tests (open-count seam); seeded `testing.F` history check (splits, moves, appends, truncations, removals) against a test-owned reference model, seed and boundary hits recorded in the PR. Done: `owner`, `fileMemo`; `TestTokenOwnerByPathComponents`, `TestFileMemoRescansOnlyChangedFiles`, `TestTokensHostsReportedIndependently`, `TestTokenHistories` (seeds 1-60) and `FuzzTokenHistories`; evidence in the PR.

## 3. Route and board

- [x] 3.1 `GET /api/tokens` beside `handleUsage` (premise `internal/web/server.go:111,818-824`), same read guard, worktree paths from the board's state. Accept: handler test for unauthenticated refusal and a report. Done: `handleTokens`, `state.ListWorktrees`; `TestTokensEndpoint`.
- [x] 3.2 `ui/src/lib/tokens.ts` types, formatting, loader on `createUsageLoader`/`startUsageRefresh` (premise `ui/src/lib/usage.ts:121,156`); `SessionFacts.svelte` (premise `:1-30`) shows four host rows with the retained-transcripts note. Accept: Vitest literals; "unknown" with reason, no `0` for missing, recorded `0` shown. Done: `ui/src/lib/tokens.ts`, `RunTokens.svelte` mounted under Session facts (a sibling component, not inside `SessionFacts.svelte`, so it keeps its own refresh); the loader is the usage loader generalised as `createJsonLoader`; `tokens.test.ts`.
- [x] 3.3 Playwright: the existing e2e fixture env gains a recorded Claude projects folder and Codex rollout; a journey asserts the selected row's counts. Accept: `task ui:e2e` green. Done: `ui/e2e/tokens.spec.ts`; `fixtures.ts` sets `CLAUDE_CONFIG_DIR` to a throwaway folder holding `e2e/tokens/claude-session.jsonl`.
- [x] 3.4 Spec delta; every new test cites it. Accept: `task test:spec`, `task spec:check` green. Done.
- [x] 3.5 Mutation evidence (protocol § 3): duplicate `message.id` counted twice; shorter-path match; bad line skipped instead of unknown; unchanged file reread; missing count rendered `0`. Accept: outcomes recorded in the PR. Done: outcomes in the PR.

## 4. Close

- [x] 4.1 `task verify`, `task ui:e2e`, `ateam doctor --check` green; evidence in the PR. Done: green at 5dc9920 (ui:e2e at 3c6718c, the last code-visible change); evidence in PR #762.
- [x] 4.2 After the approving review record, archive this change in a document-only commit and hand off `holding`. Done: archived after the approving record (codex (gpt-6-astra, medium), APPROVE at 5dc9920, PR #762 comment 7560645785); the coordinator released the PR to arm directly.

## 5. Review round 1 (REQUEST CHANGES at 64d19d9, PR #762 comment 7559882321)

- [x] 5.1 R1: judge every complete line in both scanners, whatever its spacing; a line that is not a JSON object with a string `type` is damage, placed by its readable folder (Claude) or the session's (Codex); unterminated tail still exempt; the Codex usage reading unchanged (premise `internal/usage/transcripts.go:142`, `internal/usage/codex.go:181` at 64d19d9). Accept: `TestTokensJudgeEveryCompleteLine` failed first, then passes; mutation evidence in the PR.
- [x] 5.2 R2: every total bounded at 2^53-1 before addition, reported unknown with the count's name past it; the board shows only safe integers (premise `internal/usage/tokens.go:258`, `ui/src/lib/tokens.ts` `formatCount` at 64d19d9). Accept: `TestTokensUnrepresentableTotals` (both hosts, every count) and the `formatCount` test failed first, then pass; mutation evidence in the PR.

## 6. Review round 2 (REQUEST CHANGES at f583672, PR #762 comment 7560296194)

- [x] 6.1 R1 (Codex path): token accounting classifies every complete Codex line by its decoded envelope, apart from the `"token_count"` byte filter, which now gates only the unchanged usage reading; an `event_msg` whose payload is not an object or whose `type` is absent, null, non-string or empty is damage for the session; an escaped `token_count` spelling is a total (premise `internal/usage/codex.go:182-185,197-208,240` at f583672). Accept: `TestTokensCodexPayloadType` failed first (6 subtests, via `go test -overlay` with the f583672 `codex.go`), then passes with its controls (ordinary event, other record types, unterminated tail); mutation evidence in the PR.
