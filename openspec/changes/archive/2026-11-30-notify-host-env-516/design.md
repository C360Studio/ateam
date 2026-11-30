# Design: notify-host-env-516

Drafted by claude (claude-opus-5-5, high), following the read-only design skill, from #516. Line numbers are at `fffd201`.

## Context

- `cmd/ateam/reviewlaunch.go:58-77` (`detectHost`): `ATEAM_HOST`, then `T3CODE_THREAD_ID`, `HERDR_ENV=1`, `ENJOY_MCP_ENDPOINT`, else `cli`; herdr's `return_to` is `HERDR_PANE_ID` (`:74`).
- `cmd/ateam/reviewlaunch.go:110-121` (`expandArgs`): one-pass replacement over a fixed list `pr prompt sha agent model effort return_to` (`:112`).
- `cmd/ateam/reviewlaunch.go:246-253`: `review request` expands the manifest's launch `command`/`tool` with that map.
- `cmd/ateam/reviewlaunch.go:303` and `:436-443` (`rereviewText`): the re-review message hard-codes `ateam review notify --record <record file> --from <session> --return-to <id> <n>` and `ateam review notify --decline --return-to <id> <n>`. `rereview` reaches it only with a manifest that has a notify action (`:295`), so the host is never `cli` there.
- `cmd/ateam/reviewlaunch.go:451-541` (`reviewNotify`): on `cli` with a `--return-to` it exits 1 naming `ATEAM_HOST` (`:504-511`). Unchanged here.
- `.agents/hosts/enjoy.toml:12` already writes `ATEAM_HOST=enjoy ateam review notify …`; `herdr.toml:14` and `t3code.toml:19` write a bare `ateam review notify …`. All three are gate files (`scripts/gate-files.sh`, protocol § 4).
- `herdr.toml:14`: the launching agent reads `<new pane id>` from `herdr pane split` but never hands it to the reviewer; `.agents/skills/review-pr/SKILL.md:35` says herdr reviewers read their own id from the environment, which `inherit = "core"` drops.
- `internal/state/settings.go:31-39` (`Settings`), `:79-124` (`parseSettings`, strict decode, per-key validation); doctor `--check` fails an invalid file (`internal/bootstrap/settings.go:13`). No key names the ateam command today; `grep -rn ateam_command` is empty. `docs/adoption.md:128` recommends a committed `scripts/ateam` wrapper for pinned repos.
- PR #518 (#514) edits the prompt built at `:206`; this change does not touch that line.

## Goals / Non-Goals

- **Goals:** every notify command ateam hands a reviewer runs from a shell with no host variables and no `ateam` on `PATH`.
- **Non-Goals:** messages to the author; hook/MCP commands; `review notify`'s detection; herdr launch flags (#515).

## Decisions

### D1. Where the ateam command comes from

- **A (recommended): an optional `ateam_command` key in `.agents/ateam.json`**, default `ateam`, validated as one word `^[A-Za-z0-9_./][A-Za-z0-9_./-]{0,127}$` (no blanks, quotes or `$`, since it enters another session's prompt as command text; a leading `-` could read as a flag). Cost: one field, one check, one doc row. Blast radius: the three notify texts. Forecloses nothing; a team with `ateam` on `PATH` sets nothing. It follows AGENTS.md § 3: a committed team setting that cannot weaken a merge gate.
- **B: the running binary's absolute path (`os.Executable`).** No config, but the path is the requester's machine layout (spaces in `Application Support`, a `go run` temp binary), and it is the requester's binary, not the repo's pin.
- **C: parse the MCP or hook command from `.mcp.json` / `.claude/settings.json`.** Reuses config, but those carry agent-specific variables (`$CLAUDE_PROJECT_DIR`, `$GEMINI_PROJECT_DIR`) a codex reviewer does not have.
- **Adopter seam:** a pinned repo adds `"ateam_command": "scripts/ateam"`. Doing nothing keeps `ateam`, plus the new `ATEAM_HOST=` prefix. A relative path resolves from the reviewer's working directory, a checkout root under every shipped host.

### D2. How the prefix reaches the launch prompt

- **A (recommended): a `{notify}` placeholder** expanding to `ATEAM_HOST=<host> <ateam_command> review notify`, which the three manifests use. The host is the detected one, already checked against `hostName` (`:52`). Cost: one map entry, three manifest edits (gate files: owner approval, merge after the non-gate PRs). Forecloses nothing; an adopter's own manifest without `{notify}` behaves as today.
- **B: ateam appends a notify instruction to `{prompt}`.** No gate file, but the manifests still say `finish with ateam review notify`, so the reviewer reads two conflicting finish lines until a manifest edit removes one.
- **Adopter seam:** an adopter with its own manifest replaces its literal `ateam review notify` with `{notify}`; doing nothing leaves its reviewers as exposed as today.

### D3. The herdr reviewer's own pane

- **A (recommended): herdr's text appends `--from <new pane id>`** to the finish line, the id the launching agent already read. Without it, notify sends the record but no `--reviewer-session` clause (`:412-418`), so the next round cannot come back to the same reviewer. Cost: a few words on the line D2 already edits.
- **B: leave it to #515**, which also edits `herdr.toml:14`. Same edit later, and #516's stated gap stays open in between.

### D4. Re-review text

- **Only option: `rereviewText` takes the same prefix** for both commands, from `spec.Host` and the setting. Its spec already fixes the message's other words.

## Risks / Trade-offs

- An invalid `.agents/ateam.json` makes `review request` exit 2 naming the file, as it does for a bad review policy (`cmd/ateam/reviewlaunch.go:184-188`); hooks keep their defaults.
- `ATEAM_HOST=x cmd` is POSIX shell syntax; a reviewer whose tool runs commands without a shell must split it. The shipped hosts all run a shell.
- #515 edits the same `herdr.toml` line; whichever merges second resolves one conflict.

## Migration Plan

None: the key is optional and absent keys keep today's command word.

## Open Questions

- **Q1 (owner ruling): D1, where the command comes from.** Recommended: A, the `ateam_command` key.
- **Q2 (owner ruling): D2, placeholder or prompt suffix.** Recommended: A, `{notify}`, accepting the gate-file approval and merge-last.
- **Q3 (owner ruling): D3, herdr `--from` here or in #515.** Recommended: A, here.
