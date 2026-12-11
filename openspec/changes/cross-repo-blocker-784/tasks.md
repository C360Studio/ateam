# Tasks: cross-repo-blocker-784

## 1. Approval

- [ ] 1.1 Owner approves `proposal.md`. Hold: OPEN-Q proposal awaits owner approval

## 2. Fix

- [ ] 2.1 Qualified `Depends on:` (premise `internal/state/next.go:59` `dependsLineRE` accepts only `#n`; `:99-111` `parseDependsOn`). Read `#n`, `<owner>/<repo>#n` and `http(s)://…/issues/<n>` in one comma list; a name or URL whose repository is the issue's own (from its URL, `urlEndpoint` as `parseClaims` does at `:115-140`) yields `#n`. Accept: table test with literals for each form, mixed lists, own repository by name and URL, other host, and prose after a valid list.
- [ ] 2.2 Card field `DependsOnElsewhere []string` (`depends_on_elsewhere`) set at `internal/state/forge.go:838`, declared beside `DependsOn` (`internal/state/state.go:600`). Accept: a sync-mapping test with an issue body carrying both forms.
- [ ] 2.3 Q1/Q2 (premise `internal/state/queuecheck.go:247-252`): Q2 only when both lists are empty, message `no Depends on: #n or <owner>/<repo>#n line`; Q1 skipped when `DependsOnElsewhere` is non-empty. Accept: `computeQueue` cases for the #784 reproduction, URL form, own repository closed (Q1), mixed with local closed (no finding).
- [ ] 2.4 Spec delta *Queue health checks*; `docs/daily-use.md:22`, `.agents/skills/prepare/SKILL.md:27` name the qualified form. Accept: `task spec:check`, `task test:spec`, `ateam doctor --check` (skill parity).
- [ ] 2.5 Mutation evidence (protocol § 3): drop the qualified alternative; drop the Q1 skip; treat an own-repository name as elsewhere. Accept: outcomes in the PR.

## 3. Close

- [ ] 3.1 `task verify`, `ateam doctor --check` green; evidence in the PR.
- [ ] 3.2 After the approving review record, archive this change in a document-only commit and hand off `holding`.
