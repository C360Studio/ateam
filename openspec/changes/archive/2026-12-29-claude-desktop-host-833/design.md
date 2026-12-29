# Design: claude-desktop-host-833

## Context

`detectHost` (`cmd/ateam/reviewlaunch.go:62`) knows `herdr-cli`, `herdr`, `enjoy` and `cli`. Manifests are data, `.agents/hosts/<host>.toml`. The `coordinate` skill § 2 repeats the detection order in words.

Measured 2026-12-29 in the desktop app on macOS, codex-cli 0.180.0, ateam `68bc4c0`:

- `CLAUDE_CODE_ENTRYPOINT=claude-desktop`, and `CLAUDE_CODE_HOST_SESSION_ID` equals the `local_…` id the app's own session tools report for the session.
- `ATEAM_ROLE=review codex exec` with the `workspace-write` sandbox, network on and `.git`, `.worktrees`, `.ateam` writable: `gh pr view` exit 0, `ATEAM_ROLE` seen, `.worktrees` writable, no trust prompt in a checkout codex already trusts.
- `codex exec resume <id>` recalled the earlier turn and ran `gh`.
- A prototype of D1 and D2: `review request --dry-run 830` printed `host: claude-desktop`, the session id as `return_to`, and the launch text; the host and launch tests in `cmd/ateam` passed.

Not measured: a full review through this launch, a message between two app sessions, a coordinator run.

Read in the app's instructions to its agent, not tested: `start_session` starts only Claude; it is refused on most turns that another session's message or an automated event began; a session it started wakes the starter when it ends a turn.

## Goals / Non-Goals

Goals: launch and return path with nothing set by hand; no change for any existing host. Non-goals: see `proposal.md`.

## Decisions

### D1. Detection — recommended: A

A: `CLAUDE_CODE_ENTRYPOINT=claude-desktop` with a non-empty `CLAUDE_CODE_HOST_SESSION_ID` selects `claude-desktop`, after `enjoy` and before `cli`; `return_to` is that id. B: manifest only, with `ATEAM_HOST=claude-desktop` set by the owner. A, because the settings file that would carry B's variable is shared with Claude Code in a terminal, which would then name the wrong host. Last in the order keeps every existing detection result.

### D2. Launch and notify — recommended: A

A: `launch` is `tool` text for one background shell command, `codex exec` with the sandbox flags `herdr.toml` already uses, written as `-c` settings because `codex exec resume` takes no `-s`. The app continues the requesting session when the command exits, so the reviewer gets no `return_to` and sends no notify. It could not use one: codex has no tool that reaches an app session, and it inherits the requester's session id, which `review notify` refuses as the reviewer's own (#458). `notify` is `tool` text: `SendMessage` for an app session id (`local_…`), `codex exec resume` for a codex session id, so `--reviewer-session` works. The launch names codex only.
B: a `command` array. It would block the requester for the whole review.

### D3. Coordinator — recommended: A

A: the skill's host list gains `claude-desktop`; its launch tool is `start_session` with `use_worktree: false`, so the developer claims its own worktree as the protocol says; its wake-up is the manifest's `notify` text; its session list is `list_sessions`. A refused start goes in the owner message, as a host with no launch tool does today. Judges and architects on codex use the D2 command with their own prompt. B: leave the coordinator out. A, because the wake-up path is the part the owner asked about.

### D4. Support level — recommended: *supported, less exercised*

It rests on the live runs of D5 only. `docs/hosts.md` lists the limits above.

### D5. Live check, on the owner's yes

One codex review through the shipped manifest on this change's own pull request, and one developer session started, messaged and messaging back. The second opens a session in the owner's app.

## Risks / Trade-offs

- The two environment variables are not documented as stable. If one goes, the host falls back to `cli`, today's behaviour, and `ATEAM_HOST` with `--return-to` still works.
- Quitting the app or ending the session stops a running review. The recorded request stays in pickup (#327).
- A developer started with `use_worktree: false` takes the main checkout's writer lease, as an Enjoy reviewer does.

## Migration Plan and Open Questions

One pull request. An adopting repository copies the manifest itself, as for the other hosts. No open questions beyond D1–D5.
