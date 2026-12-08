# Design: statusline-wrapper-743

## Context

Opened in this run at `d622b03`:

- `internal/usage/usage.go:81-88` `readAll` lists four hosts; `:83` fixes `claude` as `unknown: no authorized source yet (#743)`. `:19` `cacheTTL` (60 s) wraps every source; `:93` `encodable` guards every parsed time. `Window` (`:22-29`) already has `Window`, `UsedPercent` and `ResetsAt`.
- `internal/web/server.go:63,85` the board holds one `usage.Reader`; `:817-824` `handleUsage` serves it unchanged, so the `claude` reader is the only server-side change.
- `cmd/ateam/main.go:66-91` dispatches top-level commands; none touches Claude Code's `statusLine`: `git grep '"statusLine"'` is empty and the only `statusLine` identifiers are a local variable in `internal/mcpserver/server.go:417-428`.
- `internal/bootstrap/bootstrap.go:785-786` reads `~/.claude/settings.json` for hook parity only; ateam writes no user-scope Claude file today.
- Claude Code status line ([docs](https://code.claude.com/docs/en/statusline), read this run): `statusLine: {type: "command", command, padding?, refreshInterval?, hideVimModeIndicator?}` in user or project settings; the command "runs in a shell" with the session JSON on stdin, and stdout is shown. `rate_limits.{five_hour, seven_day, spend_limit}.{used_percentage 0–100, resets_at epoch s}`, each window independently absent, the whole object absent for API-key users and before a session's first response, and a window dropped once its `resets_at` passes. `context_window.{total_input_tokens, total_output_tokens, current_usage.{cache_read_input_tokens, cache_creation_input_tokens}}`; `session_id`, `cwd`. Updates are debounced 300 ms and a new trigger cancels the in-flight script.
- #566 spike (issue comment) and owner ruling: "#566 statusLine: yes, opt-in wrapper."

## Goals / Non-Goals

**Goals:** an opt-in, exactly reversible wrapper that caches the payload's `rate_limits` and context totals and never changes what the user's status line shows; `/api/usage` reads `claude` from that cache with its age.

**Non-goals:** UI (#744), run-to-session matching (#745), project-scope install, Windows, Antigravity's status line, any change from `init`, `doctor` or an upgrade.

## Decisions

**D1. Scope and surface.** (a) *Recommended:* `ateam statusline install` and `uninstall` edit only `~/.claude/settings.json` (created as `{}` if absent); `ateam statusline run` is what Claude Code calls. One user-scope install covers every repository, and the reading is account-wide anyway. A project `statusLine` overrides user scope, so in such a project the wrapper does not run and `claude` shows an older reading or `unknown`: stated in `docs/adoption.md`. Cost ~40 lines of dispatch and help. (b) `--project`: per-repository installs and a second file to round-trip, for no reading the user scope lacks. Forecloses nothing; a flag can follow. *Adopter seam:* nothing happens until the user runs install.

**D2. Where the user's command lives.** (a) *Recommended:* install replaces only `statusLine.command` with `'<os.Executable()>' statusline run --wrap <base64 of the original command>` (absent `--wrap` when there was no status line), keeping `padding`, `refreshInterval` and `hideVimModeIndicator`. The setting is self-contained: a synced settings file still runs the user's command. Base64 (standard alphabet) needs no shell quoting and decodes unambiguously. Install on a setting already holding the wrapper is a no-op. Cost ~20 lines. (b) A sidecar file under `os.UserConfigDir()/ateam`: a readable setting, but a settings file synced without the sidecar shows a blank line, and uninstall depends on a second file. *Adopter seam:* the binary path is fixed at install (as `os.Executable` reports it, symlinks kept, so a Homebrew `bin` link survives upgrades); moving the binary blanks the status line until uninstall or reinstall, which the docs say.

**D3. Exact restore.** (a) *Recommended:* a byte splice. `encoding/json` `Decoder.InputOffset` locates the top-level `statusLine` value (or the closing `}`); install replaces only the `command` string literal, or, with no status line, inserts `"statusLine": {"type": "command", "command": "..."}` before the closing brace with a fixed separator; uninstall reverses exactly that edit. Every other byte is kept. Uninstall refuses, changing nothing and exiting 1 with the current command quoted, when `statusLine.command` is not a wrapper ateam wrote. Writes go to a temporary file in the same directory, then `rename`, keeping the file mode, so a crash never leaves a half-written settings file. Cost ~80 lines. (b) Decode to a map and `MarshalIndent`: ~15 lines, but the file returns with keys sorted and reindented, which is not "restores exactly". *Adopter seam:* a settings file that is not a JSON object is refused with its parse error; nothing is written.

**D4. Merging readings from several sessions.** (a) *Recommended:* the cache (`os.UserCacheDir()/ateam/claude-statusline.json`) keeps per window (`five_hour`, `seven_day`, `spend_limit`) one `{used_percentage, resets_at, seen_at}`. A payload's window replaces the kept one when its `resets_at` is later, or equal with a higher `used_percentage` (use within one window only grows); otherwise it is ignored, so an idle session redrawing an old figure changes nothing. `seen_at` is when the kept figure was first seen, and `read_at` on `/api/usage` is the oldest `seen_at` among the windows shown. A kept window whose `resets_at` has passed is dropped at read time, as Claude Code drops it. Read-modify-write with temp file and `rename`: two sessions writing within the same instant can lose one update, which the next response repairs; no lock. Cost ~40 lines. (b) Last write wins with `read_at` the write time: ~10 lines, but an idle session's redraw makes an hours-old figure look fresh, the case #742's D2 rejected under HAAG R4. *Adopter seam:* a user who never runs Claude Code with a subscription gets `unknown`.

**D5. The wrapper never changes the status line.** (a) *Recommended:* `run` reads stdin (cap 1 MiB; over it, nothing is cached and the bytes are still passed through), runs the decoded command with `sh -c` in the same directory and environment with those exact stdin bytes, copies its stdout and stderr unchanged and exits with its exit status. Caching happens after the child is started and its failures (bad JSON, out-of-range figures, an unwritable cache) are silent and never change output or exit code. A SIGTERM from Claude Code's cancellation is passed to the child. With no `--wrap` it prints nothing and exits 0. `// shortcut: sh only, Windows runs status lines under Git Bash or PowerShell; upgrade when ateam supports Windows.` (b) Print ateam's own usage line when the user has none: unrequested. *Adopter seam:* an invalid payload means only that `claude` stays at its last reading.

**D6. Context totals for #745.** (a) *Recommended:* the cache also keeps, per `session_id`, `{cwd, total_input_tokens, total_output_tokens, cache_read_input_tokens, cache_creation_input_tokens, seen_at}` from the latest payload carrying them; entries older than 7 days are pruned on write, bounding the file. `/api/usage` does not serve them; #745 decides how. (b) Defer all token caching to #745: the issue's Definition of Done asks this change to cache them. *Adopter seam:* none until #745.

Validation (D4, D5): a window is kept only with `used_percentage` finite and ≥ 0 (above 100 kept, as for Codex) and `resets_at` a positive integer that `encodable` accepts; a malformed window is skipped, others in the payload still count. Reading (`claude` host): no cache file → `unknown: no reading yet; run ateam statusline install (API-key sessions send none)`; unreadable or unparseable cache → `unknown` with the error; no unexpired window → `unknown: no current window`. Otherwise `ok`, `source: "Claude Code status line"`, `stability: "documented"`, windows named as Claude Code names them with `used_percent` and `resets_at`. The file is read inside the existing 60 s cache.

## Risks / Trade-offs

- A status line command runs on every assistant message; `run` adds one process start, a small JSON decode and one atomic write. Its overhead is measured in tests, not promised.
- The setting embeds an absolute binary path; a removed binary blanks the user's status line until uninstall.
- The payload carries `cwd` and `transcript_path`; the cache keeps `cwd` only (for #745), never conversation text.

## Migration Plan

None: nothing is installed until the user runs install; uninstall reverses it.

## Testing

Examples suffice: D3 is a round-trip law, exercised on fixed fixtures that reach each insertion shape (no status line, `{}`, a status line with `padding` and `refreshInterval`, CRLF line endings, a command containing quotes and `$`), each asserting byte equality after install then uninstall, and install twice equals install once. Refusal on a hand-edited command; non-object and invalid JSON refused with nothing written. D4 is an order-dependent history: a test-owned table of payload sequences with expected kept windows from the rule (later reset wins; equal reset, higher share wins; lower share from an idle session ignored, `seen_at` unchanged; expired window dropped at read). D5 with a fake user command printing stdin and exiting 3: identical stdout and exit 3, also with an unwritable cache directory, an invalid payload and a 2 MiB payload; no `--wrap` prints nothing. Reader: no file, corrupt file, all windows expired, ok. Each branch gets a `task mutate:check` record.

## Open Questions

None beyond D1–D6; each is answered by its recommended option unless the owner names another.
