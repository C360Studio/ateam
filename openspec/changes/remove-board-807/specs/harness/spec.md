## MODIFIED Requirements

### Requirement: Lifecycle hook normalization under 10ms

`ateam hook` SHALL normalize lifecycle events (`session-start`, `before-prompt`, `pre-compact`, `turn-end`) from Claude Code (`SessionStart`, `UserPromptSubmit`, `PreCompact`, `Stop`), Codex CLI (`SessionStart`, `UserPromptSubmit`, `PreCompact`, `Stop`), Gemini CLI (`SessionStart`, `BeforeAgent`, `PreCompress`, `AfterAgent`), and Antigravity (`SessionStart`, `PreInvocation`, `Stop`) over JSON stdio in under 10ms using cached `.ateam/state.json`.

#### Scenario: Warm hook latency thresholds

- **WHEN** doctor evaluates hook latency
- **THEN** `ateam doctor` SHALL measure warm best-of-3 hook latency and emit a warning when latency exceeds `10000 us` (`<10ms` target budget), whose text also names the `100000 us` (`100ms`) ceiling when latency exceeds it
- **AND** no hook latency, however high, SHALL fail `ateam doctor --check`, in any repository

#### Scenario: ateam's own tests guard hook speed

- **WHEN** `task test:unit` runs in ateam's CI
- **THEN** a test that times `before-prompt` and `turn-end`, and one that times `session-start` with many worktrees, SHALL fail when their average exceeds `100ms`, so a hook regression in ateam's code fails CI where it is made

#### Scenario: Mode switch and Ponytail ladder injection

- **WHEN** `ateam hook --event before-prompt` receives a prompt containing `/ponytail on` or `/mode on`
- **THEN** it updates `.ateam/state.json` to mode `on` and returns `additionalContext` (or `injectSteps` when `--agent agy` is set) containing the Ponytail 6-step decision ladder under the banner `PONYTAIL MODE [on]`
- **AND** a prompt containing `/ponytail off` or `/mode off` updates the mode to `off` and returns no ladder
- **AND** `lite`, `ultra`, `full`, or any other word after `/ponytail` or `/mode` changes no mode, and a saved `.ateam/state.json` carrying one loads as mode `on`

#### Scenario: Ordinary prompt without mode switch

- **WHEN** `ateam hook --event before-prompt` receives a prompt with no `/ponytail` or `/mode` command
- **THEN** it returns no `additionalContext` (and an empty `{}` object for `--agent agy`) so the Ponytail ladder is not re-injected on every prompt

#### Scenario: Antigravity SessionStart and Stop hook contract

- **WHEN** `ateam hook` is invoked with `--agent agy` and a JSON payload containing `conversationId`
- **THEN** `session-start` returns `injectSteps` containing a `systemMessage` with the pickup summary and Ponytail ladder, and `turn-end` records `conversationId` in `.ateam/writer.json` and returns `{"decision":"allow"}`

#### Scenario: Automatic compaction handoff

- **WHEN** a pre-compaction event arrives
- **THEN** if `last_handoff` belongs to the same active `session_id` on the same branch, the hook preserves its 5 semantic fields (`goal`, `addresses`, `constraints`, `done_when`, `checks_to_run`) while refreshing `checkpoint_sha`, `branch`, `dirty`, and `auto_compacted: true`
- **AND** if `last_handoff` is nil, stale for a non-SHA reason, or a fallback auto-handoff from a different or unknown session, the hook writes a fallback auto-handoff whose `goal` begins with `UNKNOWN — Auto-saved before context compaction` and returns its pickup context
- **AND** if `last_handoff` is not stale, is not itself a fallback auto-handoff, and belongs to a different or unknown session, the hook leaves it unchanged and returns pickup context naming the session that holds the slot and stating that no auto-save was written
- **AND** when the Hold or shortcut scan fails (for example a `Hold:` line outside every task block), the hook still saves as above, keeps the cached holds and shortcuts, records the Hold scan error in `hold_scan_error`, and a fallback auto-handoff's `constraints` reads `holds unavailable` instead of a hold count

#### Scenario: Session identity and coordination warnings

- **WHEN** session start or MCP pickup detects changed commit identity, a competing writer lease, or an unavailable Hold scan
- **THEN** pickup context discloses each condition and never reports zero holds for an unavailable scan
- **AND** a Hold or OpenSpec queue scan error during `ateam state handoff`, `state pickup`, `state prune` or MCP pickup is recorded in `hold_scan_error` with the cached holds and queue kept, and the command still writes its state and succeeds; only `ateam state spec-check` and `ateam state holds` fail on it
- **AND** the same session lease (or a lease matching the invoking client process PID or an exited process PID) does not produce a competing-writer warning, and clearing the lease removes that warning
- **AND** once per session (persisted by session ID in `.ateam/mcp-checked-sessions.json` independently of the single writer lease), the hook enumerates `ateam mcp` processes under the same client process tree via `internal/bootstrap` and emits `MCP server PID n (build x) is older than HEAD; restart the client` when a client-tree MCP server has an `unknown` or older build commit than checkout `HEAD`

#### Scenario: Unknown lifecycle event

- **WHEN** an event has no supported lifecycle mapping
- **THEN** the hook returns no context

### Requirement: Dual-forge GitHub and Gitea state sync

`ateam` SHALL support both GitHub (`gh` CLI and REST API) and Gitea (`/api/v1` REST API) for listing issues, pull requests, and bootstrapping standard workflow labels (`type:epic`, `status:needs-decision`, `status:blocked`, `class:flake`).

#### Scenario: Gitea API sync

- **WHEN** a repository is configured with a Gitea remote or `GITEA_URL`
- **THEN** `ateam` maps Gitea issues and pull requests into unified board cards (`needs-decision`, `backlog`, `in-progress`, `in-review`, `blocked`, `done`)

#### Scenario: Reconciled bounded forge queries

- **WHEN** a configured forge is synchronized or pickup/board queries request its state
- **THEN** Synchronization SHALL reconcile the synced provider's cards into the board, dropping legacy demo cards and stale remote cards for that provider
- **AND** it SHALL preserve local cards an earlier release saved, cards from the other forge, hold reasons on matching card IDs, and decision summaries only as the scenario *A decision removed from an issue leaves the cache* allows
- **AND** it SHALL record `board_synced_at`, reject partial issue/PR failures, and permit a comment-free fallback when optional comment expansion fails
- **AND** explicit `pickup` and `board` queries SHALL attempt a bounded remote forge sync when configured (falling back to cache on failure) and surface sync timestamp and fallback status in both `pickup` and `board` responses.

#### Scenario: Worktree PR status labels and stale forge cache caveat

- **WHEN** `WorktreePRStatus` or `BuildPickupSummary` renders worktrees from `.ateam/state.json`
- **THEN** when a linked worktree's own `.ateam/state.json` holds a newer forge sync timestamp for a provider than the current state's `SyncedAtFor`, read from the repository the current state is configured for, its PR cards for that worktree's branch are consulted with that newer timestamp
- **AND** a worktree with no PR card on the board or in a newer linked-worktree cache (and not `main`/`master`/`detached` or an ancestor of `main` with `ahead == 0`) is labeled `PR unknown (cache predates branch)` when the supplying forge cache timestamp is non-zero and predates the worktree's `HEAD` commit timestamp (`head_committed_at`), and otherwise `no PR` rather than `unmerged`
- **AND** when the supplying forge cache timestamp (`SyncedAtFor` for the matched card's provider, or the active forge for `no PR` / `PR unknown (cache predates branch)`) is at least `10m` old, PR/forge-derived worktree labels append `(cache <age>)` (e.g. `open PR #64 (cache 4h)`, `no PR (cache 4h)`, `PR unknown (cache predates branch) (cache 4h)`, `merged via #57 (cache 4h)`)
- **AND** `Worktrees:` then prints `labels from forge cache synced <age> ago; run ateam state pickup`, and live git-derived fields (`head`, `dirty`, `ahead`, and `default branch` / `detached` / `merged (ancestor of main)` / `no commits yet`) carry no cache caveat
- **AND** a detached checkout is labeled `detached` on every surface, including after a live head read that names it `HEAD`, and a branch with no PR card whose head equals the `main` head is labeled `no commits yet` rather than `merged (ancestor of main)`

#### Scenario: Open work is never capped

- **WHEN** a forge holds more than 50 open issues or more than 50 open pull requests
- **THEN** synchronization SHALL list every open issue and pull request (GitHub `--state open` with a limit of 1000; Gitea `state=open`, page by page until an empty page or a page that adds no new numbers)
- **AND** it SHALL list at most the 50 most recently updated closed ones (Gitea closed issues: the 50 newest, since the issues endpoint cannot sort), merged by number with the closed copy winning
- **AND** so a worktree on an old open pull request's branch is labelled `open PR #<n>` and never `no PR`, and one on a just-merged old pull request is labelled `merged via #<n>` once GitHub's search index holds the merge (until then a sync may briefly label it `no PR`)
- **AND** the list queries for one forge SHALL run concurrently, so the sync fits the 10s per-forge best-effort sync budget
- **AND** the pickup summary's `synced` line names the closed-item cap

#### Scenario: A merged or closed pull request with a local worktree outlives the closed cap

- **WHEN** a cached `done` pull request card of the synced provider, read from the repository still configured for it, is absent from a sync (it left the 50 most recently updated closed items) and its branch is the branch of a worktree in `git worktree list` or of a handoff slot in the cache
- **THEN** reconciliation SHALL keep that card as last observed, so the worktree keeps its `merged via #<n>` or `closed without merge (#<n>)` label and a handoff about that pull request still reads stale with `PR #<n> is closed/merged`
- **AND** a worktree on a merged pull request's branch stays eligible for `ateam state prune` under its existing safety checks, while one on a branch closed without merge stays ineligible, with or without `--force`
- **AND** a later sync that returns the card's ID replaces it, and a cached `done` card whose branch has neither a worktree nor a handoff slot, and every cached open card absent from the sync, are still dropped

#### Scenario: A decision removed from an issue leaves the cache

- **WHEN** a sync returns a card that carries no decision summary while the cached card with the same ID carries one
- **THEN** reconciliation SHALL keep the cached summary only when the sync could not have read it: the returned card is an open issue whose comments the sync did not fully read (`comments_unread`), or a closed issue (closed issues are listed without comments)
- **AND** otherwise it SHALL keep only the `resolved -> <column>` marker reconciliation writes when a card leaves `needs-decision`, and not even that once the returned card is in `needs-decision` again, so `ateam state queue-check` stops reporting Q3 after the decision line is removed or the label is re-added

#### Scenario: Gitea without a target does not call tea

- **WHEN** the forge is Gitea and neither the git remote nor saved forge settings name a base URL, owner and repository
- **THEN** synchronization SHALL return an error naming `GITEA_URL`, a Gitea remote or saved forge settings, without running the `tea` CLI, and pickup SHALL fall back to the cache

#### Scenario: Cards of a repository no longer configured are forgotten

- **WHEN** the repository a provider's cache was read from is no longer the one configured for that provider, because the committed settings or the git origin changed or the provider was removed, and `ateam` next refreshes its state or records a forge read
- **THEN** that provider's cached cards, milestone counts and sync time SHALL be dropped before any of them is read, whether or not a sync of the new repository then succeeds, while local cards and the other provider's cards stay
- **AND** `ateam state prune` SHALL remove no worktree, branch or review checkout because of a pull request of the previous repository, and SHALL list each with its keep reason
- **AND** pickup, handoff staleness, commit statuses, review requests and the board SHALL not use the previous repository's cards
- **AND** a linked worktree's own cache read from another repository SHALL supply no card

### Requirement: Agent initialization and configuration parity

Initialization SHALL write usable canonical instructions, skill adapters, hook settings, and OpenSpec scaffolding. Parity checks SHALL reject missing AGENTS imports, instruction size overflow, mismatched rule row counts, copied adapter checklists, missing native hook configuration, placeholder workflow content, and documented hook event drift.

#### Scenario: Generated configuration

- **WHEN** a repository is initialized with default templates
- **THEN** its agent configuration passes parity checks

#### Scenario: Shipped review-pr skill

- **WHEN** a repository is initialized with default templates
- **THEN** `.agents/skills/review-pr/SKILL.md` is written with the same body this repository uses, with thin adapters at `.claude/skills/review-pr/SKILL.md` and `.gemini/commands/review-pr.toml`, and parity checks reject a canonical `review-pr` skill that loses its numbered steps or the record grammar markers `reviewed-by:` and `Reviewed at`

#### Scenario: Build provenance and duplicate server detection in doctor

- **WHEN** `ateam version`, `session-start`, or `ateam doctor` runs
- **THEN** build provenance (`vcs.revision` or `-ldflags` commit) is reported in `ateam version` and the `[ateam]` session-start line (or `unknown` when built without VCS metadata)
- **AND** `ateam doctor` lists running `ateam mcp` processes with their build commits
- **AND** it warns when the binary has no build provenance (`binary has no build provenance; build with task build`)
- **AND** it warns when the binary commit is behind checkout `HEAD` (`binary <build> is behind HEAD <head>; <advice>`, where the advice names the binary to rebuild or replace per Requirement: Build provenance names the binary the hooks run) or not an ancestor of checkout `HEAD`
- **AND** it warns when hook latency exceeds `10000 us` (`<10ms` budget), or when a running `ateam mcp` process is stale

#### Scenario: Stale or missing binary build provenance warning at session start

- **WHEN** `ateam hook --event session-start` runs in the ateam checkout (root `go.mod` declares `module github.com/c360studio/ateam`) with a resolved `HEAD` commit
- **THEN** it compares the embedded build commit (`state.BuildRevision()`) against `ReadFastGitHead` without spawning a git subprocess
- **AND** it emits `binary <build> is behind HEAD <head>; <advice>` (the advice names the binary to rebuild or replace per Requirement: Build provenance names the binary the hooks run) when the binary commit differs from `HEAD`
- **AND** it emits `binary has no build provenance; build with task build` when build provenance is `unknown` or `dev`, and emits neither line when the binary commit matches `HEAD`

#### Scenario: Build provenance checks only the ateam checkout

- **WHEN** the session-start hook or `ateam doctor` runs in a checkout whose root `go.mod` does not declare `module github.com/c360studio/ateam` (or that has no `go.mod`)
- **THEN** neither compares the binary's build commit with the checkout's `HEAD`: the hook prints neither a `binary <build> is behind HEAD` line nor a `binary has no build provenance` line
- **AND** doctor prints no not-an-ancestor warning and reports `build_provenance: not applicable (binary is not built from this checkout)`, and the module path is read from `go.mod` with a line scan, without spawning a subprocess
- **AND** in the ateam checkout both checks behave as before

#### Scenario: Forced init backs up hand-written harness documents

- **WHEN** `ateam init --force` would replace an existing file, for example `AGENTS.md`, a contract under `.agents/contracts/`, a skill under `.agents/skills/` or `openspec/config.yaml`, and the existing content differs from the template
- **THEN** the existing bytes are first written to `<name>.ateam-backup-<YYYYMMDD-HHMMSS>` beside the file, and the init result lists each backup path under `backed_up`
- **AND** every backup is written, synced and closed before any file is written, so if any backup cannot be written init fails without replacing any file, and a partly written backup is removed
- **AND** a file whose content already equals the template gets no backup, nor does a client configuration file, which `--force` never replaces
- **AND** when init fails after making backups, it still reports their paths, and `backed_up` is an empty list rather than `null` when nothing was backed up

#### Scenario: Init appends a missing ignore entry by whole line

- **WHEN** `ateam init` adds `.ateam/`, `.worktrees/` and `.enjoy-logs/` to `.gitignore`
- **THEN** an entry counts as present only when a line equals it once trimmed, so a comment or a longer path that contains it does not suppress it
- **AND** when `.gitignore` exists but cannot be read, init fails with the read error and does not write it

#### Scenario: Forced init replaces a symlinked file instead of writing through it

- **WHEN** `ateam init --force` would replace a generated file whose path is a symbolic link, for example an `AGENTS.md` that links to a shared rules file outside the repository
- **THEN** init removes the link and writes the template as a regular file at that path, so the link's target is never opened for writing and keeps its bytes
- **AND** a symlinked file whose target differs from the template is still backed up first, and the backup holds the target's bytes

#### Scenario: Init never writes through a symlinked .gitignore

- **WHEN** `ateam init` finds `.gitignore` is a symbolic link, live or dangling, and the link's target lacks one of `.ateam/`, `.worktrees/` and `.enjoy-logs/`
- **THEN** init writes neither the link nor its target, so the target keeps its bytes and a dangling link's target is not created
- **AND** init still succeeds and prints on stderr `ateam init: warning:` naming the link and each missing line to add by hand
- **AND** a symlinked `.gitignore` that already has every entry gets no warning

#### Scenario: Gemini context file uses the nested key

- **WHEN** `ateam init` writes `.gemini/settings.json`, or doctor checks a Gemini settings file
- **THEN** init writes `"context": {"fileName": "AGENTS.md"}` and no top-level `contextFileName`, because Gemini CLI reads only the nested key
- **AND** doctor accepts only a `context.fileName` of `AGENTS.md`; a file that names `AGENTS.md` only in the top-level `contextFileName` fails with `missing context.fileName AGENTS.md (Gemini CLI ignores the top-level contextFileName)`

#### Scenario: Quoted ateam commands parse

- **WHEN** `AGENTS.md`, `.agents/protocol.md`, a contract under `.agents/contracts/` or a skill under `.agents/skills/` quotes an inline `ateam` command
- **THEN** `task verify` fails when ateam's own flag definitions would reject it: an unknown flag, a flag after the first positional argument, or a value flag missing its value before the next token; a span ending on a value flag is accepted as a reference to that flag

#### Scenario: The rules index names only existing test files

- **WHEN** `task verify` runs in this repository and the enforcement column of `.agents/rules-index.md` names a test file, a backticked path ending in `_test.go` or in `.test.` or `.spec.` plus a JavaScript or TypeScript extension, that does not exist
- **THEN** the unit tests fail, naming the path and its row
- **AND** they also fail when the index names no test file at all
- **AND** they fail, naming the function and its row, when the column names a backticked `Test`, `Fuzz` or `Example` function that no `_test.go` file declares in the directory of the path named before it in the same cell, or that has no path before it in that cell
- **AND** `ateam doctor` and the index `ateam init` writes are unchanged

### Requirement: Committed team settings file
`ateam` SHALL read optional team settings (`merge_method`, `default_branch`, `commit_statuses`, `forges`, `ateam_version`, `ateam_command`, `queue`) from the committed, non-gate, strictly decoded version-1 file `.agents/ateam.json`. A missing file SHALL change no behaviour and no `ateam init` output. The file SHALL NOT accept keys that can weaken a merge gate.

#### Scenario: Missing file
- **WHEN** `.agents/ateam.json` does not exist
- **THEN** `ateam init` writes the same bytes as before and does not create the file
- **AND** `ateam doctor` reports nothing about it

#### Scenario: Absent keys take defaults
- **WHEN** the file omits a key
- **THEN** `merge_method` is `squash`, `commit_statuses` is `true`, and `default_branch` and `forges` behave as if no file existed

#### Scenario: Invalid file
- **WHEN** the file has an unknown key, a version other than 1, an out-of-range value, or trailing data
- **THEN** `ateam doctor --check` fails and names the file and the error
- **AND** `ateam init` returns the error
- **AND** hooks proceed with defaults

#### Scenario: Merge method renders the Close text
- **WHEN** `merge_method` is `merge` or `rebase` and `review_record` is not `aip`
- **THEN** the generated Close rule and protocol Close step name `gh pr merge --merge --auto` or `gh pr merge --rebase --auto`, and the matching Gitea `do` value `merge` or `rebase`
- **AND** `ateam doctor` warns when `.agents/protocol.md` does not name the configured method

#### Scenario: Configured default branch
- **WHEN** `default_branch` is set
- **THEN** only that branch counts as the default branch for worktree labels, prune, handoff freshness, and ahead/behind counts
- **AND** when it is unset, `main` and `master` both count as the default branch, as today

#### Scenario: Commit statuses precedence
- **WHEN** `ATEAM_COMMIT_STATUSES` is `0` or `1`
- **THEN** it overrides `commit_statuses` on that machine
- **AND** otherwise `commit_statuses: false` disables commit statuses, and an absent key leaves them enabled

#### Scenario: Committed forge list
- **WHEN** `forges` is set
- **THEN** it replaces auto-detection and any forge list an earlier release's board saved in `.ateam/state.json`
- **AND** an empty list is an error that says to omit the key to auto-detect
- **AND** when it is unset, forge detection and a saved list behave as before
- **AND** once it is removed, or the file is deleted or invalid, the next refresh restores the saved list it replaced, else detects the forge again

#### Scenario: Configured ateam command
- **WHEN** `ateam_command` is set
- **THEN** it is one word of letters, digits, `_`, `.`, `/` and `-`, not starting with `-`, and the notify commands handed to a reviewer use it
- **AND** a value with a blank, a quote or `$` is an invalid file
- **AND** when it is unset, those commands say `ateam`

### Requirement: Adoption fixtures and browser checks in CI

CI on both forges SHALL run the committed adoption fixtures under `testdata/adoption/`, one with its own Playwright journey, in an `Adoption` job on Node 22 and Node 24, and `Required` SHALL need it beside `Verify`. Each fixture run SHALL use a temporary repository with no remote and no inherited forge credentials, and SHALL fail unless the fixture's own `verify` passes and each negative case fails with its expected message.

#### Scenario: Fixture checks and their negative cases

- **WHEN** `task adoption:check` runs a fixture tree
- **THEN** it installs with `npm ci`, runs `ateam init` and the tree's `task verify`, and fails unless removing a test's citation and citing a missing Requirement each fail `ateam test-spec` naming the test or heading, and a broken behaviour fails the named test

#### Scenario: Brownfield files survive initialization

- **WHEN** `ateam init` runs without `--force` in the brownfield fixture
- **THEN** the SHA-256 of its `AGENTS.md`, `package.json`, `package-lock.json` and scripts match their values before initialization

#### Scenario: Browser and fixture failures change the required result

- **WHEN** a fixture check, its browser journey included, fails on a non-draft pull request
- **THEN** `Adoption` fails, `Required` fails, and the job uploads the kept fixture tree; on a draft `Verify` and `Adoption` are skipped under `(draft, skipped)` names

### Requirement: Subscription usage readings

The usage report, which `ateam usage` reads, SHALL list the hosts `claude`, `codex` and `antigravity`, in that order, each either `ok` with its windows exactly as the host reported them and the time of the reading, or `unknown` with a reason and no figure. A missing, unreadable or unparseable source, or a figure outside its range, SHALL yield `unknown`, never `0`.

#### Scenario: Antigravity reading

- **WHEN** `agy usage --json` exits 0 with groups of buckets, none carrying `disabled` true, each carrying `window`, `remaining_fraction` between 0 and 1 and `reset_time`
- **THEN** `antigravity` is `ok`, labelled `documented`, with one window per bucket carrying its group, window, remaining fraction and reset time, and `read_at` the time the command returned
- **AND** a `reset_time` at the Unix epoch is omitted

#### Scenario: Antigravity disabled limit

- **WHEN** a bucket in `agy usage --json` output carries `disabled` true, a `window`, a `remaining_fraction` between 0 and 1 and either no `reset_time` or a valid one, and every other bucket is valid
- **THEN** `antigravity` is `ok`, that bucket's window carries its group, window and `disabled` true with no figure and no reset time, and every other bucket is read as in *Antigravity reading*, a Unix epoch `reset_time` omitted included
- **AND** any other parse failure makes `antigravity` `unknown` with its reason: a disabled bucket whose `remaining_fraction` is missing or outside 0–1 or whose supplied `reset_time` is malformed, or a bucket without `disabled` true that has no `reset_time`

#### Scenario: Codex reading from the latest usage event

- **WHEN** the `rollout-*.jsonl` files under `$CODEX_HOME/sessions` (default `~/.codex/sessions`) hold `token_count` events with non-null `rate_limits`
- **THEN** the event with the greatest timestamp across all files is selected, ties going to the greater relative file path and then the later line, whatever the walk order, where no file holds an event later than its modification time
- **AND** `codex` is `ok`, labelled `observed format`, with its primary and present secondary windows carrying `used_percent` as given (above 100 kept), `window_minutes` and reset time, its plan type, and `read_at` the event's own timestamp
- **AND** when that selected event is malformed, `codex` is `unknown`, never an older reading
- **AND** no other content of the file appears in the report, and ateam makes no network call and reads no credential of its own to obtain any reading

#### Scenario: Codex logs that cannot hold the latest event

- **WHEN** a usage event has been found and every `rollout-*.jsonl` file not yet read was last modified more than 2 seconds before that event's timestamp
- **THEN** those files are not opened, so damage in them does not change the reading, and no result kept from an earlier read is needed
- **AND** a file modified later than that is read even when its own usage events are older, and when no file holds a usage event every file is read before `codex` is `unknown`

#### Scenario: Unknown readings

- **WHEN** `agy` is absent, fails, exceeds 10 seconds or prints output that does not parse, or a Codex log that could hold the latest event cannot be read or has an unreadable usage timestamp, or no Codex usage event exists, or an Antigravity fraction is outside 0–1 or a Codex percent is negative, missing or not a number
- **THEN** that host is `unknown` with a reason and carries no window, figure or `read_at`
- **AND** `claude` is `unknown` when no unexpired status line reading is logged

#### Scenario: Claude Code reading from the status line log

- **WHEN** the status line wrapper has logged at least one `rate_limits` window whose `resets_at` has not passed
- **THEN** `claude` is `ok`, labelled `documented`, with each unexpired window named as Claude Code names it, carrying `used_percent` and reset time, and `read_at` the oldest time a shown figure was first seen

### Requirement: Usage command

`ateam usage` SHALL read every source anew and print one line per usage window with its host, window name, a 20-cell plain-text bar, the percent used and the local reset date and time; `--json` SHALL print the report itself, unchanged. A missing value SHALL print `unknown` with its reason, never a number. A service not installed SHALL have no line. It SHALL exit 0 whether or not a host is `unknown`, and 2 with usage on an argument it does not define, before any read.

#### Scenario: One scale for every host

- **WHEN** Codex reports 27 percent used of a 10080-minute window and Antigravity reports a remaining fraction of 0.41 for `weekly` in group `Gemini Models`, both with a future reset time
- **THEN** the Codex line reads `weekly`, 5 of 20 cells filled, `27% used` and its reset date and time in local time
- **AND** the Antigravity line reads `Gemini Models weekly`, 12 of 20 cells filled and `59% used`, while `--json` carries `remaining_fraction` 0.41
- **AND** a used percent of 120 prints `120% used` with 20 cells filled

#### Scenario: Missing values

- **WHEN** a host is `unknown`
- **THEN** it prints one line with `unknown` and the report's reason
- **AND** a window without a figure prints `unknown (usage not reported)` with no bar or percent
- **AND** a window with a figure and no reset time prints its bar and percent with `reset unknown (time not reported)`

#### Scenario: A disabled limit

- **WHEN** a window is marked `disabled`
- **THEN** its line prints `disabled`, with no bar, percent or reset time

#### Scenario: A reset that has passed

- **WHEN** a window has a figure and its reset time is not after the current time
- **THEN** its line prints `unknown (reset passed at <local reset date and time>)` with no bar or percent, and `--json` carries the window unchanged

#### Scenario: A service that is not installed

- **WHEN** a host is `unknown`, its command (`claude`, `codex` or `agy`) is not on `PATH`, and its folder (`$CLAUDE_CONFIG_DIR` or `~/.claude`; `$CODEX_HOME` or `~/.codex`; `~/.gemini/antigravity-cli`) does not exist
- **THEN** the text has no line for it, while `--json` lists it as `unknown` with its reason, in the same shape as any other host
- **AND** a host with its command, its folder or a reading keeps its lines, `unknown` with its reason included
- **AND** when none of the three is installed the text is the one line `no service found: Claude Code, Codex and Antigravity are not installed`, with exit 0

## ADDED Requirements

### Requirement: Durable shared state and handoff checkpoint

State SHALL round-trip mode and the five handoff fields without inventing board cards, serialize concurrent updates without losing fields, preserve the exact bytes of a cache that fails to parse before recovering from it, and render pickup prompts deterministically. PR handoff comments and pickup decision summaries SHALL preserve the recorded handoff and forge decisions.

#### Scenario: Concurrent updates

- **WHEN** independent updates set mode and handoff
- **THEN** both values survive loading the cache

#### Scenario: Stale handoff invalidation on HEAD drift or closed PR

- **WHEN** a recorded handoff's checkpoint SHA no longer matches HEAD, its branch changed, or its subject PR (matched at the start of `goal` or by the handoff's `branch` when no open PR exists for that branch) is closed/merged on the active forge in a different session
- **THEN** the handoff is marked stale, pickup reports the staleness reason instead of injecting the outdated five-field goal as active work, and pre-compact does not re-save the stale handoff
- **AND** historical PR mentions in `addresses`, `done_when`, or mid-sentence in `goal`, or a fresh handoff written in the current session at the current `HEAD` and `branch`, do not mark the handoff stale

#### Scenario: A PR number from the other forge does not stale a handoff

- **WHEN** GitHub and Gitea are both configured and a handoff's subject PR number, or a PR on its branch, matches a closed or merged cached PR card of the forge that is not active
- **THEN** that card does not mark the handoff stale, pickup and prune keep its slot, and a different session's deliberate handoff into the slot is still refused
- **AND** the handoff's `PR #<n>` label names only a PR card of the active forge

#### Scenario: Worktree merge reconciliation and pickup worktree section

- **WHEN** state is refreshed or `BuildPickupSummary` renders a repository with worktrees
- **THEN** each worktree's `merged_into_main` field is set to `true` when a `done` PR card for its branch has `merged: true` and `head_sha` matching the worktree `head` (with `ahead == 0` ancestor check as fallback and `false` when new commits exist ahead of the merged PR or when an open PR exists)
- **AND** `BuildPickupSummary` prints a `Worktrees:` section listing each worktree's branch, dirty status, ahead count, and PR status (`merged via #n` or `open PR #n`)

#### Scenario: Per-agent per-branch handoff slots and pickup rendering

- **WHEN** multiple agents or branches record handoffs via `ateam state handoff`, `ateam_state(action="handoff")`, `pre-compact`, or the HTTP API
- **THEN** `.ateam/state.json` stores each handoff in `handoffs["<agent>@<branch>"]` (with `agent` resolved from `--agent`/`agent`, `ATEAM_AGENT`, the active writer lease, or branch prefix) while keeping `last_handoff` aliased to the current session's `<agent>@<branch>` slot
- **AND** `BuildPickupSummary` drops stale entries from `handoffs` per entry, prints the current session's `<agent>@<branch>` handoff first (`Last Handoff:\n...` or `Last Handoff: none for <agent>@<branch>`), and prints one deterministic line per other live handoff (`other handoffs: <agent>@<branch> (<age>, PR #<n>)`)

#### Scenario: A deliberate handoff does not replace another session's fresh handoff

- **WHEN** `ateam state handoff`, `ateam_state(action="handoff")`, or the HTTP API records a handoff into a slot that holds a non-stale handoff which is not a pre-compact auto-save and belongs to a different or unknown session
- **THEN** the write is refused and the slot is unchanged, no PR comment is posted, and the refusal names the slot, the holding session, its goal and its age (CLI exit 2, MCP tool error, HTTP 409)
- **AND** `--force` (CLI), `force: true` (MCP), or `?force=1` (HTTP) replaces it

#### Scenario: Pickup shows handoffs recorded inside linked worktrees

- **WHEN** `BuildPickupSummary` renders a worktree other than the current checkout whose own `.ateam/state.json` holds a handoff for that worktree's branch (`HEAD` for a detached worktree) in a slot the current state does not hold
- **THEN** pickup prints `    handoff: <goal> (<agent>@<branch>, <age>)` under that worktree's line, adding `, stale` when the current state's staleness rules (saved flag, worktree head, closed or merged PR, same-session exception) find it stale
- **AND** a missing or unreadable worktree state prints nothing, and storage of handoffs is unchanged

#### Scenario: State help is read-only

- **WHEN** `ateam state --help`, `ateam state -h`, or `ateam state help` runs
- **THEN** it prints every `state` subcommand and exits 0 without reading or writing `.ateam/state.json`, touching the writer lease, syncing a forge, or posting a comment
- **AND** an unknown `state` subcommand still exits 1 and names `ateam state --help`

#### Scenario: A handoff post whose outcome is unknown

- **WHEN** `ateam state handoff` or `ateam_state(action="handoff")` posts the PR comment and the send times out
- **THEN** the CLI prints `forge PR comment uncertain: <err>; rerun ateam state handoff to post it once` (exit 0) and MCP prints `PR comment: uncertain (<err>)`, never `skipped`, and no commit status is posted
- **AND WHEN** a later post finds that the PR's newest handoff comment has the same body, it posts nothing and reports `posted (already on PR)`, while a different newest body, or a failed read of the comments, posts

#### Scenario: A handoff on a branch with no open PR

- **WHEN** `ateam state handoff` or `ateam_state(action="handoff")` runs on GitHub or Gitea for a branch with no open pull request, including one whose only pull request is merged or closed
- **THEN** no comment is posted on any pull request, the CLI prints no `forge PR comment` line (exit 0), MCP prints `PR comment: skipped (no open PR for branch)`, and no commit status is posted
- **AND WHEN** the read that looks for the open pull request fails, nothing is posted and the CLI prints `forge PR comment skipped: <err>`

#### Scenario: A corrupt cache is preserved, then recovered

- **WHEN** `.ateam/state.json` fails to parse as JSON and a hook event or state command loads it
- **THEN** its exact bytes are first kept at `.ateam/state.json.corrupt-<first 12 hex of their SHA-256>`, reusing an existing file there only when its bytes are identical, one stderr line names that file, and the command continues from the state a missing cache gets, with the writer and task leases read as usual
- **AND** when the copy cannot be written, the load fails and `.ateam/state.json` keeps its bytes; a read error other than a parse failure still fails the load
- **AND** cards, milestones and holds return at the next sync or refresh, mode returns to `on`, and handoff slots held only in the corrupt cache are not restored

#### Scenario: The git repository is the root from any subdirectory

- **WHEN** an `ateam` command runs in a subdirectory that has its own `AGENTS.md` below a directory holding `.git` (a directory, or a file in a linked worktree)
- **THEN** the directory holding `.git` is the repository root and its `.ateam/` holds the state
- **AND** with no `.git` in any ancestor, the nearest directory holding `AGENTS.md` is the root, else the current directory

#### Scenario: A nested state directory is shown, not read

- **WHEN** `ateam state pickup` or session-start runs from a directory below the resolved repository root, and that directory or an ancestor of it below the root (the root itself excluded) holds `.ateam/state.json`
- **THEN** the output names each such `.ateam` directory as no longer read and lists every one of its handoff slots as `    handoff: <goal> (<agent>@<branch>, <age>)`, or the path alone when the file is unreadable or malformed
- **AND** when the current directory is the root, no nested-state notice is shown
- **AND** nothing under that directory is written, merged or deleted

### Requirement: Approval digest includes spec deltas

The approval digest SHALL cover each `specs/<capability>/spec.md` under the change directory, in path order, after `proposal.md` and `design.md`, and SHALL equal the two-file digest when the change has none. `spec-check`, `spec-queue` and the `ateam/proposal` status SHALL use it. `tasks.md` SHALL stay outside it, because the approving edit, task ticks and review rounds edit it after approval.

#### Scenario: Spec delta edited after approval

- **WHEN** an in-flight change's `specs/<capability>/spec.md` is edited, added or deleted after `Approved-by:` was filled with the digest
- **THEN** `ateam state spec-check` exits 1 naming that file and the current digest, and `ateam state spec-queue` labels the change `stale approval`

#### Scenario: Change without spec deltas

- **WHEN** a change has no `specs/` directory
- **THEN** its digest is the same as before this Requirement

#### Scenario: Lifecycle edits after approval

- **WHEN** after approval the hold is removed, tasks are ticked or appended in `tasks.md`, or the change is moved to `openspec/changes/archive/`
- **THEN** the digest is unchanged

## REMOVED Requirements

### Requirement: Constant-time forge webhook verification and rate limiting

**Reason**: The web server and both webhook endpoints are removed.

**Migration**: Cards change only at a forge sync: `ateam state sync`, or the bounded sync `ateam state pickup` and `ateam state next` attempt. Delete any forge webhook pointing at ateam.

### Requirement: Board state and authenticated API access

**Reason**: The board, its API and the repository registry are removed.

**Migration**: Read cards with `ateam state board`, changes with `ateam state spec-queue`, worktrees and handoffs with `ateam state pickup`; set the mode with `ateam state mode`; set forges in `.agents/ateam.json`; create and move issues on the forge.

### Requirement: Approve an OpenSpec change from the board

**Reason**: The approve endpoint is removed with the board.

**Migration**: The owner approves in words in the developer's session, and the developer run writes `Approved-by:` as the developer contract says.

### Requirement: Read-only session facts per worktree on the board

**Reason**: The board is removed.

**Migration**: `ateam state pickup` prints each worktree's label, lease and handoff, and `ateam state prune --dry-run` what may be removed.

### Requirement: Read-only owner gates and judge rulings on the board

**Reason**: The board is removed.

**Migration**: Read `ateam state spec-queue`, the pull request's handoff comments and `ateam/*` statuses, and the ruling comments on the forge.

### Requirement: Subscription usage panel on the board

**Reason**: The board is removed.

**Migration**: Run `ateam usage`.

### Requirement: Per-run token counts on the board

**Reason**: The board was their only reader.

**Migration**: None: ateam no longer counts tokens per worktree.

### Requirement: Board status bar and tabs

**Reason**: The board is removed.

**Migration**: None.

### Requirement: Durable shared state and five-field handoff

**Reason**: Its HTTP handoff scenario goes with the board; a changed Requirement cannot drop a scenario.

**Migration**: Replaced by *Durable shared state and handoff checkpoint*, otherwise unchanged.

### Requirement: Approval digest covers the change's spec deltas

**Reason**: Its board approval scenario goes with the board; a changed Requirement cannot drop a scenario.

**Migration**: Replaced by *Approval digest includes spec deltas*, otherwise unchanged.
