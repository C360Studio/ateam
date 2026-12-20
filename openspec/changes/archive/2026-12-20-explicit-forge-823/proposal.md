# Proposal: explicit-forge-823
Approved-by: Coby Leuschke (2026-12-20) sha256:b27cb5b79280

## Track

`design`: the fix is in `internal/review/`, a gate path. The owner approves this proposal, not a judge, and the owner later gives the gate-file yes for the pull request. Options are in `design.md`.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **When you set `ATEAM_FORGE` to GitHub or Gitea, the name of the server in your git origin no longer overrules it** (recommended). Today a server with "gitea" in its name wins over your choice of GitHub, and your token goes there. Alternative: none that keeps the setting's meaning.
- **If you choose GitHub while origin is on a server named "gitea", commands stop instead of guessing a GitHub repository** (recommended). Your choice names no repository, and one with the same owner and name on github.com may be a stranger's; a handoff could then be posted there. To use a GitHub copy, name it in the committed forge list; the merge check and review requests still take what `gh` finds. One habit ends: with `ATEAM_FORGE=github` set for every shell, a Gitea checkout works today by accident and will now stop until you unset it there. Alternative: use the same owner and name on github.com, as already happens for servers not named "gitea".
- **If you choose Gitea but its address is github.com, however it is spelled, the command sends nothing there and says what to set** (recommended). This holds however Gitea was chosen: the environment, a CI job, `ateam init --gitea`, `ateam state sync --forge gitea`, or a forge list you committed or saved. I ran each, and each sends the token to github.com today. An address whose name cannot be converted to what the network uses is refused too. Alternative: cover only the environment setting the issue names, and leave the other routes open.
- **While `ATEAM_FORGE` is set, ateam also stops reading the other forge it remembers from before** (recommended). Without this, a checkout that once synced from the wrong server goes on sending it your token from pickup. ateam then also forgets what it cached from it. Your decision on #814, that an origin which moves keeps both forges, stays when the setting is not used. Alternative: leave it to #818, and delete the local cache yourself until then.
- **A forge list you committed or saved still wins over `ATEAM_FORGE`, without a warning when they disagree** (recommended). The adoption guide says so for the committed list, sync does it for both, and #821 builds on it. Alternative: stop when they disagree, which the architect's read suggests; safer if you forgot the list, but it breaks checkouts that set both today.
- **This lands first, and #821 after it** (recommended). It costs you this approval and one gate-file yes. #821 then changes no gate file, so a judge or you can approve its proposal, and it needs no second yes. Until it lands, a review request on a private Gitea goes on failing as today, and sends no token. Alternative: both in one pull request; one approval and one gate-file yes in all, but both proposals are rewritten into one, the review is wider, and this fix waits for that one.

With `ATEAM_FORGE` unset, which forge is chosen stays exactly as it is.

## Why

#823. I ran the commands in scratch repositories with dummy tokens; every request was recorded and none was sent. With GitHub chosen and an origin on a server named "gitea", seven commands sent the token to that server: the merge check, `review check`, `review notify`, sync, pickup, handoff and `doctor --models`. With Gitea chosen and an origin on github.com, the same seven and `init --gitea` sent it to github.com. Handoff and `init` sent the write token. A throwaway prototype of this design sent none of them.

## What Changes

1. `internal/review/` (gate files): `ATEAM_FORGE` is tested before the host name, and one check refuses github.com as a Gitea address. It uses only the standard library.
2. `internal/state` and `internal/bootstrap`: the same check before anything is sent to a Gitea, and the remembered second forge.
3. `docs/adoption.md` and the spec delta.

## Scope & Non-Goals

- **Non-goals:** `ateam review request`'s token and choice of repository (#821); making it or the merge check read a listed GitHub repository, which no caller needs today; what an origin of unknown kind is taken for; an origin that moves with nothing set (#818); GitHub Enterprise.
- No code until the owner has approved this and the coordinator has said so.

## Definition of Done

- Tests cover every combination of the setting, the Gitea address and the kind of origin; those with the setting unset pass on today's code too.
- Each route in `design.md` is replayed on the built binary: no token goes to a forge that was not chosen, or to github.com as a Gitea, and an internationalized Gitea address still works.
- Mutants of each new rule are killed; `task verify` and `ateam doctor --check` green; owner's gate-file yes at the live head; change archived per the Close rule.
