# Tasks: herdr-app-hc-537

## 1. Approval

- [x] 1.1 Owner approves the proposal and design.

## 2. Implementation

- [x] 2.1 D1 `detectHost` (`cmd/ateam/reviewlaunch.go:65,76`): a non-empty `HC_TERMINAL_ID` selects `herdr` after `T3CODE_THREAD_ID`; `return_to` is `HC_TERMINAL_ID`. Accept: `TestDetectHost` rows (`reviewlaunch_test.go:60-64`) rewritten: `HC_TERMINAL_ID=t2` → `herdr`/`t2`; with `T3CODE_THREAD_ID` → `t3code`; `HERDR_ENV=1`+`HERDR_PANE_ID` alone → `cli`; `ATEAM_HOST=herdr`+`HC_TERMINAL_ID` → `herdr`/that id. Notify tests (`:496-513`, `:556`) use `HC_TERMINAL_ID`. `task mutate:check` `detection` with the `HC_TERMINAL_ID` case removed.
- [x] 2.2 D2 `.agents/hosts/herdr.toml` (gate file): header comment and `[launch] tool` for one `hc run --bg --json --name review-pr-{pr}-<unix seconds> --cwd <checkout> env ATEAM_ROLE=review …` carrying the prompt, `--from` the same name, `hc read <name>` to confirm delivery; codex flags gain `--no-daemon`; `[notify] command = ["hc","send","{return_to}"]`. Accept: `TestShippedHerdrManifestCodexFlags` (`:1072`) also requires `--no-daemon`; the shipped-manifest test (`:784`) requires `--from review-pr-42-` and `hc run --bg`, and no `herdr pane`/`herdr agent`; `shipped-herdr-gemini` (`:144`) unchanged in intent; the `:285-291` codex-trust refusal text says hc instead of herdr where it names the host behaviour.
- [x] 2.3 D3 lease (`internal/state/state.go:625-628,742,766,1512-1515,3178-3179`; `internal/state/writerstatus.go:104`): `HcTerminalID string \`json:"hc_terminal_id,omitempty"\`` replaces the two herdr fields, set from a non-empty `HC_TERMINAL_ID`, matched in the three caller checks, printed `(hc terminal <id>)`. Accept: `lease_test.go`, `state_test.go`, `writerstatus_test.go`, `cmd/ateam/state_writer_test.go`, `lease_handoff_test.go` (cmd and mcpserver), `commitstatus_test.go` (cmd and mcpserver), `internal/hook/hook_test.go`, `cmd/ateam/main_test.go` herdr env rows move to `HC_TERMINAL_ID` (and clear it where they cleared `HERDR_*`); a lease written with `HERDR_ENV=1`+`HERDR_PANE_ID` and no `HC_TERMINAL_ID` records no terminal; the citations at `internal/state/state_test.go:456,506` become `// spec: harness / Optional herdr app terminal identity in the writer lease`, which resolves before and after archive; `task mutate:check` `detection` on the record and on one match.
- [x] 2.4 D4 retire the plugin: delete `cmd/ateam/herdr.go`, `cmd/ateam/herdr_test.go`, `.agents/herdr/`; drop `case "herdr"` and the help line (`cmd/ateam/main.go:92,169-170,201`); `README.md:159,176`. Accept: `ateam state herdr` exits with the unknown-subcommand usage; `git grep -n 'HERDR_'` finds only this change and archives.
- [x] 2.5 D5 and docs: `.agents/protocol.md:32-33`, `.agents/skills/pickup/SKILL.md:27`, `.agents/skills/coordinate/SKILL.md:18` with `internal/bootstrap/templates.go:413` (replace "herdr `agent start` then `agent prompt`" with "herdr `hc run --bg` carrying the first task"), `.agents/skills/review-pr/SKILL.md:35` and `templates.go:606` ("herdr's launch prompt names your terminal as `--from`"), `docs/adoption.md:116,263-273,304,308,314`, `docs/hook-flow.md:51,68`. Accept: `ateam doctor --check` parity holds; bootstrap template tests pass.
- [x] 2.6 Spec deltas (this change's `specs/harness/spec.md`, `specs/model-review/spec.md`); `task spec:check`.
- [x] 2.7 `task verify`, `ateam doctor --check`, `ateam bench --selftest`; `scripts/gate-files.sh <pr>` output quoted in the handoff.

## 3. Close

- [x] 3.1 After the approving review record: archive this change in a document-only commit, hand off `holding`; on the coordinator's message merge `main`, then ask for the owner's `gate-change-approved` at the live head, and arm auto-merge when the coordinator says so.
