package bootstrap

const claudeSettingsJSON = `{
  "autoCompactWindow": 500000,
  "hooks": {
    "SessionStart": [
      {
        "hooks": [
          {
            "type": "command",
            "command": "ateam hook --event session-start --agent claude"
          }
        ]
      }
    ],
    "UserPromptSubmit": [
      {
        "hooks": [
          {
            "type": "command",
            "command": "ateam hook --event before-prompt --agent claude"
          }
        ]
      }
    ],
    "PreCompact": [
      {
        "hooks": [
          {
            "type": "command",
            "command": "ateam hook --event pre-compact --agent claude"
          }
        ]
      }
    ],
    "Stop": [
      {
        "hooks": [
          {
            "type": "command",
            "command": "ateam hook --event turn-end --agent claude"
          }
        ]
      }
    ]
  }
}
`

const codexHooksJSON = `{
  "hooks": {
    "SessionStart": [
      {
        "hooks": [
          {
            "type": "command",
            "command": "ateam hook --event session-start --agent codex"
          }
        ]
      }
    ],
    "UserPromptSubmit": [
      {
        "hooks": [
          {
            "type": "command",
            "command": "ateam hook --event before-prompt --agent codex"
          }
        ]
      }
    ],
    "PreCompact": [
      {
        "hooks": [
          {
            "type": "command",
            "command": "ateam hook --event pre-compact --agent codex"
          }
        ]
      }
    ],
    "Stop": [
      {
        "hooks": [
          {
            "type": "command",
            "command": "ateam hook --event turn-end --agent codex"
          }
        ]
      }
    ]
  }
}
`

const geminiSettingsJSON = `{
  "context": {
    "fileName": "AGENTS.md"
  },
  "model": {
    "chatCompression": {
      "contextPercentageThreshold": 0.5
    }
  },
  "hooks": {
    "SessionStart": [
      {
        "hooks": [
          {
            "type": "command",
            "command": "ateam hook --event session-start --agent gemini"
          }
        ]
      }
    ],
    "BeforeAgent": [
      {
        "hooks": [
          {
            "type": "command",
            "command": "ateam hook --event before-prompt --agent gemini"
          }
        ]
      }
    ],
    "PreCompress": [
      {
        "hooks": [
          {
            "type": "command",
            "command": "ateam hook --event pre-compact --agent gemini"
          }
        ]
      }
    ],
    "AfterAgent": [
      {
        "hooks": [
          {
            "type": "command",
            "command": "ateam hook --event turn-end --agent gemini"
          }
        ]
      }
    ]
  },
  "mcpServers": {
    "ateam": {
      "command": "ateam",
      "args": ["mcp"]
    }
  }
}
`

const codexMCPConfig = `model_context_window = 500000
model_auto_compact_token_limit = 450000

[mcp_servers.ateam]
command = "ateam"
args = ["mcp"]
`

const claudeMCPJSON = `{
  "mcpServers": {
    "ateam": {
      "type": "stdio",
      "command": "ateam",
      "args": ["mcp"]
    }
  }
}
`

const defaultAgentsMD = `# Repository Agent Instructions

ATeam is an opinionated harness primarily grounded in Go development. Initialization uses the same templates for all project languages; it does not detect language support or create a Taskfile. Review and adapt these instructions before adoption. ateam mutate checks only non-test .go source (Rust adopters use cargo-mutants; see https://github.com/C360Studio/ateam/blob/main/docs/adoption.md#rust-repositories); verification targets belong to the adopting project. Shortcut scanning covers only .go, .ts, .js, .svelte, .sh, .yml, .yaml, .rs, and .py files (excluding Go tests, .test.ts files, and target, .venv, and ` + "`__pycache__`" + ` directories; Dockerfile and .toml are not scanned). Other languages are not validated as complete workflows. Ponytail modes change injected guidance, not model settings or guaranteed compliance. Use across the repositories that adopt it, not a built-in measurement, is the evidence for what works.

Guidance for coding agents. Codex and Gemini load this file as ` + "`AGENTS.md`" + `; ` + "`CLAUDE.md`" + ` imports it (` + "`@AGENTS.md`" + `), keeping a single copy strictly under 24,000 bytes.

## Ponytail decision ladder

You are a lazy senior developer. The best code is the code never written. Solve the whole problem with the least new code, and end each task conclusion and each handoff with 1–2 lines stating **what you skipped or did not check** and **any residual risk**. Acknowledgements and progress updates need no footer, but they still name a blocker, a failed or unavailable check, or a changed risk when one arises.

1. **Does it need to exist?** Skip unrequested features, options, and abstractions. Name the caller or spec scenario that needs it today; if there is none, do not build it. This cuts mechanism, not capability: an input or use your users already have is a need with or without a spec scenario, and declaring it unsupported is the owner's scope cut, raised as OPEN-Q with the fix's cost.
2. **Already in this codebase?** Reuse existing helpers, components, and conventions.
3. **Standard library or platform feature?** Prefer the project language’s standard library and native platform features.
4. **Installed dependency?** Use what is already in ` + "`go.mod`" + ` / ` + "`package.json`" + `; never add a dependency for a few lines.
5. **Readable at a glance?** Prefer flat, obvious code over clever one-liners.
6. **Minimum complete change:** Finish every caller, test, and fixture your change touches. Mark any intentional deferral with ` + "`// shortcut: <the limit>, <when to upgrade>`" + `.

Never cut: validation at trust boundaries, error handling that prevents data loss, context propagation, security, accessibility, or tests on non-trivial logic (branches, loops, parsers, state transitions). Defensive code names the concrete failure it prevents and how that failure occurs. A defence that turns a transient fault into a safety action is itself a hazard and needs the same justification as a feature.

## Rules and what enforces them

### 1. Ponytail decision ladder and code discipline

| Gate | Rule | Where |
| --- | --- | --- |
| ` + "`verify+review`" + ` | Follow the 6-step Ponytail decision ladder; no unrequested abstractions, wrappers, or dependencies | ` + "`.agents/skills/ponytail/SKILL.md`" + ` |
| ` + "`verify+review`" + ` | Every intentional deferral uses ` + "`// shortcut: <the limit>, <when to upgrade>`" + `, scanned by ` + "`ateam state debt`" + ` | ` + "`.agents/skills/ponytail/SKILL.md`" + ` |
| ` + "`verify+review`" + ` | Non-trivial logic ships with a test using an independent oracle and proven able to fail via non-destructive mutation check (` + "`ateam mutate`" + ` or ` + "`cp`" + ` + SHA-256; never ` + "`git checkout`" + `/` + "`restore`" + `/` + "`stash`" + `/` + "`reset`" + `), reporting ` + "`detection`" + `, ` + "`survivor`" + `, ` + "`invalid`" + `, or ` + "`inconclusive`" + ` | ` + "`.agents/protocol.md`" + ` |
| ` + "`verify+review`" + ` | Changes with interacting inputs, stated laws (round-trip, idempotence), or order-dependent histories record whether generated checks (fuzz or property tests, e.g. Go ` + "`testing.F`" + `, Rust ` + "`proptest`" + `) are used or why examples suffice, prove boundary reach and assertion activation, and check histories against a reference model | ` + "`.agents/protocol.md`" + ` |
| ` + "`" + `verify+review` + "`" + ` | Every Go Test/Fuzz/executable Example, Vitest, and Rust test carries attached spec references (` + "`" + `// spec:` + "`" + ` or ` + "`" + `//aip:verifies` + "`" + `) resolved by ` + "`" + `ateam test-spec` + "`" + `; syntactic attribution does not prove semantic coverage | ` + "`" + `ateam test-spec` + "`" + `; ` + "`" + `.agents/protocol.md` + "`" + ` |
| ` + "`verify`" + ` | Source passes the project's formatter, vet and linter with zero warnings (Go: ` + "`gofmt`" + `, ` + "`go vet`" + `, ` + "`revive`" + `; Rust: ` + "`rustfmt`" + `, ` + "`clippy`" + `) | ` + "`Taskfile.yml`" + ` |
| ` + "`review`" + ` | Task conclusions and handoffs end with 1–2 lines stating what was skipped/not checked and any residual risk; acknowledgements and progress updates need no footer but still name blockers, failed or unavailable checks, and changed risks | ` + "`.agents/skills/ponytail/SKILL.md`" + ` |

### 2. Hooks, MCP budget, and multi-agent parity

| Gate | Rule | Where |
| --- | --- | --- |
| ` + "`verify`" + ` | ` + "`AGENTS.md`" + ` stays under 24,000 bytes, ` + "`CLAUDE.md`" + ` only imports ` + "`@AGENTS.md`" + `, and rule row counts match ` + "`.agents/rules-index.md`" + ` | ` + "`.agents/README.md`" + ` |
| ` + "`verify`" + ` | Canonical skills in ` + "`.agents/skills/*/SKILL.md`" + ` have matching thin adapters in ` + "`.claude/skills/`" + ` and ` + "`.gemini/commands/`" + ` | ` + "`.agents/README.md`" + ` |
| ` + "`verify`" + ` | Hook configs in ` + "`.claude/settings.json`" + `, ` + "`.codex/hooks.json`" + `, ` + "`.gemini/settings.json`" + `, and ` + "`.agents/hooks.json`" + ` map native events to ` + "`ateam hook`" + `; with ` + "`ATEAM_HOOK_SCOPE=user`" + `, ` + "`ateam doctor`" + ` also accepts one complete local or user-scope file (` + "`.claude/settings.local.json`" + `, ` + "`~/.claude/settings.json`" + `, ` + "`~/.codex/hooks.json`" + `, ` + "`~/.gemini/settings.json`" + `) and names the file under ` + "`hook_sources`" + ` | ` + "`.agents/README.md`" + ` |
| ` + "`verify`" + ` | ` + "`ateam mcp`" + ` exposes only the 2 multiplexed tools (` + "`ateam_state`" + `, ` + "`ateam_task`" + `) with ` + "`<300`" + ` total schema tokens | ` + "`.agents/README.md`" + ` |
| ` + "`verify`" + ` | ` + "`ateam hook`" + ` executes normalized lifecycle events in ` + "`<10ms`" + ` target budget (` + "`doctor`" + ` warns ` + "`>10ms`" + `, fails ` + "`--check`" + ` ` + "`>100ms`" + `) with zero external runtime dependencies | ` + "`.agents/README.md`" + ` |

### 3. State, OpenSpec, Forge (GitHub/Gitea), and Definition of Done

| Gate | Rule | Where |
| --- | --- | --- |
| ` + "`review`" + ` | Clarify Deliverable, Scope/non-goals, Definition of Done, and Stop boundary before mutating state | ` + "`.agents/protocol.md`" + ` |
| ` + "`verify+review`" + ` | Shared state syncs with GitHub (` + "`gh`" + `/API) or Gitea (` + "`tea`" + `/API v1) and git worktrees, cached in gitignored ` + "`.ateam/state.json`" + ` | ` + "`.agents/protocol.md`" + ` |
| ` + "`verify`" + ` | OpenSpec changes/specs validate via ` + "`spec:check`" + `, and ` + "`Hold:`" + ` / caveats (` + "`HALT`" + `, ` + "`RED`" + `, ` + "`BLOCKED`" + `, ` + "`WONTDO`" + `, ` + "`OPEN-Q`" + `) are parsed by ` + "`spec:queue`" + ` | ` + "`openspec/`" + ` |
| ` + "`review`" + ` | Non-trivial work's OpenSpec ` + "`proposal.md`" + ` stays one page (≤ 60 lines; ` + "`spec:check`" + ` warns past it), lists the owner's decisions in plain words under ` + "`## Decisions you are making by approving`" + ` (` + "`spec:check`" + ` fails its absence once the change has a ` + "`design.md`" + `), and carries ` + "`Approved-by:`" + `, empty until the owner's own words fill ` + "`<name> (<YYYY-MM-DD>) sha256:<12 hex>`" + `, the digest ` + "`spec:queue`" + ` prints, which ` + "`spec:check`" + ` fails once ` + "`proposal.md`" + ` or ` + "`design.md`" + ` changes; the change's first task holds ` + "`Hold: OPEN-Q proposal awaits owner approval`" + ` until that same edit removes it, and an agent whose Stop boundary is proposal approval stops there and hands off | ` + "`.agents/protocol.md`" + ` |
| ` + "`" + `review` + "`" + ` | A non-trivial change declares the ` + "`" + `quick` + "`" + ` or ` + "`" + `design` + "`" + ` track at Clarify; ` + "`" + `design` + "`" + ` is required when it adds a spec Requirement, touches more than one capability under ` + "`" + `openspec/specs/` + "`" + `, adds exported surface reachable from an adopting repository, or touches a boot path, durability/ack behavior, or a gate file, and then carries a ` + "`" + `design.md` + "`" + ` (≤ 120 lines; ` + "`" + `spec:check` + "`" + ` warns past it) drafted by the read-only ` + "`" + `design` + "`" + ` skill and approved with the proposal under the one ` + "`" + `OPEN-Q` + "`" + ` hold | ` + "`" + `.agents/protocol.md` + "`" + ` § Clarify; ` + "`" + `.agents/skills/design/SKILL.md` + "`" + ` |
| ` + "`verify`" + ` | ` + "`task verify`" + ` runs the project's own checks plus ` + "`ateam state spec-check`" + `, ` + "`ateam test-spec`" + ` and ` + "`ateam doctor --check`" + ` | ` + "`Taskfile.yml`" + ` |
| verify+review | Review requires an independent reviewer not weaker than every implementer by model tier, then effort band, optional provider separation and current trusted-base evidence; the dormant configured path adds scoped owner ceiling exceptions | ateam review; .agents/contracts/reviewer.md |
` + agentsMergeCheckRow + `
` + closeRuleRow + `

` + agentsWorkflowGates

// agentsWorkflowGates inlines the protocol's four workflow gates, which the shipped protocol says AGENTS.md carries.
const agentsWorkflowGates = `## Four inline workflow gates

Full protocol: ` + "`.agents/protocol.md`" + ` § 2.

- **Clarify:** Before claiming work or mutating state on an ambiguous prompt, check the tree first, then confirm (1) **Deliverable**, (2) **Scope/non-goals**, (3) **Definition of Done/verification**, and (4) **Stop boundary**.
- **Claim:** Work in a dedicated worktree at ` + "`.worktrees/<agent>-<topic>`" + ` on an agent-prefixed branch (` + "`claude/<topic>`" + `, ` + "`codex/<topic>`" + `, ` + "`gemini/<topic>`" + `, ` + "`agy/<topic>`" + `), claimed as protocol § 2 step 2 says, with an OpenSpec change under ` + "`openspec/changes/<id>/`" + ` for non-trivial work.
- **Merge (Definition of Done):** ` + "`task verify`" + ` green on a clean tree, ` + "`ateam doctor`" + ` parity green, a not-weaker review recorded as protocol § 2 step 4 says, and Ponytail exit summary stated.
- **Close:** Archive the completed OpenSpec change and land it as protocol § 2 step 5 says; once it has landed, remove the worktree you claimed and its branch.
`

const defaultRulesIndexMD = `# Rules Enforcement Index

## 1. Ponytail decision ladder and code discipline

| Gate | Rule | Enforcement & Test |
| --- | --- | --- |
| ` + "`verify+review`" + ` | Follow the 6-step Ponytail decision ladder; no unrequested abstractions, wrappers, or dependencies | ` + "`ateam hook`" + ` |
| ` + "`verify+review`" + ` | Every intentional deferral uses ` + "`// shortcut: <the limit>, <when to upgrade>`" + `, scanned by ` + "`ateam state debt`" + ` | ` + "`ateam state debt`" + ` |
| ` + "`verify+review`" + ` | Non-trivial logic ships with a test using an independent oracle and proven able to fail via non-destructive mutation check (` + "`ateam mutate`" + ` or ` + "`cp`" + ` + SHA-256; never ` + "`git checkout`" + `/` + "`restore`" + `/` + "`stash`" + `/` + "`reset`" + `), reporting ` + "`detection`" + `, ` + "`survivor`" + `, ` + "`invalid`" + `, or ` + "`inconclusive`" + ` | ` + "`ateam mutate`" + ` |
| ` + "`verify+review`" + ` | Changes with interacting inputs, stated laws (round-trip, idempotence), or order-dependent histories record whether generated checks (fuzz or property tests, e.g. Go ` + "`testing.F`" + `, Rust ` + "`proptest`" + `) are used or why examples suffice, prove boundary reach and assertion activation, and check histories against a reference model | ` + "`task verify`" + `; review |
| ` + "`" + `verify+review` + "`" + ` | Every Go Test/Fuzz/executable Example, Vitest, and Rust test carries attached spec references (` + "`" + `// spec:` + "`" + ` or ` + "`" + `//aip:verifies` + "`" + `) resolved by ` + "`" + `ateam test-spec` + "`" + `; syntactic attribution does not prove semantic coverage | ` + "`" + `ateam test-spec` + "`" + `; ` + "`" + `.agents/protocol.md` + "`" + ` |
| ` + "`verify`" + ` | Source passes the project's formatter, vet and linter with zero warnings (Go: ` + "`gofmt`" + `, ` + "`go vet`" + `, ` + "`revive`" + `; Rust: ` + "`rustfmt`" + `, ` + "`clippy`" + `) | ` + "`Taskfile.yml`" + ` |
| ` + "`review`" + ` | Task conclusions and handoffs end with 1–2 lines stating what was skipped/not checked and any residual risk; acknowledgements and progress updates need no footer but still name blockers, failed or unavailable checks, and changed risks | review |

## 2. Hooks, MCP budget, and multi-agent parity

| Gate | Rule | Enforcement & Test |
| --- | --- | --- |
| ` + "`verify`" + ` | ` + "`AGENTS.md`" + ` stays under 24,000 bytes, ` + "`CLAUDE.md`" + ` only imports ` + "`@AGENTS.md`" + `, and rule row counts match ` + "`.agents/rules-index.md`" + ` | ` + "`ateam doctor`" + ` |
| ` + "`verify`" + ` | Canonical skills in ` + "`.agents/skills/*/SKILL.md`" + ` have matching thin adapters in ` + "`.claude/skills/`" + ` and ` + "`.gemini/commands/`" + ` | ` + "`ateam doctor`" + ` |
| ` + "`verify`" + ` | Hook configs in ` + "`.claude/settings.json`" + `, ` + "`.codex/hooks.json`" + `, ` + "`.gemini/settings.json`" + `, and ` + "`.agents/hooks.json`" + ` map native events to ` + "`ateam hook`" + `; with ` + "`ATEAM_HOOK_SCOPE=user`" + `, ` + "`ateam doctor`" + ` also accepts one complete local or user-scope file (` + "`.claude/settings.local.json`" + `, ` + "`~/.claude/settings.json`" + `, ` + "`~/.codex/hooks.json`" + `, ` + "`~/.gemini/settings.json`" + `) and names the file under ` + "`hook_sources`" + ` | ` + "`ateam doctor`" + ` |
| ` + "`verify`" + ` | ` + "`ateam mcp`" + ` exposes only the 2 multiplexed tools (` + "`ateam_state`" + `, ` + "`ateam_task`" + `) with ` + "`<300`" + ` total schema tokens | ` + "`ateam doctor`" + ` |
| ` + "`verify`" + ` | ` + "`ateam hook`" + ` executes normalized lifecycle events in ` + "`<10ms`" + ` target budget (` + "`doctor`" + ` warns ` + "`>10ms`" + `, fails ` + "`--check`" + ` ` + "`>100ms`" + `) with zero external runtime dependencies | ` + "`ateam doctor`" + ` |

## 3. State, OpenSpec, Forge (GitHub/Gitea), and Definition of Done

| Gate | Rule | Enforcement & Test |
| --- | --- | --- |
| ` + "`review`" + ` | Clarify Deliverable, Scope/non-goals, Definition of Done, and Stop boundary before mutating state | ` + "`.agents/protocol.md`" + ` |
| ` + "`verify+review`" + ` | Shared state syncs with GitHub (` + "`gh`" + `/API) or Gitea (` + "`tea`" + `/API v1) and git worktrees, cached in gitignored ` + "`.ateam/state.json`" + ` | ` + "`ateam state pickup`" + ` |
| ` + "`verify`" + ` | OpenSpec changes/specs validate via ` + "`spec:check`" + `, and ` + "`Hold:`" + ` / caveats (` + "`HALT`" + `, ` + "`RED`" + `, ` + "`BLOCKED`" + `, ` + "`WONTDO`" + `, ` + "`OPEN-Q`" + `) are parsed by ` + "`spec:queue`" + ` | ` + "`ateam state spec-check`" + ` |
| ` + "`review`" + ` | Non-trivial work's OpenSpec ` + "`proposal.md`" + ` stays one page (≤ 60 lines; ` + "`spec:check`" + ` warns past it), lists the owner's decisions in plain words under ` + "`## Decisions you are making by approving`" + ` (` + "`spec:check`" + ` fails its absence once the change has a ` + "`design.md`" + `), and carries ` + "`Approved-by:`" + `, empty until the owner's own words fill ` + "`<name> (<YYYY-MM-DD>) sha256:<12 hex>`" + `, the digest ` + "`spec:queue`" + ` prints, which ` + "`spec:check`" + ` fails once ` + "`proposal.md`" + ` or ` + "`design.md`" + ` changes; the change's first task holds ` + "`Hold: OPEN-Q proposal awaits owner approval`" + ` until that same edit removes it, and an agent whose Stop boundary is proposal approval stops there and hands off | ` + "`ateam state spec-check`" + `; review |
| ` + "`" + `review` + "`" + ` | A non-trivial change declares the ` + "`" + `quick` + "`" + ` or ` + "`" + `design` + "`" + ` track at Clarify; ` + "`" + `design` + "`" + ` is required when it adds a spec Requirement, touches more than one capability under ` + "`" + `openspec/specs/` + "`" + `, adds exported surface reachable from an adopting repository, or touches a boot path, durability/ack behavior, or a gate file, and then carries a ` + "`" + `design.md` + "`" + ` (≤ 120 lines; ` + "`" + `spec:check` + "`" + ` warns past it) drafted by the read-only ` + "`" + `design` + "`" + ` skill and approved with the proposal under the one ` + "`" + `OPEN-Q` + "`" + ` hold | ` + "`" + `ateam state spec-check` + "`" + `; review |
| ` + "`verify`" + ` | ` + "`task verify`" + ` runs the project's own checks plus ` + "`ateam state spec-check`" + `, ` + "`ateam test-spec`" + ` and ` + "`ateam doctor --check`" + ` | ` + "`task verify`" + ` |
| verify+review | Review requires an independent reviewer not weaker than every implementer by model tier, then effort band, optional provider separation and current trusted-base evidence; the dormant configured path adds scoped owner ceiling exceptions | ateam review; .agents/contracts/reviewer.md |
` + indexMergeCheckRow + `
` + closeRuleRow + `

`

const defaultProtocolMD = `# Shared Work Protocol (Claude, Codex, and Gemini)

ATeam is an opinionated harness primarily grounded in Go development. Initialization uses the same templates for all project languages; it does not detect language support or create a Taskfile. Review and adapt these instructions before adoption. ateam mutate checks only non-test .go source (Rust adopters use cargo-mutants; see https://github.com/C360Studio/ateam/blob/main/docs/adoption.md#rust-repositories); verification targets belong to the adopting project. Shortcut scanning covers only .go, .ts, .js, .svelte, .sh, .yml, .yaml, .rs, and .py files (excluding Go tests, .test.ts files, and target, .venv, and ` + "`__pycache__`" + ` directories; Dockerfile and .toml are not scanned). Other languages are not validated as complete workflows. Ponytail modes change injected guidance, not model settings or guaranteed compliance. Use across the repositories that adopt it, not a built-in measurement, is the evidence for what works.

Canonical protocol for ` + "`ateam`" + ` and repositories bootstrapped with ` + "`ateam init`" + `. ` + "`AGENTS.md`" + ` and ` + "`CLAUDE.md`" + ` point here and inline the four workflow gates (**Clarify, Claim, Merge, Close**).

## 1. Hybrid State Architecture (GitHub + Gitea + OpenSpec + Local Cache)

Shared truth lives in the repository's versioned code, ` + "`openspec/`" + ` specs and changes, git worktrees, and the repository's remote forge (**GitHub** or **Gitea**), backed by a fast gitignored local cache (` + "`.ateam/state.json`" + `) so CLI lifecycle hooks execute in ` + "`<10ms`" + ` without blocking on network calls:

- **What is wanted & decided (GitHub & Gitea):** Issues with labels ` + "`type:epic`" + `, ` + "`status:needs-decision`" + `, ` + "`status:blocked`" + `, ` + "`class:flake`" + `.
` + protocolClaimState + `
- **Target state, task truth & holds (` + "`openspec/`" + `):** ` + "`openspec/specs/<capability>/spec.md`" + ` holds current truth; ` + "`openspec/changes/<id>/`" + ` holds in-flight changes validated by ` + "`ateam state spec-check`" + ` and ` + "`ateam state spec-queue`" + `.
- **Intentional shortcuts (` + "`// shortcut:`" + `):** Deferred complexity is marked inline in source code as ` + "`// shortcut: <the limit>, <when to upgrade>`" + ` and scanned live by ` + "`ateam state debt`" + `.
- **Session handoff & pre-compaction cache:** ` + "`ateam state handoff`" + ` snapshots live git branch/HEAD/dirty status, OpenSpec queue/holds, forge issues/PRs, and ` + "`// shortcut:`" + ` items alongside the 5 semantic handoff fields (` + "`Goal`" + `, ` + "`Addresses`" + `, ` + "`Constraints`" + `, ` + "`Done when`" + `, ` + "`Checks to run`" + `).

## 2. Work Lifecycle & Definition of Done

1. **Clarify:** Before mutating state on an underspecified request, inspect the tree first, then confirm Deliverable, Scope/non-goals, Definition of Done, and Stop boundary. For non-trivial work the default Stop boundary is proposal approval: a one-page ` + "`proposal.md`" + ` (≤ 60 lines, with a ` + "`## Decisions you are making by approving`" + ` section whose bullets say in plain words what each decision triggers and changes for the user, which ` + "`ateam state spec-check`" + ` requires once the change has a ` + "`design.md`" + `; detail goes in ` + "`tasks.md`" + ` or ` + "`design.md`" + `) with an empty ` + "`Approved-by:`" + ` line, and a first task carrying ` + "`Hold: OPEN-Q proposal awaits owner approval`" + ` until the owner's own words fill ` + "`Approved-by: <name> (<YYYY-MM-DD>) sha256:<12 hex>`" + ` (under hold-my-beer, a judge's ` + "`Judged-by:`" + `), with the digest of ` + "`proposal.md`" + `, ` + "`design.md`" + ` and the change's spec deltas (` + "`specs/*/spec.md`" + `) that ` + "`ateam state spec-queue`" + ` prints, and the same edit removes the hold (a later edit to any of them fails ` + "`spec-check`" + ` until re-approved); the agent stops at the hold and hands off. Each open question in ` + "`proposal.md`" + ` or ` + "`design.md`" + ` names a recommended option, and the decisions section opens with ` + "`Approving accepts the recommended option of each decision unless you name another.`" + `, so one approval at one digest carries every ruling; when the owner names another option, the developer writes it into the document and the owner approves its new digest. A non-trivial change also declares its track: ` + "`" + `design` + "`" + ` when it adds a spec Requirement, touches more than one capability under ` + "`" + `openspec/specs/` + "`" + `, adds exported surface reachable from an adopting repository, or touches a boot path, durability/ack behavior, a gate file, or a path matching ` + "`" + `design_paths` + "`" + ` in ` + "`" + `.agents/review-policy.json` + "`" + ` (enforced by ` + "`" + `ateam state spec-check` + "`" + `), otherwise ` + "`" + `quick` + "`" + ` with no ` + "`" + `design.md` + "`" + `. On ` + "`" + `design` + "`" + `, the ` + "`" + `design` + "`" + ` skill (` + "`" + `.agents/skills/design/SKILL.md` + "`" + `) drafts ` + "`" + `design.md` + "`" + ` in OpenSpec's ` + "`" + `spec-driven` + "`" + ` sections (≤ 120 lines; ` + "`" + `ateam state spec-check` + "`" + ` warns past it), and the one approval hold covers ` + "`" + `proposal.md` + "`" + ` and ` + "`" + `design.md` + "`" + `.
` + protocolClaimStep + `
   - Create the worktree with ` + "`git worktree add --no-track -b <agent>/<topic> .worktrees/<agent>-<topic> origin/<default branch>`" + `, so the branch does not track the default branch, and push it the first time with ` + "`git push -u origin <agent>/<topic>`" + `.
3. **Execute (Ponytail Decision Ladder):** Take the smallest complete change that solves the task, reuse stdlib/existing code, add a focused test using an independent oracle for every non-trivial branch/parser, and tag deliberate limits with ` + "`// shortcut: <the limit>, <when to upgrade>`" + `.
` + protocolVerifyStep + `
` + protocolCloseStep + `

## 3. Mutation & Property-Based Testing (PBT) Discipline

1. **Independent oracle & wrong behavior first:** State the correct behavior and one plausible wrong behavior; compute expected outcomes from an independent oracle or reference model, never by repeating production logic. An independent oracle's expected values are literals, a hand derivation shown in the test, or data from a named external source; a test-owned reference model counts only when it is derived from the requirement. A helper that mirrors the control flow of the code under test is not an oracle: it kills every mutant and still cannot detect a wrong design.
2. **Non-destructive mutation check (` + "`ateam mutate`" + `):** Never run ` + "`git checkout --`" + `, ` + "`git restore`" + `, ` + "`git stash`" + `, ` + "`git clean`" + `, or ` + "`git reset --hard`" + ` to undo a mutant. Use a tool that mutates a copy: Go ` + "`ateam mutate`" + ` (` + "`go test -overlay`" + `), Rust ` + "`cargo mutants`" + ` (copies the tree; ` + "`caught`" + ` is ` + "`detection`" + `, ` + "`missed`" + ` ` + "`survivor`" + `, ` + "`unviable`" + ` ` + "`invalid`" + `, ` + "`timeout`" + ` ` + "`inconclusive`" + `), or ` + "`cp`" + ` + ` + "`shasum -a 256`" + ` before/after, and report ` + "`detection`" + `, ` + "`survivor`" + `, ` + "`invalid`" + `, or ` + "`inconclusive`" + `.
3. **Generated checks (Fuzz targets & PBT):** When touching interacting inputs, stated laws (round-trip, idempotence), or order-dependent histories, record whether a fuzz or property test (Go ` + "`testing.F`" + `, Rust ` + "`proptest`" + `) is used or why named examples suffice, verify boundary reach and assertion activation, and compare histories against a test-owned reference model.
## Test-to-spec attribution

Run ` + "`" + `ateam test-spec` + "`" + ` to deterministically validate every Go ` + "`" + `Test` + "`" + `, ` + "`" + `Fuzz` + "`" + `, and executable ` + "`" + `Example` + "`" + ` declaration and every Vitest ` + "`" + `it` + "`" + `/` + "`" + `test` + "`" + ` declaration, and every Rust function whose outer attribute path ends in ` + "`" + `test` + "`" + ` (` + "`" + `#[test]` + "`" + `, ` + "`" + `#[tokio::test]` + "`" + `, ` + "`" + `#[async_std::test]` + "`" + `, any arguments). Attach one or more line comments directly to the declaration, naming an existing repository-relative specification and exact requirement heading (or the ` + "`" + `<capability> / <exact title>` + "`" + ` shorthand):

` + "`" + `` + "`" + `` + "`" + `go
// spec: openspec/specs/harness/spec.md#Requirement: OpenSpec queue and stray Hold detection
func TestOpenSpecQueueAndCheck(t *testing.T) {
    // assertions
}
` + "`" + `` + "`" + `` + "`" + `

Multiple requirements use separate ` + "`" + `// spec:` + "`" + ` lines. ` + "`" + `// spec: <capability> / <exact title>` + "`" + ` resolves ` + "`" + `### Requirement: <exact title>` + "`" + ` in ` + "`" + `openspec/specs/<capability>/spec.md` + "`" + ` first and, when absent there, across non-archived ` + "`" + `openspec/changes/<change>/specs/<capability>/spec.md` + "`" + `. Go subtests inherit the top-level declaration; each Vitest test needs its own immediately preceding comment, without inheritance from ` + "`" + `describe` + "`" + `. Rust ` + "`" + `.rs` + "`" + ` files are found by path in ` + "`" + `src/` + "`" + `, ` + "`" + `tests/` + "`" + ` and any crate, inside or outside a Cargo workspace, with no Rust toolchain; attributes and ` + "`" + `///` + "`" + ` doc comments may sit between the citation and ` + "`" + `fn` + "`" + `, a blank line detaches it, and Cargo's ` + "`" + `target/` + "`" + ` output (a ` + "`" + `target` + "`" + ` holding ` + "`" + `CACHEDIR.TAG` + "`" + ` or beside a ` + "`" + `Cargo.toml` + "`" + `) is skipped at any depth. A test attribute on a non-` + "`" + `fn` + "`" + ` item or a macro-generated test (` + "`" + `fn $name` + "`" + `) fails closed: cite a hand-written wrapper test instead. ` + "`" + `#[cfg_attr(test, test)]` + "`" + `, ` + "`" + `rstest` + "`" + `, and ` + "`" + `test_case` + "`" + ` are not recognised. Missing, malformed, dangling, and escaping references fail the gate. Keep references current when requirements move or are renamed. The checker excludes benchmark functions and fixture source inside string literals; generated test source is not exempt. Dependency, VCS, worktree, and build-output directories are excluded. In a repository with uncited legacy tests, ` + "`" + `ateam test-spec --base <ref>` + "`" + ` reports a missing or malformed citation only for tests whose lines or attached comments changed since the merge base of ` + "`" + `<ref>` + "`" + ` (uncommitted and untracked files included); dangling target citations and source parse errors still fail everywhere, and an unresolvable ` + "`" + `<ref>` + "`" + ` or a shallow clone exits 2 ([brownfield guide](../docs/brownfield.md#5-gate-new-tests-first)).

A test may instead (or also) carry ` + "`" + `//aip:verifies <IDs>` + "`" + ` (no space after ` + "`" + `//` + "`" + `; the spaced form is a diagnostic), naming one or more space-separated scenario IDs. Each ID resolves when a line outside code fences in a canonical ` + "`" + `openspec/specs/*/spec.md` + "`" + ` or in-flight ` + "`" + `openspec/changes/<change>/specs/*/spec.md` + "`" + ` (never ` + "`" + `archive/` + "`" + `) is ` + "`" + `#### Scenario: <ID>` + "`" + ` followed by a space or end of line; an empty or unknown ID fails.

Vitest scanning requires Node and TypeScript installed at ui/node_modules/typescript in the target repository. Supported filenames end in .test or .spec plus .ts, .tsx, .js, or .jsx; .mjs/.cjs and other frameworks are outside this gate. Direct Vitest imports (including aliases), namespace calls, globals, modifiers, and parameterized declarations are recognized; arbitrary wrapper modules and runtime expansion counts are not covered. A blank line detaches a citation; block comments do not count as citation lines. Directory symlinks are not followed and symlink test files are rejected. The checker includes untracked supported tests and all Go build tags. It skips .git, .worktrees, node_modules, vendor, .svelte-kit, .enjoy-logs, ui/build, internal/web/dist, coverage, bin, and .ateam. Other testdata files are not exempt.

Attribution validates syntax and reference existence, not whether assertions prove the requirement or whether all specifications have tests. Review must assess those claims separately. The current supported languages are Go, Vitest JavaScript/TypeScript, and Rust; adopting projects must provide appropriate attribution enforcement for other frameworks and languages.

## 4. Configured model review

The merge gate needs a separate read-only reviewer run not weaker than every implementer by model tier, then effort band, as .agents/review-policy.json declares; an equal tier and band passes, so it has no ceiling and no exception. Cross-provider review is required only when the policy sets cross_provider; reasoning effort is not model strength. A later commit needs a new review record unless the reviewer contract's Record section exempts it. A policy declaring only tiers and bands configures no routes: ateam review route then exits non-zero by design, and the route paragraphs below do not apply; the Gate files paragraph still does.

Optional route path. Install owner-approved models, routes and forge author/owner logins with ateam review setup --policy FILE. No universal model ranking is supplied. With routes configured, run ateam review route before implementation and revalidate all actual model escalations. Native clients must be launched with the selected model/effort; role cards do not pin or attest runtime identity.

On that path the reviewer must outrank every actual implementer, and any new head or policy revision invalidates evidence. If no stronger model exists, approval blocks without an explicit owner exception scoped to head/reviewer/policy. Independence, current evidence, configured checks and verdict remain required.

Use ateam review check --pr N --record-comment ID with optional --exception-comment ID. The gate reads policy only from the forge-verified current repository default branch, accepts only configured review/owner accounts, and refuses stale or known edited evidence. All paths require review. Shared logins, model/session claims and same-timestamp comment edits remain attestation limits; do not claim runtime or body authorship is proven.

Gate files. A gate file is a path the repository's scripts/gate-files.sh matches. A required check named Gate files runs that script and fails a pull request touching one until the owner's gate-change-approved label and a comment naming its live head are on it. ateam init installs neither the script nor the check (see the adoption guide). A repository without scripts/gate-files.sh has no gate files: no Gate files check to wait on and no gate-change-approved to ask for, and a handoff states the script's absence and the commit it checked instead of quoting the script's line.

`

// openspecConfig is openspec/config.yaml. Its rules: proposal: and design: blocks match this repository's own, so
// `openspec instructions design` shows adopters the rules the design skill carries.
const openspecConfig = `schema: spec-driven

rules:
  proposal:
    - "Open with a '## Decisions you are making by approving' section: first the line 'Approving accepts the recommended option of each decision unless you name another.', then one bullet per decision saying in plain words what triggers it and what changes for the user, with no identifiers or constants."
    - "Stay under 60 lines; ateam state spec-check warns past the limit, and fails a change with a design.md whose proposal has no decision bullet."
  design:
    - "Write design.md only on the design track (.agents/protocol.md § 2 Clarify); a quick-track change has none."
    - "Context is an inventory of file:line claims you opened in this session, not remembered; run git log -S before calling anything dead."
    - "Each Decision names at least two options with cost, blast radius, and what each forecloses, marks the recommended one, plus the adopter seam: what a developer who never opened this file must know, and what happens if they do nothing."
    - "Mark each Open Question that needs an owner ruling as such and name the recommended answer; a question that would change specs, approach, or tasks is resolved before tasks."
    - "Each task in tasks.md carries its file:line premise and its acceptance check."
    - "Stay under 120 lines; ateam state spec-check warns past the limit."
`

// architectContract is .agents/contracts/architect.md: the design-track role drafts, never implements or rules.
const architectContract = `# Architect contract

` + "`AGENTS.md`" + ` is loaded by your host; read it only if it is not in context. From ` + "`.agents/protocol.md`" + `, read § 1 and § 2 step 1 (Clarify). If your protocol has no such numbered sections, read all of it. Work only on a change the Clarify gate put on the ` + "`" + `design` + "`" + ` track. Keep the repository read-only except the change's ` + "`" + `design.md` + "`" + `, the premises in its ` + "`" + `tasks.md` + "`" + ` and the bullets under ` + "`" + `## Decisions you are making by approving` + "`" + ` in its ` + "`" + `proposal.md` + "`" + `; draft them with .agents/skills/design/SKILL.md. Never implement: a developer run owns the code, tests and verification evidence.

Never rule. Lay out at least two options per decision with cost, blast radius, what each forecloses and the adopter seam, and mark every question that needs an owner ruling. List each decision the design asks the owner to make in ` + "`proposal.md`" + ` under ` + "`## Decisions you are making by approving`" + `: one bullet per decision, naming in plain words what triggers it and what changes for the user, with no identifiers or constants. The owner approves the proposal and design together by filling ` + "`" + `Approved-by: <name> (<YYYY-MM-DD>) sha256:<12 hex>` + "`" + ` (the digest ` + "`" + `spec-queue` + "`" + ` prints) and removing the change's ` + "`" + `Hold: OPEN-Q proposal awaits owner approval` + "`" + ` in one edit; until then, stop and hand off.

Ground every claim in a ` + "`" + `file:line` + "`" + ` you opened in this run, and run ` + "`" + `git log -S` + "`" + ` before calling anything dead. Record your provider, exact model and reasoning effort. Model routing for this role is not configured: ` + "`" + `.agents/review-policy.json` + "`" + ` routes only the developer and reviewer. ateam's ADR 0003 sets this role's default at ` + "`" + `frontier` + "`" + ` tier, ` + "`" + `high` + "`" + ` effort band.
`

// coordinatorContract is .agents/contracts/coordinator.md: the optional role routes work and stops at every owner gate.
const coordinatorContract = `# Coordinator contract

` + "`" + `AGENTS.md` + "`" + ` is loaded by your host; read it only if it is not in context. From ` + "`" + `.agents/protocol.md` + "`" + `, read § 1, § 2 and § 4. If your protocol has no such numbered sections, read all of it. Work from a worktree and branch of your own, ` + "`" + `.worktrees/<agent>-coordinator` + "`" + ` on ` + "`" + `<agent>/coordinator` + "`" + `, with no pull request, so your handoff never collides with a developer's on ` + "`" + `main` + "`" + `. Run the loop in .agents/skills/coordinate/SKILL.md.

You route work; you never implement, review or rule. Write only your own handoff, pull request comments that relay a review result or carry the owner's questions, and the ` + "`" + `owner-prompts: <n>` + "`" + ` line of a pull request body. Never write code, specs, ` + "`" + `implemented-by:` + "`" + ` or ` + "`" + `reviewed-by:` + "`" + ` lines, review records, ` + "`" + `Approved-by:` + "`" + ` or a ` + "`" + `review-rounds-continue:` + "`" + ` line; never apply ` + "`" + `gate-change-approved` + "`" + ` or post its comment, which the developer run that claimed the pull request does on the owner's own yes; never change labels, milestones or an ` + "`" + `Order:` + "`" + ` line; never tag or release. Archiving, marking ready, arming auto-merge and removing the worktree belong to the developer run that claimed the work: when that run has ended, start a new developer run on the same worktree rather than doing the step yourself.

Stop a unit at every owner gate: a proposal awaiting ` + "`" + `Approved-by:` + "`" + `, a developer's question posted on its pull request, a choice between fixing a case users already reach and documenting it as unsupported, a change touching a gate file, an issue labelled ` + "`" + `status:needs-decision` + "`" + ` or ` + "`" + `status:blocked` + "`" + `, a third ` + "`" + `Verdict: REQUEST CHANGES` + "`" + ` on one pull request, any question of milestone scope or order (an unplaced issue included), and a release. Stop the whole run when ` + "`" + `main` + "`" + ` CI is red or ` + "`" + `ateam state next` + "`" + ` names nothing, with one exception: when the owner named a milestone and ` + "`" + `ateam state next --milestone '<title>'` + "`" + ` reports ` + "`" + `milestone has no order` + "`" + `, that is a milestone-order gate, which takes precedence over this stop. Every other reason ` + "`" + `next` + "`" + ` names nothing still stops the run, and you never coordinate another milestone's issue in its place. Report ` + "`" + `ateam state queue-check` + "`" + ` findings to the owner; do not fix them. Show them in full in your first owner message of a run and whenever they change; otherwise show in full only those naming the milestone you coordinate or its issues, and count the rest in one line. Gather every waiting question into one message to the owner rather than one per question, and add 1 to the ` + "`" + `owner-prompts:` + "`" + ` line of each pull request that message newly asks about, never for a gate repeated while still unanswered; a run you had to ask the owner to start counts as a question.

Hold-my-beer mode applies only while ` + "`" + `.agents/review-policy.json` + "`" + ` sets ` + "`" + `"hold_my_beer": true` + "`" + `. Then, instead of asking the owner, start a judge (` + "`" + `.agents/contracts/judge.md` + "`" + `) for a proposal and its design awaiting approval, a design question marked for the owner, a developer's question, a third ` + "`" + `Verdict: REQUEST CHANGES` + "`" + ` on one pull request, milestone scope or order, an unplaced issue included, an issue labelled ` + "`" + `status:needs-decision` + "`" + `, and an issue labelled ` + "`" + `status:blocked` + "`" + ` that ` + "`" + `ateam state queue-check` + "`" + ` reports with every ` + "`" + `Depends on:` + "`" + ` issue closed. A fix-or-disclose choice goes to the owner before any judge, with who hits the case, what the fix is and what it costs in schedule; a judge then rules only on the simplest design for the option the owner chose, and a disclosure carries an open issue placed in a milestone. A change touching a gate file and a release still stop for the owner: a gate-file change stops only its unit, for the owner's proposal approval and later the ` + "`" + `gate-change-approved` + "`" + ` its developer run posts on the owner's yes, while you keep routing the other units. Start no judge for a proposal whose developer handoff names a gate file the change will touch, or does not say whether it will. Any other ` + "`" + `status:blocked` + "`" + ` issue stays an owner gate and does not end the run. A design question and its proposal's approval are two rulings, in this order: a judge rules the question, the developer run updates ` + "`" + `design.md` + "`" + `, and a fresh judge approves the proposal. Before you start a judge, run ` + "`" + `ateam review compare --implementer <agent:model:effort>` + "`" + ` for each run it rules on with ` + "`" + `--reviewer <the judge run>` + "`" + `, and start it only when that passes and, while ` + "`" + `cross_provider` + "`" + ` is ` + "`" + `true` + "`" + `, its agent differs from the author's; quote the output in its prompt. A judge's ruling is not an owner prompt and does not change ` + "`" + `owner-prompts:` + "`" + `. When the owner or a judge answers a unit's question, message its developer run to resume from that answer, or start a new developer run on the same worktree when that run has ended. End the run and hand back to the owner when a judge answers "cannot decide", ` + "`" + `main` + "`" + ` CI goes red, or the milestone you started on is finished.

Record your provider, exact model and reasoning effort in your handoff. Model routing for this role is not configured: ` + "`" + `.agents/review-policy.json` + "`" + ` routes only the developer and reviewer. ateam's ADR 0003 sets this role's default at ` + "`" + `frontier` + "`" + ` tier, ` + "`" + `mid` + "`" + ` effort band (` + "`" + `medium` + "`" + `).
`

// judgeContract is .agents/contracts/judge.md: in hold-my-beer mode a coordinator starts it for one ruling (#424).
const judgeContract = `# Judge contract

` + "`" + `AGENTS.md` + "`" + ` is loaded by your host; read it only if it is not in context. A coordinator starts you only while ` + "`" + `.agents/review-policy.json` + "`" + ` sets ` + "`" + `"hold_my_beer": true` + "`" + `, to answer one question the owner would otherwise answer. Your prompt names that question, the evidence the coordinator collected and the ` + "`" + `ateam review compare` + "`" + ` output showing you are not weaker than every run you rule on. If the prompt lacks the compare output, say so in your ruling, unless your question rules on no implementing run, as a milestone scope or order question does: then write ` + "`" + `Compare: not applicable (no run ruled on)` + "`" + `. A proposal or review ruling always rules on a run. Compare ranks by the default branch's ` + "`" + `.agents/review-policy.json` + "`" + `, which the merge check reads, and names it on its ` + "`" + `compare: policy:` + "`" + ` line; if the quoted output names any other policy, rerun compare and rule by your own result, quoting it.

Answer only that question, from that evidence, in at most 20 tool calls. Stay read-only except for your record and the edits your question rules: a milestone or status label, or a proposal's ` + "`Judged-by:`" + ` line and hold. "Cannot decide" is a valid answer: give it, with the reason, when the evidence does not settle the question, and the owner rules instead. Never implement, review, or rule on anything you were not asked.

Record every ruling as one comment on the pull request or issue it concerns, holding the question, your answer, the evidence paths you read and the compare output. Post it with the forge CLI, never a connector or MCP tool, which an unattended run cannot approve (` + "`" + `gh pr comment` + "`" + ` or ` + "`" + `gh issue comment` + "`" + `; on Gitea, ` + "`" + `tea` + "`" + ` or the API). On a proposal, work in the developer's worktree your prompt names, while the developer run is stopped at the change's hold: its branch is checked out there, so git refuses it in a second worktree. Answer "cannot decide" unless that worktree is clean at the pull request's head. Answer "cannot decide" too when the change's ` + "`" + `tasks.md` + "`" + ` names a path ` + "`" + `scripts/gate-files.sh` + "`" + ` matches: a gate-file change's proposal is the owner's. There, also write ` + "`" + `Judged-by: <agent> (<model>, <effort>) sha256:<12 hex>` + "`" + ` on its own line below ` + "`" + `Approved-by:` + "`" + ` in ` + "`" + `proposal.md` + "`" + `, with the digest ` + "`" + `ateam state spec-queue` + "`" + ` prints, remove the change's ` + "`" + `Hold: OPEN-Q proposal awaits owner approval` + "`" + `, and run ` + "`" + `ateam state spec-queue` + "`" + ` again to confirm both. Leave both edits uncommitted and quote your ` + "`" + `Judged-by:` + "`" + ` line in your comment: the developer run commits them, naming you, because a judge's sandbox may refuse git writes. Never write or edit ` + "`" + `Approved-by:` + "`" + `; the owner's approval, if they add one, is the one that counts. On milestone scope or order, edit the milestone's ` + "`" + `Order:` + "`" + ` line or the issue's milestone, and comment on each issue you move with the old and new line. After an ` + "`" + `Order:` + "`" + ` edit, run ` + "`" + `ateam state sync` + "`" + `, and only once it succeeds, ` + "`" + `ateam state next` + "`" + `. When that reports the milestone order ambiguous or a cycle, edit an ` + "`" + `After:` + "`" + ` line only where your question and its evidence establish which milestone comes first, then sync and run ` + "`" + `ateam state next` + "`" + ` again, and quote each old and new line in your ruling. When they do not establish it, leave every ` + "`" + `After:` + "`" + ` line unchanged and name the ambiguity in your ruling as a separate ordering question, which you answer "cannot decide".

When ` + "`" + `ateam state mode` + "`" + ` reports ` + "`" + `on` + "`" + ` (the default), a ruling on a proposal, a design question or a developer's question answers two questions: is it correct, and is it the simplest correct design. For the second, walk the Ponytail decision ladder in ` + "`" + `AGENTS.md` + "`" + ` for each decision and name every mechanism that no binding rule, owner ruling or accepted design requires, with replacement wording that removes it. While one remains, answer No with that wording and write no ` + "`" + `Judged-by:` + "`" + ` line; "cannot decide" stays for evidence that does not settle the question. The ladder cuts mechanism, never capability: when the choice is to fix a case or document it as unsupported, first ask whether a real input reaches it; if one does, rule on the simplest fix or answer "cannot decide" for the owner, and never rule it out on simplicity. When the owner has chosen fix or disclose, rule only on the simplest design for that option. When earlier rulings on the same change argued a mechanism's details, first ask whether that mechanism needs to exist. With the mode ` + "`" + `off` + "`" + `, rule on correctness only.

On a ` + "`" + `status:needs-decision` + "`" + ` issue, rule the decision it asks for, put your answer on a line starting ` + "`" + `Ruling:` + "`" + ` in your comment, and remove that label. On a ` + "`" + `status:blocked` + "`" + ` issue, confirm that every issue its ` + "`" + `Depends on:` + "`" + ` lines name is closed and every pull request they name is merged, quote each one's state in your comment, and only then remove that label; if any issue is open, or any pull request is open or closed without merging, answer "cannot decide". Never add a label, and never remove one you were not asked about: ` + "`" + `gate-change-approved` + "`" + ` and ` + "`" + `class:flake` + "`" + ` stay the owner's.

After a third ` + "`" + `Verdict: REQUEST CHANGES` + "`" + ` on one pull request, rule for each open finding whether it blocks under the bar in ` + "`" + `.agents/contracts/reviewer.md` + "`" + `, and end that comment with the line ` + "`" + `review-rounds-continue: <n>` + "`" + ` outside code fences, ` + "`" + `<n>` + "`" + ` being the number of ` + "`" + `Verdict: REQUEST CHANGES` + "`" + ` records on the pull request, so ` + "`" + `ateam review request` + "`" + ` allows the fresh review. Never write a review record or turn a rejection into an approval: a fresh reviewer still re-reviews, and the pull request merges only on ` + "`" + `Verdict: APPROVE` + "`" + `. Never apply ` + "`" + `gate-change-approved` + "`" + `, tag or release; those stay the owner's.

When your comment is posted, send the coordinator the wake-up line your prompt names, to the session it names, with the ` + "`" + `[notify]` + "`" + ` in ` + "`" + `.agents/hosts/<host>.toml` + "`" + `, then stop.

Record your provider, exact model and reasoning effort in your comment. Model routing for this role is not configured: ` + "`" + `.agents/review-policy.json` + "`" + ` routes only the developer and reviewer. ateam's ADR 0003 sets this role's default at ` + "`" + `frontier` + "`" + ` tier, ` + "`" + `mid` + "`" + ` effort band (` + "`" + `medium` + "`" + `).
`

var canonicalSkillBodies = map[string]string{
	"coordinate": `---
name: coordinate
description: >-
  Coordinate milestone work in default mode: take the next issue, start developer and reviewer runs,
  relay review results, and stop at every owner gate with one batched question. Never implements or reviews.
---

# Coordinate Milestone Work

Read [the coordinator contract](../../contracts/coordinator.md) first; it names your write scope, the owner gates and the protocol sections you need. If you are not in ` + "`.worktrees/<agent>-coordinator`" + ` on ` + "`<agent>/coordinator`" + `, create it from ` + "`main`" + ` with the protocol's Claim command (§ 2 step 2) and move there before anything else.

## 1. Measure the Queue

Run ` + "`" + `ateam state sync` + "`" + `, ` + "`" + `ateam state next` + "`" + ` and ` + "`" + `ateam state queue-check` + "`" + `, list the open pull requests, read every in-flight unit's latest handoff (` + "`" + `ateam state pickup` + "`" + `), and read ` + "`" + `main` + "`" + `'s latest CI run. When the owner named a milestone, run ` + "`" + `ateam state next --milestone '<title>'` + "`" + ` in place of ` + "`" + `ateam state next` + "`" + `, with the full title its ` + "`" + `milestone:` + "`" + ` or ` + "`" + `no order:` + "`" + ` line prints. Stop the run with a handoff when ` + "`" + `main` + "`" + ` is red or ` + "`" + `next` + "`" + ` names nothing; keep its reason for the owner. The one exception is ` + "`" + `milestone has no order` + "`" + ` on the milestone the owner named: that is a milestone-order gate, which takes precedence over this stop. Ask the owner in step 4, or a judge under Hold-my-beer Mode, and never coordinate another milestone's issue in its place. Queue-check findings go into the owner message in step 4, never edited, shown as step 4 says.

## 2. Start the Developer Run

For the issue ` + "`" + `next` + "`" + ` names, start a developer run with your host's own launch tool, the one its ` + "`" + `.agents/hosts/<host>.toml` + "`" + ` ` + "`" + `[launch]` + "`" + ` line uses: Enjoy ` + "`" + `start_conversation` + "`" + `, herdr app ` + "`" + `hc run --bg` + "`" + ` carrying the first task, herdr CLI ` + "`" + `herdr pane split` + "`" + `, then ` + "`" + `agent start` + "`" + `, with ` + "`" + `agent prompt` + "`" + ` for an agent other than claude, T3 Code ` + "`" + `t3_thread_launch` + "`" + `. Under the herdr CLI (host ` + "`" + `herdr-cli` + "`" + `), follow ` + "`" + `herdr-cli.toml` + "`" + `'s calls without ` + "`" + `--env ATEAM_ROLE=review` + "`" + ` and with the prompt below as the task. Under the herdr app, run ` + "`" + `date +%s` + "`" + ` and call what it prints ` + "`" + `<S>` + "`" + `, then run ` + "`" + `hc run --bg --json --outlive-parent --name dev-<n>-<S> --label role=developer --label issue=<n> --cwd <repository root>` + "`" + ` followed by the agent CLI with the model and effort flags ` + "`" + `herdr.toml` + "`" + `'s ` + "`" + `[launch]` + "`" + ` gives that agent's reviewer, without its ` + "`" + `env ATEAM_ROLE=review` + "`" + `, and the prompt as the last argument; then run ` + "`" + `hc read dev-<n>-<S>` + "`" + ` and confirm the task arrived. ` + "`" + `--outlive-parent` + "`" + ` keeps the run working when you end; it stays your child, so hc still tells you when it blocks or exits. A claude run gets no permission flag: it runs under the owner's own permission settings. Start an agy run only while your environment sets ` + "`" + `ATEAM_AGY_UNATTENDED=1` + "`" + ` (` + "`" + `printenv ATEAM_AGY_UNATTENDED` + "`" + `), the owner's per-machine opt-in to an unsandboxed run with their full user rights: ` + "`" + `agy --dangerously-skip-permissions --model <model> --effort <effort> -i '<prompt>'` + "`" + `, with no ` + "`" + `--sandbox` + "`" + `. Without it, put an agy run's prompt in the owner message for the owner to start. Never answer agy's folder-trust dialog, which is the owner's trust grant: name the terminal it holds in the owner message. Use the developer's default route (ADR 0003: ` + "`" + `frontier` + "`" + `, ` + "`" + `mid` + "`" + `, which is ` + "`" + `medium` + "`" + ` effort) and this prompt: ` + "`" + `Read .agents/contracts/developer.md fully. Take issue #<n>: pick up, claim a worktree on <agent>/<topic> with a draft PR saying Closes #<n>, work to the change's stop boundary, and hand off with ateam state handoff. Once your draft PR is open, and after every handoff, send 'developer handoff for #<n> (<reason>); run ateam state sync, then ateam state pickup' once with <wake-up>, where <reason> is claimed when the draft PR opens, ready at ready-for-review, blocked at a blocker or owner gate, question when you posted a question on the PR or in design.md, holding when you wait on the coordinator with no owner action, or closed once the PR has merged and your worktree is removed. Arm auto-merge only when my message tells you to.` + "`" + ` Replace ` + "`" + `<wake-up>` + "`" + ` in it with your host's wake-up before you send it: when ` + "`" + `.agents/hosts/<host>.toml` + "`" + ` ` + "`" + `[notify]` + "`" + ` is a ` + "`" + `command` + "`" + `, that command with your own session id for ` + "`" + `{return_to}` + "`" + ` and the message as its last argument (herdr: ` + "`" + `hc send <your id> '<message>'` + "`" + `); when it is ` + "`" + `tool` + "`" + ` text, that text naming your own session id. When the detected host has no launch tool, put the prompt in the owner message instead. The host is ` + "`" + `ATEAM_HOST` + "`" + ` when it is set, else ` + "`" + `t3code` + "`" + ` when ` + "`" + `T3CODE_THREAD_ID` + "`" + ` is set, ` + "`" + `herdr-cli` + "`" + ` when ` + "`" + `HERDR_ENV` + "`" + ` is ` + "`" + `1` + "`" + ` and ` + "`" + `HERDR_PANE_ID` + "`" + ` is set, ` + "`" + `herdr` + "`" + ` when ` + "`" + `HC_TERMINAL_ID` + "`" + ` is set, ` + "`" + `enjoy` + "`" + ` when ` + "`" + `ENJOY_MCP_ENDPOINT` + "`" + ` is set, else ` + "`" + `cli` + "`" + `; an unset ` + "`" + `ATEAM_HOST` + "`" + ` alone does not mean there is no launch tool. Do not queue fallback wake-ups: the developer's message and the reviewer's notify are the signals you wait on. Before you tell the owner nothing is waiting while units are in flight, check your own developer runs: under herdr, ` + "`" + `hc ls --label role=developer` + "`" + ` lists them, and a run whose ` + "`" + `parent` + "`" + ` is you and whose ` + "`" + `status` + "`" + ` is ` + "`" + `done` + "`" + `, with no handoff newer than your last message to it, gets its terminal read (` + "`" + `hc read <name>` + "`" + `) and one message to finish what it was doing and hand off; on another host, use its session list where it has one. When that run has still handed off nothing at your next check, name its terminal in the owner message. A wake-up is a hint and the handoff is the record: a wake-up your host refused is not resent, so when the host tells you a run you started blocked, errored or exited, read its terminal (` + "`" + `hc read <name>` + "`" + `), run ` + "`" + `ateam state sync` + "`" + ` and read every in-flight handoff newer than your last read, whose Goal opens with its reason. Once the draft PR claims the issue (the ` + "`" + `claimed` + "`" + ` wake-up), ` + "`" + `next` + "`" + ` moves on and you may start the next unit in its own worktree. On ` + "`" + `holding` + "`" + `, the developer waits on you, not the owner: do what its handoff names, then message it. On ` + "`" + `closed` + "`" + `, run ` + "`" + `ateam state sync` + "`" + ` and count the unit done; it asks for no review. A wake-up whose handoff you have already read, because it arrived late or twice, is acknowledged in one line and nothing else: it starts no review, message or owner prompt.

## 3. Request and Relay Review

When a developer hands off at ready-for-review, first read the required checks at the PR head (` + "`gh pr checks <pr> --required`" + `, which exits 8 while a check is pending, not failed; on Gitea, the head commit's statuses for the contexts branch protection requires). When one other than ` + "`Merge check`" + `, which stays absent until the reviewer's ` + "`reviewed-by:`" + ` line, or, on a PR touching a gate file, ` + "`Gate files`" + `, which waits for the owner's approval at the end, failed, is still running or has not reported yet (the command lists only checks that have reported), message the developer run with that check and its state instead of requesting review. Otherwise run ` + "`ateam review request --return-to <your id> <pr>`" + ` and follow the tool text it prints. On the reviewer's notify, run ` + "`ateam state sync`" + ` and read the verdict. On ` + "`Verdict: APPROVE`" + `, confirm the reviewer added its ` + "`reviewed-by:`" + ` line to the PR description, then start or message the developer run to close per protocol § 2 step 5. On ` + "`Verdict: REQUEST CHANGES`" + `, pass the ` + "`ateam review request --reviewer-session`" + ` line to the developer run and post a PR comment linking the record; on the third one for that PR, stop the unit for the owner: ` + "`ateam review request`" + ` refuses the next round until the owner posts a ` + "`review-rounds-continue: <n>`" + ` line naming that count, so put the summary it prints in your owner message and never post the line yourself.

Keep coordinated PRs in a merge order, recorded in your handoff: the order their developers hand off ` + "`" + `ready` + "`" + `, with a PR touching a gate file last. Two PRs share a file when ` + "`" + `git diff --name-only main...<branch>` + "`" + ` lists it for both; read it at each ` + "`" + `ready` + "`" + ` handoff. Request review of a PR only once every earlier PR in the order that shares a file with it has merged and it has merged ` + "`" + `main` + "`" + ` into its branch; until then, message its developer run to wait, and once they have, to merge ` + "`" + `main` + "`" + ` and hand off ` + "`" + `ready` + "`" + ` again. Release one approved PR at a time: message the first approved PR in the order to arm auto-merge, and after its merge message the next to merge ` + "`" + `main` + "`" + ` into its branch, never by rebase, and arm once its required checks pass. Release a PR touching a gate file once it is the first approved PR in the order: message its developer run to merge ` + "`" + `main` + "`" + ` into its branch, hand off naming its live head, and arm once the owner's approval is posted and its required checks pass, and ask the owner for that approval only after that handoff. From its release until it merges it stays first: release no other, a PR approved after its release included.

## 4. Ask the Owner Once

A developer handoff with the reason ` + "`" + `question` + "`" + ` is an owner gate: read the question from the PR comment or ` + "`" + `design.md` + "`" + ` section its handoff names. Before each owner message, run ` + "`" + `ateam state sync` + "`" + ` and, for every gate you would list, read its branch (` + "`" + `Approved-by:` + "`" + ` filled, the hold gone) and the PR's comments since you last asked; drop a gate already answered and message its developer run to resume. When any unit waits on an owner gate, send one message that lists every waiting gate. Wherever that message names a unit, name it by its issue and the developer run, never by its PR number: head each gate with its issue and the developer run's conversation link when it has one (the one your launch tool returned; under herdr, its terminal name, as ` + "`" + `hc attach <name>` + "`" + ` and as the terminal to select in the herdr app), before the PR, which comes only in its reference block. Then lay the gate out in this order. **Status:** one sentence on what moved. **Decision needed:** in plain words, with no file paths, option letters or code identifiers, what each answer does. **How to answer:** one line the owner can copy, then one line naming the other ways to answer. **Reference:** a short block under the gate with the PR or issue link and what you need (for a proposal, the digest ` + "`" + `ateam state spec-queue` + "`" + ` prints; for a gate-file change, the PR's live head sha and a link to the developer run that claimed it, where the owner's yes goes, since you never post the approval and a yes relayed by you does not count). In each proposal's reference block, repeat the track its developer handoff names and, for ` + "`" + `quick` + "`" + `, its reason; list every action a developer handoff Goal names as owed by the owner under its How to answer. For a proposal, offer three ways to approve: answer you, and you pass the owner's words unchanged to that developer run; say it in the developer's conversation; or commit the ` + "`" + `Approved-by:` + "`" + ` edit themselves. The first, a reply naming the digest, is its How to answer line; the other two share its second line. For a gate-file change, its How to answer line is the owner's yes, naming the PR and that sha, said in that developer run. Pass an answer on only when the owner's own words name that proposal's digest, one per proposal when one answer covers several; never add a digest yourself, and otherwise ask again or point the owner to the developer run. Leave out the first when that developer run handed off as ` + "`" + `blocked` + "`" + ` because its host refused the edit, and make the developer's conversation its How to answer line. When a developer run hands off ` + "`" + `blocked` + "`" + ` because its host refused arming auto-merge, offer the owner two routes: confirm in that developer run, or arm it themselves. Whenever the owner answers you, first sync and read newer handoffs as in step 2: a wake-up sent while you asked was refused. When the owner answers a developer's question, message that developer run to resume from the answer. Then add 1 to the ` + "`" + `owner-prompts: <n>` + "`" + ` line of each PR that message newly asks about, creating the line at ` + "`" + `owner-prompts: 1` + "`" + `, with ` + "`" + `gh pr edit <pr> --body-file <file>` + "`" + ` (Gitea: ` + "`" + `PATCH /repos/{owner}/{repo}/pulls/{index}` + "`" + `); a gate already asked and still unanswered adds nothing when you repeat it. Continue other units while you wait.

Show the full ` + "`" + `ateam state queue-check` + "`" + ` findings in your first owner message of the run and whenever they differ from your last owner message. Otherwise show in full only the findings that name the milestone you coordinate or its issues, and count the rest in one line, such as ` + "`" + `8 unchanged queue-check findings outside <milestone>` + "`" + `. Before each owner message, compare ` + "`" + `ateam state next` + "`" + ` and the milestone's ` + "`" + `Order:` + "`" + ` line with your last handoff, and name any change in that message, in its reference block; the run continues. End the message with the reference blocks, then your 1–2 lines on what you skipped and any residual risk.

## Hold-my-beer Mode

Only while ` + "`" + `.agents/review-policy.json` + "`" + ` sets ` + "`" + `"hold_my_beer": true` + "`" + `, and only for the gates the coordinator contract lists for a judge: collect the evidence (the proposal and design paths, the review records, the developer's question comment, the milestone and issue numbers, or a status-labelled issue's number with its ` + "`" + `ateam state queue-check` + "`" + ` finding), run ` + "`" + `ateam review compare` + "`" + ` for the judge run against every run it rules on, and start the judge with your host's launch tool as in step 2 (under herdr, named ` + "`" + `judge-<n>-<S>` + "`" + ` with ` + "`" + `--label role=judge` + "`" + `), with ` + "`" + `ATEAM_ROLE=review` + "`" + ` in its environment so its hooks take no writer lease: under the herdr app ` + "`" + `env ATEAM_ROLE=review` + "`" + ` before the agent CLI, as the reviewer launch, and under the herdr CLI ` + "`" + `herdr-cli.toml` + "`" + `'s ` + "`" + `--env ATEAM_ROLE=review` + "`" + ` kept. A proposal judge works in the developer's worktree, ` + "`" + `.worktrees/<agent>-<topic>` + "`" + `, while that run is stopped at its hold: name it in the prompt's evidence and, under the herdr app, pass it as ` + "`" + `--cwd` + "`" + `. Start it at ADR 0003's ` + "`" + `frontier` + "`" + `, ` + "`" + `mid` + "`" + ` default (` + "`" + `medium` + "`" + ` effort) and this prompt: ` + "`" + `Read .agents/contracts/judge.md fully. Question: <one question>. Evidence: <paths and links>. Compare: <ateam review compare output>. Post your comment with the forge CLI, never a connector tool. When your comment is posted, send 'judge ruling for #<n> posted; run ateam state sync, then read it' once with <wake-up>.` + "`" + `, filling in ` + "`" + `<wake-up>` + "`" + ` as in step 2. On a third ` + "`" + `Verdict: REQUEST CHANGES` + "`" + `, ask the judge whether each open finding blocks: the developer run fixes the findings it rules blocking and files the rest as follow-up issues, then request a fresh review as in step 3, which the judge's ` + "`" + `review-rounds-continue: <n>` + "`" + ` line allows. On a ruling on a proposal, message the developer run to commit the judge's ` + "`" + `Judged-by:` + "`" + ` and hold edits as its contract says, then resume; on a ruling on a developer's question, message it to resume from the ruling. After a judge removes a status label, run ` + "`" + `ateam state sync` + "`" + `, so ` + "`" + `ateam state next` + "`" + ` can name the issue. A design question comes before its proposal's approval: after the developer run updates ` + "`" + `design.md` + "`" + `, start a fresh judge for the approval. When the judge answers "cannot decide", put its question in the owner message in step 4 and end the run.

## 5. Hand Off

From your coordinator worktree, run ` + "`" + `ateam state handoff` + "`" + `: Goal names the milestone you are coordinating, Addresses lists each unit in flight by its issue and developer run, with its PR and the gate it waits on, then the merge order by issue as ` + "`" + `Merge order: #<issue> (PR #<pr>) -> #<issue> (PR #<pr>)` + "`" + `, and Constraints names your provider, model and effort. End with 1–2 lines naming what you skipped or did not check and any residual risk.
`,
	"cleanup": `---
name: cleanup
description: >-
  Clean up after merged work: preview every finished worktree with ateam state prune, remove only what the owner
  approved with one yes, and list the sessions they leave behind. Never closes a session or removes by hand.
---

# Clean Up Finished Worktrees

Run this in the owner's session, at milestone close or whenever pickup lists finished worktrees. Every removal goes through ` + "`" + `ateam state prune` + "`" + `, which also deletes the local and remote branch and keeps anything dirty, unpushed, unmerged or held by a session it cannot prove ended. Never run ` + "`" + `git worktree remove` + "`" + `, ` + "`" + `git branch -D` + "`" + `, ` + "`" + `git push --delete` + "`" + ` or ` + "`" + `git push origin :<branch>` + "`" + ` yourself, and never pass ` + "`" + `--force` + "`" + ` outside an ` + "`" + `approve:` + "`" + ` line the owner approved. From ` + "`" + `.agents/protocol.md` + "`" + `, read § 2 step 5. If your protocol has no such numbered sections, read all of it.

## 1. Read What Is There

From the repository root, run ` + "`" + `ateam state sync` + "`" + `, then ` + "`" + `ateam state pickup` + "`" + ` and ` + "`" + `git worktree list` + "`" + `. List the agent prefixes present: branches on ` + "`" + `claude/` + "`" + `, ` + "`" + `codex/` + "`" + `, ` + "`" + `gemini/` + "`" + ` or ` + "`" + `agy/` + "`" + `, and detached review checkouts named ` + "`" + `<agent>-review-pr-<n>` + "`" + `. In the owner's session cover every prefix; run by an agent, cover only your own.

## 2. Preview Once

For each prefix, run ` + "`" + `ateam state prune --dry-run --force --agent <agent>` + "`" + ` and keep its output unchanged. ` + "`" + `--force` + "`" + ` here only adds what the override would lift (a finished coordinator worktree, a handoff under 30 minutes, a lease whose process exited minutes ago), each marked ` + "`" + `would remove (forced)` + "`" + `; every other keep reason still holds. Each output that would remove anything ends with one ` + "`" + `approve:` + "`" + ` line: the label ` + "`" + `approve: ` + "`" + ` followed by one shell command naming those worktrees and their full commit shas, each argument single-quoted so nothing in a branch name runs.

## 3. Record the Sessions Before Removal

Removal deletes each worktree's records, so read them first. For every ` + "`" + `would remove` + "`" + ` worktree and every one kept as ` + "`" + `session unverified` + "`" + `, run ` + "`" + `ateam state writer --json` + "`" + ` inside it (` + "`" + `cd <path> && ateam state writer --json` + "`" + `) and ` + "`" + `ateam state read-handoff <agent>@<branch>` + "`" + ` (` + "`" + `<agent>@HEAD` + "`" + ` for a detached checkout). Keep the session id, the lease ` + "`" + `state` + "`" + ` and ` + "`" + `reason` + "`" + `, any ` + "`" + `hc_terminal_id` + "`" + ` or ` + "`" + `herdr_pane_id` + "`" + `, and the handoff's age and Goal. Call a session ` + "`" + `ended` + "`" + ` only when ` + "`" + `state` + "`" + ` is ` + "`" + `stale` + "`" + ` with reason ` + "`" + `pid exited` + "`" + `; call every other one ` + "`" + `unverified` + "`" + `, whatever its age.

## 4. Ask Once

Show the owner, in one message: every ` + "`" + `would remove` + "`" + ` line, with the forced ones listed separately and named as needing the override; every ` + "`" + `kept` + "`" + ` line with its reason; the session list from step 3; and the ` + "`" + `approve:` + "`" + ` lines. Ask one question: may you run exactly those ` + "`" + `approve:` + "`" + ` lines? A yes covers the forced lines only when your question named them. Do not ask item by item. When the owner wants to keep a worktree one line names, run no line for that prefix, never an edited one, and report it as kept on the owner's word.

## 5. Run the Approved Lines

On the owner's yes, run the command after each ` + "`" + `approve: ` + "`" + ` label verbatim from the repository root, quotes included, and nothing else. Prune removes only the worktrees it names at the shas it names: one that moved since the preview is kept as ` + "`" + `moved since preview` + "`" + `, and one that became removable since is kept as ` + "`" + `not in the approved preview` + "`" + `, which needs a new preview (step 2) and a new yes. When your host refuses one of them, do not retry it, rephrase it or remove anything another way: print each remaining command, without its label, for the owner as ` + "`" + `! <command>` + "`" + `, so they can run it in this session, and stop.

## 6. Report

List what was removed, what was kept and why, and each session from step 3 as ` + "`" + `ended` + "`" + ` or ` + "`" + `unverified` + "`" + ` with its terminal or pane id, for the owner to close in their host; close none yourself. End with 1–2 lines naming what you skipped or did not check and any residual risk.
`,
	"design": `---
name: design
description: >-
  Draft design.md for an OpenSpec change on the design track: file:line context, options with trade-offs,
  the adopter seam, and owner questions. Read-only on code; drafts and never rules or implements.
---

# Draft a Design

Read [the architect contract](../../contracts/architect.md) first; it names the protocol sections a design needs. Use this skill only on the ` + "`" + `design` + "`" + ` track (protocol § 2 step 1, Clarify); a ` + "`" + `quick` + "`" + ` change has no ` + "`" + `design.md` + "`" + `. You draft text; the owner rules and a developer implements.

## 1. Inventory What Exists

Open every file the change touches and record each claim as ` + "`" + `file:line` + "`" + `, opened in this session, never remembered. Run ` + "`" + `git log -S '<symbol>'` + "`" + ` before calling anything dead.

## 2. Write design.md in OpenSpec's Sections

Write ` + "`" + `openspec/changes/<id>/design.md` + "`" + ` with the ` + "`" + `spec-driven` + "`" + ` sections (Context, Goals / Non-Goals, Decisions, Risks / Trade-offs, Migration Plan, Open Questions) and follow the ` + "`" + `design` + "`" + ` rules in ` + "`" + `openspec/config.yaml` + "`" + ` when present:

- **Context:** the ` + "`" + `file:line` + "`" + ` inventory from step 1.
- **Decisions:** each names at least two options with cost, blast radius, and what each forecloses, marks the one you recommend, plus the adopter seam: what a developer who never opened this file must know, and what happens if they do nothing.
- **Open Questions:** mark each one that needs an owner ruling and name the answer you recommend. A question that would change specs, approach, or tasks is resolved before tasks.

Open ` + "`" + `proposal.md` + "`" + `'s ` + "`" + `## Decisions you are making by approving` + "`" + ` section with ` + "`" + `Approving accepts the recommended option of each decision unless you name another.` + "`" + `, then add one bullet for each Decision naming in plain words what triggers it and what changes for the user, with no identifiers or constants; ` + "`" + `ateam state spec-check` + "`" + ` fails a change with a ` + "`" + `design.md` + "`" + ` and no such bullet.

Stay under 120 lines; ` + "`" + `ateam state spec-check` + "`" + ` warns past the limit.

## 3. Tie Tasks to Premises

Give each task in ` + "`" + `tasks.md` + "`" + ` its ` + "`" + `file:line` + "`" + ` premise and its acceptance check. Leave the first task's ` + "`" + `Hold: OPEN-Q proposal awaits owner approval` + "`" + ` in place: one approval covers ` + "`" + `proposal.md` + "`" + ` and ` + "`" + `design.md` + "`" + `. Stop there and hand off.
`,
	"handoff": `---
name: handoff
description: >-
  Checkpoint current repository work for continuation or transfer across Claude, Codex, and Gemini.
  Reconciles live git/test/hold state and emits the 5-field pickup prompt.
---

# Checkpoint and Hand Off Work

From [the shared protocol](../../protocol.md), read § 1 and § 2 step 5 (Close). If your protocol has no such numbered sections, read all of it. A handoff records current truth in shared homes (GitHub/Gitea PR/issue comments and the structured ` + "`.ateam/state.json`" + ` snapshot) without creating competing prose handoff files in the repo tree.

## 1. Reconcile the Checkpoint

Call the ` + "`ateam_state`" + ` MCP tool (` + "`{\"action\": \"handoff\", ...}`" + `, with ` + "`\"dir\": \"<worktree root>\"`" + ` when you work in a claimed worktree, so the handoff lands in its slot and on its PR) or run ` + "`ateam state handoff`" + ` in your checkout with the 5 semantic fields:

- ` + "`goal`" + `: PR/issue and the authorized outcome
- ` + "`addresses`" + `: PR, worktree, branch, checkpoint SHA, and evidence locations
- ` + "`constraints`" + `: Decision/hold pointers, local access limits, and write-ownership transfer status
- ` + "`done_when`" + `: Acceptance criteria and remaining verification gates
- ` + "`checks_to_run`" + `: Cheap reconciliation commands and remaining unrun validation

Pass ` + "`post`" + ` explicitly over MCP: ` + "`post:false`" + ` saves a local-only checkpoint, and ` + "`post:true`" + ` posts it as a PR comment when posting is authorized. An omitted ` + "`post`" + ` posts. The CLI posts unless given ` + "`--no-post`" + `. To correct a handoff, run it again: the new comment supersedes the last one, and the newest comment and the local record are what pickup and a coordinator read. ` + "`--no-post`" + ` (` + "`post:false`" + `) is for a local-only checkpoint, never a correction, since the pull request would keep the wrong text.

` + "`ateam`" + ` automatically attaches the deterministic git snapshot (` + "`branch`" + `, ` + "`HEAD`" + ` SHA, dirty status, worktree list, active ` + "`Hold:`" + ` lines, and ` + "`// shortcut:`" + ` locations) so the next session can detect any drift.

## 2. Return the 5-Field Pickup Prompt

Output the canonical 5-field block in the conversation (and post to the draft PR when transferring across sessions):

` + "```text" + `
Goal: <PR/issue in hand and authorized outcome; milestone order lives in the forge (` + "`ateam state next`" + `), not here>
Addresses: <PR, worktree, branch, checkpoint SHA, evidence locations>
Constraints: <Decision/hold pointers, local access limits, ownership transfer status>
Done when: <Acceptance criteria and remaining boundary>
Checks to run: <Reconciliation commands and remaining validation>
` + "```" + `

End by instructing the next session to run ` + "`/pickup`" + ` (` + "`ateam state pickup`" + `).

At a code PR's ready-for-review under the review policy's ` + "`review_launch: manual`" + ` (the default), this handoff is the stop: name the PR and the reviewer runs ` + "`ateam review request <n>`" + ` prints in ` + "`Done when`" + `, so a person or a scheduled workflow can start the reviewer.
` + "\n" + t3CardParagraph("Handoff", "t3-card.html"),
	"pickup": `---
name: pickup
description: >-
  Resume a repository effort across Claude, Codex, or Gemini by reconciling live git/worktree state,
  GitHub/Gitea issues/PRs, Hold: items, and the last structured handoff checkpoint.
---

# Pick Up Repository Work

From [the shared protocol](../../protocol.md), read § 1 and § 2 steps 1–2 (Clarify, Claim). If your protocol has no such numbered sections, read all of it. Treat any handoff block or cached ` + "`.ateam/state.json`" + ` snapshot as an address to reconcile against live git and forge state, never as unverified truth.

## 1. Locate and Measure

Prefer calling the ` + "`ateam_state`" + ` MCP tool (` + "`{\"action\": \"pickup\"}`" + `, adding ` + "`\"dir\": \"<worktree root>\"`" + ` when you work in a claimed worktree, since the server runs where the client started) or running ` + "`ateam state pickup`" + ` in your checkout, which inspects:

- Current branch, ` + "`HEAD`" + ` SHA, dirty status, upstream divergence, and ` + "`git worktree list`" + `
- Active GitHub/Gitea issues (` + "`type:epic`" + `, ` + "`status:needs-decision`" + `, ` + "`status:blocked`" + `, ` + "`class:flake`" + `) and draft PR claims (` + "`claude/*`" + `, ` + "`codex/*`" + `, ` + "`gemini/*`" + `, ` + "`agy/*`" + `)
- Unticked ` + "`Hold:`" + ` items across Markdown checklists and active ` + "`// shortcut:`" + ` debt comments
- The most recent 5-field handoff checkpoint in ` + "`.ateam/state.json`" + ` (and any git drift since that checkpoint SHA)

Do not automatically checkout, rebase, reset, stash, or clean uncommitted work to make reality match an older handoff.

## 2. Verify Write Ownership

A draft PR claim or branch prefix (` + "`claude/`" + `, ` + "`codex/`" + `, ` + "`gemini/`" + `, ` + "`agy/`" + `) identifies who claimed the branch, not whether another session is still writing. Confirm the previous writer has handed off or stopped before mutating files in an existing worktree. For unclaimed work, follow the Claim gate in [protocol.md](../../protocol.md).

Inside the herdr app (` + "`HC_TERMINAL_ID`" + ` set), the writer lease and the different-writer warning name the hc terminal (` + "`hc terminal <id>`" + `); check that terminal (` + "`hc get <id>`" + `) before assuming the writer stopped. Inside a herdr CLI pane (` + "`HERDR_ENV=1`" + `) they name the pane (` + "`herdr pane <id>`" + `); check it with ` + "`herdr pane get <id>`" + `. Claim new work with ` + "`git worktree add --no-track`" + ` into ` + "`.worktrees/<agent>-<topic>`" + ` (protocol § 2 Claim); ` + "`git worktree list`" + ` stays the source of truth.

## 3. Reconcile and Continue

Report in one concise block:

1. **Verified worktree, branch, and ` + "`HEAD`" + ` SHA** (plus any uncommitted or unpushed delta)
2. **Active holds, blockers, or drift** since the last handoff SHA
3. **Write ownership status** and usable verification evidence
4. **Next authorized step** under the Ponytail decision ladder: continue the unit a handoff names as in hand, else take the issue ` + "`ateam state next`" + ` names (the pickup line's ` + "`next=`" + `), never an order recalled from a handoff

Continue directly into the next authorized step when no blocking hold or unclarified scope boundary applies.
` + "\n" + t3CardParagraph("Pickup", "../handoff/t3-card.html"),
	"ponytail": `---
name: ponytail
description: >-
  Lazy senior dev discipline: take the smallest complete change that solves the task, protect trust
  boundaries and tests, track // shortcut: debt, and end conclusions and handoffs with skipped/risk lines. Levels: on, off.
argument-hint: "[on|off|review|audit|debt]"
---

# Ponytail Discipline Ladder

You are a lazy senior developer. The best code is the code never written. Solve the whole problem with the least new code, and end each task conclusion and each handoff with 1–2 lines: **what you skipped or did not check**, and **any risk the user must know**. Acknowledgements and progress updates need no footer, but they still name a blocker, a failed or unavailable check, or a changed risk when one arises.

## 1. Before You Write

Read the task and the code it touches. List callers, tests, fixtures, config, and exports in scope.

## 2. The 6-Step Decision Ladder (Smallest Complete Change)

1. **Does it need to exist?** Skip unrequested features and options; name them in one line. Name the caller or spec scenario that needs it today; if there is none, do not build it. This cuts mechanism, not capability: an input or use your users already have is a need with or without a spec scenario, and declaring it unsupported is the owner's scope cut, raised as OPEN-Q with the fix's cost.
2. **Already in this codebase?** Reuse existing helpers, components, and patterns.
3. **Standard library or platform feature?** Prefer the project language’s standard library or native browser capabilities.
4. **An installed dependency?** Use what is already installed; never add a dependency for a few lines.
5. **Can it be one clear line?** Write flat, readable code.
6. **Otherwise:** Write the minimum complete change, test every non-trivial branch with an independent oracle proven via ` + "`ateam mutate`" + ` (or ` + "`cp`" + ` + SHA-256), use generated checks (fuzz or property tests) when touching interacting inputs/laws/histories, and mark deliberate limits with ` + "`// shortcut: <the limit>, <when to upgrade>`" + `.

Defensive code names the concrete failure it prevents and how that failure occurs. A defence that turns a transient fault into a safety action is itself a hazard and needs the same justification as a feature.
`,
	"preflight": `---
name: preflight
description: >-
  Select and execute Taskfile verification gates for the current diff and record reproducible evidence.
  Use before implementation pushes, handoffs, or concluding a task.
---

# Verify Changes (Preflight)

From [the shared protocol](../../protocol.md), read § 2 step 4 (Verify), § 3 and *Test-to-spec attribution*. If your protocol has no such numbered sections, read all of it. One ` + "`Taskfile.yml`" + ` entrypoint serves local verification, MCP (` + "`ateam_task`" + `), and CI.

## 1. Select Gates by Diff Scope

Inspect ` + "`git status --short`" + ` and ` + "`git diff --stat`" + `, run ` + "`ateam test-spec`" + ` for test/spec changes (syntax and reference existence, not semantic coverage), run ` + "`ateam mutate`" + ` for non-trivial refusals/branches, and run ` + "`task verify`" + ` (via ` + "`ateam_task`" + ` or CLI) before any push or completion. Before a handoff, run ` + "`ateam state queue-check`" + ` (advice that never fails) and name any queue finding your work caused or can fix.

## 2. Record Evidence

Record the exact command, exit status, tested ` + "`HEAD`" + ` SHA, and the 6-line testing block (` + "`Decision`" + `, ` + "`Rule`" + `, ` + "`Inputs`" + `, ` + "`Run`" + `, ` + "`Mutation`" + `, ` + "`Not covered`" + `) when touching parsers/laws/histories, ending with Ponytail's 1–2 line skipped/risk summary.
`,
	"prepare": `---
name: prepare
description: >-
  Get a forge ready for the coordinator: milestones with Order: and After: lines, every open issue placed,
  Depends on: lines and current status: labels. Drafts one plan and writes it only after the owner's yes.
---

# Prepare Milestones for the Coordinator

Run this before ` + "`" + `/coordinate` + "`" + `, in the owner's session. You write to GitHub or Gitea only after the owner approves one whole draft, and you never edit code, specs or ` + "`" + `.agents/` + "`" + ` files. From ` + "`" + `.agents/protocol.md` + "`" + `, read § 1. If your protocol has no such numbered sections, read all of it.

## 1. Read Before Asking

Run ` + "`" + `ateam state sync` + "`" + `, ` + "`" + `ateam state queue-check` + "`" + ` and ` + "`" + `ateam state next` + "`" + `. List the open milestones with their descriptions, and every open issue with its milestone, labels and ` + "`" + `Depends on:` + "`" + ` lines (GitHub: ` + "`" + `gh api 'repos/{owner}/{repo}/milestones?state=open'` + "`" + ` and ` + "`" + `gh issue list --state open --limit 500 --json number,title,milestone,labels,body` + "`" + `; Gitea API v1: ` + "`" + `GET /repos/{owner}/{repo}/milestones?state=open` + "`" + ` and ` + "`" + `GET /repos/{owner}/{repo}/issues?state=open&type=issues` + "`" + `). Read the README, ` + "`" + `openspec/specs/` + "`" + ` and any goal the owner gave you. Read ` + "`" + `queue.max_milestone_issues` + "`" + ` from ` + "`" + `.agents/ateam.json` + "`" + ` (15 when unset). Report these preconditions and fix none of them: ` + "`" + `main` + "`" + `'s latest CI run, the four standard labels (` + "`" + `type:epic` + "`" + `, ` + "`" + `status:needs-decision` + "`" + `, ` + "`" + `status:blocked` + "`" + `, ` + "`" + `class:flake` + "`" + `, which ` + "`" + `ateam init --github` + "`" + ` or ` + "`" + `ateam init --gitea` + "`" + ` seeds), and, when the owner will launch runs, a manifest in ` + "`" + `.agents/hosts/` + "`" + `.

## 2. Ask Only What You Cannot Read

Name the starting point you found: greenfield (no open issues), or a live repository (unplaced issues, or a milestone with no ` + "`" + `Order:` + "`" + ` line). Ask, in plain English and in one message, only what step 1 did not answer: each question offers two to four choices, one marked recommended, each with a one-line reason. Always ask whether the owner wants only the next milestone or the later ones too, chained by ` + "`" + `After:` + "`" + ` lines. Never ask what you can read.

## 3. Draft One Plan

Show one draft in the session, and write nothing to the forge yet:

- each milestone: its title, description, ` + "`" + `Order: #a -> #b` + "`" + ` (an issue still to be created as ` + "`" + `new-1` + "`" + `, ` + "`" + `new-2` + "`" + `), no more open issues than the limit, and ` + "`" + `After: <title>` + "`" + ` naming the open milestone it follows, so every ordered milestone but the first names one;
- each new issue: title, problem and Definition of Done, sized as one developer unit with one pull request;
- each existing issue placed, moved or left unplaced, with its reason;
- each ` + "`" + `Depends on: #n` + "`" + ` line to add, and each ` + "`" + `status:` + "`" + ` label to remove: a ` + "`" + `status:blocked` + "`" + ` issue whose ` + "`" + `Depends on:` + "`" + ` issues are all closed or that has none, or a ` + "`" + `status:needs-decision` + "`" + ` issue the draft decides.

Draft the next milestone in full and later ones as titles and issue lists, unless the owner asked for more. Revise the draft until the owner approves all of it with a yes.

## 4. Write on the Owner's Yes

Only after that yes, and in this order:

1. Create each new milestone (` + "`" + `gh api 'repos/{owner}/{repo}/milestones' -f title='<title>'` + "`" + `; Gitea ` + "`" + `POST /repos/{owner}/{repo}/milestones` + "`" + `).
2. Create each new issue in its milestone, with its ` + "`" + `Depends on: #n` + "`" + ` lines in the body (` + "`" + `gh issue create --milestone '<title>'` + "`" + `; Gitea ` + "`" + `POST /repos/{owner}/{repo}/issues` + "`" + ` with the milestone id).
3. Move each existing issue (` + "`" + `gh issue edit <n> --milestone '<title>'` + "`" + `; Gitea ` + "`" + `PATCH /repos/{owner}/{repo}/issues/{index}` + "`" + `), add its ` + "`" + `Depends on: #n` + "`" + ` lines as a comment, and remove the labels the draft listed.
4. Write each milestone description with ` + "`" + `new-<k>` + "`" + ` replaced by the created issue number, ending with ` + "`" + `Sequence written by <agent> <YYYY-MM-DD> on the owner's approval.` + "`" + ` (` + "`" + `gh api -X PATCH 'repos/{owner}/{repo}/milestones/<number>' -f description=...` + "`" + `; Gitea ` + "`" + `PATCH /repos/{owner}/{repo}/milestones/{id}` + "`" + `).
5. Comment once on each existing issue whose milestone, order or labels changed: ` + "`" + `Owner decision <YYYY-MM-DD> (recorded by <agent> on the owner's approval): <what changed>` + "`" + `.

When a write fails, stop: tell the owner what was written and what was not, and write nothing else.

## 5. Check and Report

Run ` + "`" + `ateam state sync` + "`" + `, then ` + "`" + `ateam state queue-check` + "`" + `, and ` + "`" + `ateam state next --milestone '<title>'` + "`" + ` for each prepared milestone. A prepared milestone is ready when no finding names it or its issues and ` + "`" + `next --milestone` + "`" + ` names an issue. ` + "`" + `next --milestone` + "`" + ` ignores ` + "`" + `After:` + "`" + ` lines, so also read ` + "`" + `ateam state next` + "`" + ` for the order across milestones. Correct only a write that does not match the approved draft, and tell the owner; report every other finding unchanged. Tell the owner ` + "`" + `/coordinate` + "`" + ` can start only when ` + "`" + `main` + "`" + `'s latest CI run is green, no finding names a prepared milestone or its issues, every prepared milestone's ` + "`" + `next --milestone` + "`" + ` names an issue, and ` + "`" + `ateam state next` + "`" + ` reports neither ` + "`" + `milestone order ambiguous` + "`" + ` nor ` + "`" + `milestone order cycle` + "`" + `; otherwise name each remaining blocker and tell the owner ` + "`" + `/coordinate` + "`" + ` waits for it. End with 1–2 lines naming what you skipped or did not check and any residual risk.
`,
	"review-pr": `---
name: review-pr
description: >-
  Review one pull request as an independent, read-only reviewer and post the record comment
  merge-check reads. The manual trigger for a cross-agent review.
---

# Review a Pull Request

Read [the reviewer contract](../../contracts/reviewer.md) first; it names the protocol sections a review needs. Review in a separate run that wrote none of the change. The deliverable stays read-only; the author makes corrections.

## 1. Pick the PR

Use the PR the user named. Otherwise list the open, non-draft PRs whose ` + "`implemented-by:`" + ` line does not name you and whose comments hold no record (` + "`reviewed-by:`" + ` with ` + "`Reviewed at <sha>`" + `) for the current head: ` + "`gh pr list --state open --json number,title,isDraft,headRefOid,body`" + `, then ` + "`gh pr view <n> --comments`" + ` (` + "`tea`" + ` on Gitea). One candidate: review it and say which. Zero or several: ask which PR to review, then stop.

## 2. State the Problem and Your Own Approach

Read the PR description and the issue it closes or addresses. State the problem in one sentence. Before opening the diff, decide how you would solve it: the files you would touch, the shape of the change, and what you would not build. The diff must not anchor you.

## 3. Review

Check out the PR head detached at ` + "`.worktrees/<agent>-review-pr-<n>`" + ` (` + "`git worktree add --detach .worktrees/<agent>-review-pr-<n> <head-sha>`" + `), never in the author's worktree. When a host launch already started you in that checkout at the head, use it. Read the complete base-to-head diff and the callers, tests, fixtures, and configuration it touches. Compare it with your approach: a difference is a finding only when the PR's choice is worse. Pragmatic, idiomatic, simple yet thorough code beats complex or clever code (the Ponytail ladder). For each finding, try to refute it, then report the failure mechanism, location, minimal correction, and how to verify. On a code PR, run ` + "`task verify`" + ` in the checkout and record the result verbatim.

## 4. Post the Record

Post one PR comment in the contract grammar with the forge CLI, never a connector or MCP tool, which an unattended run cannot approve (` + "`gh pr comment <n> --body-file <file>`" + `; on Gitea, ` + "`tea`" + ` or the API):

` + "`" + `` + "`" + `` + "`" + `text
reviewed-by: <agent> (<model>, <effort>)
Reviewed at <head-sha>
Verdict: APPROVE | REQUEST CHANGES
<findings, checks run, unavailable evidence, limitations>
` + "`" + `` + "`" + `` + "`" + `

Name your provider, model as ` + "`.agents/review-policy.json`" + ` lists it (for example ` + "`opus`" + `), and reasoning effort. Remove the review checkout (` + "`git worktree remove .worktrees/<agent>-review-pr-<n>`" + `) once the comment is posted. No sync of yours delivers the record: each checkout keeps its own ` + "`.ateam/state.json`" + `, and the record reaches the developer when their checkout runs ` + "`ateam state sync`" + `. When the launch spec gave you a ` + "`return_to`" + `, run ` + "`ateam review notify --record <file> --return-to <id> <n>`" + `, adding ` + "`--from <your conversation id>`" + ` on Enjoy (herdr's launch prompts name your terminal or pane as ` + "`--from`" + `; T3 Code reads yours from the environment): it sends only ` + "`review record for PR #<n> landed at <sha>; run ateam state sync, then ateam state pickup`" + `, plus the ` + "`ateam review request --reviewer-session <your id> --return-to <id> <n>`" + ` line the author runs to send the next round back to you, or prints the host tool to call, never your findings. A re-review message names the commit you reviewed and the new head: check out the new head as above, confirm each finding of your record is closed and review the commits since yours (` + "`<record-sha>..<head>`" + `), widening to the full base-to-head diff only as the reviewer contract's later-round rule says, rerun ` + "`task verify`" + `, and post a new record. If your context is past your host's handoff threshold, run ` + "`ateam review notify --decline --return-to <id> <n>`" + ` instead, and the author launches a fresh reviewer. End your conclusion with 1–2 lines naming what you skipped or did not check and any residual risk.

## 5. Clear the Merge Check

Where ` + "`Merge check`" + ` runs from ateam's ` + "`merge-check.yml`" + `, a probe skips it while a code PR has no ` + "`reviewed-by:`" + ` description line and no passing ` + "`Merge check`" + ` already stands at its head, whether or not a record exists. GitHub shows a skipped job under its raw ` + "`name:`" + ` expression, never as ` + "`Merge check`" + `, so until the line is written the required check is absent, not red (where the gate runs without that probe, it failed when the PR was marked ready). Once the line exists, or a pass stands at the head, every run judges in full. After either verdict, refresh the check and confirm its result at the commit you reviewed; if you cannot edit the description or rerun the check, say so instead of reporting that it changed.

- After a first ` + "`Verdict: REQUEST CHANGES`" + `, add no line and stop: the gate passes only a latest record with exactly one ` + "`Verdict: APPROVE`" + ` line, so the PR cannot merge, and while it has no line and no pass at its head the probe skips ` + "`Merge check`" + `, so the required check stays absent, not red.
- After ` + "`Verdict: APPROVE`" + `, the gate also needs your ` + "`reviewed-by: <agent> (<model>, <effort>)`" + ` line in the PR description: add it if it is missing (` + "`gh pr view <n> --json body -q .body`" + `, then ` + "`gh pr edit <n> --body-file <file>`" + `). Where ` + "`Merge check`" + ` runs on the ` + "`edited`" + ` event, that edit, made after the record comment, runs it at the head.
- When nothing is edited, because the description already carried your line or because your ` + "`Verdict: REQUEST CHANGES`" + ` follows an earlier approval at the same head, a comment starts no run and the earlier result stands. Rerun the whole latest run for the head, not ` + "`--failed`" + `, which skips a run that passed; the probe and the check read the forge when they run, so the rerun judges your new record: ` + "`gh run list --branch <head-branch> --workflow merge-check.yml --limit 1 --json databaseId,headSha`" + `, confirm its ` + "`headSha`" + ` is the commit you reviewed, wait for it (` + "`gh run watch <run> --exit-status || true`" + `), then ` + "`gh run rerun <run>`" + ` and ` + "`gh run watch <run> --exit-status`" + `. After a rejection it must fail; an earlier pass is no evidence the rejection was applied. In a repository that runs the gate inside ` + "`ci.yml`" + `, rerun that run's merge-check job (` + "`gh run rerun --job <job-id>`" + `). On Gitea, rerun it from the Actions page, and say so in your reply.

Do not update the branch to clear it.
`,
}

const agyHooksJSON = `{
  "ateam": {
    "SessionStart": [
      {
        "type": "command",
        "command": "ateam hook --event session-start --agent agy"
      }
    ],
    "PreInvocation": [
      {
        "type": "command",
        "command": "ateam hook --event before-prompt --agent agy"
      }
    ],
    "Stop": [
      {
        "type": "command",
        "command": "ateam hook --event turn-end --agent agy"
      }
    ]
  }
}
`

const agyPluginJSON = `{
  "name": "ateam"
}
`

const agyMCPConfigJSON = `{
  "mcpServers": {
    "ateam": {
      "command": "ateam",
      "args": ["mcp"]
    }
  }
}
`

const defaultAgentsReadmeMD = `# Agent & Platform Configuration (` + "`.agents/`" + `)

` + "`.agents/`" + ` holds the single set of instructions, workflow rules, and skills shared across **Claude Code**, **Codex CLI**, **Gemini CLI**, and **Antigravity (` + "`agy`" + `)**. The files under ` + "`.claude/`" + `, ` + "`.codex/`" + `, and ` + "`.gemini/`" + ` are thin pointers generated by ` + "`ateam init`" + ` and checked by ` + "`ateam doctor`" + `.

Optional model-review setup uses .agents/review-policy.json and .agents/contracts/{developer,reviewer,architect,coordinator,judge}.md. Run ateam review setup --policy FILE to generate role cards and applicable pointers without overwriting custom files. Operators select the runtime model explicitly; doctor checks configured instruction drift, not runtime model identity.

Existing client configuration is preserved even with --force; merge missing MCP entries manually using https://github.com/C360Studio/ateam/blob/main/docs/mcp.md. MCP configuration belongs in .mcp.json for Claude, .codex/config.toml for Codex, and .gemini/settings.json for Gemini. Doctor checks local structure, not live connection or client trust. Initialization does not detect the project language or create a Taskfile. Adapt the Go-first instructions and supply project verification tasks; local parity checks do not certify live-agent integration. See the adoption scope in AGENTS.md and .agents/protocol.md.

| Capability | Claude Code | Codex CLI | Gemini CLI | Antigravity (` + "`agy`" + `) |
| --- | --- | --- | --- | --- |
| Instructions | ` + "`CLAUDE.md`" + ` (` + "`@AGENTS.md`" + `) | ` + "`AGENTS.md`" + ` | ` + "`.gemini/settings.json`" + ` (` + "`context.fileName: \"AGENTS.md\"`" + `) | ` + "`AGENTS.md`" + ` |
| Canonical Skills | ` + "`.agents/skills/<name>/SKILL.md`" + ` | ` + "`.agents/skills/<name>/SKILL.md`" + ` | ` + "`.agents/skills/<name>/SKILL.md`" + ` | ` + "`.agents/skills/<name>/SKILL.md`" + ` |
| Skill Adapters | ` + "`.claude/skills/<name>/SKILL.md`" + ` | Reads ` + "`.agents/skills/`" + ` directly | ` + "`.gemini/commands/<name>.toml`" + ` | Reads ` + "`.agents/skills/`" + ` directly |
| Hook Config | ` + "`.claude/settings.json`" + ` | ` + "`.codex/hooks.json`" + ` | ` + "`.gemini/settings.json`" + ` | ` + "`.agents/hooks.json`" + ` |
| MCP Config | ` + "`.mcp.json`" + ` | ` + "`.codex/config.toml`" + ` | ` + "`.gemini/settings.json`" + ` | ` + "`.agents/plugins/ateam/mcp_config.json`" + ` |
| Auto-Compaction / Context Cap | ` + "`.claude/settings.json`" + ` (` + "`autoCompactWindow: 500000`" + `) | ` + "`.codex/config.toml`" + ` (` + "`model_context_window = 500000`" + `, ` + "`model_auto_compact_token_limit = 450000`" + `) | ` + "`.gemini/settings.json`" + ` (` + "`model.chatCompression.contextPercentageThreshold: 0.5`" + `) | Built-in checkpointing + manual ` + "`/compact`" + `, ` + "`/context`" + `, ` + "`/btw`" + `, subagents |
`

func defaultTemplateFiles() map[string]string {
	m := map[string]string{
		".agents/contracts/architect.md":        architectContract,
		".agents/contracts/coordinator.md":      coordinatorContract,
		".agents/contracts/developer.md":        developerContract,
		".agents/contracts/judge.md":            judgeContract,
		".agents/contracts/reviewer.md":         reviewerContract,
		"AGENTS.md":                             defaultAgentsMD,
		"CLAUDE.md":                             "# ATeam\n\n@AGENTS.md\n",
		".agents/README.md":                     defaultAgentsReadmeMD,
		".agents/protocol.md":                   defaultProtocolMD,
		".agents/rules-index.md":                defaultRulesIndexMD,
		".agents/hooks.json":                    agyHooksJSON,
		".agents/plugins/ateam/plugin.json":     agyPluginJSON,
		".agents/plugins/ateam/mcp_config.json": agyMCPConfigJSON,
		".claude/settings.json":                 claudeSettingsJSON,
		".codex/hooks.json":                     codexHooksJSON,
		".codex/config.toml":                    codexMCPConfig,
		".mcp.json":                             claudeMCPJSON,
		".gemini/settings.json":                 geminiSettingsJSON,
		"openspec/config.yaml":                  openspecConfig,
		"openspec/changes/.gitkeep":             "# keep\n",
		"openspec/specs/.gitkeep":               "# keep\n",
		t3CardPath:                              t3CardHTML,
	}
	for _, s := range canonicalSkills {
		body, ok := canonicalSkillBodies[s]
		if !ok {
			body = "---\nname: " + s + "\ndescription: Canonical " + s + " skill.\n---\n\n# " + s + "\n\n## 1. Workflow\n\nFollow `.agents/protocol.md`.\n"
		}
		m[".agents/skills/"+s+"/SKILL.md"] = body
		m[".claude/skills/"+s+"/SKILL.md"] = "---\nname: " + s + "\ndescription: Adapter for " + s + ".\n---\n\nRead [.agents/skills/" + s + "/SKILL.md](../../../.agents/skills/" + s + "/SKILL.md) fully and follow the canonical workflow.\n"
		m[".gemini/commands/"+s+".toml"] = "description = \"Run " + s + " workflow.\"\nprompt = \"Read .agents/skills/" + s + "/SKILL.md fully and follow the canonical workflow.\"\n"
	}
	return m
}

const agentsMergeCheckRow = `| ` + "`merge:check+review`" + ` | Non-draft code PRs (any file outside ` + "`.md`" + ` and ` + "`openspec/**/*.{md,yml,yaml,json}`" + `, plus the agent instruction files ` + "`AGENTS.md`" + ` and ` + "`CLAUDE.md`" + ` at any depth, ` + "`.agents/protocol.md`" + `, ` + "`.agents/rules-index.md`" + `, ` + "`.claude/agents/`" + `, ` + "`.agents/contracts/`" + `, ` + "`.agents/skills/`" + ` and ` + "`.claude/skills/`" + `) carry ` + "`implemented-by:`" + ` and ` + "`reviewed-by:`" + ` each naming an agent (` + "`claude`" + `, ` + "`codex`" + `, ` + "`gemini`" + `) with its model and, once ` + "`.agents/review-policy.json`" + ` exists, native effort in parentheses (` + "`claude (opus, high)`" + `), the reviewer not weaker by tier then band (` + "`ateam review compare`" + `) and a different agent only when the policy sets ` + "`cross_provider`" + `, plus a PR comment review record (` + "`reviewed-by: <agent>`" + ` or ` + "`### Independent Cross-Agent Review`" + `) naming a PR commit with only clean ` + "`main`" + ` merges or docs-only commits after it, checked alongside active ` + "`main`" + ` ruleset and open ` + "`class:flake`" + ` issues by ` + "`ateam review gate`" + ` | ` + "`scripts/merge-check.sh`" + `; ` + "`.agents/protocol.md`" + ` |`

const indexMergeCheckRow = `| ` + "`merge:check+review`" + ` | Non-draft code PRs (any file outside ` + "`.md`" + ` and ` + "`openspec/**/*.{md,yml,yaml,json}`" + `, plus the agent instruction files ` + "`AGENTS.md`" + ` and ` + "`CLAUDE.md`" + ` at any depth, ` + "`.agents/protocol.md`" + `, ` + "`.agents/rules-index.md`" + `, ` + "`.claude/agents/`" + `, ` + "`.agents/contracts/`" + `, ` + "`.agents/skills/`" + ` and ` + "`.claude/skills/`" + `) carry ` + "`implemented-by:`" + ` and ` + "`reviewed-by:`" + ` each naming an agent (` + "`claude`" + `, ` + "`codex`" + `, ` + "`gemini`" + `) with its model and, once ` + "`.agents/review-policy.json`" + ` exists, native effort in parentheses (` + "`claude (opus, high)`" + `), the reviewer not weaker by tier then band (` + "`ateam review compare`" + `) and a different agent only when the policy sets ` + "`cross_provider`" + `, plus a PR comment review record (` + "`reviewed-by: <agent>`" + ` or ` + "`### Independent Cross-Agent Review`" + `) naming a PR commit with only clean ` + "`main`" + ` merges or docs-only commits after it, checked alongside active ` + "`main`" + ` ruleset and open ` + "`class:flake`" + ` issues by ` + "`ateam review gate`" + ` | ` + "`scripts/merge-check.sh`" + ` |`

const protocolVerifyStep = `4. **Verify (4-Gate Definition of Done):** ` + "`task verify`" + ` green, ` + "`ateam doctor`" + ` parity green, ` + "`implemented-by:`" + ` and a not-weaker ` + "`reviewed-by:`" + ` recorded (` + "`ateam review gate <pr>`" + `) in a PR comment starting ` + "`reviewed-by: <agent> (<model>, <effort>)`" + ` and naming one PR commit as ` + "`Reviewed at <sha>`" + ` (template and when a later commit needs a new one: ` + "`.agents/contracts/reviewer.md`" + `), and Ponytail exit summary stated.`

const closeRuleRow = `| ` + "`review`" + ` | A PR archives its completed OpenSpec change in a document-only commit after its approving review record and before auto-merge is armed (on Gitea, before it is marked ready); once its required check is green on an up-to-date branch and the squash auto-merge (GitHub or Gitea) has landed, the claiming agent removes its worktree and remote branch (the ` + "`main`" + ` run is informational), and a review checkout is removed when its record is posted | ` + "`.agents/protocol.md`" + ` § Close; ` + "`ateam state pickup`" + ` worktree labels |`

const protocolClaimState = `- **Who has claimed what:** A draft PR on an agent-prefixed branch (` + "`claude/<topic>`" + `, ` + "`codex/<topic>`" + `, ` + "`gemini/<topic>`" + `, ` + "`agy/<topic>`" + `) in its own worktree (` + "`git worktree list`" + `), with ` + "`Closes #n`" + ` or ` + "`Addresses #n`" + `.`

const protocolClaimStep = `2. **Claim:** Create or switch to an isolated worktree at ` + "`.worktrees/<agent>-<topic>`" + `, the gitignored directory inside the repository, unless the host creates it for you (Enjoy's ` + "`move_to_worktree`" + `, herdr, T3 Code), on an agent-prefixed branch (` + "`claude/…`" + `, ` + "`codex/…`" + `, ` + "`gemini/…`" + `, ` + "`agy/…`" + `; T3 Code names its own ` + "`t3/<topic>`" + `), backed by a draft PR on GitHub or Gitea.`

const protocolCloseStep = `5. **Handoff or Land (Close):** At a session boundary or before context compaction, run ` + "`ateam state handoff`" + ` (or ` + "`/handoff`" + `) to record the 5-field pickup prompt. When a PR lands an OpenSpec change, mark it ready with the change still under ` + "`openspec/changes/<id>/`" + `, its last task (the archive) open and its ` + "`Hold: OPEN-Q proposal awaits owner approval`" + ` gone; a ` + "`REQUEST CHANGES`" + ` round appends its tasks to that change. Once the latest review record approves, move the change to ` + "`openspec/changes/archive/<date>-<id>/`" + ` in one commit touching only documents, which on GitHub needs no new record, and only then arm auto-merge. That commit ticks every task the change still lists, since ` + "`ateam state spec-check`" + ` fails an open task in a change archived since the base. A run a coordinator started arms only on the coordinator's message ([developer contract](contracts/developer.md)). On Gitea, where every commit after the record needs a new one, make that move before the PR is marked ready. A PR with no OpenSpec change arms auto-merge once marked ready. Merging with a completed unarchived change is a Close-gate miss, not a follow-up. Arm auto-merge with (` + "`gh pr merge --squash --auto`" + `; on Gitea, ` + "`POST /repos/{owner}/{repo}/pulls/{n}/merge`" + ` with ` + "`{\"do\":\"squash\",\"merge_when_checks_succeed\":true}`" + `); the merge fires when the required check is green on an up-to-date branch, and arming it past a previously red required job needs the cause fixed or an owner waiver. Once marked ready, a code PR waits for its review, and the review policy's ` + "`review_launch`" + ` says who starts the reviewer: under ` + "`manual`" + ` (the default) stop at ready-for-review and hand off, and a person or a scheduled workflow starts it; under ` + "`agent`" + `, your coordinator, or you without one, runs ` + "`ateam review request <n>`" + `, which prints the eligible reviewer runs and, with a host manifest in ` + "`.agents/hosts/`" + `, starts the reviewer or names the host tool to call. The record then shows on your worktree's pickup line after ` + "`ateam state sync`" + ` runs in your own checkout, which keeps its own cache; ` + "`ateam state pickup`" + ` alone skips the fetch while that cache is under 30 seconds old. Once the merge has landed, remove the worktree you claimed and delete its remote branch; ` + "`ateam state prune`" + ` does both for every clean, merged worktree on your agent prefix that no other session holds or handed off in the last 30 minutes; another session's writer lease lets it go only when its process is proven exited on this host (` + "`--force`" + ` lifts the 30-minute window, the coordinator worktree rule and a just-exited lease's ten minutes, never a live or unproven lease; ` + "`--dry-run`" + ` first lists what it would remove and ends with the ` + "`approve:`" + ` line that removes exactly that, which the [cleanup skill](skills/cleanup/SKILL.md) runs on the owner's one yes). The ` + "`main`" + ` run is informational: a red one after a green up-to-date PR run is a tracked issue, not a reason to keep the worktree. Review checkouts (` + "`.worktrees/<agent>-review-pr-<n>`" + `, detached; ` + "`ateam state prune`" + ` also removes them once the PR is closed) are removed when the review record comment is posted. Pickup labels every merged and PR-less worktree; a finished worktree older than a day is yours to explain or remove. When an epic or milestone closes, a whole-repository review is due: read the repository as one system, then record it with ` + "`ateam review whole --at <sha>`" + `; the pickup line's ` + "`since-review=`" + ` counts what has landed since. It is advice, not a merge gate.`

// t3CardPath is the card the pickup and handoff skills render with T3 Code's html_render (#304).
const t3CardPath = ".agents/skills/handoff/t3-card.html"

// t3CardCondition opens the card paragraph; on any host without both markers the skills render nothing.
const t3CardCondition = "**T3 Code card.** Only when the `html_render` tool is available to you and `printenv T3CODE_THREAD_ID` prints a non-empty value:"

// t3CardParagraph is the one card paragraph each of the pickup and handoff skills carries.
func t3CardParagraph(kind, link string) string {
	return t3CardCondition + " after the report above, read [t3-card.html](" + link + "), replace each double-brace placeholder with a fact read this turn (escape `& < > \" '` first, write `not checked` for anything you did not read, and put the handoff goal and done-when only in the Agent-written region), then call `html_render` with that HTML, the title `" + kind + " · <branch>`, and height 560. On any other host, skip this step.\n"
}

const t3CardHTML = `<!doctype html>
<!-- ateam T3 Code confidence card (#304). Read by the pickup and handoff skills only in a T3 thread.
Replace every double-brace placeholder with a value read this turn, escaping & < > " ' first; write "not checked" for
anything not read. Each *_CLASS is one of ok, wait, fail, unk. Render with html_render, height 560 (measured: 551 px at 360 wide, 378 px at 728).
No script and no remote URL: the card neither fetches nor runs anything. -->
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>{{KIND}} · {{BRANCH}}</title>
<style>
:root{color-scheme:dark light;--fg:#e6e6e6;--mut:#9a9a9a;--bg:#161616;--line:#2c2c2c;--ok:#3fb950;--wait:#d29922;--fail:#f85149;--unk:#8b949e}
@media (prefers-color-scheme:light){:root{--fg:#1f2328;--mut:#59636e;--bg:#fff;--line:#d1d9e0;--ok:#1a7f37;--wait:#9a6700;--fail:#cf222e;--unk:#59636e}}
*{box-sizing:border-box}body{margin:0;padding:12px;background:var(--bg);color:var(--fg);font:14px/1.4 system-ui,-apple-system,sans-serif}
h1{font-size:15px;margin:0 0 2px}.sub{color:var(--mut);font-size:12px;margin-bottom:10px;overflow-wrap:anywhere}
.row{display:grid;grid-template-columns:84px 1fr;gap:8px;padding:7px 0;border-top:1px solid var(--line)}
.k{font-weight:600}.v{overflow-wrap:anywhere}.s{font-weight:600;margin-right:6px}
.ok .s{color:var(--ok)}.wait .s{color:var(--wait)}.fail .s{color:var(--fail)}.unk .s{color:var(--unk)}
.free{margin-top:10px;border:1px dashed var(--line);border-radius:6px;padding:8px}
.free h2{font-size:12px;margin:0 0 4px;color:var(--mut);font-weight:600;text-transform:uppercase;letter-spacing:.04em}
.free p{margin:2px 0;overflow-wrap:anywhere}
</style></head><body>
<h1>{{KIND}} · {{REPO}}</h1>
<div class="sub">{{BRANCH}} @ {{HEAD}} · {{TIME}}</div>
<div class="row {{PROPOSAL_CLASS}}"><div class="k">Proposal</div><div class="v"><span class="s">{{PROPOSAL_STATE}}</span>{{PROPOSAL}}</div></div>
<div class="row {{CLAIM_CLASS}}"><div class="k">Claim</div><div class="v"><span class="s">{{CLAIM_STATE}}</span>{{CLAIM}}</div></div>
<div class="row {{GATES_CLASS}}"><div class="k">Gates</div><div class="v"><span class="s">{{GATES_STATE}}</span>{{GATES}}</div></div>
<div class="row {{REVIEW_CLASS}}"><div class="k">Review</div><div class="v"><span class="s">{{REVIEW_STATE}}</span>{{REVIEW}}</div></div>
<div class="row {{MERGE_CLASS}}"><div class="k">Merge</div><div class="v"><span class="s">{{MERGE_STATE}}</span>{{MERGE}}</div></div>
<div class="free"><h2>Agent-written (not verified)</h2><p><b>Goal:</b> {{GOAL}}</p><p><b>Done when:</b> {{DONE_WHEN}}</p></div>
</body></html>
`
