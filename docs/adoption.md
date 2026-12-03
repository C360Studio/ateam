# Adopting ATeam in a repository

ATeam is a Go-first lab for testing agent harness configuration, with partial Rust support ([Rust repositories](#rust-repositories)). Its portable coordination mechanisms can be useful in other projects, but it does not provide a validated end-to-end workflow for every language. Choose its workflow intentionally: the generated instructions favor Ponytail’s smallest-complete-change discipline, OpenSpec, worktrees, issue-linked draft PRs, and explicit handoffs.

See [bringing ateam into an existing repository](brownfield.md) for a worked path through `init` and `doctor`, and [how the harness runs](hook-flow.md) for the hook lifecycle and which workflow rules rely on agent cooperation.

## Adoption steps

1. Build/install ATeam and make the executable available to your agents. Building ATeam is separate from building the project you want agents to edit.
2. Review your existing agent instructions and settings. Run `ateam init` in the intended repository without `--force` and merge what `ateam doctor --check` lists, as in the [brownfield guide](brownfield.md); `--force` is not the migration path. It overwrites generated documents/adapters but preserves client settings. Before it replaces a hand-edited `AGENTS.md`, `CLAUDE.md`, `.agents/protocol.md` or `.agents/rules-index.md`, it copies the old bytes to `<name>.ateam-backup-<YYYYMMDD-HHMMSS>` beside the file and lists those paths under `backed_up` in its JSON output; move your own rules back from there. Follow the [MCP migration guide](mcp.md#migrating-existing-configurations) to merge registration into existing files.
3. Adapt the instructions to your language and actual delivery policy. Generated references to Go tooling, mutation checks, and verification targets are not automatic implementations of those checks. Keep canonical instructions and adapter/rule-index parity consistent.
4. Create a `Taskfile.yml` exposing your project's checks, including a `verify` target: `ateam doctor --check` fails without one, because the shipped skills and protocol run `task verify`. For example, a Python project's `verify` task could run its existing lint/type/test commands. Do not copy ATeam's own Taskfile unchanged: it expects this repository's `cmd/`, `internal/`, `go.mod`, and Svelte `ui/` layout.
5. Run `ateam doctor --check`, inspect `ateam task list`, and execute the project checks. Separately verify that your installed agent versions actually load the intended instructions, hooks, and MCP settings. A parity pass is not an integration certification.
6. Use pickup and handoff for continuity. Handoff can post to the open PR; use `--no-post` for a local-only checkpoint.

For non-Go mutation evidence, the shared protocol describes a manual backup/checksum approach, and Rust adopters run `cargo-mutants` ([Rust repositories](#rust-repositories)). That is a workflow responsibility, not a built-in equivalent of `ateam mutate` for another language.

## Feature and language boundaries

| Feature | Current behavior |
| --- | --- |
| `ateam init` | Writes the same templates regardless of language across Claude Code, Codex CLI, Gemini CLI, and Antigravity (`agy` via `.agents/hooks.json` and `.agents/plugins/ateam/`), including ~500k token context/auto-compaction defaults where supported (`.claude/settings.json`, `.codex/config.toml`, `.gemini/settings.json`). Leaves existing role contracts under `.agents/contracts/` in place; [link them to the base contracts](brownfield.md#existing-specialist-contracts). Does not inspect manifests to select a toolchain, create a Taskfile, install tools, or migrate existing configuration. Existing client configuration is always preserved, including with `--force`; that flag replaces generated documents and adapters, first copying a hand-written `AGENTS.md`, `CLAUDE.md`, `.agents/protocol.md` or `.agents/rules-index.md` to `<name>.ateam-backup-<YYYYMMDD-HHMMSS>`; missing files are added and ignore entries are appended. |
| Hooks, modes, pickup/handoff, forge state, board | Operate on repository/session metadata rather than a language compiler. This is architectural portability, not evidence of complete support for every project or agent version. |
| OpenSpec tracks (`spec-queue`, `spec-check`) | Language-independent workflow files under `openspec/`. Non-trivial changes declare `quick` (`proposal.md` + `tasks.md`, no `design.md`) or `design` (adds `design.md` via `/design` and `.agents/contracts/architect.md` when a Requirement, cross-capability change, adopter surface, boot/durability path, or gate file is in scope), gated on `Approved-by: <name> (<YYYY-MM-DD>) sha256:<12 hex>` in `proposal.md` (bound to the digest of `proposal.md` and `design.md`; `spec-check` fails once it is stale) and Task 1's `Hold: OPEN-Q proposal awaits owner approval`. `ateam state spec-check` enforces task-scoped `Hold:` placement in Go, warns without failing past 60 lines (`proposal.md`) or 120 lines (`design.md`), and runs `openspec validate --all --strict --no-interactive` when `node_modules/.bin/openspec` or `openspec` on `PATH` exists (printing a skip notice otherwise). `ateam init` writes `openspec/config.yaml` as `schema: spec-driven` plus the `rules: design:` that `.agents/skills/design/SKILL.md` also carries, so `openspec instructions design` shows them; an existing `openspec/config.yaml` is left untouched. Triggers are reviewed by humans/agents, not diff-parsed, and `ateam review gate` prints a non-blocking note when a code PR's OpenSpec change lacks `Approved-by:`. |
| `ateam test-spec` | Validates attached `// spec:` references on Go Test/Fuzz/executable Example, Vitest, and Rust (`#[test]`-style attribute) declarations against exact OpenSpec requirement headings. This is syntactic attribution, not semantic coverage. A brownfield repository starts with `--base <ref>`, which gates only tests changed since `<ref>` ([brownfield guide](brownfield.md#5-gate-new-tests-first)). Other test frameworks/languages need project-owned enforcement; initialization does not create a Taskfile gate. See [the protocol](../.agents/protocol.md#test-to-spec-attribution). |
| `ateam review` | Optional project-approved model comparisons and independent review evidence. Requires explicit policy. `setup`, `route`, `check` and `compare` launch no models; `ateam review request` starts a reviewer only under `review_launch: agent` with a host manifest ([review launch hosts](#optional-review-launch-hosts)). Enforces no runtime sandbox and installs no branch protection. See [model review](model-review.md). |
| `ateam mutate` | Requires a non-test `.go` target, an external mutant copy, and a working Go test environment. Rejects other source extensions before starting tests. Rust adopters run `cargo-mutants` instead ([Rust repositories](#rust-repositories)); there is no Python or JavaScript recipe. |
| `ateam state debt` | Scans only `.go`, `.ts`, `.js`, `.svelte`, `.sh`, `.yml`, `.yaml`, `.rs`, `.py`. Skips `_test.go` and `.test.ts`, plus any directory with one of these names at any depth: `.git`, `.ateam`, `.agents`, `.claude`, `.codex`, `.gemini`, `.worktrees`, `.enjoy-logs`, `.svelte-kit`, `node_modules`, `vendor`, `dist`, `build`, `bin`, `coverage`, `playwright-report`, `test-results`, `openspec`, `docs`, `testdata`, `benchmarks`, `target`, `.venv`, and `__pycache__`. A Rust `src/bin/` is therefore not scanned. Extensionless `Dockerfile` and `.toml` (`Cargo.toml`) are not scanned by decision (#383): keep build-file shortcuts in a scanned script or source file. Java, JSX, and TSX files are skipped, not diagnosed as unsupported. |
| Shortcut syntax | A line must begin with optional whitespace followed by `//`, `///`, `//!` (optionally followed by a nested `//`), `#`, or `--`, then `shortcut:`. The first comma outside `()` and `[]` separates the limit from its revisit trigger; when no comma is outside brackets (for example `a (b, c)` or an unclosed `(`), the first comma does. This is a text scan, not a language parser; trailing code comments and HTML comments are not recognized. |
| `ateam task` / `ateam_task` | Requires a project-owned `Taskfile.yml` and the Task executable to run targets. Target discovery asks `task --list-all --json`, so Task v3 `includes:` targets are listed and accepted (#206); when the Task executable is absent or fails, it falls back to two-space-indented top-level tasks in the root `Taskfile.yml`. Missing Taskfiles or unknown targets produce errors. |
| `ateam doctor` | Checks local file/configuration parity, schema budget, and measured hook latency (warns above the 10ms target, fails `--check` above 100ms; best of three warm runs). `AGENTS.md` and `.agents/rules-index.md` must agree with each other on numbered rule sections and table rows, and `.agents/protocol.md` must keep the phrases the harness depends on, but the rules themselves are yours (#158). Only the eight canonical skills (`pickup`, `handoff`, `preflight`, `ponytail`, `review-pr`, `design`, `coordinate`, `prepare`) get strict checks; other skills are listed as `adopter_skills` and adapter aliases as `skill_aliases` (#159). It warns about completed but unarchived OpenSpec changes, duplicate `ateam serve` processes, and a running `ateam mcp` process that serves this repository and is older than the build it is compared with (`HEAD` in the ateam checkout, the on-disk `bin/ateam` elsewhere); processes serving other repositories are listed but not warned about, and the binary-versus-`HEAD` provenance check applies only in the ateam checkout (#150, #151). It fails `--check` when the root `Taskfile.yml` is missing or has no `verify` task, found the way `ateam task` lists targets (a `verify` alias does not count), because the shipped skills and protocol run `task verify` (#415). It warns, never fails, when `.agents/review-policy.json` ranks a model differently from ateam's built-in reference table or lacks one of its entries, and when a Claude, Codex or Gemini settings file or agent frontmatter names a model no tier ranks; `--models` also asks each provider with a key in the environment (`ANTHROPIC_API_KEY`, `OPENAI_API_KEY`, `GEMINI_API_KEY` or `GOOGLE_API_KEY`) which models it serves, caching the IDs in `.ateam/models.json` for 24 hours, and reads the model lines on the last 20 merged pull requests (#505). It warns, never fails, when a `.agents/hosts/` manifest lacks a fix a release required ([review launch hosts](#optional-review-launch-hosts), #536). Plain `ateam doctor` makes no network call. Does not validate your language toolchain, task coverage, or actual live-agent integration. |
| `ateam bench` | Runs built-in offline self-tests (`--selftest`, `--rescore`) and paired Go benchmark experiments (`run`, `compare`, `rescore`, `export`) with command or native API adapters (`claude`, `codex`, `gemini`) and versioned instruction bundles ([benchmarks/README.md](../benchmarks/README.md)). Does not benchmark arbitrary non-Go repositories or prove general agent performance gains on real project work. |

Sources: [scanner](../internal/state/shortcut.go), [initialization](../internal/bootstrap/bootstrap.go), [task runner](../internal/taskrunner/taskrunner.go), [mutation runner](../internal/mutate/mutate.go), [CLI](../cmd/ateam/main.go), and [benchmark fixtures](../internal/bench/bench.go).

## Rust repositories

What a Cargo repository gets, as of v0.4.4. Owner rulings are on #385 and #386; the first adopter was a Cargo workspace with one crate excluded from it.

**Works unchanged.** Hooks, MCP, modes, pickup/handoff, forge state and the merge gate, OpenSpec tracks, and `ateam doctor` read repository and session metadata, not a compiler.

**Rust-aware.** `ateam state debt` scans `.rs` and skips `target/` at any depth, and any directory named `bin` too, so shortcuts under `src/bin/` are not seen (the full skip list is in the row above). `ateam test-spec` gates every function whose outer attribute path ends in `test` (`#[test]`, `#[tokio::test]`, `#[async_std::test]`), found by path whether or not its crate is a workspace member, with no Rust toolchain; macro-generated tests fail closed ([protocol](../.agents/protocol.md#test-to-spec-attribution)).

**Mutation evidence: `cargo-mutants`.** `ateam mutate` stays Go-only. Install `cargo-mutants` yourself and run it on the code a test covers, for example `cargo mutants --file src/frame.rs`. It mutates a copy of the tree, so the working tree stays untouched, and writes each outcome under `mutants.out/` (gitignore it). Report its outcomes in ateam's vocabulary:

| `cargo-mutants` | Report as |
| --- | --- |
| `caught` | `detection` |
| `missed` | `survivor` |
| `unviable` (does not build) | `invalid` |
| `timeout`, or the unmutated baseline fails | `inconclusive` |

A repository that builds only in Docker runs `cargo mutants` inside its build container; that is a documented limit, not a blocker.

**Worktrees and excluded crates.** The Claim rule puts worktrees under `.worktrees/` inside the repository. A crate listed in the root manifest's `exclude` then fails with "current package believes it's in a workspace when it's not": cargo skips the worktree's root manifest and walks up to the main checkout's. Add an empty `[workspace]` table to the excluded crate's `Cargo.toml`; member crates are unaffected. An excluded crate also keeps its own `Cargo.lock`; commit it, or `task verify` leaves the tree dirty.

**A `task verify` that passed:**

```yaml
verify:
  cmds:
    - cargo clippy --workspace -- -D warnings
    - cargo test --workspace
    - cargo check -p firmware-core --target thumbv7em-none-eabihf   # no_std crates on the embedded target
    - cargo check --manifest-path boards/pilot/Cargo.toml --features board-a   # excluded crate, per board feature
    - ateam state spec-check
    - ateam test-spec
    - ateam doctor --check
```

Docker-only: replace the `cargo` lines with `docker build --target test .` (a stage that runs clippy and tests) plus the container smoke tests, and keep the three `ateam` lines on the host.

**Generated instructions.** `ateam init` writes the same text for every language; tool names in it are labelled examples (Go: `gofmt`, `go vet`, `revive`, `testing.F`; Rust: `rustfmt`, `clippy`, `proptest`, `cargo-mutants`). Replace `.agents/rules-index.md` whole with your own rows, as the [brownfield guide](brownfield.md) describes. ateam ships no Rust developer or reviewer contract: add one as an [existing specialist contract](brownfield.md#existing-specialist-contracts) (for example `.agents/contracts/rust-reviewer.md`) that opens by pointing at the base contract.

## What the host governs

ATeam does not govern what data leaves the machine, who can see the result, which tools a session may run, or what a session may spend. The host runtime (Claude Code, Codex CLI, Gemini CLI, Antigravity, or a wrapper such as Enjoy, herdr or T3 Code) owns these, and ateam cannot see the host's settings. Decide each one before work starts:

| Concern | What ateam does | Where to set it |
| --- | --- | --- |
| Egress | ATeam's own network calls go to the forge (sync, pickup, handoff comments, commit statuses, the merge gate) and, for live `ateam bench` runs, to the model endpoints you configure. The agent's prompts, file contents and command output go to its model provider through the host. | The host's provider and telemetry settings, and your account or organization agreement with the model provider |
| Audience | Handoff comments, review records and commit statuses are written to the PR. On a public repository anyone can read them, and the PR body, branch names and commits too. | The repository's visibility on the forge. Keep private data out of a public repository's PRs |
| Effectful tools | Hooks run `ateam hook` and never block or grant a tool. The reviewer contract asks for a read-only review, but nothing in ateam enforces it. | The host's permission and sandbox settings, for example `permissions` in `.claude/settings.json` and `sandbox_mode` and `approval_policy` in `.codex/config.toml`, for both the implementing and the reviewing session |
| Spend | No bound. `ateam bench` records the usage and cost the Claude CLI reports after a run, but sets no budget. | The model provider's spend limits, or the host's own limit if it has one |

## Hooks outside the project settings

A project that pins its client settings file (for example a review manifest that hashes `.claude/settings.json`) can register ateam's hooks elsewhere and set `ATEAM_HOOK_SCOPE=user` in the environment that runs `ateam doctor`. `ateam hook` itself reads no settings file. With the knob set, a client whose project hook file lacks the hooks passes when one of its local or user-scope files carries them all (`.claude/settings.local.json` is project-local and untracked, not user scope):

| Client | Project file | Local and user-scope files doctor reads, in order |
| --- | --- | --- |
| Claude Code | `.claude/settings.json` | `.claude/settings.local.json`, `~/.claude/settings.json` |
| Codex CLI | `.codex/hooks.json` | `~/.codex/hooks.json` |
| Gemini CLI | `.gemini/settings.json` | `~/.gemini/settings.json` |
| Antigravity | `.agents/hooks.json` | none; doctor reports that `agy` has no user-scope hooks doctor reads |

The file must be valid JSON and carry every required `ateam hook --event <event>` command and the client's `--agent`, the same checks as the project file. Hooks split across files fail: each file is checked on its own, so a partial or malformed file never passes. Doctor's JSON names the file that satisfied each client under `hook_sources`. Unset, doctor reads only the project files, as before; any other value is a violation. `~` is the home directory from `os.UserHomeDir` (`$HOME` on Unix), and Codex's `$CODEX_HOME` is not read. Gemini's context file (the nested `context.fileName`; Gemini CLI ignores the top-level `contextFileName`) must be `AGENTS.md`: the project file's value wins when it sets one, as Gemini gives project settings precedence; only when it sets none and the knob is set does `~/.gemini/settings.json` decide, and the violation names the file whose value was checked. Doctor checks files, not whether the client loads them, with one exception. Codex runs project hooks only after you run `codex` in the checkout and approve them, and it records that approval per absolute `.codex/hooks.json` path in `$CODEX_HOME/config.toml` (`~/.codex/config.toml` when `CODEX_HOME` is unset). Codex 0.172.0 keys a linked git worktree to its main checkout's path, so approving the hooks once in the main checkout covers its worktrees (#529); each separate clone needs its own approval. Doctor reports `codex_hook_trust` (`trusted`, `untrusted`, or `not checked: <reason>`) and warns, without failing `--check`, when an event lacks an approval for this checkout or, in a linked worktree, for its main checkout. It checks only that an approval exists, not its hash, so an approval that an edit to the hooks revoked still reads `trusted`. `ateam review request` asks codex itself instead (below), so the two can disagree; the launch refusal then quotes codex's reason.

## Command dependencies

A single compiled executable does not mean every command works without external tools.

| Operation | Requirements |
| --- | --- |
| Install a release | Go only: `go install github.com/c360studio/ateam/cmd/ateam@<tag>` (no Node or Task). The board UI is not embedded in a module install. |
| Build ATeam from source | Go at the version in `go.mod` (currently 1.26.4), Node/npm for the embedded UI, and Task if following the Taskfile build path. Install UI dependencies first with `npm ci` in `ui/`. |
| Run hooks | The `ateam` executable the hook command names (a bare `ateam`, as `init` writes it, resolves on the agent's PATH), readable repository files, and writable local state for events that save it. No subprocesses or network calls in the hook handler. |
| Inspect live Git/worktree state | Git and a repository. Some hook paths read Git metadata directly; full reconciliation invokes Git. |
| Execute project tasks | Task plus the tools used by those tasks. Go is not required merely because a project task runs a Python or JavaScript test command. |
| Test-to-spec attribution | Go and Rust scanning use the compiled binary (Rust needs no toolchain; macro-generated, `rstest` and `test_case` tests are unsupported); Vitest scanning also needs Node and TypeScript at the target repository’s `ui/node_modules/typescript`. Supported test filenames and wrapper limitations are in the protocol. |
| Go mutation / benchmark behavioral self-tests | Go toolchain and a usable build cache. These tests spawn `go test`; offline means no model API calls, not that a toolchain can be absent. |
| Forge state/issue operations | Network access and suitable authentication; GitHub state operations use `gh`, while Gitea supports its API/token and `tea` paths. Local-only work does not require forge access. |
| Review setup / route | Local files and the compiled binary; no network or model launch. The owner supplies approved model identities and comparisons. |
| Review evidence check | Git, a clean checkout matching the live PR head and containing the current default-branch base, plus network access to the forge API. GitHub accepts `GH_TOKEN`, then `GITHUB_TOKEN`, with optional `gh auth token --hostname github.com` fallback only for the default GitHub API. Gitea accepts `GITEA_TOKEN`, then `ATEAM_GITEA_TOKEN`; it does not use `tea` for review evidence. On either forge `ATEAM_TOKEN_READ` (else `ATEAM_TOKEN_WRITE`) is used first; forge writes (PR handoff comments, label bootstrap) use `ATEAM_TOKEN_WRITE` (else `ATEAM_TOKEN_READ`), and `ateam doctor` warns while one token serves both roles. Public readable evidence may work without authentication. |
| Serve the board | The compiled binary with embedded UI assets; Node is a build dependency, not a requirement to serve those assets. |
| herdr app (optional) | The herdr app (herdr-core, `hc`; checked with 0.1.23). Without it nothing changes: every herdr app behavior is gated on `HC_TERMINAL_ID`. |
| herdr CLI (optional) | The herdr terminal multiplexer (`herdr`, 0.9.5), for machines the app does not run on, such as Intel Macs. Install it from herdr, not a package manager: the release binary from github.com/herdrdev/herdr/releases or `herdr.dev/install.sh`. Without it nothing changes: every herdr CLI behavior is gated on `HERDR_ENV=1` with `HERDR_PANE_ID`. |

## Pinning a release per repository

The [README](../README.md#install-a-release-adopters) installs one `ateam` per machine. This section is for a repository that must run a specific release.

`go install` writes to `$(go env GOBIN)`, else `$(go env GOPATH)/bin`, which holds one `ateam`. When two repositories on one machine pin different releases, whichever installed last wins. Give each repository its own directory instead, for example a gitignored `.tools/bin`:

```bash
GOBIN="$PWD/.tools/bin" go install github.com/c360studio/ateam/cmd/ateam@v0.4.7
```

Hooks run the command written in the hook config, and `ateam init` writes a bare `ateam`, which resolves on the agent's `PATH`, not to the repository's pin. To run the pinned binary, change the hook commands to its path, for example `"$CLAUDE_PROJECT_DIR"/.tools/bin/ateam hook --event … --agent claude` in `.claude/settings.json`; `ateam doctor` accepts any hook command whose program ends in `/ateam`. In a linked worktree, `$CLAUDE_PROJECT_DIR` is that worktree, whose `.tools/bin` is empty unless you install there too. Either install into each worktree, or commit a small wrapper such as `scripts/ateam` that execs the main checkout's `.tools/bin/ateam` (found from the worktree's `.git` file, without forking `git`, to keep within the hook budget), and name the wrapper in the hook commands.

A program path with a slash, such as `scripts/ateam`, resolves against the hook's or MCP server's working directory, not `PATH`, so it exits 127 in a session started below the checkout root (for example in `ui/`). `ateam doctor` warns (without failing `--check`) when a hook command or an `ateam` MCP registration without `cwd` uses such a relative path (#378). No host was found to hand hooks the repository root (#339):

| Host | Hook working directory and variable | Wiring |
| --- | --- | --- |
| Claude Code | `$CLAUDE_PROJECT_DIR`, documented as the directory the session started in; not run live | `"$CLAUDE_PROJECT_DIR"/scripts/ateam hook …`; start the session at the checkout or worktree root |
| Gemini CLI 0.43 | Hooks run in the session's working directory, and `$GEMINI_PROJECT_DIR` (also exported as `$CLAUDE_PROJECT_DIR`) is that same directory (read from its source, not run live) | `"$GEMINI_PROJECT_DIR"/scripts/ateam hook …`; start the session at the root |
| Codex CLI | Unverified | Start the session at the root |
| Antigravity (`agy`) | Unverified | Start the session at the root |

The MCP server has the same constraint: it takes its repository from its working directory ([MCP guide](mcp.md)). A command that finds the root itself, such as `sh -c 'exec "$(git rev-parse --show-toplevel)/scripts/ateam" "$@"' ateam hook …`, works from any directory, but it forks `git` on every event: about 11 ms measured here, past the hook's 10 ms budget. A bare `ateam` on `PATH` works from any directory but runs the `PATH` binary, not the pin.

Declare the pin as `ateam_version` in [`.agents/ateam.json`](#team-settings), for example `{"version":1,"ateam_version":"v0.4.7"}`. The version then has one source, and both a Taskfile and CI can read it before ateam is installed: `ATEAM_VERSION: {sh: jq -r .ateam_version .agents/ateam.json}` in a Taskfile, or `go install github.com/c360studio/ateam/cmd/ateam@$(jq -r .ateam_version .agents/ateam.json)` in CI. The older one-line `.agents/ateam-version` file is deprecated and will be dropped in a later release. Until then it is read when the key is absent, and when both declare a pin and they differ, the key wins and doctor warns. With a pin declared, `ateam doctor` reports `pin` and fails when the running binary, or the `hook_binary` the Claude hook command resolves to, is not exactly that release, so a `v0.4.7-8-g<sha>` source build fails a `v0.4.7` pin. A hook binary that does not resolve, as on a CI runner, is reported without failing. Doctor reads only the Claude hook command, so check Codex and Gemini hooks name the same binary. Without a pin, nothing changes; in the ateam checkout itself the pin is ignored, because doctor compares the build with `HEAD` there.

## Forge tokens

Forge reads (board, sync, pickup, review evidence, the merge check) and writes (PR handoff comments, commit statuses, label bootstrap) can use separate tokens: `ATEAM_TOKEN_READ` for reads and `ATEAM_TOKEN_WRITE` for writes. Either one alone serves both roles. When neither is set, `ateam doctor` warns that reads and writes share one token, in CI too; the warning is intended and does not fail `--check`. The merge check treats the variables differently on each forge:

- **Gitea:** `ateam review gate` and `ateam review check` resolve `ATEAM_TOKEN_READ`, then `ATEAM_TOKEN_WRITE`, then `GITEA_TOKEN`, then `ATEAM_GITEA_TOKEN`.
- **GitHub:** the merge check ignores the role variables and uses `gh`'s own resolution (`GH_TOKEN`, `GITHUB_TOKEN`, then `gh auth`). `ateam review check` does honor them first.

CI sets neither role variable, so both gates run on the job token. A role token with less access makes the check fail rather than pass.

## The merge gate on GitHub and Gitea

Call the released binary from your own CI or `task verify`; do not copy ateam's workflows or `Taskfile.yml`. `ateam review gate [PR]` exits 0 on pass, 1 on a failed rule, and 2 when a read was unavailable (`scripts/merge-check.sh` is only a wrapper around it). It checks that main requires a status check with the up-to-date rule, that a non-draft code PR carries `implemented-by:` and `reviewed-by:` with a record at its head, and that no `class:flake` issue is open.

| Behavior | GitHub | Gitea |
| --- | --- | --- |
| Required check | An active ruleset on `main` requires a status check named `Required` with `strict_required_status_checks_policy`. | Branch protection on `main` requires the context `CI / Required (pull_request)`: workflow name `CI`, job name `Required`. Renaming either breaks the gate. |
| More required checks | Set `ATEAM_REQUIRED_CHECKS` to a comma-separated list, for example `Required,Merge check`, and the gate requires every name; unset, it requires `Required` alone. | The same, with full contexts, for example `CI / Required (pull_request),Merge check / Merge check (pull_request)`; unset, `CI / Required (pull_request)` alone. |
| Gate files | ateam's own check: `ateam init` installs neither `scripts/gate-files.sh` nor `gate-files.yml`, and a repository without the script has no gate files (shipped protocol § 4). To add one, adapt the script's `gate` list to your own gate files and make `Gate files` a required check. ateam's `gate-files.yml` runs on `pull_request`, because GitHub's default event policy blocks `pull_request_target` in public repositories from 2026-12-02. A copy still on `pull_request_target` then ends in `startup_failure`, and every PR blocks on the required `Gate files` check until it is switched (#360). The script runs from the PR's tree, so a PR that edits the gate's own files is judged by its copy; review is the control. Deleting or renaming the job leaves the required check missing, so the PR stays blocked. | The same workflow on `pull_request`. Branch protection requires the context `Gate files / Gate files (pull_request)`; one that still lists `(pull_request_target)` blocks every PR. |
| Merge check trigger | In a private or internal repository, run the merge-check workflow on `pull_request_target` with the same `types`, so the workflow comes from the base branch and a PR that edits it is not judged by its own copy. Keep the base-commit checkout and never check out or run the PR's code: the job runs with the base repository's token. The check run still lands on the PR head, so the awaiting probe, the ruleset and `gh run list --branch <head-branch>` behave as under `pull_request` (checked live on a private repository, #402). In a public repository keep `pull_request`, because of the event policy above (#360), and rely on `Gate files` and review. | `pull_request` only. `ateam review gate` refuses `pull_request_target` on Gitea, whose status contexts carry the event name. |
| Awaiting probe | A job that runs `ateam review gate --awaiting` reads the head's `Merge check` check runs, so its token needs `checks: read` beside `contents`, `issues` and `pull-requests: read`. Without it the probe errors and prints no `awaiting=` line, and the full check runs, so a code PR still waiting for its review shows a red `Merge check` instead of the skipped one (#370). A probe job written before v0.4.0 lacks it. | It reads the head's commit statuses, which the job token's `contents: read` covers; no extra permission. |
| Transport | Reads go through the `gh` CLI. | HTTPS only; plain HTTP is refused except on a loopback address. |
| Token in CI | Whatever `gh` finds (`GH_TOKEN` or `GITHUB_TOKEN`). | The Actions job token only, passed as `GITEA_TOKEN`. It cannot read the up-to-date setting, so the gate prints `strict=unverified` and a warning; a local run with an admin token checks it fully. |
| Draft pull requests | Every job is skipped on a draft and renamed off its required name, so a draft reports no result. `Gate files` still runs when a label is removed. | A `WIP:` title marks a draft. Jobs are skipped on it and renamed off their required names, so rerunning a WIP run cannot pass a required check; `edited` (leaving `WIP:`, or any other edit) starts a fresh run. Needs **Gitea 28.x**: older Gitea evaluates neither the job-name expression nor the compound `always()` on `Required`, so keep the pre-#257 workflows there. |

Local forge selection: an exported `GITEA_URL` takes priority over a github.com `origin` (unless `ATEAM_FORGE=github`), so unset it when working on a GitHub repository. Without it, the API URL comes from the `origin` host: an `ssh://` remote's port is dropped because it is the SSH port, and an `http(s)://` remote's port is kept. A forge serving HTTPS on a non-default port behind an SSH remote needs `GITEA_URL`. Forge transport errors print the full request URL, host included, so do not paste gate output from a private Gitea instance into a public place.

## Decision records and retention

Three decision classes are consequential in this repository. The forge history is their only record, and it is kept for the life of the repository. ATeam keeps no other copy. The `.ateam/` cache and handoff text are not records.

| Decision | Who decides | Record |
| --- | --- | --- |
| Merge | The squash auto-merge, after the required check and the merge gate pass | The merged PR with its `implemented-by:`, `reviewed-by:`, review record comment and check runs, and the squash commit on `main` |
| Gate-change approval | The owner, by a yes naming the PR and its head sha; the developer run that claimed the PR posts the record on it | The `gate-change-approved` label event and the `gate-change-approved: <sha>` PR comment ([protocol § 4](../.agents/protocol.md)) |
| Proposal approval | The owner | The `Approved-by: <name> (<YYYY-MM-DD>) sha256:<12 hex>` line in the change's `proposal.md` and the commit that removed its `OPEN-Q` hold, kept under `openspec/changes/archive/` |

A record disappears when someone deletes a PR comment, removes a label, deletes the repository, or rewrites `main`. Under a shared forge login the record names the login, not the person who acted. An adopting repository declares its own classes and retention. Copy this table only if the forge history really is its record.

## Informational commit statuses

`ateam state sync` and a posting handoff (`ateam state handoff` without `--no-post`, or the MCP `ateam_state` handoff without `post: false`) set three commit statuses on the open PR head, so GitHub, Gitea, and any client that shows a PR's checks list shows them too. Sync covers each open PR whose branch has a worktree on this machine; a handoff covers its own branch's PR. A reviewer's `ateam review notify --record` sets `ateam/review-record` alone, on the commit its record names, so the verdict shows even when auto-merge lands before the author's next sync (#414). They describe the PR; no gate reads them, none is a required check, and `task merge:check` is unchanged. Hooks, pickup, prune, board, the MCP pickup, and the UI never write them.

| Context | Condition (first match wins) | State and description |
| --- | --- | --- |
| `ateam/proposal` | the PR touches no `openspec/changes/` directory | not posted |
| `ateam/proposal` | a touched change has an empty `Approved-by:` or an open `OPEN-Q` hold at the head | `pending` `awaiting owner approval (OPEN-Q): <id>` |
| `ateam/proposal` | a touched change's `Approved-by:` digest no longer matches its `proposal.md` and `design.md` at the head | `pending` `approval stale: <id>` |
| `ateam/proposal` | every touched change is approved | `success` `approved by <name> (<YYYY-MM-DD>): <id>` |
| `ateam/handoff` | no handoff on the branch | not posted |
| `ateam/handoff` | the handoff checkpoint is not the PR head | `pending` `handoff stale: at <sha7>, head <sha7>` |
| `ateam/handoff` | the handoff tree was dirty | `pending` `handoff at <sha7> has uncommitted changes` |
| `ateam/handoff` | otherwise | `success` `handoff at <sha7>, <time UTC>` |
| `ateam/review-record` | no review record | not posted |
| `ateam/review-record` | on GitHub, every commit after the record's is a document-only commit or a merge of `main` touching none of the PR's code files, the commits `task merge:check` accepts | the verdict rows below, with `, current at head <sha7>` appended |
| `ateam/review-record` | the record names another commit | `pending` `record at <sha7> is behind head <sha7>` |
| `ateam/review-record` | `APPROVE` or `REQUEST CHANGES` | `success` or `failure` `<verdict> self-reported by <agent> (<model>, <effort>) at <sha7>`: the record's own lines name the reviewer and models, and no check reads who wrote the comment |
| `ateam/review-record` | any other verdict, or none | `pending` `record at <sha7> has no single verdict` |

A context is written only when its state or description differs from the latest status with that context on the head, so a repeated sync posts nothing. Writes use the write token (`ATEAM_TOKEN_WRITE`, see above), which needs permission to set commit statuses. A rejected write prints one warning and never changes an exit code; `ateam doctor` then warns from the cache, naming the context and HTTP or `gh` exit code but never the token, and `--check` still passes. `REQUEST CHANGES` shows as a red check although nothing requires it. Statuses refresh only on sync, posting handoffs and a reviewer's notify, so they lag a bare `git push` until the next one. Set `commit_statuses: false` in [`.agents/ateam.json`](#team-settings) to turn all of this off for the team, or `ATEAM_COMMIT_STATUSES=0` (or `1`) to override that on one machine.

## Team settings

A team can commit settings it chooses in `.agents/ateam.json`. The file is optional. Without it, ateam behaves as it does today and `ateam init` writes the same bytes. It is not a gate file: a key that can weaken a merge gate belongs in `.agents/review-policy.json` or gate-protected workflow env, never here. `ATEAM_*` environment variables carry only per-machine, per-session, secret or test values, or a documented override, and `.ateam/` is runtime cache only.

```json
{
  "version": 1,
  "merge_method": "rebase",
  "default_branch": "trunk",
  "commit_statuses": false,
  "ateam_version": "v0.4.7",
  "ateam_command": "scripts/ateam",
  "forges": [{"provider": "gitea", "base_url": "https://git.example", "owner": "team", "repo": "app"}]
}
```

| Key | Values and default | Effect |
| --- | --- | --- |
| `version` | `1`, required | Any other value is an error. |
| `merge_method` | `squash` (default), `merge`, or `rebase` | `ateam init` writes `gh pr merge --<method> --auto` and Gitea `"do":"<method>"` into the Close rule and the protocol Close step. Under `review_record: aip` it has no effect, since no PR is merged. |
| `default_branch` | a branch name; unset keeps both `main` and `master` as the default branch | Only this branch counts as the default branch for worktree labels, prune, handoff freshness, and ahead/behind counts, which are measured against it. |
| `commit_statuses` | `true` (default) or `false` | Turns [commit statuses](#informational-commit-statuses) on or off. `ATEAM_COMMIT_STATUSES` set to `0` or `1` overrides it on one machine; any other value is ignored. |
| `ateam_version` | one release such as `v0.4.7`; unset declares no pin | [`ateam doctor`](#pinning-a-release-per-repository) fails when the running binary or the hook binary is not exactly this release. It replaces the deprecated `.agents/ateam-version` file, which is read only when the key is absent; when both are set and differ, the key wins and doctor warns. |
| `ateam_command` | one word of letters, digits, `_`, `.`, `/` and `-`, not starting with `-`; unset is `ateam` | The command every notify command handed to a reviewer runs (`ATEAM_HOST=<host> <ateam_command> review notify`, [review launch hosts](#optional-review-launch-hosts)). Set it when the pinned binary sits behind a wrapper such as `scripts/ateam` and `ateam` is not on the reviewer's `PATH`; a relative path resolves from the reviewer's working directory, a checkout root. |
| `queue` | an object whose only key is `max_milestone_issues`, a positive integer; unset is 15 | The queue checks report a milestone holding more open issues than this (Q5 in `ateam state queue-check`). It is advice and gates nothing. |
| `forges` | a non-empty list of `{provider, base_url, owner, repo}`, at most one per provider; unset keeps auto-detection, and an empty list is an error (omit the key instead) | The committed list replaces forge detection, `ATEAM_FORGE`, and any list edited in the board. The board's forge settings then refuse edits with a 409 that names this file. Tokens never go in this file. |

The file is decoded strictly: an unknown key, a wrong type, an out-of-range value, trailing data, or a file over 64 KiB is an error. `ateam doctor --check` fails on it and names the file, and `ateam init` returns the error. Hooks and state refresh fall back to the defaults so a session is never blocked, so a broken file shows only in doctor. An older ateam rejects a key it does not know, so a new key arrives with a version bump.

Changing `merge_method` does not rewrite docs already committed. `ateam doctor` warns while `.agents/protocol.md` does not name the configured `gh pr merge --<method> --auto`; run `ateam init --force` (which backs up the harness docs first) or edit the Close text by hand. A forge list already cached in `.ateam/state.json` is ignored while a committed list exists. When the list is removed, or the file is deleted or invalid, the next refresh restores the list last edited in the board, or detects the forge again if there was none.

## Optional external task lease

A daemon that assigns tasks to checkouts can show its own lease to agents through one file. ATeam reads the file and never writes, refreshes, or clears it, makes no call to the daemon, and takes no ownership decision from it: the writer lease, the handoff slot, and prune ignore it. If the daemon writes nothing, nothing changes.

Write `.ateam/task-lease.json` atomically (temp file plus rename), or point `ATEAM_TASK_LEASE_FILE` at an absolute or root-relative path:

```json
{"id":"0f3a","issue":284,"holder":"worker-1","expires_at":"2026-11-03T12:00:00Z","source":"factory"}
```

All five fields are required and unknown fields are ignored. `issue` is a positive integer, `expires_at` is RFC 3339, and each string is at most 256 bytes with no control characters. The file is at most 64 KiB. Pickup and `session-start` print `Task lease: issue #284 holder=worker-1 expires=2026-11-03T12:00:00Z (source factory)`, with `expired` appended once `expires_at` passes. A file that breaks these rules prints one `WARNING: task lease file unreadable (<reason>)` line and pickup continues.

A handoff can name its lease in `Addresses` as `aip-lease:<id>`. The prefix is case-insensitive, and the token reads `A-Z`, `a-z`, `0-9`, `_`, and `-`, so keep the `id` to those. On a different `id`, pickup prints `handoff lease <id> is not the current task lease <id2>`. Only the first token is compared.

Before assigning a task, run `ateam state writer --json` in the checkout. It prints one object with `state`, a fixed-text `reason`, and, when a lease was read, the stored `agent`, `session_id`, `pid`, `last_seen`, `hc_terminal_id`, `herdr_pane_id`, `host`, and `pid_ns`. All four states exit 0; a non-zero exit means the command failed, and bad usage exits 2. Treat `unknown` as occupied.

| `state` | Meaning |
| --- | --- |
| `none` | No lease file. |
| `live` | Same host and PID namespace, live PID, within the 10-minute TTL. |
| `stale` | Same host and namespace with an exited PID, or a lease from elsewhere (or with no host) past the TTL. |
| `unknown` | A lease from elsewhere within the TTL, a live PID past the TTL on the same host, or an unreadable or incomplete lease. An idle session left open reads this until it exits. |

Limits: `last_seen` changes only at session start, each prompt, and turn end, so a turn longer than ten minutes on another host reads `stale`. Off Linux there is no `pid_ns`, so two containers sharing a hostname compare as one place. `stale` across hosts assumes clocks roughly agree.

The check is advisory. ATeam is not the final authority: only `session-start` checks for another writer, and `before-prompt` and `turn-end` overwrite the lease without a check, so a second session takes it at its first prompt and the last writer wins. Nothing blocks edits, and a session yields only if its agent acts on the warning. A session can also take the lease between your check and your assignment. Give each task its own worktree, because that is what keeps writers apart.

To tell whether the command exists, run `ateam version --json`, which prints `version`, `commit`, and a `capabilities` list containing `state-writer-json` and `task-lease-file`. Older versions ignore the flag and print plain text with exit 0, so output that does not parse as JSON means an older ATeam.

## Optional herdr adapter

When agents run in terminals of the [herdr](https://herdr.dev) app (herdr-core, CLI `hc`), each terminal sets `HC_TERMINAL_ID`, its address. ATeam reads it in three places and keeps the rest local: the writer lease records it as `hc_terminal_id` and the different-writer warning names the terminal (`hc get <id>` shows it); `ateam review request` detects the `herdr` host from it and takes it as `return_to`; and the reviewer's notify reaches it with `hc send`. The hook path only reads env and never calls `hc`. Claim with `git worktree add`: the app's own *New worktree* puts checkouts under its `worktrees.directory` (default `~/.herdr/worktrees`), outside `.worktrees/`. Its plugin (toasts and pickup/spec-queue popups) was removed in #537.

The herdr CLI (the terminal multiplexer, 0.9.5) is a second host, `herdr-cli` (#558). Each of its panes sets `HERDR_ENV=1` and `HERDR_PANE_ID`. The writer lease records the pane as `herdr_pane_id`, and the different-writer warning names it; `ateam review request` detects `herdr-cli` from the two variables and takes the pane as `return_to`; and the reviewer's notify reaches it with `herdr agent prompt`. herdr keeps the outer `HC_TERMINAL_ID` in its panes, so a pane inside an app terminal carries both ids, and the innermost wins: the host is `herdr-cli`, pickup names the pane, and inside a pane only the pane decides whose lease it is. An app terminal never claims a lease a pane recorded, so two panes in one terminal never release or hide each other's lease. If the app's terminals ever inherit `HERDR_*` (not observed), set `ATEAM_HOST=herdr`. To check a download, compare `shasum -a 256 herdr-macos-x86_64` (or your platform's asset) with the `sha256` entry for your platform in `https://herdr.dev/latest.json`, which `install.sh` checks for you, or with the digest `gh release view v0.9.5 -R herdrdev/herdr --json assets` shows. Both come from the publisher: they prove the bytes arrived intact, not who built them; herdr publishes no signature.

An interactive Antigravity (`agy`) session in an hc terminal runs its commands in agy's macOS sandbox, which denies `hc` and its socket, `gh`'s config (`~/.config/gh`) and `~/.codex` (so `ateam doctor` reports codex hook trust as not checked): run those outside the sandbox or approve them when agy asks (#539). Before its first turn, agy asks whether to trust a checkout it has not seen, and it may stop again to approve its first command; hc shows either as `blocked, turn 0`, so `hc read <terminal>` before treating the session as stuck.

## T3 Code hosts

[T3 Code](https://github.com/pingdotgg/t3code) in worktree-per-thread mode creates each thread's worktree under T3's own home directory, not `.worktrees/`. The directory is T3's `worktreesDirectory` setting (default `~/.t3/worktrees/<project>/`). The thread starts on a temporary `t3/<hex8>` branch, and T3 renames it after the first message by its `branchNamingMode` setting (`static`, `semantic`, or `custom`, with the prefix `branchNamePrefix`, default `t3`). In the live run on 2026-11-07, the default naming renamed `t3/cd3b2a8b` to `t3/adoption-docs-correction` while the first turn ran. The session-start `[ateam]` line therefore names the temporary branch, so read the branch again before you open the draft PR. That first line also shows `forge=` empty and `synced=never`, because the hook runs before the new worktree's first sync; run `/pickup` before you rely on forge state. Keep the `t3/` prefix for every provider. The prefix is one value per project, not one value per provider, so a static `claude` prefix would also name Codex threads `claude/…`. The writer lease, the handoff, and `implemented-by:` record the agent. The Claim gate exempts the host-created worktree and branch; the agent still opens the draft PR and the OpenSpec change. Pickup lists the worktree through `git worktree list`, and because `t3/` names no agent, its line names the owner from the worktree's handoff, else its writer lease, else `owner unknown`. `ateam state prune` keeps it as `no agent prefix (host-created branch)`; remove it from T3 or with `git worktree remove`. Put `npm ci` or `ateam doctor` in the repository's `t3.json` `runOnWorktreeCreate` script. In a T3 thread, `/pickup` and `/handoff` also render a five-row confidence card (Proposal, Claim, Gates, Review, Merge) above the reply with T3's `html_render` tool, from `.agents/skills/handoff/t3-card.html`; they do so only when that tool is available and `T3CODE_THREAD_ID` is set, and they write `not checked` for any fact not read that turn.

Do not use T3's revert-to-checkpoint, its commit dialog, or its PR refresh on a claimed branch. These user actions run `git restore`, `git reset`, and `git clean -fd`, which can delete uncommitted work and `.ateam/` state. Commit and push from the thread instead. T3's checkpoints are commits on hidden refs written through a temporary index, so they do not change `HEAD`, the real index, or `git status`. T3's storage cleanup can remove a thread's worktree. With `worktreeKeepWhen: tracked-changes`, it also runs `git clean -ffdx` in that worktree, which deletes `.ateam/state.json`. It never deletes a branch. Run `/handoff` before you archive a thread. In the live run on 2026-11-07, archiving a thread with T3's default storage settings left its worktree, its `.ateam/state.json`, and its local and remote branch in place.

T3 does not remove `CLAUDE_CODE_SESSION_ID`. T3 starts the Claude CLI with a new `--session-id` and exports that id, and it sends the thread id separately as `T3CODE_THREAD_ID`. Handoffs record the CLI session id. `ateam review request` reads `return_to` from `T3CODE_THREAD_ID`. T3 also sets `CLAUDE_CODE_ENTRYPOINT=t3-code`. On macOS, T3's desktop server process found `ateam` in `~/.local/bin`, and `gh` authenticated through the keyring with `GH_TOKEN`, `GITHUB_TOKEN`, and `ATEAM_TOKEN_*` all unset. Not checked: a machine with no keyring login, where the hooks can fail and show no error.

Whether ATeam's hooks fire depends on the provider. The table comes from T3 Code's source at main @ 6577c6b6 on 2026-11-06. The Claude row was checked in a live run on 2026-11-07: hooks, skills, and `T3CODE_THREAD_ID` reached the model in a project-root thread and in a worktree thread. No live session was run for the other providers:

| Provider | How T3 runs it | Hooks, skills, `T3CODE_THREAD_ID` |
| --- | --- | --- |
| Claude | Agent SDK with no `settingSources`, which defaults to every source | hooks and skills load; the thread id is in the process env |
| Codex | one shared `codex app-server`, the thread's cwd per thread | project hooks run once `.codex/hooks.json` is trusted in Codex, once per checkout, which covers its linked worktrees (T3 does not bypass hook trust; `ateam doctor` warns while it is not); `AGENTS.md` and skills load; the thread id reaches only the shells Codex runs |
| Antigravity | T3's own ACP runtime with a private `GEMINI_HOME` that isolates hooks | no ATeam hooks and no thread id: run `ateam state pickup` at the start and `/handoff` at the end by hand; `.agents/skills` is probably visible |
| Gemini CLI | no built-in driver, only through T3's remote ACP registry | unverified |

T3 also names threads and branches with short `codex exec` runs in the thread's cwd that leave hooks enabled. With Codex as T3's text-generation model, those runs fire ATeam's hooks. In the live run on 2026-11-07, a Codex session that had already exited held the writer lease in a new Claude worktree thread, and it saved no rollout file. Pickup then named the worktree's owner as `codex` until the Claude session ran `/handoff`. The cause is probably the branch-naming run, but this was not traced. Run `/handoff` early in a T3 worktree thread, so that pickup takes the owner from the handoff and not from the lease. Unverified: whether Codex's hook processes see the thread id.

## Optional review launch hosts

The review policy's `review_launch` says who starts a cross-agent reviewer: `manual` (the default) or `agent` ([ADR 0002](adr/0002-model-tiers-and-effort-bands.md#addendum-review-launch-owner-ruling-on-295-2026-11-06)). `ateam review request <pr>` prints one JSON object naming the eligible reviewer runs, the prompt in the reviewer agent's own skill syntax (`$review-pr <n>` for codex, `/review-pr <n>` for claude and gemini; the reviewer is `--reviewer`, else the first eligible run), the head sha the record must bind to, the detected host and `return_to`. The head sha is always the PR's, read from the forge, never the local checkout's `HEAD`. With no `--implementer` flags it also reads the PR's `implemented-by:` line; it exits 2 when it cannot read the PR. Under `manual` it never runs anything.

The host-specific part is an optional data file, `.agents/hosts/<host>.toml`, with a `[launch]` and a `[notify]` table. Each holds `command`, an argument array run without a shell, or `tool`, text printed for the agent to follow where the host has no one-command form. Placeholders `{pr}`, `{prompt}`, `{sha}`, `{agent}`, `{model}`, `{effort}`, `{return_to}` and `{notify}` are replaced inside each argument in one pass. `{agent}`, `{model}` and `{effort}` come from `--reviewer` or the first eligible run. `{notify}` is `ATEAM_HOST=<host> <ateam_command> review notify`, the detected host and the [`ateam_command`](#team-settings) setting (else `ateam`): a reviewer shell that drops the host variables, as Codex's `shell_environment_policy.inherit = "core"` does, would otherwise resolve to `cli` and send nothing (#516). Write `{notify}` wherever a launch text tells the reviewer to run `ateam review notify`; the re-review message uses the same prefix. A missing manifest means print only. A malformed one fails with fixed text that does not echo the file. Manifests decide what `agent` mode executes, so this repository lists `.agents/hosts/` with its gate files. `ateam init` never writes these files, so a copy kept from an older release keeps its old launch: `ateam doctor` warns, without failing `--check`, for each fix a release required that a manifest lacks (`{notify}` instead of a spelled-out `ateam review notify`; on herdr, `--from` and codex's `-a never -s workspace-write`; a herdr CLI manifest still named `herdr.toml`; on `herdr-cli`, codex's `check_for_update_on_startup=false`), naming the release and issue. It checks only those tokens, so local edits that keep them stay quiet; to merge a newer release, compare your file with `.agents/hosts/<host>.toml` at that release's tag (#536).

| Host | Detected by | `return_to` |
| --- | --- | --- |
| override | `ATEAM_HOST=<host>`, checked first | per host |
| T3 Code | `T3CODE_THREAD_ID` (Claude's process and Codex's shells; never Antigravity) | the thread id |
| herdr CLI (`herdr-cli`) | `HERDR_ENV=1` with `HERDR_PANE_ID`, checked before the app | `HERDR_PANE_ID` |
| herdr app | `HC_TERMINAL_ID` | `HC_TERMINAL_ID` |
| Enjoy | `ENJOY_MCP_ENDPOINT` | none in env: pass `--return-to <conversation id>` |
| terminal | none of the above (`cli`) | none: a terminal reviewer such as `codex exec` runs synchronously |

A reviewer is read-only, so it should not take the writer lease of the checkout it starts in. With `ATEAM_ROLE=review` in its environment, its hooks write no lease at session start, before a prompt, or at turn end. The herdr launch sets the variable with `env ATEAM_ROLE=review` before the agent CLI, because `hc run` neither forwards the caller's environment nor takes an environment option. Start a terminal reviewer as `ATEAM_ROLE=review codex exec …`. A coordinator starts every hold-my-beer judge with the same variable, because a proposal judge edits in the developer's worktree, whose lease stays the developer's. The T3 Code launch sets no variable, because a per-thread value cannot reach Codex's hooks through T3's shared `codex app-server`. Instead, the requester creates the detached `.worktrees/<agent>-review-pr-<n>` checkout and starts the thread there with `workspaceStrategy` `existing_worktree`, so the reviewer's lease stays in its own checkout. Two cases are not covered. Enjoy's `start_conversation` takes no environment or working directory, so an Enjoy reviewer still takes the project checkout's lease; run `/handoff` in that checkout afterward. For the same reason the reviewer starts on whatever branch the main project folder has checked out, which may predate the harness, so the shipped `enjoy.toml` launch tells it to read the review-pr skill and reviewer contract from `origin/HEAD` when they are missing there or the pull request edits them, and to review in its own detached checkout (#600); `ateam doctor` warns on a copy without that line. T3's own `codex exec` naming runs still take a thread worktree's lease (see T3 Code hosts).

When the manifest's `launch` names `{return_to}` and none is known from `--return-to` or the host's environment, `ateam review request` exits 2 naming the flag, so no reviewer starts without a way back; `--dry-run` prints the same line as a warning and exits 0.

The reviewer finishes with `ateam review notify --record <file> --return-to <id> <pr>` (plus `--from <its conversation id>` on Enjoy). Notify sends only `review record for PR #<n> landed at <sha>; run ateam state sync, then ateam state pickup`, followed by `; to re-review after fixes run ateam review request --reviewer-session <id> --return-to <your id> <n>` when the reviewer's session is known, through the manifest's `notify` command, as its last argument. On a host with only a notify tool it prints the tool to call. On `cli` it sends nothing: with a `--return-to` it exits 1, prints the message and target to deliver by hand, and names `ATEAM_HOST` (a shell without the host marker resolves to `cli`, #358). On a host whose manifest has a `[notify]` command or tool it exits 2 and sends nothing without `--return-to`, or with one naming the reviewer's own session, because the environment names the reviewer, never the implementer (#458). The record body never enters the message. `ateam state sync` fetches comments only for open PRs whose branch has a local worktree, within the existing comment budget, and pickup appends `; review record at <sha>, <verdict>, <agent> (<model>, <effort>)` to that worktree's line, with `, stale` once the head moves past the sha. A fetch that fails or runs out of budget leaves the line as it was. Each checkout caches in its own `.ateam/state.json`, so the reviewer's sync never reaches the developer: the record arrives when the developer's checkout syncs. `ateam state pickup` skips the fetch while that cache is under 30 seconds old and session-start never fetches, which is why the notify message asks for `ateam state sync` first.

This repository ships `enjoy.toml`, `herdr.toml`, `herdr-cli.toml`, and `t3code.toml` as references. Enjoy is MCP-only (`start_conversation`; `queue_message` within a project, `message_project_conversation` across projects). herdr's launch is `tool` text (agent flags differ by agent) for one `hc run --bg` call that carries the reviewer's first task, under the terminal name `review-pr-<n>-<unix seconds>` (hc refuses a name a live terminal holds) that the reviewer also passes as `--from`; the requester then confirms delivery with `hc read`, since a task passed as an argument gets no `first_message` receipt. The reviewer ends with the requesting terminal, hc's default. Its notify is the command `hc send {return_to}`; hc also types its own turn-end and exit notes into the requesting terminal. Its codex launch runs unattended (#515): `--no-daemon` keeps codex's commands inside hc, and `-a never` in the `workspace-write` sandbox with network on and the shared `.git`, `.worktrees`, `.ateam` and, when `go` is on `PATH`, Go's caches as extra writable roots, so anything the sandbox still blocks fails back to codex instead of prompting. Because codex's hooks-trust dialog holds the first task, `ateam review request` asks codex (`codex app-server`, `hooks/list`, at most 5 seconds) and exits 2 for a codex reviewer under herdr unless every hook codex lists for the checkout, project or user scope, is enabled and trusted and each ateam hook event is among them (#552). It names the checkout and each hook or event codex objects to: run `codex` there once and approve its hooks, or pass a non-codex `--reviewer`. A `.codex/hooks.json` that lost an ateam hook is refused too. When codex cannot answer, it falls back to doctor's config read. `--dry-run` prints the refusal as a warning. `ateam review request` also exits 2 for a gemini reviewer under herdr, whether named or chosen first (#539): `gemini -m M` cannot pin the effort the merge gate ranks, and Antigravity (`agy`) in its command sandbox could neither run `gh` nor reach the hc socket in a live test (PR #559), so pass a codex `--reviewer`, or print the prompt with `ATEAM_HOST=cli ateam review request …` and start the reviewer yourself (it then has no `return_to`; sync to see its record); `--dry-run` prints it as a warning. The hc launch form was run live with a codex reviewer (bbstack#126, hc 0.1.23); a claude launch under hc was not. herdr 0.9.5 starts an agent only in an existing pane and takes its task afterwards, so `herdr-cli.toml`'s launch is `tool` text for three calls: `herdr pane split --pane {return_to} --direction right --no-focus --env ATEAM_ROLE=review`, `herdr agent start review-pr-<n> --kind <agent> --pane <new pane id> -- <flags>`, then `herdr agent prompt <new pane id>` with the task, which names the new pane as `--from`. Its notify is the command `herdr agent prompt {return_to}`, which reaches only a pane where herdr detects a supported agent. Its codex flags are the app's without `--no-daemon`, an hc flag, and the codex trust refusal above applies under `herdr-cli` too: herdr 0.9.5 is where the lost prompt was found (#515). The gemini refusal is the app's: under `herdr-cli` a gemini reviewer still starts with `gemini -m M` at its CLI default effort, which the prompt discloses and the merge gate can reject, so prefer a codex `--reviewer`. A claude launch and notify under herdr 0.9.5 were run live (PR #561). T3 Code's `t3` CLI has `t3 thread start <project> <message> --provider --model` and `t3 thread send <thread> <message>`, which queues the message without interrupting a busy thread. Its launch is `tool` text for the in-thread MCP tool `t3_thread_launch`, whose `modelSelection.options` sets effort before the first turn (`effort` for `claudeAgent`, `reasoningEffort` for `codex`); `t3 thread start` takes no effort and starts at the model's default, which the merge gate can reject. Its notify is the command `t3 thread send {return_to}`. Not run live.

## Unattended agy runs started by a coordinator (opt-in)

A coordinator running under the herdr app (the `coordinate` skill) starts claude and codex developers and judges itself. It starts an Antigravity (`agy`) developer or judge only on a machine where the owner has opted in, because agy cannot run unattended inside its sandbox: its sandbox blocks `gh` and the herdr app's socket (#539). Without the opt-in, the coordinator puts the agy run's prompt in its message to the owner, who starts agy themselves.

To opt in, start the coordinator with `ATEAM_AGY_UNATTENDED=1` in its environment, for example `hc run … env ATEAM_AGY_UNATTENDED=1 claude …` (`hc run` does not pass on the caller's environment). Any other value, or none, is off. It is a per-machine setting on purpose: no commit or merged pull request can turn it on for anyone. Only the coordinator's skill reads it; no ateam command does.

What the opt-in grants. The coordinator then starts `agy --dangerously-skip-permissions` with no `--sandbox`, so every agy developer or judge it starts:

- runs every command with your full user rights, unattended: your `gh` token, keychain, SSH keys and any file you can read or write;
- has no sandbox, so a write outside its worktree succeeds;
- is told, but not forced, to keep to its own worktree and branch, while it reads issue, comment and pull request text that anyone who can comment may have written.

agy also asks once per directory it starts in whether you trust it: the repository root, and each worktree a developer run is restarted in. No flag skips that question, and the coordinator never answers it. The coordinator names the terminal it holds in its message to you.

## Tips: a quieter, less blocked interactive agy

ATeam does not write agy's own settings: they are per user, in `~/.gemini/antigravity-cli/settings.json`, and they decide what a session may run (see *What the host governs*). These are settings you can choose for an interactive session. They were checked against agy 1.5.23 and draw on [this post](https://wezzard.com/post/2026/11/making-antigravity-cli-usable-7276/), written for 1.5.10. Back up the file first, and keep any keys you already have, such as `model` and `trustedWorkspaces`:

```json
{
  "showTips": false,
  "enableTerminalSandbox": true,
  "toolPermission": "proceed-in-sandbox",
  "permissions": {
    "allow": [
      "command(ateam)", "command(git)", "command(gh)", "command(go)",
      "command(task)", "command(hc)",
      "read_file(/Users/<you>/.config/gh)"
    ]
  },
  "trustedWorkspaces": ["/path/to/your/repo"]
}
```

- `showTips: false` removes the rotating tips under the spinner. To hide the startup logo and the account email in the header, add `export AGY_CLI_HIDE_LOGO=1` and `export AGY_CLI_HIDE_ACCOUNT_INFO=1` to your shell profile. Leave `verbosity` at its default: `high` shows every tool call and thought in full.
- `proceed-in-sandbox` runs, without asking, every command that stays inside agy's sandbox, and asks only when a command tries to leave it. The default, `request-review`, stops before every file write.
- A `command(<prefix>)` rule allows every command that starts with that prefix: `command(git)` also allows `git push`. Keep the list to the tools you would approve anyway. Never use `command(*)`, and do not use `"always-proceed"` or `--dangerously-skip-permissions` outside a throwaway machine. Unattended coordinator runs have their own opt-in (*Unattended agy runs started by a coordinator* above).
- `read_file(<absolute path>)` takes an absolute path, not `~`. Allowing `~/.config/gh` may let `gh` read its config inside the sandbox; this is unverified, and `hc`'s socket stays blocked (#539).
- Adding the repository to `trustedWorkspaces` answers the trust question for the root. Each new worktree may still ask once.
- The sandbox also blocks running binaries from outside the standard system paths, such as `ateam` in `~/go/bin` and `hc` in `~/.local/bin`. agy's own system prompt tells it to try every command in the sandbox first "unless mentioned otherwise", so each of those commands fails once before agy retries it with `BypassSandbox: true`. A personal rules file, `~/.gemini/GEMINI.md`, can mention otherwise, and with an allow rule for the command the retry no longer stops to ask. For example:

  ```markdown
  - The terminal sandbox cannot run `ateam`, `hc` or `gh` here. Run those three with
    `BypassSandbox: true` on the first try; run every other command in the sandbox.
  - For `ateam state` reads, prefer the `ateam_state` MCP tool, which runs outside the sandbox.
  - When you report to me, write plain sentences: what happened, what you need from me,
    what you will do next. Leave out raw `key=value` fields and commit hashes unless I ask.
  ```

  `read_file(<bin dir>)` grants for those directories may make the sandboxed run work as well; this is unverified.

## Optional model review

Initialization installs the canonical architect, developer, reviewer, coordinator, and judge contracts (`.agents/contracts/{architect,developer,reviewer,coordinator,judge}.md`) but leaves model policy unconfigured (`.agents/review-policy.json` routes only `developer` and `reviewer`; this repository's role catalog and default tiers live in [ADR 0003](adr/0003-roles-and-routes.md)). To adopt the stronger-reviewer gate:

1. Have the owner approve exact model identities, explicit stronger-than relationships, reviewer/owner forge accounts, and required checks. Provider separation is optional; it never substitutes for a stronger reviewer. At the model ceiling, approval requires an explicit scoped owner exception.
2. Follow [model-review setup](model-review.md#configure-an-approved-policy), run `ateam review setup --policy approved-policy.json`, and inspect the generated policy, cards, and pointers. Select the specified model in each native client yourself.
3. Land the initial configuration in a separate owner-authorized PR to the repository default branch. The checker reads policy from that trusted baseline; the adoption PR cannot authorize itself with candidate policy.
4. For subsequent work, run `ateam review route`, including every actual implementation model after escalation. Have an independent reviewer record current verification and post fresh evidence, then run `ateam review check` on the clean current PR head. See [review evidence and exceptions](model-review.md#review-and-record-evidence).

The commands validate eligibility and supplied evidence; they do not automatically enforce a forge merge restriction. Adopting projects must choose where to require the check in their delivery workflow. See [upgrade and troubleshooting](model-review.md#upgrade-and-troubleshooting) for existing installations and stale provider pointers.

## Plain technical prose (STE-style anti-buzzword recipe)

This recipe is opt-in. `ateam` does not enable it in its own repository or its `init` templates. The prompt borrows the intent of Simplified Technical English (STE). It does not use the ASD-STE100 dictionary and does not claim ASD-STE100 conformance.

```text
STYLE [Simplified Technical English] — Write plain, concrete technical prose; zero buzzword soup:
1. Active voice, real actor: name the package, command, file:line, or role that acts ("CheckOpenSpec rejects...", not "validation is performed to ensure...").
2. Short units: one action or idea per sentence (<=20 words for steps, <=25 for explanations); <=6 sentences per paragraph, topic sentence first.
3. Unstack noun piles (<=3 modifiers): write "timeout for comment fetches in forge.go", not "forge comment fetch timeout orchestration configuration".
4. Condition before command: "When X fails, return exit 1." Use MUST / MUST NOT for requirements, never mushy "should appropriately".
5. Ban filler: cut leverage, utilize, robust, seamless, comprehensive, holistic, streamline, facilitate, ensure, and e.g./i.e./etc. (name the exact items). One term per concept; do not rotate synonyms.
```

Wire it in one of two ways. Neither needs Go code.

- **Per-artifact OpenSpec `rules:`.** Add the prompt to the artifacts people review in your `openspec/config.yaml`. Coding turns do not load it, so it costs no tokens there. `MUST` / `MUST NOT` satisfies both the prompt and `openspec validate --strict`; you do not need `SHALL`.

  ```yaml
  rules:
    proposal:
      - "STYLE [Simplified Technical English] — ... (paste the five rules above)"
    specs:
      - "STYLE [Simplified Technical English] — ..."
    design:
      - "STYLE [Simplified Technical English] — ..."
  ```

- **On-demand `/ste` adopter skill.** Put the prompt in `.agents/skills/ste/SKILL.md` with `name: ste` and a `description` in its front matter. `ateam doctor --check` lists it under `adopter_skills`. Optional thin adapters work like the canonical ones: `.claude/skills/ste/SKILL.md` links to `../../../.agents/skills/ste/SKILL.md`, and `.gemini/commands/ste.toml` sets `prompt = "Read .agents/skills/ste/SKILL.md fully and follow it."`. Doctor checks only that their links resolve.

The prompt relies on the model to follow it. For a mechanical check, run your own prose linter, such as `vale`, from your `Taskfile.yml`. If you license a controlled-English dictionary, keep it in your own repository, not in `ateam` templates.

## Ponytail and measurement

The decision ladder is guidance for choosing the smallest complete solution. Its Go implementation injects a compact prompt and records a repository discipline mode, `on` or `off`; `off` suppresses ladder injection but does not erase repository rules or stop all state bookkeeping. These modes do not select a model, change its reasoning budget, or enforce obedience.

The benchmark self-tests (`ateam bench --selftest` and `--rescore <selftest.json>`) establish whether the supplied fixtures and checks behave as expected. Paired experiments (`ateam bench run|compare|rescore`, documented in [benchmarks/README.md](../benchmarks/README.md)) run counterbalanced A/A calibrations and A/B instruction or bundle comparisons against isolated Go tasks, and `ateam bench rescore <run.json>` reruns the Go grader against saved candidate source without invoking the adapter again. Small pilot tasks and calibration runs validate the measurement harness; they do not prove general productivity or quality gains on arbitrary production repositories.
