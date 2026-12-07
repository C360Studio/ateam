# Tasks: state-gaps-623

## 1. Approval

- [ ] 1.1 Owner approves the proposal.
  Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 D1: `type:epic` sets `epic` only when the item is not a PR (premise: `internal/state/forge.go:813-821`). Accept: a PR payload labelled `type:epic` maps to Type `pr`, and `computeNext` skips the issue it closes; mutation restoring the old loop gives `detection`.
- [ ] 2.2 D2: `parseClaims` also reads `owner/repo#n` and `https://<host>/<owner>/<repo>/issues/<n>` when they match the PR's own URL (premise: `next.go:60`, `:113`; caller `forge.go:830`). Accept: table test with this repository's URL and short forms (claimed), another repository's (not claimed), and the existing `#n` cases; mutation dropping the repository match gives `detection`.
- [ ] 2.3 D3: a filled `Approved-by:` with a digest and no name fails spec-check and is labelled `approval unnamed` (premise: `approval.go:137-169`). Accept: test with `Approved-by: sha256:<current>`; mutation gives `detection`.
- [ ] 2.4 D4: `ghPostPRHandoffComment` and `ghNewestHandoffMatches` pass the configured `--repo` (premise: `forge.go:976`, `:1082`, `:1112`). Accept: fake `gh` on `PATH` logs its arguments; each call carries `--repo github.com/<owner>/<repo>` when the config names one, and none when it does not.
- [ ] 2.5 D5: `Load` keeps a lease read error in a non-persisted field and pickup prints the warning (premise: `state.go:1701-1703`, warning at `:3321`). Accept: corrupt `writer.json` gives the warning line and pickup exits 0.
- [ ] 2.6 D6: `firstParentIndex` reports a `rev-list` error and pickup prints `since-review=unknown` (premise: `wholereview.go:50-56`). Accept: test with an unknown tip ref.
- [ ] 2.7 D7: the prefix match in `next --milestone` ignores case (premise: `next.go:319`). Accept: `--milestone V0.4` resolves `v0.4.17 Cleanup`.
- [ ] 2.8 D8: `MoveCard` refuses a `github`/`gitea` card into or out of `done` (premise: `state.go:2676`). Accept: test for both directions plus a local card that moves.
- [ ] 2.9 D9: skip comment fetch for closed Gitea issues (`forge.go:410-426`), delete `staleForgeCacheAgeFor` (`state.go:2243`), drop `|--` from `shortcutPattern` (`shortcut.go:22`). Accept: Gitea fake server records no comments request for a closed issue; a `-- shortcut:` line in a `.sh` file is not reported.
- [ ] 2.10 `task verify` and `ateam doctor --check` green; evidence recorded here.

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit, then arm auto-merge on the coordinator's message.
