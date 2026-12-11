# Tasks: cross-repo-blocker-784

## 1. Approval

- [x] 1.1 Owner approves `proposal.md`. Done: judge codex (gpt-6.2-astra, medium) Yes at sha256:8bd010681d1f (PR #790 comment 7626540096), committed in 7c6c29e; earlier No at sha256:2bf20368e6e6 (comment 7626481393).

## 2. Fix

- [x] 2.1 Qualified `Depends on:` entries (premise `internal/state/next.go:59` `dependsLineRE` accepts only `#n`; `:99-111` `parseDependsOn`). The comma list also takes `<owner>/<repo>#n` and `http(s)://…/issues/<n>`; bare `#n` are returned as today, and a qualified entry contributes no number, only a `qualified` flag. Accept: table test with literals for each form alone, mixed lists in both orders, a qualified name of this repository yielding no number, and a line with no valid list. Done: `dependsEntry` and `parseDependsOn` returning `(nums, qualified)`; `TestDependsOnQualified`.
- [x] 2.2 Card boolean `DependsOnElsewhere bool` (`depends_on_elsewhere`) set at `internal/state/forge.go:838`, declared beside `DependsOn` (`internal/state/state.go:600`). Accept: a sync-mapping test with the qualified form in a body and in a comment. Done: `TestQualifiedDependsOnAtSync` (body and comment).
- [x] 2.3 Q1/Q2 (premise `internal/state/queuecheck.go:244-252`): the unread case first, unchanged; Q2 only when `DependsOn` is empty and the boolean unset, message `no Depends on: #n or <owner>/<repo>#n line`; Q1 skipped while the boolean is set. Accept: `computeQueue` cases for the #784 reproduction, the URL form, both mixed orders with #5 closed (no finding), `#5` alone closed (Q1). Done: three new `TestComputeQueueRules` cases (qualified only, local closed plus qualified, unread wins); the mixed orders are parser rows feeding the same boolean.
- [x] 2.4 `next` unchanged (premise `internal/state/next.go:281`). Accept: `computeNext` case with an unlabelled ordered issue carrying `Depends on: C360Studio/ateam#5`, #5 open, names that issue. Done: `TestQualifiedDependsOnAtSync` names #1 with `Depends on: C360Studio/ateam#5`, #5 open.
- [x] 2.5 Spec delta *Queue health checks*; `docs/daily-use.md:22`, `.agents/skills/prepare/SKILL.md:27` name the qualified form. Accept: `task spec:check`, `task test:spec`, `ateam doctor --check` (skill parity). Done: `task spec:check`, `task test:spec` green.
- [x] 2.6 Mutation evidence (protocol § 3): drop the qualified alternative; drop the Q1 skip; let a qualified entry's number into `DependsOn`. Accept: outcomes in the PR. Done: M1 qualified alternative dropped, M2 Q1 skip dropped, M3 qualified number let into `DependsOn`: all `detection`.

## 3. Close

- [x] 3.1 `task verify`, `ateam doctor --check` green; evidence in the PR. Done: green at f081022 (task verify exit 0, ateam doctor --check exit 0); evidence in PR #790.
- [ ] 3.2 After the approving review record, archive this change in a document-only commit and hand off `holding`.

## 4. Review round 1 (REQUEST CHANGES at 3d84e97, PR #790 comment 7627898641)

- [x] 4.1 R1: a URL or `<owner>/<repo>#n` entry runs to the next comma or space, and only an issue endpoint (`urlEndpoint` with `issueEndpointRE`) or an exact `<owner>/<repo>#n` sets `qualified`; trailing sentence punctuation is trimmed (premise `internal/state/next.go:61-62` at 3d84e97). Accept: parser rows for fragment, slash and query before `#5`, a file URL alone and before `#5`, `other/repo#9x, #5`, `#5, other/repo#9).`; scheduling with #5 open names #5 for the three URL forms; the file URL keeps Q2; a Gitea comment keeps `#5`. Done: the reviewed `next.go` as a mutant (`want #5`), an always-qualified mutant (`want one Q2`, `other/repo#9x`): all `detection`.

## 5. Review round 2 (REQUEST CHANGES at 83372a2, PR #790 comment 7628153970)

- [x] 5.1 R1 (still open): `urlEndpoint` accepted any path prefix before `/issues/<n>` (premise `internal/state/next.go` `parseDependsOn` at 83372a2). `isIssueURL` requires `<owner>/<repo>/issues/<n>` with optional trailing slash, query or fragment; on github.com nothing precedes `<owner>`; another host may have a subpath, but no segment before `issues` may be a repository route word (`blob`, `tree`, `src`, `raw`, `media`, `blame`, `commit`, `-` …) or empty. Accept: `TestIsIssueURL` (27 literal shapes across github.com, Gitea, subpath and GitHub Enterprise hosts); parser rows for both reviewer URLs; queue-level Q2 for the numeric GitHub file path, the owner-only path and a Gitea `src/branch` file. Done: mutants (reviewed any-prefix rule, GitHub prefix allowed, route words dropped, owner segment not required) all `detection`.

## 6. Review round 3 (REQUEST CHANGES at 0e96bb9, PR #790 comment 7628547859; judge ruling comment 7628587020: both block)

- [x] 6.1 R1: a route word rejected valid names (`team/src`, owner `tree`, Gitea repository `raw`, a forge mounted under `/wiki`); R2: `strconv.Atoi` took `-9`/`+9` (premise `internal/state/next.go:151,158-161` at 0e96bb9). `isIssueURL(raw, ownURL)`: on github.com the path is exactly `/<owner>/<repo>/issues/<n>`; on the issue's own forge host it is exactly `<mount>/<owner>/<repo>/issues/<n>` with the mount read from the issue's own URL; on another host a route word marks a file view only at the third segment or later; the number is ASCII digits. Accept: `TestIsIssueURL` (50 literal shapes); `TestIssueURLQueueOutcomes` through `mapForgeItemToCard` and `computeQueue`: each judge case clears Q2 as its shorthand does (GitHub and Gitea own forges, a Gitea issue naming github.com `team/src`, a foreign mounted host), and signed numbers, numeric file links, a missing repository and Gitea `src/branch` files give Q2. Done: mutants (`Atoi`, the reviewed route-word rule, own-host branch dropped, mount not compared) all `detection`.
