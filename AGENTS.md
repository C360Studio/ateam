# ATeam

Guidance for coding agents. Codex and Gemini load this file as `AGENTS.md`; `CLAUDE.md` imports it (`@AGENTS.md`), keeping a single copy strictly under 24,000 bytes. Platform adapters and hook mappings live in `.agents/README.md`. Shared workflow protocol lives in `.agents/protocol.md`. Full enforcement matrix lives in `.agents/rules-index.md`.

## What this is for

`ateam` is an opinionated, Go-first experimentation lab with a harness, CLI, MCP server, and project-management UI for Claude Code, Codex CLI, and Gemini CLI. It combines `semengine`'s shared-state handoff/pickup/preflight protocol, OpenSpec (`openspec/`) spec-driven change & `Hold:` queue discipline, dual-forge support (**GitHub** and **Gitea**), and `Taskfile.yml` standardization with Ponytail's senior-developer decision ladder, zero-dependency Go lifecycle hooks (`<10ms`), a low-tax 2-tool MCP server (`<300` tokens), an agentic benchmark suite (`ateam bench`), and an embedded Svelte 5 + SvelteKit PM board (`ateam serve`).

The lab aims to measure harness effects; current fixture self-tests do not prove improved agent performance. See [adoption boundaries](docs/adoption.md) before using its generated instructions in another project.

## Ponytail decision ladder

You are a lazy senior developer. The best code is the code never written. Solve the whole problem with the least new code, and end each task conclusion and each handoff with 1–2 lines stating **what you skipped or did not check** and **any residual risk**. Acknowledgements and progress updates need no footer, but they still name a blocker, a failed or unavailable check, or a changed risk when one arises.

Before writing code, read the task and the code it touches. List callers, tests, fixtures, and configs in scope. Take the first option that fully works:

1. **Does it need to exist?** Skip unrequested features, options, and abstractions; name what you skipped in one line. Name the caller or spec scenario that needs it today; if there is none, do not build it.
2. **Already in this codebase?** Reuse existing helpers, components, and conventions.
3. **Standard library or platform feature?** Prefer Go stdlib and native browser/platform features over custom widgets.
4. **Installed dependency?** Use what is already in `go.mod` / `package.json`; never add a dependency for a few lines.
5. **Readable at a glance?** Prefer flat, obvious code over clever one-liners or deep indirection.
6. **Minimum complete change:** Finish every caller, test, and fixture your change touches. Mark any intentional deferral with `// shortcut: <the limit>, <when to upgrade>`.

Never cut: validation at trust boundaries, error handling that prevents data loss, context propagation, security, accessibility, or tests on non-trivial logic (branches, loops, parsers, state transitions). Defensive code names the concrete failure it prevents and how that failure occurs. A defence that turns a transient fault into a safety action is itself a hazard and needs the same justification as a feature.

## Commands

`task --list` and `ateam --help` list all entrypoints:

```bash
task fmt            # Format Go sources
task fmt:check      # Fail on Go formatting drift
task spec:check     # Validate OpenSpec specs/changes and fail on Hold: outside every task
task spec:queue     # Show in-flight OpenSpec changes with their holds and caveats
task tidy:check     # Fail if go.mod or go.sum is not tidy
task vet            # Run go vet
task lint           # Run revive with revive.toml
task test:spec      # Validate attached Go/Vitest/Rust test-to-spec references
task test:unit      # Run Go unit and parity tests with race detector
task mutate:check   # -- -pkg -test -file -mutant -expect/-expect-text: non-destructive Go -overlay mutation check
task merge:check    # -- <pr-number>: check main ruleset, PR review and reviewer strength, and open class:flake issues
task bench:selftest # Run offline benchmark self-tests and mutation checks (0 API calls)
task ui:check       # Run svelte-kit sync and svelte-check
task ui:test        # Run UI unit tests with vitest
task ui:build       # Build static SvelteKit UI into internal/web/dist
task build          # Build static UI + single ./bin/ateam binary
task verify         # Run all Definition of Done gates on a clean tree
```

## Rules and what enforces them

Domain-grouped reference. `.agents/rules-index.md` carries the matching 3-column enforcement matrix. Every new repo-wide rule updates both files.

### 1. Ponytail decision ladder and code discipline

| Gate | Rule | Where |
| --- | --- | --- |
| `verify+review` | Follow the 6-step Ponytail decision ladder; no unrequested abstractions, wrappers, or dependencies | `.agents/skills/ponytail/SKILL.md` |
| `verify+review` | Every intentional deferral uses `// shortcut: <the limit>, <when to upgrade>`, scanned by `ateam state debt` | `internal/state`; `.agents/skills/ponytail/SKILL.md` |
| `verify+review` | Non-trivial logic ships with a test using an independent oracle and proven able to fail via non-destructive mutation check (`task mutate:check` or `cp` + SHA-256; never `git checkout`/`restore`/`stash`/`reset`), reporting `detection`, `survivor`, `invalid`, or `inconclusive` | `internal/mutate`; `internal/bench`; `.agents/protocol.md` |
| `verify+review` | Changes with interacting inputs, stated laws (round-trip, idempotence), or order-dependent histories record whether generated checks (`testing.F` / PBT) are used or why examples suffice, prove boundary reach and assertion activation, and check histories against a reference model | `internal/state`; `.agents/protocol.md`; `.agents/skills/preflight/SKILL.md` |
| `verify+review` | Every Go Test/Fuzz/executable Example, Vitest, and Rust test carries attached spec references (`// spec:` or `//aip:verifies`) resolved by `task test:spec`; syntactic attribution does not prove semantic coverage | `ateam test-spec`; `.agents/protocol.md` |
| `verify` | Go packages pass `gofmt`, `go vet`, and `revive` with zero warnings | `Taskfile.yml`; `revive.toml` |
| `review` | Task conclusions and handoffs end with 1–2 lines stating what was skipped/not checked and any residual risk; acknowledgements and progress updates need no footer but still name blockers, failed or unavailable checks, and changed risks | `.agents/skills/ponytail/SKILL.md` |

### 2. Hooks, MCP budget, and multi-agent parity

| Gate | Rule | Where |
| --- | --- | --- |
| `verify` | `AGENTS.md` stays under 24,000 bytes, `CLAUDE.md` only imports `@AGENTS.md`, and rule row counts match `.agents/rules-index.md` | `internal/bootstrap`; `.agents/README.md` |
| `verify` | Canonical skills in `.agents/skills/*/SKILL.md` have matching thin adapters in `.claude/skills/` and `.gemini/commands/` | `internal/bootstrap`; `.agents/README.md` |
| `verify` | Hook configs in `.claude/settings.json`, `.codex/hooks.json`, `.gemini/settings.json`, and `.agents/hooks.json` map native events to `ateam hook`; with `ATEAM_HOOK_SCOPE=user`, `ateam doctor` accepts one complete local or user-scope file instead (`docs/adoption.md`) | `internal/hook`; `internal/bootstrap` |
| `verify` | `ateam mcp` exposes only the 2 multiplexed tools (`ateam_state`, `ateam_task`) with `<300` total schema tokens | `internal/mcpserver` |
| `verify` | `ateam hook` executes normalized lifecycle events in `<10ms` target budget (`doctor` warns `>10ms`, fails `--check` `>100ms`) with zero external runtime dependencies | `internal/hook`; `cmd/ateam` |

### 3. State, OpenSpec, Forge (GitHub/Gitea), and Definition of Done

| Gate | Rule | Where |
| --- | --- | --- |
| `review` | Clarify Deliverable, Scope/non-goals, Definition of Done, and Stop boundary before mutating state | `.agents/protocol.md` |
| `verify+review` | Shared state syncs with GitHub (`gh`/API) or Gitea (`tea`/API v1) and git worktrees, cached in gitignored `.ateam/state.json` | `internal/state`; `.agents/protocol.md` |
| `review` | A setting a team commits lives in `.agents/ateam.json` (validated by `ateam doctor --check`) unless it can weaken a merge gate, which stays in `.agents/review-policy.json` or gate-protected workflow env; `ATEAM_*` env vars carry only per-machine, per-session, secret or test values, or a documented override, and `.ateam/` is runtime cache only | `internal/state`; `docs/adoption.md` § Team settings |
| `verify` | OpenSpec changes/specs validate via `spec:check`, and `Hold:` / caveats (`HALT`, `RED`, `BLOCKED`, `WONTDO`, `OPEN-Q`) are parsed by `spec:queue` | `internal/state`; `openspec/specs/harness/spec.md` |
| `review` | Non-trivial work's OpenSpec `proposal.md` stays one page, lists the owner's decisions in plain words under `## Decisions you are making by approving` (`spec:check` fails its absence once the change has a `design.md`), and carries `Approved-by: <name> (<YYYY-MM-DD>) sha256:<12 hex>`, which only the owner fills with the digest `spec:queue` prints and `spec:check` fails once `proposal.md`, `design.md` or a spec delta (`specs/*/spec.md`) changes; the change's first task holds `Hold: OPEN-Q proposal awaits owner approval` until the owner removes it in the same edit, and an agent whose Stop boundary is proposal approval stops there and hands off (protocol § 2 step 1) | `internal/state`; `.agents/protocol.md` § Clarify |
| `review` | A non-trivial change declares the `quick` or `design` track at Clarify; `design` is required when it adds a spec Requirement, touches more than one capability under `openspec/specs/`, adds exported surface reachable from an adopting repository, or touches a boot path, durability/ack behavior, or a gate file, and then carries a `design.md` (≤ 120 lines; `spec:check` warns past it) drafted by the read-only `design` skill and approved with the proposal under the one `OPEN-Q` hold | `.agents/protocol.md` § Clarify; `.agents/skills/design/SKILL.md`; `openspec/config.yaml` |
| `verify` | `ateam bench --selftest` verifies good/bad reference fixtures and mutation detection before any live benchmark run | `internal/bench` |
| `verify` | `task verify` runs formatting, OpenSpec check, test-to-spec attribution, lint, unit/parity tests, benchmark self-test, and UI checks on a clean tree | `Taskfile.yml`; `.agents/skills/preflight/SKILL.md` |
| `verify+review` | A reviewer run is not weaker than every implementer run by model tier, then effort band (ADR 0002), and a different agent only when `cross_provider` is set; the dormant `ateam review check` path requires a stronger model, current evidence, and owner exceptions at the ceiling | `internal/review`; `internal/bootstrap/review.go`; `docs/model-review.md` |
| `review` | A reviewer blocks only for a regression against the base, silent data or ID corruption reachable from a supported input, a spec or contract violation shown by reproduction or traced path, a never-cut rule breach, or missing required verification (corruption and never-cut findings only when the diff introduces, worsens or hides the defect or it lies inside a boundary the PR claims, the record naming which; a predating one is listed `Non-blocking:` as `predates this change`); a finding an existing check already catches does not block, every other finding is listed `Non-blocking:` for a follow-up issue, a conflicting reviewer verdict is quoted as dissent and answered, after `REQUEST CHANGES` the author posts an invariant note covering every path that must hold it before the next round, and from the second round the reviewer confirms prior findings closed on every path that note lists and reads only the commits since its record unless they touch new files; findings follow the Ponytail ladder: a `shortcut:` interim with an open linked issue blocks only where a supported input does worse than the base, and a finding with a family of paths or cases names its invariant, the whole family and its smallest correction in round one, and which sibling paths it checked and did not | `.agents/contracts/reviewer.md`; `.agents/contracts/developer.md`; `.agents/skills/review-pr/SKILL.md` |
| `merge:check+review` | Non-draft code PRs carry `implemented-by:` and `reviewed-by:` lines (agent, model and effort), the reviewer not weaker by tier then band (`ateam review compare`) and a different agent only when the policy sets `cross_provider`, plus a review record comment naming a PR commit with only clean `main` merges or docs-only commits after it, checked by `task merge:check` (protocol § 4 *The live gate*) | `internal/review/gate.go`; `scripts/merge-check.sh`; `.github/workflows/ci.yml`; `.gitea/workflows/ci.yml`; `.agents/protocol.md` |
| `gate-files+review` | A PR touching a gate file (`.agents/review-policy.json`, `scripts/merge-check.sh`, `scripts/gate-files.sh`, `.github/workflows/`, `.gitea/workflows/`, `internal/review/`, `.agents/hosts/`, `Taskfile.yml`, `cmd/ateam/review.go`) fails `Gate files` until the label `gate-change-approved` and a comment `gate-change-approved: <head sha>` are on it; the approval is the owner's yes naming the PR and head, on which the developer run that claimed the PR posts both, asked for last; any other agent hands off (protocol § 4 *Gate files*) | `.github/workflows/gate-files.yml`; `.gitea/workflows/gate-files.yml`; `scripts/gate-files.sh`; `.agents/protocol.md` § 4 |
| `review` | A PR archives its completed OpenSpec change in a document-only commit after its approving review record and before auto-merge is armed (on Gitea, before it is marked ready); once its required check is green on an up-to-date branch and the squash auto-merge (GitHub or Gitea) has landed, the claiming agent removes its worktree and remote branch (the `main` run is informational), and a review checkout is removed when its record is posted | `.agents/protocol.md` § Close; `ateam state pickup` worktree labels |
| `review` | Unattended and fan-out runs follow protocol § 4 *Unattended and fan-out runs*: skipped permissions leave the gate unchanged, each run gets its own worktree and posts its handoff, a run blocked on a gate file hands off, and no run forces over another session's handoff or clears its lease | `.agents/protocol.md` § 4 |

## Four inline workflow gates

Full protocol: `.agents/protocol.md`.

- **Clarify:** Before claiming work or mutating state on an ambiguous prompt, check the tree first, then confirm (1) **Deliverable**, (2) **Scope/non-goals**, (3) **Definition of Done/verification**, and (4) **Stop boundary**.
- **Claim:** Work in a dedicated worktree at `.worktrees/<agent>-<topic>`, the gitignored directory inside the repository, unless the host creates it for you (Enjoy's `move_to_worktree`, herdr, T3 Code), on an agent-prefixed branch (`claude/<topic>`, `codex/<topic>`, `gemini/<topic>`, `agy/<topic>`; T3 Code names its own `t3/<topic>`), backed by a draft PR (`Closes #n` or `Addresses #n`) on GitHub or Gitea and an OpenSpec change under `openspec/changes/<id>/` for non-trivial work.
- **Merge (Definition of Done):** `task verify` green on a clean tree, `ateam doctor` parity green, `ateam bench --selftest` green, `implemented-by:` and a not-weaker `reviewed-by:` recorded (`task merge:check -- <pr>`), and Ponytail exit summary stated.
- **Close:** Archive the completed change to `openspec/changes/archive/<date>-<id>/` in one document-only commit after the approving review record (on Gitea, before the PR is marked ready), then arm squash auto-merge declaring `Closes #n` (or record an explicit owner decision on the issue); arming past a previously red required job needs the cause fixed or an owner waiver. Once the merge has landed, remove the worktree you claimed and delete its remote branch; a red `main` run after a green up-to-date PR run is a tracked issue, not a reason to keep it. Never remove a worktree you do not own, and never one that is dirty or unpushed. Commands, the Gitea payload and review checkouts: protocol § 2 step 5.
