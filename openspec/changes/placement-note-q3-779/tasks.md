# Tasks: placement-note-q3-779

## 1. Approval

- [ ] 1.1 Owner approves `proposal.md`. Hold: OPEN-Q proposal awaits owner approval

## 2. Fix

- [ ] 2.1 Whole word keeps inner hyphens (premise `internal/state/forge.go:988-996`, `hasWord` splits on every rune but letter, digit, `.`). Accept: `TestPlacementRecord` cases `placed in v0.1.0-alpha.19, position 2 of 7.` and ``placed in `v0.1.0-beta.2`.`` true for their milestones; `v0.1.0-alpha.19` false for `v0.1.0-alpha.1`; `pilot-run` false for `pilot`; existing cases unchanged.
- [ ] 2.2 Prepare skill wording (premise `.agents/skills/prepare/SKILL.md:39`). Step 5 reads: "When an issue is placed in a milestone or reordered within it, start the change description with `placed in <milestone title>` and include the position if its order changed. For a label-only edit, describe the actual label change." Accept: a queue-check test with `status:needs-decision` and rows 4–5 as prepare will emit them (`placed in v0.1.0-alpha.19, position 2 of 7.` in `v0.1.0-alpha.19`; `placed in later.` in `later`) reports no Q3; a `moved from` note keeps its Q3 finding.
- [ ] 2.3 Spec delta for *Recorded decision lines* (premise `openspec/specs/harness/spec.md:1852-1903`). Accept: `task spec:check`, `task test:spec`.
- [ ] 2.4 Mutation evidence (protocol § 3): restore the hyphen split; drop the edge trim. Accept: outcomes in the PR.

## 3. Close

- [ ] 3.1 `task verify`, `ateam doctor --check` green; evidence in the PR.
- [ ] 3.2 After the approving review record, archive this change in a document-only commit and hand off `holding`.
