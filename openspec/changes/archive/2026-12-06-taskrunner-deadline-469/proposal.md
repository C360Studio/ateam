# Proposal: taskrunner-deadline-469
Approved-by:
Judged-by: codex (gpt-6-astra, medium) sha256:4af42dd0b453

## Track

`quick`: it adds one scenario to the existing `harness` Requirement *Task target discovery and validation*, touches one capability and one package (`internal/taskrunner`, plus the two callers that print its error), adds no exported surface (no command, flag, file or setting), and touches no boot path, durability or ack behaviour, gate file or `design_paths` glob.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **D1. When `ateam task <target>` or the MCP `ateam_task` call hits its 5-minute deadline or is cancelled, the whole process tree of that task is killed and the call returns within about a second** (recommended). Today only `task` itself is killed: anything it started (a test binary, `sleep`) keeps running, and the call waits for it to finish, so the deadline is not a deadline. On Windows only `task` itself is still killed, marked as a `shortcut:`. The other option kills only `task` but stops waiting after a second, which ends the hang and still leaves the children running.
- **D2. A failed task's output is printed once, not twice** (recommended). The error no longer repeats the output: `ateam task` prints the output and then `ateam task run <target>: task <target> failed: <reason>`, and the MCP `ateam_task` call returns the output followed by that error line, so an agent still sees why the task failed. The other option keeps the output in the error and stops the CLI printing it, which makes the CLI's output and error streams harder to tell apart.

## Why

#469, from the 2026-11-28 whole-repository review (reproduced): a task running `sleep 6` under a 1.5 s deadline returned after 6 s with `signal: killed` and left `sleep` running. `Run` (`internal/taskrunner/taskrunner.go:158-161`) sets no `cmd.WaitDelay` (listing does) and kills only the `task` process; its error embeds the whole output, which `cmd/ateam/main.go` prints after already printing the output.

## What Changes

1. `taskrunner.Run`: start `task` in its own process group, kill the group on cancel, set `WaitDelay` to one second; drop the output from the error text.
2. `mcpserver` `ateam_task`: on error return the output followed by the error, since it currently returns only the error.
3. A test with a fake `task` that starts a child and blocks: under a short deadline `Run` returns promptly and the child is gone; the error text does not carry the output.

## Scope & Non-Goals

- **In-bounds:** `internal/taskrunner/`, `internal/mcpserver/server.go`'s `ateam_task` error path, their tests, this change's spec delta.
- **Non-goals:** the 5-minute deadline itself; task listing (already bounded); Windows job objects; `internal/bench`'s own process helper, which #565 removes.

## Definition of Done

- The deadline test above and an MCP error-path test, each shown able to fail by `task mutate:check` (`detection`).
- `task verify`, `ateam doctor --check`, `ateam bench --selftest` green; change archived per the Close rule.
