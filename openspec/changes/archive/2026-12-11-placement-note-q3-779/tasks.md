# Tasks: placement-note-q3-779

## 1. Approval

- [x] 1.1 Owner approves `proposal.md`. Done: judge codex (gpt-6.2-astra, medium) Yes at sha256:9aeac201dca5 under hold-my-beer (PR #788 comment 7626468442), committed in 7d1fd53; earlier No at sha256:ca6eae8dbef1 (comment 7626417903).

## 2. Fix

- [x] 2.1 Whole word keeps inner hyphens (premise `internal/state/forge.go:988-996`, `hasWord` splits on every rune but letter, digit, `.`). Accept: `TestPlacementRecord` cases `placed in v0.1.0-alpha.19, position 2 of 7.` and ``placed in `v0.1.0-beta.2`.`` true for their milestones; `v0.1.0-alpha.19` false for `v0.1.0-alpha.1`; `pilot-run` false for `pilot`; existing cases unchanged. Done: `hasWord` keeps inner `-` and trims `.-` at the ends; `TestPlacementRecord` gains seven #779 cases, including a trailing hyphen.
- [x] 2.2 Prepare skill wording (premise `.agents/skills/prepare/SKILL.md:39`). Step 5 reads: "When an issue is placed in a milestone or reordered within it, start the change description with `placed in <milestone title>` and include the position if its order changed. For a label-only edit, describe the actual label change." Accept: a queue-check test with `status:needs-decision` and rows 4–5 as prepare will emit them (`placed in v0.1.0-alpha.19, position 2 of 7.` in `v0.1.0-alpha.19`; `placed in later.` in `later`) reports no Q3; a `moved from` note keeps its Q3 finding. Done: step 5 carries the ruling's text verbatim; `TestPrepareNotesDoNotResolveQ3`.
- [x] 2.3 Spec delta for *Recorded decision lines* (premise `openspec/specs/harness/spec.md:1852-1903`). Accept: `task spec:check`, `task test:spec`. Done in the proposal commit.
- [x] 2.4 Mutation evidence (protocol § 3): restore the hyphen split; drop the edge trim. Accept: outcomes in the PR. Done: hyphen split restored `detection` in both tests; edge trim dropped `detection` in `TestPlacementRecord`, `survivor` in `TestPrepareNotesDoNotResolveQ3` (no trailing-hyphen row there).

## 3. Close

- [x] 3.1 `task verify`, `ateam doctor --check` green; evidence in the PR. Done: green at 12169d6 (task verify exit 0, doctor --check exit 0); evidence in PR #788.
- [x] 3.2 After the approving review record, archive this change in a document-only commit and hand off `holding`. Done: archived after the approving record (codex (gpt-6.2-astra, medium), APPROVE at 12169d6, PR #788 comment 7627029150).

## 4. Review round 1 (REQUEST CHANGES at 7ad34b4, PR #788 comment 7626752764)

- [x] 4.1 R1: the milestone word is searched only in the placement text after the first `:` (premise `internal/state/forge.go:971` at 7ad34b4, `hasWord(line, …)`). Accept: `Owner decision 2026-12-11: placed on hold until legal signs off.` in `2026-12-11 Release` is not a placement and reports Q3; `… placed in 2026-12-11 Release.` is. Done: `hasWord(rest, …)`; reverting it is `detection` in `TestPlacementRecord` and `TestPrepareNotesDoNotResolveQ3`.
- [x] 4.2 R2: an empty trimmed word never matches; a punctuation-only milestone word matches only an identical token (premise `internal/state/forge.go:994` at 7ad34b4). Accept: ``Ruling: placed on hold pending `legal`.`` in `- Triage` is not a placement and reports Q3; `… placed in - Triage.` is. Done: dropping the guard is `detection` in both tests. Invariant note: PR #788 comment 7626775967.
