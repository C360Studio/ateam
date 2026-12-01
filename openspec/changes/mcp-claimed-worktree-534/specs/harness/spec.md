## ADDED Requirements

### Requirement: MCP state acts on the caller's checkout

`ateam_state` and `ateam_task` SHALL accept an optional `dir` naming a checkout root of the server's repository (its main checkout or a linked worktree) and SHALL act on it. A `dir` that is not such a root SHALL be refused before state is read or written. Without `dir`, when the caller's live writer lease is in exactly one other checkout of the repository and not in the server's, `handoff` SHALL be refused naming that checkout and other `ateam_state` actions SHALL warn naming it.

#### Scenario: Handoff from a linked worktree with dir

- **WHEN** the server runs in the main checkout and a session calls `ateam_state` `handoff` with `dir` set to its linked worktree on branch `claude/x`
- **THEN** the handoff is saved under `claude@claude/x` in the worktree's cache and posted on that branch's open PR

#### Scenario: dir outside the repository's checkouts

- **WHEN** `dir` is a subdirectory of a checkout, another repository, or a missing path
- **THEN** the tool returns `isError: true` naming `dir`, and the cache and `writer.json` are unchanged

#### Scenario: Handoff without dir while the session works in a worktree

- **WHEN** no `dir` is given and the caller's live writer lease is only in one linked worktree
- **THEN** `handoff` returns `isError: true` naming that worktree and saves and posts nothing
- **AND** `pickup` answers for the server's checkout with a warning line naming that worktree

#### Scenario: No lease elsewhere

- **WHEN** no `dir` is given and the caller's lease is in the server's checkout, in no checkout, or in more than one
- **THEN** every action behaves as before, with no warning
