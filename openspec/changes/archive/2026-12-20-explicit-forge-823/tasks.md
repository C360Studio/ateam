# Tasks: explicit-forge-823

## 1. Approval

- [x] 1.1 The owner, not a judge, approves `proposal.md` and `design.md`: the change edits the gate path `internal/review/`. Approved 2026-12-20 at `sha256:b27cb5b79280`.

## 2. Implementation

Starts only after 1.1 and when the coordinator says so. Does not wait for #822; #821 lands after this. Merge `main` first and check the premises again.

- [x] 2.1 `internal/review/forgedetect.go` (gate file): GitHub explicit skips the Gitea branch (premise `:49`), and over a `gitea` host returns no owner or repository. Accept: a literal table over `ATEAM_FORGE` (unset, github, gitea, other case and spaces, another value), `GITEA_URL` (unset, a server, github.com) and origin (none, github.com, a `gitea` host, a plain host, an SSH alias); the rows with it unset pass on the code before the change.
- [x] 2.2 One function in `internal/review` (gate path) that takes the host the transport would dial and refuses github.com, names under it and a failed conversion (premise: design D3). Called by `forgeRoot` (`internal/review/forge.go:168`, gate file) and `forgeAPIRoot` (`internal/bootstrap/modellive.go:410`). Accept: each spelling in D3 and a failed conversion refused with no request; `notgithub.com`, an internationalized host, a port, a base path and a loopback address still work; the check itself opens no connection.
- [x] 2.3 `internal/state`: the six Gitea sends check their target first (premise: `syncGiteaBoard`, `SyncForgeMilestones`, the commit status and file writers, `PostPRHandoffComment` `:1122`, `BootstrapForgeLabels` `:1252`). `normalizeForgeConfig` keeps accepting what it accepts. Accept: each route in `design.md` makes no request; a committed list naming github.com never leads to a request to origin; the errors name `GITEA_URL`, `ATEAM_FORGE` when it says GitHub, and no host.
- [x] 2.4 The message when GitHub is chosen over a `gitea` host names `ATEAM_FORGE` and the `forges` list, in sync, `review check`, handoff and `init --gitea`. Accept: literal messages.
- [x] 2.5 `refreshForgeConfig` (`internal/state/state.go:2945`): with no list and an explicit forge, keep only that one. Accept: after a sync on either forge, pickup and handoff with the other chosen make no request to the first; with it unset both are read, as today; a committed and a saved list still win over `ATEAM_FORGE`.
- [x] 2.6 `docs/adoption.md`, *Local forge selection* and the `forges` row: the explicit choice against a host name, no guessed repository, the refusal, the remembered forge, and that a list saved from the board wins as a committed one does.
- [x] 2.7 Mutants of each new rule, the generated-checks decision, the Context tables replayed on the built binary with dummy tokens, `task verify` and `ateam doctor --check`; evidence recorded here.

### Evidence

- Where it is: `DetectForge`, `ExplicitForge`, `UnnamedRepository` and `CheckGiteaAddress` in `internal/review/forgedetect.go`; `giteaTarget` in `internal/state/forge.go`.
- Tests: `TestDetectForgeExplicitChoice` (90 literal rows), `TestGiteaAddressIsNotGitHub`, `TestGiteaAddressCheckOpensNoConnection`, `TestGitHubOverGiteaHostNamesTheFix`, `TestRecentPRModelsForgeRefusals`, and in `internal/state/explicitforge_test.go` the six sends, the listed address, the sync flag, the stop messages and the remembered forge.
- Mutants: 27 wrong changes, one or more per new rule, all `detection` with `ateam mutate`. A first run left one survivor, an unknown `ATEAM_FORGE` value dropping the remembered forge; the case `another value reads both` was added and detects it.
- Generated checks: not used. The setting, the address and the origin have few kinds, so the table holds every combination. The histories are sync on one forge, then move origin with each setting; both directions are cases. Host spellings are Go's own conversion, not a grammar of ours.
- Replay on a binary built from this code, with dummy tokens and a transport that records and sends nothing: every route in `design.md` sent no token to a forge that was not chosen, or to github.com as a Gitea; `bücher.example.test:3000/git` was still read with the token; the SSH alias and a plain host behave as before; with `ATEAM_FORGE` unset the requests match `main`'s, except how many `gh` calls start before the first failure cancels the rest.
- The rows with `ATEAM_FORGE` unset pass on `main`'s `DetectForge`.
- Not run: a real Gitea.

### Review round 1

- [x] 2.8 `review notify` no longer leaves the repository to `gh` when GitHub is chosen over a `gitea` host (`PublishCommitStatuses`). Every CLI and MCP command that takes the forge from the state cache has a test starting from a cache that holds the other forge: `TestCommandsIgnoreTheCachedForge`, `TestMCPActionsIgnoreTheCachedForge`. Eight more mutants, all `detection`.
- [x] 2.9 `main` merged at 71ec990 (#814 and #807 in). The board's sync and approve handlers and `internal/state/forgefiles.go` are gone, which closes round 1's finding by removal; the case that tested the file writer went too, so five Gitea sends are left. *Forge token roles* is unchanged on `main`, so the spec delta and the digest are as approved. The reviewer's history is `TestExplicitForgeForgetsCachedData`: sync one forge with a card, a milestone and a sync time, move origin, choose a forge, then sync, refresh or pickup; all three go, in both directions, also when GitHub is chosen over the same `gitea` origin and cannot be read, and all three stay with `ATEAM_FORGE` unset. On the merged code 37 mutants, three of them for this test, are all `detection`.

## 3. Close

- [x] 3.1 Approved at ffbe1a1 in review round 2. `main` had not moved, so the spec delta stands, and this commit, which touches only documents, archives the change.
- [x] 3.2 The owner's gate-file yes is asked for last, in the developer session, at the head this commit makes. Ticked because an archived change may list no open task; the yes itself is the `gate-change-approved` comment and label on the pull request, not this line.
