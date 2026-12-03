# Tasks: adopter-gate-files-555

## 1. Approval

- [x] 1.1 Judge judge-555-1796245072 approves the proposal under hold_my_beer at sha256:92e5b3f44234, choosing D1-a and D2 (PR #591 ruling comment).

## 2. Implementation

- [x] 2.1 Shipped protocol § 4 *Gate files* paragraph (premise: `defaultProtocolMD` in `internal/bootstrap/templates.go` has no § 4 *Gate files*, yet the shipped developer contract cites it). Accept: the paragraph in the template and a shipped-text assertion on `ateam init` output.
- [x] 2.2 Developer contract clause, both copies (premise: `.agents/contracts/developer.md:19` and `developerContract`, `internal/bootstrap/review.go:35`, name only `scripts/gate-files.sh <pr>`). Accept: the absent-script wording in both; parity green.
- [x] 2.3 `docs/adoption.md` *Gate files* row per D2.
- [x] 2.4 Spec delta: MODIFIED *Optional coordinator role*, scenario *Developer handoffs surface what the owner must see*. Shipped-text literals in `internal/bootstrap/coordinator_test.go`; mutation of each template string shown as `detection`. `task verify`, `ateam doctor --check`, `ateam bench --selftest`; quote `scripts/gate-files.sh <pr>` output.
  Evidence at `4796a52`: `task verify` exit 0; `ateam doctor --check` exit 0 (warnings only: `go run` build provenance, hook latency under `go run`, stale MCP processes); `ateam bench --selftest` exit 0 (`ui-datepicker` reports `passed: false`, unsupported, as on `main`). Mutation (`task mutate:check`, overlay, `TestInitShipsDeveloperHandoffFields`, `-expect-text lacks`): developer contract `say it is absent and name the commit you checked.` → `say it is absent.` (`review.go`) → `detection`; protocol `has no gate files:` → `still has gate files:` (`templates.go`) → `detection`; protocol `the route paragraphs below do not apply; the Gate files paragraph still does.` → the old `the rest of this section does not apply.` → `detection`. Premise correction from the judge: the protocol constant is `defaultProtocolMD`, not `protocolTemplate`. The spec delta is applied to `openspec/specs/harness/spec.md` at archive (task 3.1).
  Re-run after merging `main` at 9a54f85 (clean merge; delta rebuilt from the landed requirement), at `0e09a85`: `task verify` exit 0; `ateam doctor --check` exit 0; `ateam bench --selftest` exit 0; the three mutations above each `detection` again.

## 3. Close

- [x] 3.1 After the approving review record (codex (gpt-6-astra, high), Verdict: APPROVE at 52c2732, PR #591 comment 7364042506): archive this change in a document-only commit, hand off `holding`, and arm auto-merge when the coordinator says so.
