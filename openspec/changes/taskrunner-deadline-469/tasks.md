# Tasks: taskrunner-deadline-469

## 1. Approval

- [x] 1.1 Owner approves the proposal.

## 2. Implementation

- [x] 2.1 `Run` configures `task` with its own process group (`Setpgid`), a `cmd.Cancel` that kills the group, and `cmd.WaitDelay = time.Second`, in a unix file with a `!unix` fallback that sets only `WaitDelay` under a `// shortcut:` (premise: `internal/taskrunner/taskrunner.go:158-161` uses bare `exec.CommandContext`). Accept: a fake `task` that starts `/bin/sleep 30` in the background, records its PID and waits, run under a 1.5 s deadline, returns in under 5 s with `context.DeadlineExceeded` reachable through the error or `signal: killed`, and the recorded PID no longer exists; mutation dropping the group kill shows `detection`.
- [x] 2.2 `Run`'s error names the target and the exit cause but no longer embeds the output; the output is still returned. `ateam_task` in `internal/mcpserver/server.go` returns the output followed by the error when the task exits non-zero. Accept: a taskrunner test asserts that a fake exiting 1 has its output returned and absent from the error; an MCP test asserts the call's text carries both the output and the error, once each; mutation returning only the error shows `detection`.
- [x] 2.3 Spec delta applied; `task verify`, `ateam doctor --check`, `ateam bench --selftest` green; evidence recorded here. Generated checks: not needed, since the change has no input grammar, stated law or order-dependent history beyond the one cancel path the 2.1 test drives. Gate files: this change will touch none (`internal/taskrunner/`, `internal/mcpserver/` and `openspec/` only).
  - Evidence: `TestRunKillsTaskProcessGroupAtDeadline` (returns in about 2.5 s under a 1.5 s deadline; the recorded `sleep` PID is gone) and `TestRunErrorOmitsTaskOutput` in `internal/taskrunner`, `TestMCPTaskToolReturnsOutputAndErrorOnce` in `internal/mcpserver`. `task mutate:check`: dropping `Setpgid` and the group `Cancel` → `detection` (`the task's child … still runs after Run returned`); re-embedding the output in `Run`'s error → `detection` (`Run error = "task fmt failed: exit status 1\nboom-output\n"`); `ateam_task` returning only the error → `detection`. Not covered: `WaitDelay` alone has no killing test, since the group kill already closes the pipe; it bounds the wait for a descendant that left the group.
  - Evidence at `f172a52`: `task verify` exit 0 (clean tree; `internal/taskrunner` and `internal/mcpserver` ok under `-race`), `ateam doctor --check` exit 0, `ateam bench --selftest` exit 0. The spec delta lands in `openspec/specs/harness/spec.md` at archive.

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit, hand off `holding`, and arm auto-merge when the coordinator says so.
