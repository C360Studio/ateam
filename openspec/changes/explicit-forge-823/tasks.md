# Tasks: explicit-forge-823

## 1. Approval

- [x] 1.1 The owner, not a judge, approves `proposal.md` and `design.md`: the change edits the gate path `internal/review/`. Approved 2026-12-20 at `sha256:b27cb5b79280`.

## 2. Implementation

Starts only after 1.1 and when the coordinator says so. Does not wait for #822; #821 lands after this. Merge `main` first and check the premises again.

- [ ] 2.1 `internal/review/forgedetect.go` (gate file): GitHub explicit skips the Gitea branch (premise `:49`), and over a `gitea` host returns no owner or repository. Accept: a literal table over `ATEAM_FORGE` (unset, github, gitea, other case and spaces, another value), `GITEA_URL` (unset, a server, github.com) and origin (none, github.com, a `gitea` host, a plain host, an SSH alias); the rows with it unset pass on the code before the change.
- [ ] 2.2 One function in `internal/review` (gate path) that takes the host the transport would dial and refuses github.com, names under it and a failed conversion (premise: design D3). Called by `forgeRoot` (`internal/review/forge.go:168`, gate file) and `forgeAPIRoot` (`internal/bootstrap/modellive.go:410`). Accept: each spelling in D3 and a failed conversion refused with no request; `notgithub.com`, an internationalized host, a port, a base path and a loopback address still work; the check itself opens no connection.
- [ ] 2.3 `internal/state`: the six Gitea sends check their target first (premise: `syncGiteaBoard`, `SyncForgeMilestones`, the commit status and file writers, `PostPRHandoffComment` `:1122`, `BootstrapForgeLabels` `:1252`). `normalizeForgeConfig` keeps accepting what it accepts. Accept: each route in `design.md` makes no request; a committed list naming github.com never leads to a request to origin; the errors name `GITEA_URL`, `ATEAM_FORGE` when it says GitHub, and no host.
- [ ] 2.4 The message when GitHub is chosen over a `gitea` host names `ATEAM_FORGE` and the `forges` list, in sync, `review check`, handoff and `init --gitea`. Accept: literal messages.
- [ ] 2.5 `refreshForgeConfig` (`internal/state/state.go:2945`): with no list and an explicit forge, keep only that one. Accept: after a sync on either forge, pickup and handoff with the other chosen make no request to the first; with it unset both are read, as today; a committed and a saved list still win over `ATEAM_FORGE`.
- [ ] 2.6 `docs/adoption.md`, *Local forge selection* and the `forges` row: the explicit choice against a host name, no guessed repository, the refusal, the remembered forge, and that a list saved from the board wins as a committed one does.
- [ ] 2.7 Mutants of each new rule, the generated-checks decision, the Context tables replayed on the built binary with dummy tokens, `task verify` and `ateam doctor --check`; evidence recorded here.

## 3. Close

- [ ] 3.1 After the approving review record, merge `main`, rebuild the spec delta from its current Requirement, and archive this change in a document-only commit.
- [ ] 3.2 Last, the owner's gate-file yes in the developer session, naming the pull request and its live head.
