# Tasks: explicit-forge-823

## 1. Approval

- [ ] 1.1 The owner, not a judge, approves `proposal.md` and `design.md`: the change edits the gate path `internal/review/`. Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

Starts only after #822 has merged, 1.1 is done and the coordinator has messaged. Merge `main` first and rebuild the premises below.

- [ ] 2.1 `internal/review/forgedetect.go` (gate file): GitHub explicit skips the Gitea branch (premise `:49`). Accept: a literal table over `ATEAM_FORGE` (unset, github, gitea, other case and spaces, another value), `GITEA_URL` (unset, a server, github.com) and origin (none, github.com, a `gitea` host, a plain host); the rows with it unset pass on the code before the change.
- [ ] 2.2 Refuse github.com as a Gitea address: one function in `internal/review`, called by `forgeRoot` (`internal/review/forge.go:168`, gate file), `normalizeForgeConfig` (`internal/state/forge.go:111`) and `forgeAPIRoot` (`internal/bootstrap/modellive.go:410`); `PostPRHandoffComment` (`:1122`) and `BootstrapForgeLabels` (`:1252`) call `normalizeForgeConfig` before a Gitea send. Accept: each route in `design.md` makes no request, and the error names `GITEA_URL`, `ATEAM_FORGE` too when it says GitHub, and no host; `notgithub.com` and a Gitea under a path still work.
- [ ] 2.3 `refreshForgeConfig` (`internal/state/state.go:2945`): with no chosen list and an explicit forge, keep only that one. Accept: after a Gitea sync, pickup with `ATEAM_FORGE=github` makes no request to the Gitea; with it unset both are read, as today; a committed and a saved list still win.
- [ ] 2.4 `cmd/ateam/reviewlaunch.go`: remove the first two parts of `giteaConflict`, keep the forge-list part. Accept: `TestReviewRequestForgeConflict` passes with only the changed expectations of D5.
- [ ] 2.5 `docs/adoption.md`, *Local forge selection*: the explicit choice decides, the refusal, the one remembered-forge rule, and #822's sentence cut to the forge list.
- [ ] 2.6 Mutants of each new rule, the generated-checks decision, the Context tables replayed on the built binary with dummy tokens, `task verify` and `ateam doctor --check`; evidence recorded here.

## 3. Close

- [ ] 3.1 After the approving review record, merge `main`, rebuild the spec delta from its current Requirement, and archive this change in a document-only commit.
- [ ] 3.2 Last, the owner's gate-file yes in the developer session, naming the pull request and its live head.
