## ADDED Requirements

### Requirement: Per-run token counts on the board

`GET /api/tokens` SHALL report, for every git worktree, each host in the fixed host order: Claude Code transcript and Codex session-log token totals of sessions in that worktree (longest containing path; Claude by each response's folder, Codex by the session's initial folder), with session count and newest reading time, labelled `observed format`, or `unknown` with a reason; Antigravity and Gemini CLI always `unknown`. The selected Current Ops row SHALL show them, a missing figure never as 0.

#### Scenario: Counts per worktree

- **WHEN** a Claude Code response written as three transcript lines with one message id was made in a linked worktree, and a Codex session started in that worktree has running totals 100 then 250 input tokens and later moves to the main checkout
- **THEN** that worktree's Claude Code counts include the response once, its Codex input reads 250, and the main checkout's counts include neither

#### Scenario: Hosts reported independently

- **WHEN** a worktree was worked by both Claude Code and Codex
- **THEN** its row shows both hosts' counts and also shows Antigravity and Gemini CLI as `unknown: per-run token source not implemented`

#### Scenario: No matching session, and recorded zero

- **WHEN** no Claude Code session worked in a worktree, and a Codex session there recorded 0 cached input tokens
- **THEN** Claude Code reads `unknown` with the reason, and Codex cached input reads `0`

#### Scenario: Damaged record

- **WHEN** a complete transcript line with a readable folder in one worktree carries a negative count
- **THEN** Claude Code reads `unknown` on that worktree naming the file and line, other worktrees keep their counts, and no partial total is shown
- **AND** an unterminated last line is skipped as still being written

#### Scenario: Damage that cannot be placed

- **WHEN** a complete transcript line has no readable folder, or a Codex session log cannot be opened or has no valid session header
- **THEN** that host reads `unknown` on every worktree, naming the file
