# Tasks: debt-triggers-624

## 1. Approval

- [x] 1.1 Owner approves the proposal and design.

## 2. Implementation

- [x] 2.1 D1: rewrite the seven `not specified` notes (premise: `internal/review/gate_github.go:21`, `internal/state/commitstatus.go:488`, `internal/state/forge.go:331`, `:632`, `:669`, `:859`, `internal/state/openspec.go:478`). Accept: `ateam state debt` shows a condition for each.
- [x] 2.2 D1: rewrite the half-sentence and workaround notes (premise: `internal/bootstrap/codextrust.go:55`, `internal/state/forgefiles.go:414`, `internal/review/gate.go:303`, `internal/state/state.go:2418`, `internal/hook/hook.go:192`). Accept: each `revisit_trigger` in `ateam state debt` is a whole condition. Found in the same class at implementation and fixed too: `internal/taskrunner/process_other.go:11` (trigger began "not the processes it started;") and, after merging `main`, `internal/mutate/mutate.go:491` from #475 (trigger began "not a full diff, so").
- [x] 2.3 D2: `runStateDebt` warns per `not specified` item on stderr (premise: `cmd/ateam/main.go:248-256`). Accept: test with one note with and one without a comma: stdout JSON lists both, stderr names only the second's `<path>:<line>`, exit 0; mutation dropping the warning gives `detection`.
- [x] 2.4 D3 as ruled (premise: `internal/web/server.go:796`, `:899`). Under (b): test that the log line says `browser=true` with `Sec-Fetch-Site` and `browser=false` without; mutation gives `detection`.
- [x] 2.5 `task verify` and `ateam doctor --check` green; `ateam state debt` shows no `not specified` and no warning; evidence recorded here.

Evidence at `609aa71` (implementer: claude (opus, medium)):

- `task verify`: exit 0 on a clean tree (after `npm ci` in `ui/`). `ateam doctor --check`: exit 0; warnings are environmental (unprovenanced `go run` build, running MCP processes older than HEAD, hook latency 11.4ms over the 10ms target).
- After merging `main` (`eb940ab`) and the mutate.go note: `task verify` exit 0 again at `57f41f1`; `ateam state debt`: 26 items, 0 `not specified`, empty stderr. After re-approval at `sha256:f876ab429839` (delta carries #471's scenarios) and merging `main` (`ee32025`): `task verify` exit 0 at `07af8a3`, same debt result.
- Mutation 2.3: `-file cmd/ateam/main.go`, mutant tests `RevisitTrigger == ""`: `detection` (`TestRunStateDebtWarnsOnMissingTrigger`, "want only the line-6 warning").
- Mutation 2.4: `-file internal/web/server.go`, mutant logs `browser=true` always: `detection` (`TestApproveLogsWhetherTheCallerLookedLikeABrowser`, "browser=false").
- Generated checks: not used. The warning is one branch on one field the scanner already sets (its parser is covered by `TestScanShortcuts`); the test has one item on each side. The log flag is one header-presence branch, covered by both cases.
- Not covered: a half-sentence trigger (for example one starting "so") is not detected; MCP `debt` prints no warning (non-goals).

- Final merge of `main` (#687, #691, #699, #689, #693, #696, #686): `forge.go` conflict resolved; #508 deleted the tea fallback and its shortcut (task 2.1's `forge.go:331`). At `df2c640`: `task verify` exit 0, `ateam doctor --check` exit 0, `ateam state debt` 25 items, 0 `not specified`, empty stderr; approval still `sha256:f876ab429839`.

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit, then wait for the coordinator's message to release the PR; ask the owner for `gate-change-approved` at the live head last.
