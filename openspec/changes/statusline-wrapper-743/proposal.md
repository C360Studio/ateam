# Proposal: statusline-wrapper-743
Approved-by:
Judged-by:

## Track

`design`: the change adds exported surface reachable from an adopting repository (a new `ateam statusline` command), adds a spec Requirement and edits the user's Claude Code settings file (protocol § 2 step 1). No gate file is touched.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **The wrapper goes in your personal Claude Code settings, only when you run the install command** (recommended (a)). Nothing changes when you run `ateam init` or upgrade. It covers every project you open; a project that sets its own status line keeps it, and Claude Code usage then reads as unknown or older there. (b) Install per project: you would have to install it in each repository.
- **Your own status line keeps everything but its command, and the wrapper carries your command exactly as written** (recommended (a)). Your spacing and refresh settings stay as they were. The wrapper's command holds your original command, character for character as the file spelled it, plus a note of whether the file and the status line existed before; the wrapper runs your command from that and uninstall restores from it, so there is one copy and a settings file copied to another machine still works. (b) Keep your command in a separate ateam file: a copied settings file without it shows a blank status line. (c) Write your command out in a shell pipeline: readable, but stored twice, and stopping a slow status line no longer reaches it.
- **Uninstall reverses only ateam's own edit, or refuses** (recommended (a)). Before writing, it checks the whole status line is exactly as ateam left it; any change to it, even to the spacing, makes it refuse and touch nothing. Settings you changed elsewhere in the file after installing are kept. If the file did not exist before, it is removed only when nothing else was added to it. A settings file that is a link stays a link. If something else changes the file before ateam's last check, ateam stops without writing; a change Claude Code makes in the tiny moment after that check could still be overwritten, as ruled below. (b) Rewrite the whole file: your settings come back reformatted with keys sorted.
- **An older figure from an idle session never replaces a newer one, even when sessions report at the same moment** (recommended (a)). Several open sessions all report usage, and an idle one repeats its old figure when its status line redraws. Each report is added as one line to a daily usage log; nothing is rewritten, so no report can erase another. When the board reads the log, it keeps, for each window, the figure with the later reset time and, within one window, the higher share used, and its age is when that figure was first seen; a damaged line is skipped, never read as 0. (b) Keep one saved reading and let sessions take turns rewriting it: a session can wait on another (review finding R3). (c) The last session to report wins: an idle session can make an old figure look fresh.
- **Your status line behaves exactly as before** (recommended (a)). ateam watched how Claude Code itself starts a status line command on a Mac (a standard shell, not your login shell, stopped as a group), and the wrapper starts yours the same way, with the same folder, environment and input. You see the same output and errors, it ends the same way (including when stopped), and stopping it also stops anything your command started. Saving the reading never changes what it shows and delays it by at most 20 ms, as ruled below; ateam never adds text, and with no command of your own the status line stays blank. (b) Start your command apart and pass stop signals on: more code, less faithful. (c) Show ateam's own usage text when you have none.
- **Ruled by the owner: a settings change Claude Code makes at the very moment you install or uninstall is not fully protected** (owner, 2026-12-09: "#743: settings (a), Linux (b).", PR #753 comment 7552008362). ateam checks the file one last time just before replacing it and stops if anything changed; a change Claude Code makes in the instant after that check is lost. The help and docs say so.
- **Ruled by the owner: Mac only for now** (same ruling). How Claude Code starts a status line was checked on a Mac only, so install refuses on other systems; Linux is #756. Removing an installed wrapper still works everywhere.
- **Ruled by the owner: the reading is saved by adding one line to a file while your command runs** (owner, 2026-12-09: "yes a simple file based system is fine", PR #753 comment 7557408854, choosing the consult in comment 7557284204 over the earlier "#743 R3: (a)", after review finding R3). There is no lock, no second process and no waiting on another session. If your command finishes before the line is written, the wrapper waits at most 20 ms more and otherwise drops that one reading; a slow disk can therefore lose readings, never stall your status line.
- **Each line in the usage log names its tool** (recommended (a)). Every line carries `"host": "claude"`, so the same log can later hold other tools' readings without a new file format; the board reads only `claude` lines here. (b) Leave it out and name the file for Claude Code only: a later tool needs its own file and reader.
- **Each session's latest context size is saved for later, not shown yet** (recommended (a)). The wrapper keeps each session's most recent context token counts, exactly as Claude Code reported them, and working folder, for a week. These are a snapshot of the current context, not the total a session used, so per-run token accounting (#745) must find its own source for totals. Nothing on the board changes from them here. (b) Save nothing until #745: the issue asks for them here.

## Why

#743, owner ruling 2026-12-08 on #566: "#566 statusLine: yes, opt-in wrapper." Claude Code sends plan usage only to the status line command, so without the wrapper `/api/usage` shows Claude Code as unknown forever. The logged session context snapshots feed #745.

## What Changes

1. New `ateam statusline install | uninstall | run` in `cmd/ateam`.
2. `internal/usage`: the status line usage log writer, the settings splice, and the `claude` host read from the log in place of the fixed unknown.
3. `openspec/specs/harness/spec.md`: new Requirement *Claude Code status line wrapper*; *Subscription usage readings* gains the Claude Code reading.
4. `docs/adoption.md`: how to install and remove the wrapper.

## Scope & Non-Goals

- **In-bounds:** the files above and this change.
- **Non-goals:** Linux (#756); the usage panel (#744); matching runs to session tokens and cumulative token accounting (#745); project-scope install; Windows (status line commands there run under PowerShell); Antigravity's status line; any change by `ateam init` or `ateam doctor`.

## Definition of Done

- Install and uninstall round-trip a settings file byte for byte (no file, no status line, an existing one, escaped literals, a symlink); uninstall refuses any change to the installed status line and a file changed mid-edit, and keeps unrelated later edits.
- The wrapper matches the observed host invocation of the user's command (stdout, stderr, exit status, signal termination, cancellation of its children, oversized input), including when the log cannot be written; with no command it prints nothing; concurrent writers never lose a newer figure.
- `/api/usage` reports `claude` from the log with its `read_at`, or `unknown` with a reason.
- Each new branch mutation-checked with `task mutate:check`; `task verify` and `ateam doctor --check` green.
