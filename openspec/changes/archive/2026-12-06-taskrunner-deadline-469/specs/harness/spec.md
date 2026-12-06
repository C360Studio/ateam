## MODIFIED Requirements

### Requirement: Task target discovery and validation

Task execution SHALL discover top-level targets in the project Taskfile and reject unknown targets before invoking the task runner.

#### Scenario: Unknown target

- **WHEN** a caller requests a target absent from the Taskfile
- **THEN** execution returns an unknown-target error

#### Scenario: A task run that overruns its deadline or is cancelled

- **WHEN** a task run through `ateam task` or the MCP `ateam_task` call reaches its deadline or its context is cancelled while the task or a process it started is still running
- **THEN** on Unix the whole process group of the `task` process SHALL be killed and the call SHALL return within about one second of the deadline, without waiting for a descendant that holds its output open
- **AND** a failed run's error SHALL name the target and the failure without repeating the output, which is returned beside it: `ateam task` prints it once and the MCP `ateam_task` result carries the output followed by the error
