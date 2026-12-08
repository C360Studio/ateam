# Proposal: statusline-wrapper-743
Approved-by:

## Track

`design`: the change adds exported surface reachable from an adopting repository (a new `ateam statusline` command), adds a spec Requirement and edits the user's Claude Code settings file (protocol § 2 step 1). No gate file is touched.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **The wrapper goes in your personal Claude Code settings, only when you run the install command** (recommended (a)). Nothing changes when you run `ateam init` or upgrade. It covers every project you open; a project that sets its own status line keeps it, and Claude Code usage then reads as unknown or older there. (b) Install per project: you would have to install it in each repository.
- **Your own status line keeps everything but its command, which moves inside the wrapper's command** (recommended (a)). Your spacing and refresh settings stay as they were. Because your command travels inside the setting itself, a settings file copied to another machine still shows your status line. (b) Keep your command in a separate ateam file: the setting reads more plainly, but a copied settings file without that file shows a blank status line.
- **Uninstall puts your settings file back byte for byte** (recommended (a)). Only the status line's command is swapped in and out; every other line, its order and spacing are left alone. If you changed the status line by hand after installing, uninstall refuses and touches nothing. (b) Rewrite the whole file: simpler, but your settings come back reformatted with keys sorted.
- **An older figure from an idle session never replaces a newer one** (recommended (a)). Several open sessions all report usage, and an idle one repeats its old figure when its status line redraws. ateam keeps, for each window, the figure with the later reset time and, within one window, the higher share used, and its age is when that figure was first seen. (b) The last session to report wins: simpler, but an idle session can make an old figure look fresh.
- **Your status line always comes first** (recommended (a)). The wrapper prints exactly what your command prints and exits with its exit code, whether or not ateam could save the reading; ateam never adds text. With no command of your own the status line stays blank. (b) Show ateam's own usage text when you have none: a feature nobody asked for.
- **Each session's token totals are saved for later, but not shown yet** (recommended (a)). The wrapper also keeps each session's latest context token counts and working folder for a week, so per-run token accounting (#745) has a source; nothing on the board changes from them in this change. (b) Save nothing until #745: the issue asks for them here.

## Why

#743, owner ruling 2026-12-08 on #566: "#566 statusLine: yes, opt-in wrapper." Claude Code sends plan usage only to the status line command, so without the wrapper `/api/usage` shows Claude Code as unknown forever. The cached session token totals feed #745.

## What Changes

1. New `ateam statusline install | uninstall | run` in `cmd/ateam`.
2. `internal/usage`: the status line cache writer, the settings splice, and the `claude` host read from the cache in place of the fixed unknown.
3. `openspec/specs/harness/spec.md`: new Requirement *Claude Code status line wrapper*; *Subscription usage readings* gains the Claude Code reading.
4. `docs/adoption.md`: how to install and remove the wrapper.

## Scope & Non-Goals

- **In-bounds:** the files above and this change.
- **Non-goals:** the usage panel (#744); matching runs to session tokens (#745); project-scope install; Windows (status line commands there run under PowerShell); Antigravity's status line; any change by `ateam init` or `ateam doctor`.

## Definition of Done

- Install and uninstall round-trip a settings file byte for byte, with and without an existing status line; uninstall refuses a hand-changed status line.
- The wrapper's output and exit code equal the user's command's on the same input, including when the cache cannot be written; with no command it prints nothing.
- `/api/usage` reports `claude` from the cache with its `read_at`, or `unknown` with a reason.
- Each new branch mutation-checked with `task mutate:check`; `task verify` and `ateam doctor --check` green.
