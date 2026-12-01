# Proposal: agy-session-identity-540
Approved-by: Coby Leuschke (2026-12-01) sha256:972e1f0d02a2

## Track

`quick`: it adds no Requirement (it adds one scenario to *Default-branch handoff freshness follows the remote tip* and one to *Prune finished worktrees the caller owns*), touches one capability (`harness`), adds no flag, command or API (two host environment variables join the existing caller lookups, and one branch prefix the code already recognises joins the documented list), and touches no gate file, boot path or durability path.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **An Antigravity tool shell identifies its session by `ANTIGRAVITY_CONVERSATION_ID`** (recommended). After this, `ateam state handoff`, `pickup`, `prune` and the lease checks run from inside `agy` carry that id, so a handoff no longer warns `written without a session id` and no longer holds its slot against every session. It is read last, after `ATEAM_SESSION_ID` and the Claude, Codex and Gemini ids, as those are read today. The premise, not checked here: it equals the `conversationId` the `agy` hooks already write to the writer lease; the issue saw both, but did not compare them.
- **`ANTIGRAVITY_AGENT` set to any non-empty value resolves the caller as `agy`** (recommended), after `ATEAM_AGENT` and the Claude, Codex and Gemini checks, matching `ateam hook --agent agy`. After this, `ateam state prune` from inside `agy` prunes `agy/*` worktrees without `--agent`.
- **`agy/<topic>` is Antigravity's branch prefix, and prune keeps one prefix per agent** (recommended). The protocol, `AGENTS.md` and the generated templates list `agy/<topic>` beside `claude/`, `codex/` and `gemini/`; the code already infers `agy` from `agy/*` and from `agy-review-pr-<n>` checkouts. An `agy` run still records `implemented-by:` / `reviewed-by:` as `gemini (<model>, <effort>)`, as `docs/model-review.md` already says, since the review gate ranks models, not hosts. The other option, from the issue, is that `agy` claims `gemini/<topic>` and prune lets `agy` own `gemini/*` too; that makes a Gemini CLI session's finished worktrees removable by an `agy` session, and the lease and handoff checks are the only thing left between them.

## Why

#540: inside `agy`, `ResolveEnvSessionID` and `resolveAgentFromEnv` (`internal/state/state.go:686`, `:1374`) read no `ANTIGRAVITY_*` variable, so a CLI handoff is written with `session_id: null` and `ateam state prune` resolves the caller as `agent` and keeps every worktree. The docs list no `agy/` prefix, while hooks, leases and prune already use `agy`.

## What Changes

1. `resolveAgentFromEnv` maps a non-empty `ANTIGRAVITY_AGENT` to `agy`; `ResolveEnvSessionID` appends `ANTIGRAVITY_CONVERSATION_ID`.
2. `agy/<topic>` joins the branch-prefix lists in `AGENTS.md`, `.agents/protocol.md`, `.agents/skills/pickup/SKILL.md`, `docs/daily-use.md`, and the protocol templates (`internal/bootstrap/templates.go`, `internal/bootstrap/reviewrecord.go`); `docs/model-review.md` gains one line that the `agy/` branch prefix and the `gemini` review identity differ by design.
3. Spec delta for the two scenarios above.

## Scope & Non-Goals

- **In-bounds:** the two functions in `internal/state/state.go` and their tests, the docs and templates named above, this change's spec delta.
- **Non-goals:** `internal/mcpserver/` and the MCP root (PR #548, #534); `PopulateMCPProvenance` (PR #549, #535); the writer-lease rekey (#537); a host nested inside another host (which variable wins when both sets are present); accepting `agy:` in `ateam review compare` or the PR lines; `queue-check`, which resolves no caller.

## Definition of Done

- Tests with Claude, Codex, Gemini and `ATEAM_*` variables cleared: `ANTIGRAVITY_AGENT=1` resolves `agy`, and `ATEAM_AGENT` still wins over it; `ANTIGRAVITY_CONVERSATION_ID` resolves as the session id, and `ATEAM_SESSION_ID` still wins over it; a CLI handoff under them lands in `agy@<branch>` with that session id and no warning; prune with no `--agent` under `ANTIGRAVITY_AGENT=1` would remove a finished `agy/<topic>` worktree and keeps `gemini/<topic>`. `task mutate:check` shows `detection` with each new lookup removed.
- `task verify`, `ateam doctor --check`, `ateam bench --selftest` green; change archived per the Close rule.
