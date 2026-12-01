## ADDED Requirements

### Requirement: MCP state acts on the caller's checkout

`ateam_state` and `ateam_task` SHALL accept an optional `dir` naming the root of the server's main checkout or of a linked worktree and SHALL act on it. A `dir` that is not such a root SHALL be refused before state is read or written. Without `dir`, when the caller's writer lease, its process alive at any age, is in exactly one other checkout of the repository and not in the server's, `handoff` SHALL be refused naming that checkout and other `ateam_state` actions SHALL warn naming it.

#### Scenario: Handoff from a linked worktree with dir

- **WHEN** the server runs in the main checkout and a session calls `ateam_state` `handoff` with `dir` set to its linked worktree on branch `claude/x`
- **THEN** the handoff is saved under `claude@claude/x` in the worktree's cache and posted on that branch's open PR

#### Scenario: dir outside the repository's checkouts

- **WHEN** `dir` is a subdirectory of a checkout, another repository, or a missing path
- **THEN** the tool returns `isError: true` naming `dir`, and the cache and `writer.json` are unchanged

#### Scenario: Registered worktree path reused by another repository

- **WHEN** a linked worktree was moved with a plain rename and an unrelated repository was created at its old path, which the repository's worktree registration still names
- **THEN** a `dir` naming that path is refused before any read, write or task run, a writer lease there is not counted as one of the caller's checkouts, and the MCP server's exit cleanup leaves that repository's files in place

#### Scenario: Handoff without dir while the session works in a worktree

- **WHEN** no `dir` is given and the caller's writer lease is only in one linked worktree, its process alive, even when it was last refreshed more than 10 minutes ago
- **THEN** `handoff` returns `isError: true` naming that worktree and saves and posts nothing
- **AND** `pickup` answers for the server's checkout with a warning line naming that worktree

#### Scenario: No lease elsewhere

- **WHEN** no `dir` is given and the caller's lease is in the server's checkout, in no checkout, or in more than one
- **THEN** every action behaves as before, with no warning
