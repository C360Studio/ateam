# Tasks: herdr-cli-host-558

## 1. Approval

- [ ] 1.1 Owner approves the proposal and design. Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 D1 `detectHost` (`cmd/ateam/reviewlaunch.go:59-79`): `HERDR_ENV == "1"` with non-empty `HERDR_PANE_ID` selects `herdr-cli` after `T3CODE_THREAD_ID`, before `HC_TERMINAL_ID`; `return_to` is `HERDR_PANE_ID`. Accept: `TestDetectHost` rows: `HERDR_ENV=1`+`HERDR_PANE_ID=p-2` → `herdr-cli`/`p-2`; plus `HC_TERMINAL_ID=t2` → still `herdr-cli`/`p-2`; `HERDR_ENV=1` alone → `cli`; `HC_TERMINAL_ID` alone → `herdr`; `T3CODE_THREAD_ID` and `ATEAM_HOST` still win. `task mutate:check` `detection` with the two cases swapped.
- [ ] 2.2 D2 `.agents/hosts/herdr-cli.toml` (gate file) from `24ea536^:.agents/hosts/herdr.toml`, header rewritten. Accept: shipped-manifest test (`reviewlaunch_test.go:774`) covers `herdr-cli`: expanded tool holds `herdr pane split --pane impl-1`, `--env ATEAM_ROLE=review`, `herdr agent start review-pr-42`, `herdr agent prompt <new pane id>`, `--from <new pane id>`, the `{notify}` expansion; notify = `herdr agent prompt {return_to}`; codex clause holds `-a never`, `-s workspace-write`, network and `--add-dir`s and no `--no-daemon`; gemini caveat as `shipped-herdr-gemini` (`:145`).
- [ ] 2.3 D3 lease (`internal/state/state.go:628-630,748,772,779,1524,3211`; `internal/state/writerstatus.go:104`): `herdr_pane_id` recorded only under `HERDR_ENV=1` with a pane id; one innermost-identity helper replaces `isCallerHcTerminal` at the three caller checks (pane caller: pane match only; hc caller: hc match only against a lease with no pane id); printed `(herdr pane <id>)` in preference to the hc terminal. Accept: `lease_test.go`, `state_test.go`, `writerstatus_test.go`, `cmd/ateam/lease_handoff_test.go` rows with no caller session id: recorded under `HERDR_ENV=1`, not recorded without it; own pane releases; sibling pane `p-B` with shared `HC_TERMINAL_ID=t2` against a `p-A`/`t2` lease leaves `writer.json` byte-identical and still reports the other writer; hc-only caller `t2` against a `p-A`/`t2` lease does not release; pane caller against a `t2`-only lease does not release by terminal; hc-only own lease still releases; a resolved session id still decides alone; warning names the pane; tests cite the new Requirement; `task mutate:check` `detection` on the record guard and one match.
- [ ] 2.4 D4 `reviewlaunch.go:288` refuses for `herdr` or `herdr-cli`. Accept: `TestCodexTrustRefusal` (`:1036`) gains a `herdr-cli` untrusted row (exit 2) and a trusted row (exit 0).
- [ ] 2.5 Docs: `docs/adoption.md:116,263-265,296,306` (CLI row, both hosts, install from herdr with the sha256 check), `.agents/skills/pickup/SKILL.md:27`, `.agents/skills/coordinate/SKILL.md:18` + `internal/bootstrap/templates.go:413` (add "herdr CLI `herdr pane split`, `agent start`, then `agent prompt`"), `.agents/skills/review-pr/SKILL.md:35` + `templates.go:606` ("herdr's launch prompts name your terminal or pane as `--from`"), `docs/hook-flow.md:51`. Accept: `ateam doctor --check` parity; bootstrap template tests pass.
- [ ] 2.6 Spec deltas (this change's `specs/harness/spec.md`, `specs/model-review/spec.md`); `task spec:check`.
- [ ] 2.7 D5, only on the owner's yes in the developer session: download `herdr-macos-aarch64` v0.9.5 to a scratch directory, record its sha256 and match it against `latest.json` and GitHub's digest, smoke-run the launch and notify in a herdr pane, remove the binary; record the result in the PR. Without the yes, record it as skipped.
- [ ] 2.8 `task verify`, `ateam doctor --check`, `ateam bench --selftest`; `scripts/gate-files.sh <pr>` output quoted in the handoff.

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit, hand off `holding`; on the coordinator's message merge `main`, then ask for the owner's `gate-change-approved` at the live head, and arm auto-merge when the coordinator says so.
