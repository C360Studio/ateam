## RENAMED Requirements

- FROM: `### Requirement: Optional herdr pane identity in the writer lease`
- TO: `### Requirement: Optional herdr app terminal identity in the writer lease`

## MODIFIED Requirements

### Requirement: Optional herdr app terminal identity in the writer lease
When `HC_TERMINAL_ID` is non-empty, the writer lease SHALL record it from the environment only as `hc_terminal_id`, and pickup output SHALL name that terminal in the writer line and the different-writer warning. The lease SHALL record no herdr 0.9.5 identity and SHALL ignore `HERDR_ENV`, `HERDR_PANE_ID` and `HERDR_WORKSPACE_ID`.

#### Scenario: Pane variable without herdr
- **WHEN** `HERDR_ENV=1` and `HERDR_PANE_ID` are set and `HC_TERMINAL_ID` is not
- **THEN** the lease records no terminal identity

#### Scenario: Different writer inside herdr
- **WHEN** a recent lease from another session carries an hc terminal id
- **THEN** the pickup warning names that terminal

### Requirement: Handoff releases only the caller's writer lease

`ateam state handoff` and `ateam_state(action="handoff")` SHALL remove `.ateam/writer.json` only when the lease is live and positively identifies the caller by session ID, or, without one, by hc terminal or client/own PID. The ownership decision, the save, and the removal SHALL run under the state lock that every lease write holds. Any other lease SHALL stay byte-identical and SHALL remain the cached writer.

#### Scenario: Another session's live lease survives a handoff

- **WHEN** `writer.json` holds a live lease for session A (any agent) and session B saves a handoff through the CLI or MCP
- **THEN** the handoff is saved, `writer.json` is byte-identical, and the cached writer equals it

#### Scenario: The caller's own lease is released

- **WHEN** `writer.json` holds a live lease for the caller's session and the handoff succeeds
- **THEN** `writer.json` is removed and the cached writer is empty

#### Scenario: A refused handoff releases nothing

- **WHEN** the handoff is refused because another session's fresh handoff holds the slot
- **THEN** neither `.ateam/state.json` nor `writer.json` changes

#### Scenario: A lease written during the handoff survives

- **WHEN** a lease write starts after the handoff has decided ownership and before it would remove the lease
- **THEN** the write waits for the state lock, and the replacement lease exists after the handoff returns

#### Scenario: A failed release is reported

- **WHEN** the handoff is saved but `writer.json` cannot be removed
- **THEN** the CLI exits 1 and MCP returns an error, each saying that the handoff was saved and the writer lease was not released

#### Scenario: The caller's hc terminal releases its lease

- **WHEN** no caller session id resolves and `writer.json` holds a live lease whose `hc_terminal_id` equals the caller's `HC_TERMINAL_ID`
- **THEN** the handoff removes `writer.json`

### Requirement: Host launch manifest
When `.agents/hosts/<host>.toml` exists for the detected host, ateam SHALL read its `launch` and `notify` argument arrays and substitute the launch placeholders inside each argument; an action may instead hold `tool` text, expanded the same way and printed, never run, for a host with no one-command form. A missing manifest SHALL change no output other than `launch: printed`; a malformed one SHALL fail with fixed text that does not echo the file.

#### Scenario: Detection order
- **WHEN** no `ATEAM_HOST` is set
- **THEN** the host is `t3code` when `T3CODE_THREAD_ID` is set, else `herdr` when `HC_TERMINAL_ID` is non-empty, else `enjoy` when `ENJOY_MCP_ENDPOINT` is set, else `cli`
- **AND** under `herdr` the `return_to` is `HC_TERMINAL_ID`, and `HERDR_ENV=1` alone selects `cli`

#### Scenario: Placeholders
- **WHEN** an argument holds `{pr}`, `{prompt}`, `{sha}`, `{agent}`, `{model}`, `{effort}`, or `{return_to}`
- **THEN** each is replaced by the launch spec's value

#### Scenario: Override wins
- **WHEN** `ATEAM_HOST=herdr` and `T3CODE_THREAD_ID` are both set
- **THEN** the detected host is `herdr`

#### Scenario: Placeholder inside an argument
- **WHEN** a `launch` argument is `--prompt={prompt}`
- **THEN** the argument becomes `--prompt=/review-pr <n>` as one argument, with no shell splitting

#### Scenario: Malformed manifest
- **WHEN** the manifest is not valid TOML or `launch` is not an array of strings
- **THEN** `ateam review request` exits non-zero with a fixed-text reason

#### Scenario: Shipped host manifests name the selected reviewer run
- **WHEN** `.agents/hosts/enjoy.toml`, `.agents/hosts/t3code.toml`, or `.agents/hosts/herdr.toml` expands `[launch] tool`
- **THEN** the reviewer prompt names `{agent}`, `{model}`, and `{effort}` and tells the reviewer to use them in `reviewed-by:`

## REMOVED Requirements

### Requirement: Optional herdr caveat notifications
**Reason**: It drove the herdr 0.9.5 plugin, whose event envelope the herdr app does not have; #537 drops herdr 0.9.5 support.
**Migration**: Run `ateam state spec-queue` or `ateam state pickup` to see `HALT`, `RED` and `BLOCKED` caveats.

### Requirement: herdr plugin panes
**Reason**: `herdr plugin pane open` exists only in herdr 0.9.5; #537 drops it.
**Migration**: Run `ateam state pickup` or `ateam state spec-queue` in a terminal.
