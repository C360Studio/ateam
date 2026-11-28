# Tasks: notify-return-to-458

## 1. Approval

- [ ] 1.1 Owner approves the proposal. Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 `reviewNotify` takes its target from `--return-to` only (premise: `cmd/ateam/reviewlaunch.go:465` sets `target := envReturn`, the caller's own `HERDR_PANE_ID` / `T3CODE_THREAD_ID` from `detectHost` at `:57-76`; `:488` correctly uses the same value as the reviewer's own session). Accept: tests on a herdr env and a T3 env with no `--return-to` exit 2 and record no call; `task mutate:check` detection with `:465` restored.
- [ ] 2.2 Refuse a missing target on every host with a `[notify]` (premise: the check at `:516-519` covers only `Notify.Command`; the `Notify.Tool` case at `:524` prints a tool line with an empty target). Accept: a tool-host test with no `--return-to` exits 2 and prints nothing to stdout; `task mutate:check` detection.
- [ ] 2.3 Refuse a target equal to the reviewer's own session, from the environment or `--from`, for `--record` and `--decline`. Accept: table cases exit 2 and send nothing; `task mutate:check` detection.
- [ ] 2.4 Model-review spec delta applied at archive; one sentence in `docs/adoption.md` § notify; `task verify`, `ateam doctor --check`, `ateam bench --selftest`.

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit, then arm auto-merge when the coordinator says so.
