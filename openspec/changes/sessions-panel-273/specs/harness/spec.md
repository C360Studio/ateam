## ADDED Requirements

### Requirement: Read-only session facts per worktree on the board

The dashboard state SHALL carry, for every git worktree, its writer lease, its handoffs with age and staleness reasons, and an advisory prune verdict for the worktree's owning agent in the selected checkout's context with that agent's dry-run command, using the rules of `ateam state pickup` and `ateam state prune`. Current Ops SHALL render handoff text only in a region labelled agent-written, apart from git and forge facts, SHALL name each verdict's source, and SHALL change no state.

#### Scenario: Lease, stale handoff and prune candidate

- **WHEN** one linked worktree holds a lease whose process is alive, another holds a handoff whose branch head has moved since it was recorded, and a third is clean, owned by its branch's agent and labelled merged
- **THEN** the first row shows the lease's agent, pid and last-seen age as live, the second shows the handoff marked stale with its reason, and the third shows `prune candidate` as an advisory verdict naming the selected checkout and the forge cache age, with `ateam state prune --agent <agent> --dry-run`
- **AND** a lease whose process is proven exited reads `pid exited`, and a lease recorded on another host or PID namespace names that place whether fresh or expired, never `pid exited`
- **AND** the selected checkout reads `current checkout`, whether on a branch or a detached review checkout at a closed PR head, and a worktree the effective session occupies is judged differently from one another session occupies, as `ateam state prune` judges them

#### Scenario: Agent text is fenced

- **WHEN** a worktree with no matching card or forge PR has a handoff whose goal and addresses name a pull request
- **THEN** that text, its goal, addresses and constraints appear only inside the region labelled agent-written, anywhere in Current Ops
- **AND** the row's title, branch, head, dirty and PR badge come from git, the forge cache or the generated worktree label, and the row shows no PR badge
