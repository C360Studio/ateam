# Tasks: state-gaps-623

## 1. Approval

- [ ] 1.1 Owner approves the proposal.

## 2. Implementation

- [x] 2.1 D1: `type:epic` sets `epic` only when the item is not a PR (premise: `internal/state/forge.go:813-821`). Accept: a PR payload labelled `type:epic` maps to Type `pr`, and `computeNext` skips the issue it closes; mutation restoring the old loop gives `detection`.
- [x] 2.2 D2: `parseClaims` takes the PR's own URL and also reads `owner/repo#n` (on the PR's host) and `http(s)://<host>/<owner>/<repo>/issues/<n>` when host and owner/repository identify the PR's repository, parsed with `net/url` (premise: `next.go:60`, `:113`; caller `forge.go:830`). Accept: table test with this repository's URL and short forms (claimed), an HTTP Gitea URL as in `forge_test.go` (claimed), another repository's and the same path on another host (not claimed), and the existing `#n` cases; record why deterministic examples suffice; mutation dropping the host match gives `detection`.
- [x] 2.3 D3: a filled `Approved-by:` with a digest and no name fails spec-check and is labelled `approval unnamed` (premise: `approval.go:137-169`). Accept: test with `Approved-by: sha256:<current>`; mutation gives `detection`.
- [x] 2.4 D4: `ghPostPRHandoffComment` and `ghNewestHandoffMatches` pass the configured `--repo` (premise: `forge.go:976`, `:1082`, `:1112`). Accept: fake `gh` on `PATH` logs its arguments; each call carries `--repo github.com/<owner>/<repo>` when the config names one, and none when it does not.
- [x] 2.5 D5: per `design.md`, `Load` keeps a lease read error in a non-persisted field on both its branches and `BuildPickupSummary` prints the warning (premise: `state.go:1701-1703`, warning at `:3321`, hook `internal/hook/hook.go:139`, `:174`, lease write `:175-177`). Accept: corrupt `writer.json` gives the warning line with and without an existing state cache; pickup and session-start exit 0; pickup leaves the file unchanged and session-start replaces it with its own lease, as today.
- [x] 2.6 D6: `firstParentIndex` reports a `rev-list` error and both callers handle it: pickup prints `since-review=unknown`, and `RecordWholeReview` refuses with the git error rather than `not on the default branch` (premise: `wholereview.go:50-56`, `:62`, `:97`). Accept: test with an unknown tip ref.
- [x] 2.7 D7: the prefix match in `next --milestone` ignores case (premise: `next.go:319`). Accept: `--milestone V0.4.17` resolves `v0.4.17 Cleanup`, as `v0.4.17` does, and the following-space boundary test (`next_test.go:218-232`) still passes.
- [x] 2.8 D8: `MoveCard` refuses a `github`/`gitea` card into or out of `done` before mutating it (premise: `state.go:2676`). Accept: test for both directions leaving the card unchanged, a forge card moving between other columns, and a local card that moves into `done`.
- [x] 2.9 D9: delete `staleForgeCacheAgeFor` (`state.go:2243`, uncalled since #390), drop `|--` from `shortcutPattern` (`shortcut.go:22`); closed Gitea issue comments are still fetched (`forge.go:410-426`, read by `extractDecisionSummary` at `:888`). Accept: a `-- shortcut:` line in a `.sh` file is not reported.
  Evidence at `4fd07cc` (task mutate:check, each `detection`): 2.1 `TestEpicLabelledPRStaysPR` (drop `!isPR`); 2.2 `TestParseClaimsByRepository` (match path suffix only, no host); deterministic rows cover each axis (bare/short/URL form, host, port, scheme, owner, repo, case, subpath, anchor, missing PR URL), so no generated check; 2.3 `TestCheckOpenSpecUnnamedApproval` and `TestJudgedProposalStatus` (drop the unnamed case); 2.4 `TestPostPRHandoffCommentOnGitHubUsesTheConfiguredRepo` (no `--repo` on `pr comment`); 2.5 `TestUnreadableWriterLeaseWarns` and hook `TestSessionStartUnreadableWriterLeaseWarnsThenReplaces` (drop the error field); 2.6 `TestWholeReviewUnknownWhenHistoryUnreadable` (ignore the error, twice: snapshot and record); 2.7 `TestComputeNextScopedToMilestone` (case-sensitive prefix); 2.8 `TestMoveCardForgeDoneIsTheForges` (refuse only into done); 2.9 `TestScanShortcutsDashIsNotAMarker` (restore `|--`). D4 fixtures in `cmd/ateam` and `internal/mcpserver` accept the trailing `--repo`.
  D9's closed-issue skip was dropped on the owner's answer to https://github.com/C360Studio/ateam/pull/691#issuecomment-7484194017, relayed by the coordinator: "#623: keep reading closed Gitea comments".
- [x] 2.10 `task verify` and `ateam doctor --check` green; evidence recorded here.
  Evidence at `6ac98bc` (merge of `origin/main` at `1e2e16d`): `task verify` exit 0 (openspec strict ok, test-spec ok, every Go package ok under `-race`, UI check/test/build, clean tree); `ateam doctor --check` exit 0, `passed: true`, 18 warnings, none from this change (hook latency measured on the installed build `59afa83`, stale MCP processes, one shared forge token).

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit, then arm auto-merge on the coordinator's message.
