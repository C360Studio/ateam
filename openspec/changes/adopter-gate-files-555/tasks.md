# Tasks: adopter-gate-files-555

## 1. Approval

- [ ] 1.1 Owner approves the proposal. Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 Shipped protocol § 4 *Gate files* paragraph (premise: `protocolTemplate` in `internal/bootstrap/templates.go` has no § 4 *Gate files*, yet the shipped developer contract cites it). Accept: the paragraph in the template and a shipped-text assertion on `ateam init` output.
- [ ] 2.2 Developer contract clause, both copies (premise: `.agents/contracts/developer.md:19` and `developerContract`, `internal/bootstrap/review.go:35`, name only `scripts/gate-files.sh <pr>`). Accept: the absent-script wording in both; parity green.
- [ ] 2.3 `docs/adoption.md` *Gate files* row per D2.
- [ ] 2.4 Spec delta: MODIFIED *Optional coordinator role*, scenario *Developer handoffs surface what the owner must see*. Shipped-text literals in `internal/bootstrap/coordinator_test.go`; mutation of each template string shown as `detection`. `task verify`, `ateam doctor --check`, `ateam bench --selftest`; quote `scripts/gate-files.sh <pr>` output.

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit, hand off `holding`, and arm auto-merge when the coordinator says so.
