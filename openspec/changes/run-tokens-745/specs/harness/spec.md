## ADDED Requirements

### Requirement: Per-run token counts on the board

`GET /api/tokens` SHALL report, per git worktree and host, the token counts the host recorded for sessions working in it (longest containing worktree path), with session count and newest reading time: Claude Code transcript input, cache write, cache read and output, each response once; Codex's last running input, cached and output totals; both labelled `observed format`. The selected Current Ops row SHALL show them, or `unknown` with a reason, never 0.

#### Scenario: Counts per worktree

- **WHEN** a Claude Code response written as three transcript lines with one message id was made in a linked worktree, and a Codex session started in that worktree has running totals 100 then 250 input tokens
- **THEN** that worktree's Claude Code counts include the response once, its Codex input reads 250, and the main checkout's counts include neither

#### Scenario: No matching session

- **WHEN** no Claude Code or Codex session worked in a worktree
- **THEN** its row reads `unknown` with the reason, and no `0` appears for its counts

#### Scenario: Damaged record

- **WHEN** a complete transcript line in a worktree's session cannot be parsed or carries a negative count
- **THEN** that host reads `unknown` on that row naming the file and line, and no partial total is shown
- **AND** an unterminated last line is skipped as still being written
