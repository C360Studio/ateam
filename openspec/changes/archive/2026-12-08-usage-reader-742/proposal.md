# Proposal: usage-reader-742
Approved-by:
Judged-by: codex (gpt-6-astra, medium) sha256:90f14931b227

## Track

`design`: the change adds a spec Requirement (subscription usage readings on the board's API) to the `harness` capability (protocol § 2 step 1). No gate file is touched.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **Antigravity is asked at most once a minute** (recommended (a)). The first time the board asks for usage, ateam runs Antigravity's own usage command (about two seconds) and keeps the answer for a minute, so a board polling every few seconds does not start a command each time, and nothing runs while nobody looks. A failed or hung command (stopped after ten seconds) is also kept for a minute and shows as unknown. (b) Run it on every request: always freshest, a two-second wait and a new process per poll. (c) A background timer: readings are warm, but ateam runs the command even when nobody watches.
- **Codex's reading is the latest one Codex wrote, dated when Codex wrote it** (recommended (a)). ateam looks through all of Codex's own session logs, takes the usage line with the latest time written in it, and reports that time, so an idle Codex shows an old reading with its true age. If that latest line is damaged, Codex shows unknown rather than an older figure. Looking through the logs takes under a second, so it shares Antigravity's one-minute keep. (b) Date it when ateam read the file: the age would look fresh while the figure is days old.
- **Each figure is shown as the host gave it** (recommended (a)). Antigravity reports what is left and Codex reports what is used; the API keeps each as given, named so it cannot be mistaken for the other, with no arithmetic. (b) Convert both to "remaining": one shape for the panel, but a number neither host wrote.
- **A host with anything malformed is unknown as a whole** (recommended (a)). A missing command, an unreadable log, a missing or wrong-typed field, a negative Codex percentage or an Antigravity share outside 0–1 makes that host `unknown` with the reason, never a partial or zero figure. A Codex percentage above 100 is kept as given, since Codex can report use past the limit. A window with no reset time (Antigravity sends 1 January 1970 for an unused window) is shown without one. (b) Show the windows that parsed and drop the rest: more data shown, but a missing window looks like it does not exist.
- **Claude Code and Gemini CLI are listed as unknown** (recommended (a)). Both appear in the answer with the reason, so the panel (#744) always shows four hosts; #743 later fills Claude Code. (b) Leave them out until a source exists.

## Why

#742: no usage reader exists. The #566 spike and its ruling found Antigravity and Codex readable locally without ateam holding a credential or calling a vendor itself; the board's usage panel (#744) and per-run tokens (#745) build on this reader.

## What Changes

1. New package `internal/usage`: the Antigravity and Codex parsers, the Codex log scan, and the one-minute cache both share.
2. `internal/web/server.go`: a protected read route `GET /api/usage`.
3. `openspec/specs/harness/spec.md`: Requirement *Subscription usage readings*.
4. Recorded fixtures under `internal/usage/testdata/` holding only usage lines, no conversation text.

## Scope & Non-Goals

- **In-bounds:** the files above and this change.
- **Non-goals:** the board panel (#744); Claude Code's status line wrapper (#743); per-session token counts (#745); Codex `app-server` (experimental, ruled out by #566); any network call or credential read by ateam.

## Definition of Done

- `GET /api/usage` returns the four hosts, each `ok` with its windows and reading time or `unknown` with a reason; no `0` ever stands in for a missing reading.
- Parser and finder tests on recorded fixtures, each new branch mutation-checked with `task mutate:check` and the outcome recorded in the PR.
- `task verify` and `ateam doctor --check` green.
