# Proposal: statusline-test-leak-765
Approved-by:
Judged-by: codex (gpt-6-astra, medium) sha256:8a07441271a8

## Track

`quick`: no design trigger applies. The change adds no Requirement and no exported surface, touches one capability (`harness`, *Claude Code status line wrapper*) and no gate file, and is off every boot and durability path: a reading the wrapper drops today is still dropped.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **The wrapper works out its log directory when it starts** (recommended (a)). `ateam statusline run` reads the user cache directory once, before it starts reading the payload, and the background append writes there even if the environment changes later. For a user nothing changes: the log is the same file it is today. Option (b): tests pass the log directory in explicitly; that adds a parameter to the exported `RunStatusLine` (a design-track trigger) and still leaves a test that forgets it writing to the real cache.
- **A test fails when a background append outlives it** (recommended (a)). The wrapper counts its unfinished appends; every `internal/usage` test that isolates its home waits up to 3 s at cleanup for that count to reach zero and fails if it does not. Option (b): no check, relying on (a) alone; a later change that moves the path lookup back would leak silently again.

## Why

#765: on 2026-12-09 the owner's `~/Library/Caches/ateam/claude-statusline-2026-12-09.jsonl` held a line built from `internal/usage/claude_test.go`'s `payload(t, "s", {"five_hour": {7, 4e9}})`, and the board showed it as real usage. `logPayload` (`internal/usage/claude.go`) runs in a goroutine that `RunStatusLine` stops waiting for after 20 ms, and `appendLine` calls `cacheDir()` (`os.UserCacheDir()`) only when it writes. A write that outlives its test reads the environment after `t.Setenv` has restored the real `HOME`; on macOS `UserCacheDir` ignores `XDG_CACHE_HOME`.

## What Changes

1. `internal/usage/claude.go`: `RunStatusLine` resolves the directory before starting `logPayload`; `appendLine` and `logPath` take it; a package `sync.WaitGroup` counts appends in flight.
2. `internal/usage/statusline_test.go`: `isolateHome` registers the cleanup check; `internal/usage/claude_test.go`: a test that changes `HOME` and `XDG_CACHE_HOME` while the append is blocked and expects the line in the first directory only; mutation evidence.

## Scope & Non-Goals

- **In-bounds:** the files above and this change.
- **Non-goals:** other code that reads `HOME` (`codex.go`, `transcripts.go`) reads it synchronously and is not changed. No new flag, setting or spec Requirement.

## Definition of Done

- A background append lands in the directory resolved when `run` started, on macOS and Linux, shown by a literal-path test; an append still pending at a test's cleanup fails that test.
- `task verify` and `ateam doctor --check` green; change archived per the Close rule.
