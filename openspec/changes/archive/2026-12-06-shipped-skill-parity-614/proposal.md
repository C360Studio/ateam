# Proposal: shipped-skill-parity-614
Approved-by: Coby Leuschke (2026-12-06) sha256:bb607e385eb3

## Track

`quick`: shipped instruction text in `internal/bootstrap/templates.go`, the repository's `handoff` and `pickup` skills, and a parity test in `internal/bootstrap`. It adds no Requirement, changes no spec, adds no command, flag, file or setting, and touches no gate file, boot path or durability path.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **D1. How the shipped `handoff` and `pickup` skills match this repository's** (recommended: byte-identical). `ateam init` writes the same two files this repository uses, so an adopter's agent gets the `"dir": "<worktree root>"` instruction and the herdr writer-lease checks, and a test fails if the two copies ever differ, as it already does for `coordinate`, `prepare`, `review-pr` and `design`. The repository copies say "GitHub/Gitea" where they now say "GitHub" only. The other option keeps the shorter shipped text and pins only the `dir` sentence in both copies.
- **D2. What the shipped `AGENTS.md` gains** (recommended: the "Never cut:" sentence and a short *Four inline workflow gates* section). An adopter's `AGENTS.md` then carries the never-cut list the shipped reviewer contract blocks on, and the four gates (Clarify, Claim, Merge, Close) the shipped protocol says it inlines, each one line pointing at the protocol. About 1.5 KB more in a 9.4 KB file. The other option deletes "and inline the four workflow gates" from the protocol's line 3 (both copies) and adds only "Never cut:".

## Why

#614, from the 2026-12-03 whole-repository review: #548 added the `dir` instruction to the repository's `handoff` and `pickup` skills but not to `templates.go`, so an adopter's agent in a claimed worktree records its handoff in the slot of the checkout the MCP client started in. The shipped protocol says `AGENTS.md` inlines the workflow gates; the shipped `AGENTS.md` does not, and lacks the "Never cut:" sentence the shipped reviewer contract cites.

## What Changes

1. `templates.go` `handoff` and `pickup` bodies become the repository files' text (D1); the repository copies take "GitHub/Gitea".
2. `templates.go` `defaultAgentsMD` gains "Never cut:" and the four gates (D2).
3. The existing shipped == repository test is extended to both skills, and a comment names the files deliberately richer in the repository: `AGENTS.md`, `.agents/README.md`, `.agents/rules-index.md`, `.agents/protocol.md`, and the `ponytail` and `preflight` skills (this repository's Go/Svelte gates, commands and enforcement paths).

## Scope & Non-Goals

- **In-bounds:** the files above and any wording test that pins a changed sentence.
- **Non-goals:** a description for `dir` in the MCP schema (`internal/mcpserver/server.go`; it spends the `<300`-token budget); making the richer files identical; the protocol's other drift.

## Definition of Done

- Parity test covers both skills; a mutation removing the `dir` sentence from the shipped copy gives `detection`.
- `task verify`, `ateam doctor --check` green.
