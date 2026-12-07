# Proposal: mcp-coordinator-loop-642
Approved-by:
Judged-by: codex (gpt-6-astra, medium) sha256:de2ee4a7568d

## Track

`design`: it adds a spec Requirement and exported surface reachable from adopting repositories (a global `-C <dir>` CLI flag and three `ateam_state` MCP actions). It touches no gate file: `.agents/hosts/herdr.toml` needs no edit (design.md, Context).

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **D1. The MCP state tool gains sync, next and queue check** (recommended). A coordinator can run its whole loop through the MCP tool, which hosts like agy run with no approval prompt. The tool's description grows by about fifteen tokens and stays under its 300-token budget. The other option adds nothing and leaves the coordinator on shell commands.
- **D2. MCP sync does exactly what the CLI sync does, commit statuses included** (recommended). Switching a coordinator from the shell to MCP changes nothing about what the forge shows. The other option skips commit statuses from MCP, so status checks on pull requests go stale when the coordinator uses MCP.
- **D3. Every ateam command accepts a leading folder option, as git does** (recommended). A coordinator in the main checkout runs one command against its worktree instead of changing folder first and chaining the command, so a single "always allow" rule covers it. A folder that does not exist is an error before anything runs. The other option relies on MCP's existing folder argument and leaves shell users chaining commands.
- **D4. The coordinate skill tells coordinators to run each ateam, gh and hc command on its own, never chained or substituted** (recommended). It also prefers the MCP actions when they are available. The agy settings guide keeps the allow list it already ships and gains one line saying why chains still prompt. The other option also narrows the guide's gh rule to read, comment and edit subcommands; that costs about ten more rules, and gh can still merge through its general API command.

## Why

#642: in agy (and Claude Code) a prefix "always allow" rule matches only a single unchained command. The coordinate skill's loop (`ateam state sync`, `next`, `queue-check`) runs from `.worktrees/<agent>-coordinator`, so agents emit `cd … && ateam …`, which prompts on every turn; MCP calls do not prompt, but `ateam_state` lacks those three actions.

## What Changes

1. `internal/mcpserver/server.go`: add `sync`, `next`, `queue_check` and a `milestone` string to `ateam_state`; move the CLI sync body into `internal/state` so both call it.
2. `cmd/ateam/main.go`: a leading `-C <dir>` resolves the repository root from `<dir>`.
3. `.agents/skills/coordinate/SKILL.md`, `docs/mcp.md`, `docs/adoption.md`, `ateam --help`: the prefix-clean rule and the new surface.
4. Spec delta: one harness Requirement with three scenarios.

## Scope & Non-Goals

- **In-bounds:** the files above, their tests, this change's spec delta.
- **Non-goals:** a third MCP tool; `--forge` on MCP sync; changing `.agents/hosts/*.toml`; agy's sandbox or trust dialog (#539).

## Definition of Done

- Tests for each new MCP action, the `milestone` argument, `-C` (valid, missing, non-directory) and the schema budget, each shown able to fail by `task mutate:check` (`detection`).
- `task verify` and `ateam doctor --check` green; change archived per the Close rule.
