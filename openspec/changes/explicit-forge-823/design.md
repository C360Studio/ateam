# Design: explicit-forge-823

## Context

Opened in this run at `5e7c69b`, and #822 at `bfa09a2`:

- `internal/review/forgedetect.go:44` `DetectForge`: line 49 takes Gitea when `ATEAM_FORGE=gitea`, or `GITEA_URL` is set and GitHub is not explicit, or the host contains `gitea`; only the last ignores the explicit choice. Line 56 tests GitHub second. Unchanged in substance since the first commit (`git log -S`).
- With `ATEAM_FORGE=gitea` and no `GITEA_URL` the address is origin's host, so `https://github.com`.
- Address checks that exist: `forgeRoot` (`internal/review/forge.go:168`), `normalizeForgeConfig` (`internal/state/forge.go:111`, which at `:131` already refuses a GitHub address other than `api.github.com`) and `forgeAPIRoot` (`internal/bootstrap/modellive.go:410`). Two Gitea sends use none of them: `PostPRHandoffComment` (`internal/state/forge.go:1122`) and `BootstrapForgeLabels` (`:1252`).
- `refreshForgeConfig` (`internal/state/state.go:2945`): with no chosen list it adds the detected forge to the saved ones and keeps the other provider's entry; `RefreshWithBestEffortSync` (`:2863`) then reads both.

**Callers of `DetectForge`** (`state.DetectForge` wraps it) and what changes. "Sent" is what I saw with `ATEAM_FORGE=github` and a `gitea.` origin (A), and `ATEAM_FORGE=gitea` with a github.com origin (B); dummy tokens, every request recorded by a substitute transport.

| Caller | Commands | Sent today, A and B | After |
| --- | --- | --- | --- |
| `gatecmd.Forge` (`gatecmd.go:215`) | `review gate` | read token, both | A: GitHub through `gh`, which refuses a Gitea origin before any request. B: exit 2, nothing sent |
| same | `review request` | nothing (#822 refuses) | as `review gate` |
| `reviewCheck` (`cmd/ateam/review.go:293`) | `review check` | read token, both | A: api.github.com. B: refused |
| `doctorModels` (`doctormodels.go:23`) | `doctor --models` | read token, both | A: api.github.com. B: `not checked`, with the reason |
| `refreshLocal` (`state.go:2809`) | `state sync`, `pickup` and each command that refreshes; MCP and the board alike | read token, both | A: `gh --repo github.com/<owner>/<repo>`. B: sync fails with the reason, pickup shows the cache |
| same | `state handoff`; commit status of `review notify` and sync | write token on handoff, read token on the status read before its write, both | as sync; the failure stays a warning |
| `InitRepo` (`bootstrap.go:130`) | `init --github`, `init --gitea` | `--gitea` B: write token. `--github`: `gh` only | `--gitea`: A and B refused. `--github`: unchanged |

**Routes to github.com that do not need B**, all seen sending: `GITEA_URL=https://github.com`; under Actions with `GITHUB_SERVER_URL=https://github.com` and `ATEAM_FORGE=gitea` (`gatecmd.go:205`, which does not call `DetectForge`); a committed `forges` entry; and, with nothing explicit, `init --gitea` and `state sync --forge gitea` (`internal/state/sync.go:25`), which keep `https://api.github.com` from the detected GitHub and change only the provider.

**A remembered forge**, seen: sync once as Gitea, then point origin at github.com and set `ATEAM_FORGE=github`. `state pickup` reads GitHub and also sends the read token to the Gitea; `state sync` does not.

## Goals / Non-Goals

**Goals:** an explicit choice decides everywhere; no Gitea token reaches github.com. **Non-goals:** as in `proposal.md`.

## Decisions

**D1. Explicit choice against the host name.** (a) *Recommended:* in `DetectForge`, GitHub explicit skips the whole Gitea branch. One condition; every caller follows. Cost: `ATEAM_FORGE=github` exported globally stops working by accident in a Gitea checkout, and sync there reads github.com's repository of that owner and name, which may be a stranger's; handoff would comment there only on an open pull request from a branch of the same name. (b) Return an error on disagreement: changes the signature and every caller, and forbids a GitHub mirror of a Gitea origin. (c) Refuse in each command, as #822 does: seven copies. Adopter seam: set the variable only where it is true; doing nothing with it unset changes nothing.

**D2. Gitea at github.com.** (a) *Recommended:* refuse, naming no host and what to change: `GITEA_URL`, or `ATEAM_FORGE` when it says GitHub. (b) Fall back to GitHub: contradicts the choice, and sends a token meant for Gitea to GitHub. github.com means the host itself or any name under it, in any letter case, with or without a port. Adopter seam: the message says what to set.

**D3. Where the refusal sits.** (a) *Recommended:* one small function in `internal/review`, called by the three address checks above, and the two sends that skip them call `normalizeForgeConfig` first. It covers every route in Context, whichever way Gitea was chosen. Cost: a committed list naming github.com as a Gitea now fails `doctor --check`, and as with any invalid file the other commands fall back to defaults. (b) In `DetectForge` alone, by leaving the address empty: smaller, but Actions, the two flags and the lists stay open. D1 (a) would also make `init --gitea` worse under `ATEAM_FORGE=github`: it reaches the right Gitea today and would send the write token to api.github.com. Adopter seam: none.

**D4. The remembered forge.** (a) *Recommended:* with no chosen list and `ATEAM_FORGE` naming a forge, `refreshForgeConfig` keeps only the detected one. With #814 merged, its cached cards are dropped as for a forge removed from the settings. A shell with the variable and one without will then differ in what they keep; the second adds only what origin names. (b) Leave it to #818: the checkouts #823 already misrouted keep sending the token from pickup. The owner's #814 ruling (an origin that moves keeps both) concerns detection and is untouched. Adopter seam: to use two forges, commit both.

**D5. `giteaConflict` in #822.** (a) *Recommended:* remove its first part (`ATEAM_FORGE` is github but Gitea was resolved), which D1 makes unreachable, and its second (the address is github.com), which D3 covers because `review.ReadPullBody` goes through `forgeRoot` before any read. Keep the third (a committed or saved list names only GitHub): `gatecmd.Forge` reads no list. Its tests stay; the three "github over a gitea host" cases now expect a `gh` read and still no request to Gitea. (b) Keep all three: two unreachable or doubled rules.

## Risks / Trade-offs

- The token variables do not say which forge they are for, so with GitHub chosen `ATEAM_TOKEN_READ` goes to GitHub. That is the choice being followed.
- `scripts/gate-files.sh` takes its own path: with `ATEAM_FORGE=gitea` it sends `GITEA_TOKEN` to `GITHUB_SERVER_URL`. Only ateam's Gitea workflow sets that; left alone.
- Not run: a real Gitea, a saved list naming github.com, and the MCP server and the board, which call the same functions (read, not run).

## Migration Plan

None. A checkout misrouted earlier corrects itself at its next refresh with the variable set. #814 edits `internal/state/state.go` and #807 removes the board's sync route; `main` is merged before the code is written.

## Open Questions

None beyond the decisions above.
