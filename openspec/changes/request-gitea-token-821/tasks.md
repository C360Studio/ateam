# Tasks: request-gitea-token-821

## 1. Approval

- [ ] 1.1 `proposal.md` and `design.md` approved. Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

Line numbers are at `1b3f08e`. Starts only after 1.1, after #823 (PR #824) has merged, and when the coordinator says so. Merge `main` first, never rebase, and check the premises again.

- [ ] 2.1 Confirm what `main` then holds: `review.DetectForge` honors `ATEAM_FORGE` over the host name, and `forgeRoot` (`internal/review/forge.go:168`), which `ReadPullBody` reaches through `gateSourceFor` (`internal/review/gate.go:216`), refuses github.com after name conversion. Accept: the round 1 and round 3 environments make no request to the Gitea or to github.com through `review request`. If either fails, stop and hand off as `blocked`; do not add the check here.
- [ ] 2.2 `internal/state`: a function that loads the settings (an error stops) and the state (an I/O error stops), runs `refreshForgeConfig` (`internal/state/state.go:2945`) on that in-memory state with the detection `refreshLocal` uses (`:2809`), and returns the active forge and whether a list chose it (`ForgesConfigured` afterwards). It saves nothing and scans nothing. Accept: literal table over committed, saved, restored, mixed and emptied lists, a leftover copy of a removed list, a forge only remembered from a sync, a missing and a damaged cache; the state file's bytes are unchanged.
- [ ] 2.3 `cmd/ateam/reviewlaunch.go`: `requestForgeConfig` returns the list's forge when one chose it, address, owner and repository together, else `gatecmd.Forge`'s (premise `:163`). On Gitea it sets `gatecmd.Token`. `requestForge` (`:515`) takes its provider from the same selection. An emptied saved list exits 2 saying no forge is configured. Remove `notChosen`, `parseForgeAddress` and both refusals. Accept: 2.5.
- [ ] 2.4 `docs/adoption.md`: at `:269` the sentences on the request's token and refusals go; the `forges` row (`:330`) says `ateam review request` reads the listed repository on Gitea while the merge check reads origin's. The token order at `:249` keeps naming the request.
- [ ] 2.5 Tests in `cmd/ateam/reviewtoken_test.go`: `TestReviewRequestGiteaToken` stays. `TestReviewRequestForgeChoice` becomes a table of which host and path was read, every request recorded and the listed and origin targets answering with different heads, so a right answer from the wrong repository fails. Rows, each with and without `--implementer`:
  - committed, saved, restored and mixed lists against another host, another repository on one server, another port and base path, and against `GITEA_URL`;
  - a list naming only GitHub, read through a fake `gh`, with no Gitea request; `gh`'s arguments unchanged for a GitHub checkout, listed or not;
  - `ATEAM_FORGE=github` with a Gitea-only list, and with both providers;
  - an emptied saved list, an invalid settings file, a state file that cannot be opened, a listed `http:` address: exit 2, no request;
  - a damaged and a missing state file: the same read, with the token;
  - github.com spelled with ideographic and full-width dots, from origin, `GITEA_URL` and a list: no request; an internationalized Gitea host: read with the token;
  - a public repository with no token; a redirect; no token in output, errors, launch command or stored state.
- [ ] 2.6 Generated-checks decision, mutants of the selection, the token and each stop, the rejected rounds' environments replayed on the built binary with dummy tokens, `task verify`, `ateam doctor --check`; evidence recorded here. The pull request body and invariant comment are rewritten to the new rule.

No task changes a gate file.

## 3. Close

- [ ] 3.1 After the approving review record, merge `main`, rebuild the spec delta from its current Requirement, and archive this change in a document-only commit.
