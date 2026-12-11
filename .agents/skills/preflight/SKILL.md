---
name: preflight
description: >-
  Select and execute Taskfile verification gates for the current diff and record reproducible evidence.
  Use before implementation pushes, handoffs, or concluding a task.
---

# Verify Changes (Preflight)

From [the shared protocol](../../protocol.md), read § 2 step 4 (Verify), § 3 and *Test-to-spec attribution*. If your protocol has no such numbered sections, read all of it. One `Taskfile.yml` entrypoint serves local verification, MCP (`ateam_task`), and CI.

## 1. Select Gates by Diff Scope

Inspect `git status --short` and `git diff --stat` before choosing gates:

- **Test or specification changes:** `task test:spec`. The gate proves only syntax and target existence, so check yourself that each reference matches the test's assertions.
- **Docs or skill definitions only:** `task fmt:check`, `ateam doctor --check`, and `git diff --check`
- **Go packages (`cmd/`, `internal/`):** `task fmt:check`, `task vet`, `task lint`, `task test:unit`, and `task mutate:check` for non-trivial refusals/branches
- **SvelteKit UI (`ui/`):** `task ui:check`, `task ui:test`, `task ui:build`
- **Before any push or completion (Full 4-Gate DoD):** `task verify`
- **Fresh checkout or worktree:** run `npm ci --prefix ui` before the first `task verify`; `test:spec` needs TypeScript from `ui/node_modules` and stops without it.
- **Before a handoff:** `ateam state queue-check` lists queue findings (stale blocker or decision labels, unplaced issues, overloaded or finished milestones). It is advice and never fails; name any finding your work caused or can fix in the handoff.

Run gates with the `ateam_task` MCP tool (`{"target": "verify"}`) or `task verify`.

## 2. Record Evidence

Evidence counts only for the `HEAD` SHA (or reproducible dirty snapshot) it measured:

- Record the exact command, exit status, and tested SHA.
- For changes touching parsers, laws, histories, or refusal guards, record the 6-line testing block (`Decision`, `Rule`, `Inputs`, `Run` with seed/completed checks and seed replay vs. `-fuzz` exploration separated, `Mutation` verdict from `task mutate:check`, and `Not covered`).
- Never report historical green before later edits as current proof, and never report a `survivor` or `inconclusive` mutation run as a `detection`.
- End your conclusion with Ponytail's 1–2 line summary: **what was skipped or not checked** and **any residual risk**.
