# Tasks: template-source-619

## 1. Approval

- [ ] 1.1 Owner approves the proposal and design. Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 D1: add root `templates.go` (package `ateam`) embedding the twelve paths explicitly (premise: `design.md` Context). Accept: `go build ./...` passes; deleting one listed path fails the build.
- [ ] 2.2 D1, D2: replace the constants at `templates.go:366,376,390`, `review.go:17,44`, `canonicalSkillBodies` entries for the six skills and `t3CardHTML` `:819` with reads of the embedded files. Derive the AIP reviewer contract by trimming `reviewerRecordPRComment` (premise: `review.go:42-74`, `reviewrecord.go:51`). Accept: init output byte-identical to base for every file under the default and `review_record: aip` policies (script diff recorded here).
- [ ] 2.3 D3: remove only the copy-equality comparisons at `coordinator_test.go:36,90`, `next_skill_test.go:68`, `parity_test.go:125,150` and `prepare_test.go:34` for embedded paths; add `TestEmbeddedTemplatesShip` and a check that the embedded reviewer contract ends with `reviewerRecordPRComment`. Accept: each instruction assertion in those tests remains; a mutation dropping one path from `defaultTemplateFiles()` gives `detection`.
- [ ] 2.4 `task verify` and `ateam doctor --check` green; Go bytes and removed test lines recorded. Gate files: this change will touch none.

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit (stage the tick), hand off `holding`, and arm auto-merge when the coordinator says so.
