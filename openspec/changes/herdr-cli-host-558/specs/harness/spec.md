## ADDED Requirements

### Requirement: Optional herdr CLI pane identity in the writer lease
When `HERDR_ENV` is `1` and `HERDR_PANE_ID` is non-empty, the writer lease SHALL record `HERDR_PANE_ID` from the environment as `herdr_pane_id`. When no caller session id decides ownership, every caller check (handoff release, active-writer and different-writer) SHALL use the caller's innermost terminal identity: a caller with `HERDR_ENV=1` and a non-empty `HERDR_PANE_ID` SHALL match a lease only by `herdr_pane_id` equal to that pane and never by hc terminal; any other caller SHALL match by `hc_terminal_id` only a lease that records no `herdr_pane_id`; a case these rules do not match SHALL fall through to the PID check. Pickup output SHALL name that pane in the writer line and the different-writer warning, in preference to an hc terminal recorded beside it.

#### Scenario: Pane recorded inside herdr
- **WHEN** `HERDR_ENV=1` and `HERDR_PANE_ID=p-2` are set
- **THEN** the lease records `herdr_pane_id` `p-2`

#### Scenario: Pane id without HERDR_ENV
- **WHEN** `HERDR_PANE_ID` is set and `HERDR_ENV` is not `1`
- **THEN** the lease records no herdr pane

#### Scenario: Different writer in a herdr pane
- **WHEN** a recent lease from another session carries a herdr pane id and an hc terminal id
- **THEN** the pickup warning names the herdr pane

#### Scenario: Sibling pane sharing an hc terminal
- **WHEN** no caller session id resolves, a live lease records `herdr_pane_id` `p-A` and `hc_terminal_id` `t2`, and the caller has `HERDR_ENV=1`, `HERDR_PANE_ID=p-B` and `HC_TERMINAL_ID=t2`
- **THEN** a handoff leaves `writer.json` byte-identical and pickup still warns of the other writer

#### Scenario: Outer terminal against a pane's lease
- **WHEN** no caller session id resolves, a live lease records `herdr_pane_id` `p-A` and `hc_terminal_id` `t2`, and the caller has `HC_TERMINAL_ID=t2` and no `HERDR_ENV`
- **THEN** the lease is not the caller's by terminal identity

#### Scenario: Pane caller against a lease without a pane
- **WHEN** no caller session id resolves, a live lease records only `hc_terminal_id` `t2`, and the caller has `HERDR_ENV=1`, `HERDR_PANE_ID=p-B` and `HC_TERMINAL_ID=t2`
- **THEN** the lease is not the caller's by terminal identity

## MODIFIED Requirements

### Requirement: Optional herdr app terminal identity in the writer lease
When `HC_TERMINAL_ID` is non-empty, the writer lease SHALL record it from the environment as `hc_terminal_id`, and pickup output SHALL name that terminal in the writer line and the different-writer warning unless a herdr pane is recorded beside it. The herdr CLI's pane identity is recorded only as *Optional herdr CLI pane identity in the writer lease* says.

#### Scenario: Pane variable without herdr
- **WHEN** `HERDR_PANE_ID` is set, `HERDR_ENV` is not `1`, and `HC_TERMINAL_ID` is not set
- **THEN** the lease records no terminal or pane identity

#### Scenario: hc terminal recorded
- **WHEN** `HC_TERMINAL_ID=t2` is set and `HERDR_ENV` is not
- **THEN** the lease records `hc_terminal_id` `t2` and no herdr pane

#### Scenario: Different writer inside herdr
- **WHEN** a recent lease from another session carries an hc terminal id and no herdr pane id
- **THEN** the pickup warning names that terminal

### Requirement: Handoff releases only the caller's writer lease

`ateam state handoff` and `ateam_state(action="handoff")` SHALL remove `.ateam/writer.json` only when the lease is live and positively identifies the caller by session ID, or, without one, by herdr pane or hc terminal under the innermost-identity rule of *Optional herdr CLI pane identity in the writer lease*, or by client/own PID. The ownership decision, the save, and the removal SHALL run under the state lock that every lease write holds. Any other lease SHALL stay byte-identical and SHALL remain the cached writer.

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

- **WHEN** no caller session id resolves, the caller is not in a herdr pane, and `writer.json` holds a live lease that records no `herdr_pane_id` and whose `hc_terminal_id` equals the caller's `HC_TERMINAL_ID`
- **THEN** the handoff removes `writer.json`


#### Scenario: The caller's herdr pane releases its lease

- **WHEN** no caller session id resolves, `HERDR_ENV=1`, and `writer.json` holds a live lease whose `herdr_pane_id` equals the caller's `HERDR_PANE_ID`
- **THEN** the handoff removes `writer.json`

### Requirement: Host launch manifest
When `.agents/hosts/<host>.toml` exists for the detected host, ateam SHALL read its `launch` and `notify` argument arrays and substitute the launch placeholders inside each argument; an action may instead hold `tool` text, expanded the same way and printed, never run, for a host with no one-command form. A missing manifest SHALL change no output other than `launch: printed`; a malformed one SHALL fail with fixed text that does not echo the file.

#### Scenario: Detection order
- **WHEN** no `ATEAM_HOST` is set
- **THEN** the host is `t3code` when `T3CODE_THREAD_ID` is set, else `herdr-cli` when `HERDR_ENV` is `1` and `HERDR_PANE_ID` is non-empty, else `herdr` when `HC_TERMINAL_ID` is non-empty, else `enjoy` when `ENJOY_MCP_ENDPOINT` is set, else `cli`
- **AND** under `herdr-cli` the `return_to` is `HERDR_PANE_ID`, also when `HC_TERMINAL_ID` is set; under `herdr` it is `HC_TERMINAL_ID`; and `HERDR_ENV=1` with no `HERDR_PANE_ID` selects `cli`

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
- **WHEN** `.agents/hosts/enjoy.toml`, `.agents/hosts/t3code.toml`, `.agents/hosts/herdr.toml`, or `.agents/hosts/herdr-cli.toml` expands `[launch] tool`
- **THEN** the reviewer prompt names `{agent}`, `{model}`, and `{effort}` and tells the reviewer to use them in `reviewed-by:`

