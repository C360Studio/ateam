# Proposal: statusline-wrapper-743
Approved-by:

## Track

`design`: the change adds exported surface reachable from an adopting repository (a new `ateam statusline` command), adds a spec Requirement and edits the user's Claude Code settings file (protocol § 2 step 1). No gate file is touched.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **The wrapper goes in your personal Claude Code settings, only when you run the install command** (recommended (a)). Nothing changes when you run `ateam init` or upgrade. It covers every project you open; a project that sets its own status line keeps it, and Claude Code usage then reads as unknown or older there. (b) Install per project: you would have to install it in each repository.
- **Your own status line keeps everything but its command, and the wrapper carries your command exactly as written** (recommended (a)). Your spacing and refresh settings stay as they were. The wrapper's command holds your original command, character for character as the file spelled it, plus a note of whether the file and the status line existed before; the wrapper runs your command from that and uninstall restores from it, so there is one copy and a settings file copied to another machine still works. (b) Keep your command in a separate ateam file: a copied settings file without it shows a blank status line. (c) Write your command out in a shell pipeline: readable, but stored twice, and stopping a slow status line no longer reaches it.
- **Uninstall reverses only ateam's own edit, or refuses** (recommended (a)). Before writing, it checks the whole status line is exactly as ateam left it; any change to it, even to the spacing, makes it refuse and touch nothing. Settings you changed elsewhere in the file after installing are kept. If the file did not exist before, it is removed only when nothing else was added to it. A settings file that is a link stays a link, and if something else changes the file while ateam is editing it, ateam stops without writing. (b) Rewrite the whole file: your settings come back reformatted with keys sorted.
- **An older figure from an idle session never replaces a newer one, even when sessions write at the same moment** (recommended (a)). Several open sessions all report usage, and an idle one repeats its old figure when its status line redraws. ateam keeps, for each window, the figure with the later reset time and, within one window, the higher share used, and its age is when that figure was first seen. Sessions take turns writing the saved reading; if a turn does not come within a tenth of a second, that update is skipped and your status line is not delayed. (b) Let sessions write without taking turns: two sessions writing at once can put back an older figure. (c) The last session to report wins: an idle session can make an old figure look fresh.
- **Your status line behaves exactly as before** (recommended (a)). Before any code is written, ateam checks how Claude Code itself starts a status line command, and the wrapper starts yours the same way, with the same folder, environment and input. You see the same output and errors, it ends the same way (including when stopped), and stopping it also stops anything your command started. Saving the reading never delays it or changes what it shows; ateam never adds text, and with no command of your own the status line stays blank. (b) Assume a standard shell without checking. (c) Show ateam's own usage text when you have none.
- **Each session's latest context size is saved for later, not shown yet** (recommended (a)). The wrapper keeps each session's most recent context token counts, exactly as Claude Code reported them, and working folder, for a week. These are a snapshot of the current context, not the total a session used, so per-run token accounting (#745) must find its own source for totals. Nothing on the board changes from them here. (b) Save nothing until #745: the issue asks for them here.

## Why

#743, owner ruling 2026-12-08 on #566: "#566 statusLine: yes, opt-in wrapper." Claude Code sends plan usage only to the status line command, so without the wrapper `/api/usage` shows Claude Code as unknown forever. The cached session token totals feed #745.

## What Changes

1. New `ateam statusline install | uninstall | run` in `cmd/ateam`.
2. `internal/usage`: the status line cache writer, the settings splice, and the `claude` host read from the cache in place of the fixed unknown.
3. `openspec/specs/harness/spec.md`: new Requirement *Claude Code status line wrapper*; *Subscription usage readings* gains the Claude Code reading.
4. `docs/adoption.md`: how to install and remove the wrapper.

## Scope & Non-Goals

- **In-bounds:** the files above and this change.
- **Non-goals:** the usage panel (#744); matching runs to session tokens and cumulative token accounting (#745); project-scope install; Windows (status line commands there run under PowerShell); Antigravity's status line; any change by `ateam init` or `ateam doctor`.

## Definition of Done

- Install and uninstall round-trip a settings file byte for byte (no file, no status line, an existing one, escaped literals, a symlink); uninstall refuses any change to the installed status line and a file changed mid-edit, and keeps unrelated later edits.
- The wrapper matches the observed host invocation of the user's command (stdout, stderr, exit status, signal termination, cancellation of its children, oversized input), including when the cache cannot be written; with no command it prints nothing; concurrent writers never lose a newer figure.
- `/api/usage` reports `claude` from the cache with its `read_at`, or `unknown` with a reason.
- Each new branch mutation-checked with `task mutate:check`; `task verify` and `ateam doctor --check` green.
