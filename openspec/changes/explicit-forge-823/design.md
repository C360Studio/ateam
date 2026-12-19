# Design: explicit-forge-823

## Context

Opened in this run at `5e7c69b`. "Run" means a build whose HTTP transport records each request and sends none, a fake `gh`, and dummy tokens.

- `internal/review/forgedetect.go:44` `DetectForge`: line 49 takes Gitea when `ATEAM_FORGE=gitea`, or `GITEA_URL` is set and GitHub is not explicit, or the host contains `gitea`; only the last ignores the explicit choice. Line 56 tests GitHub second. With `ATEAM_FORGE=gitea` and no `GITEA_URL` the address is origin's host, so `https://github.com`.
- Address checks that exist: `forgeRoot` (`internal/review/forge.go:168`), `normalizeForgeConfig` (`internal/state/forge.go:111`) and `forgeAPIRoot` (`internal/bootstrap/modellive.go:410`). Two Gitea sends use none: `PostPRHandoffComment` (`internal/state/forge.go:1122`) and `BootstrapForgeLabels` (`:1252`).
- `refreshForgeConfig` (`internal/state/state.go:2945`): a committed or saved list replaces detection, `ATEAM_FORGE` included. Without one it adds the detected forge and keeps the other provider's entry, which `RefreshWithBestEffortSync` (`:2863`) reads too.
- Go's transport converts an internationalized host itself (`net/http` `canonicalAddr`, `idnaASCIIFromURL`). The converter is inside the standard library and not exported; `go.mod` has one dependency, not `golang.org/x/net`.

**Callers of `DetectForge`** (`state.DetectForge` wraps it). A is `ATEAM_FORGE=github` with a `gitea.` origin, B is `ATEAM_FORGE=gitea` with a github.com origin. Both columns were run, the last on a throwaway prototype.

| Caller | Commands | Sent today, A and B | After |
| --- | --- | --- | --- |
| `gatecmd.Forge` (`gatecmd.go:215`) | `review gate` | read token, both | A: `gh`, which refuses a Gitea origin before any request. B: exit 2, nothing sent |
| same | `review request` | a request with no token, both | as `review gate` |
| `reviewCheck` (`cmd/ateam/review.go:293`) | `review check` | read token, both | stops, both |
| `doctorModels` (`doctormodels.go:23`) | `doctor --models` | read token, both | nothing sent, both |
| `refreshLocal` (`state.go:2809`) | `state sync`, `pickup` and each command that refreshes; MCP and the board call the same code (read, not run) | read token, both | sync stops and pickup shows the cache, both |
| same | `state handoff`; commit status of `review notify` | write token; read token on the status read before its write | nothing sent to a Gitea; the failure stays a warning |
| `InitRepo` (`bootstrap.go:130`) | `init --gitea`; `--github` runs `gh` only, unchanged | write token, both | stops, both |

**Other routes that send a Gitea token to github.com**, all run: `GITEA_URL=https://github.com`; Actions with `GITHUB_SERVER_URL=https://github.com` and `ATEAM_FORGE=gitea` (`gatecmd.go:205`, no `DetectForge`); a committed and a saved list; and, with nothing explicit, `init --gitea` and `state sync --forge gitea` (`internal/state/sync.go:25`), which change the provider and keep `https://api.github.com`. The reverse, `state sync --forge github` on a Gitea, already stops.

**A remembered forge**, run in both directions: sync on one forge, then move origin and set `ATEAM_FORGE=github`; `state pickup` also sends the read token to the Gitea.

**A namesake repository**, run: `ATEAM_FORGE=github` with origin `https://git.example.test/o/a.git` makes `state handoff` comment, with the write token, on `github.com/o/a`'s pull request from a branch of the same name. D1 alone would extend that to `gitea.` hosts.

## Goals / Non-Goals

**Goals:** an explicit choice beats a host name everywhere; no Gitea token reaches github.com. **Non-goals:** as in `proposal.md`.

## Decisions

**D1. Explicit choice against the host name.** (a) *Recommended:* in `DetectForge`, GitHub explicit skips the whole Gitea branch. One condition; every caller follows. (b) An error on disagreement: changes the signature and every caller, and a listed GitHub copy would be refused as well. (c) Refuse in each command: seven copies. Adopter seam: doing nothing with the variable unset changes nothing.

**D2. Which GitHub repository, when GitHub is chosen over a `gitea` host.** (a) *Recommended:* none: the provider is GitHub with no owner or repository, which the existing checks refuse, and `gh` refuses by itself. The message must name `ATEAM_FORGE` and the committed list; today's says only that owner and repo are empty. (b) Origin's owner and name: the namesake write above. (c) Refuse for every origin not on github.com: also stops an SSH alias such as `git@github-work:o/a.git`, which needs `ATEAM_FORGE=github` and works today (run). So the plain-host case stays as it is, a limit of this change. Adopter seam: commit a `forges` entry for a GitHub copy.

**D3. What counts as github.com.** (a) *Recommended:* ask the transport. A throwaway `http.Transport` whose `DialContext` records the address and returns an error gives the host it would dial, at about 9 µs a check, with no connection and no new dependency. Then drop the port and final dots, ignore case, and refuse `github.com` and names under it. A failed conversion leaves non-ASCII bytes in that host, or no dial at all; both are refused. Run: `github。com`, `github．com`, `github｡com`, `ｇithub.com`, `%EF%BD%87ithub.com`, `ssh.github。com` and `GitHub.com.:443` all become github.com; `bücher.example.test:3000/git` becomes `xn--bcher-kva.example.test` and is still read with the token. (b) Add `golang.org/x/net/idna`: a direct call, but a dependency whose version can differ from the one in Go. (c) A list of dot characters: misses the other mappings, as review round 3 of #822 says. Adopter seam: none.

**D4. Where the refusal sits.** (a) *Recommended:* at every Gitea send. One function in `internal/review`, called by `forgeRoot`, `forgeAPIRoot` and one small wrapper of `normalizeForgeConfig` that the six Gitea sends in `internal/state` use (board, milestones, commit status, files, handoff, labels). (b) Inside `normalizeForgeConfig`: fewer edits, but the settings file is parsed with it, so a committed list naming github.com turns invalid, and an invalid file falls back to origin. Run on a first prototype: sync and handoff then sent both tokens to origin's Gitea. (c) In `DetectForge` alone: leaves Actions, the two flags and the lists open. Adopter seam: the message names `GITEA_URL`, and `ATEAM_FORGE` when it says GitHub, and no host.

**D5. The remembered forge.** (a) *Recommended:* with no list and `ATEAM_FORGE` naming a forge, `refreshForgeConfig` keeps only the detected one. With #814 merged, its cached cards go as for a forge removed from the settings. (b) Leave it to #818: checkouts #823 already misrouted keep sending the token. The owner's #814 ruling concerns an origin that moves with nothing set and is untouched. Adopter seam: to use two forges, commit both.

**D6. A list against `ATEAM_FORGE`.** (a) *Recommended:* the list wins, silently, as `docs/adoption.md:330` says and sync does (run: GitHub explicit, a Gitea-only list, the listed Gitea is read). `review gate` reads no list and follows `ATEAM_FORGE` (run). (b) Stop on disagreement, the architect's suggestion for #821: it would be new behavior for every command that refreshes.

**D7. Landing order.** (a) *Recommended:* this change, then #821, which needs D1 and D3 with `forgeRoot` refusing, and nothing else from here. On `main`, `review request` sends no token, so this merge opens nothing. (b) One pull request for both. Costs are in `proposal.md`.

## Risks / Trade-offs

- The token variables do not say which forge they are for, so with GitHub chosen `ATEAM_TOKEN_READ` goes to GitHub. That is the choice being followed.
- `scripts/gate-files.sh` takes its own path: with `ATEAM_FORGE=gitea` it sends `GITEA_TOKEN` to `GITHUB_SERVER_URL`. Only ateam's Gitea workflow sets that; left alone.
- Not bound: a listed GitHub repository in the merge check's reader (`internal/review/gate_github.go`). `review gate` takes `gh`'s choice on purpose, and #821 says it does not need it.
- Not run: a real Gitea.

## Migration Plan

None. A checkout misrouted earlier corrects itself at its next refresh with the variable set. #814 edits `internal/state/state.go` and #807 removes the board; `main` is merged before the code is written.

## Open Questions

None beyond the decisions above.
