## ADDED Requirements

### Requirement: Read-only session facts per worktree on the board

The dashboard state SHALL carry, for every git worktree, its writer lease, its handoffs with age and staleness reasons, and its prune verdict judged as the worktree's owning agent with that agent's dry-run command, using the rules of `ateam state pickup` and `ateam state prune`. Current Ops SHALL render handoff text only in a region labelled agent-written, apart from git and forge facts, SHALL name each verdict's source, and SHALL change no state.

#### Scenario: Lease, stale handoff and prune candidate

- **WHEN** one linked worktree holds a lease whose process is alive, another holds a handoff whose branch head has moved since it was recorded, and a third is clean, owned by its branch's agent and labelled merged
- **THEN** the first row shows the lease's agent, pid and last-seen age as live, the second shows the handoff marked stale with its reason, and the third shows `prune candidate` with the forge cache age and `ateam state prune --agent <agent> --dry-run`
- **AND** a lease whose process is proven exited reads `exited`, and one recorded on another host reads as not checkable here

#### Scenario: Agent text is fenced

- **WHEN** a handoff goal contains text that reads like a git or forge fact
- **THEN** it appears only inside the region labelled agent-written, and the row's branch, head, dirty and PR facts come from git and the forge cache
