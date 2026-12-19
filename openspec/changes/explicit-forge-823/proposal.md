# Proposal: explicit-forge-823
Approved-by:

## Track

`design`: the fix is in `internal/review/`, a gate path. The owner approves this proposal, not a judge, and the owner later gives the gate-file yes for the pull request. Options are in `design.md`.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **When you set `ATEAM_FORGE` to GitHub or Gitea, every command uses that one, whatever the server in your git origin is called** (recommended). Today a server with "gitea" in its name wins over your choice of GitHub, and your token goes there. This changes one habit that works by accident: if `ATEAM_FORGE=github` is set in your shell for everything, commands in a Gitea checkout stop reading Gitea and look for a repository of the same owner and name on github.com. Unset it there. Alternative: stop with an error when the two disagree; safer for that habit, but then setting it does not decide, and a GitHub copy of a Gitea repository could not be used.
- **If you choose Gitea but the only address ateam can find is github.com, the command stops, sends nothing and tells you to name your Gitea server** (recommended). Today it sends your Gitea token to github.com. Alternative: quietly use GitHub instead; that overrides your choice.
- **That stop holds however Gitea was chosen** (recommended): the environment, a CI job, `ateam init --gitea`, `ateam state sync --forge gitea`, or a forge list you committed or saved. I ran each except the saved list, and each sends the token to github.com today. A committed list naming github.com as a Gitea becomes an error in that file; it never worked. `ateam init --gitea` with `ATEAM_FORGE=github` set also stops, because the two disagree; today it reaches a Gitea origin. Alternative: cover only the environment setting the issue names; a smaller change that leaves the other routes open.
- **While `ATEAM_FORGE` is set, ateam also stops reading the other forge it remembers from before** (recommended). Without this the fix is incomplete: a checkout that has already synced from the wrong server remembers it, and pickup goes on sending it your token. ateam then also forgets the issues and pull requests it cached from it. A forge list you committed or saved still wins over the setting, as today. Your decision on #814, that an origin which moves keeps both forges, stays as it is when the setting is not used. Alternative: leave this to #818; until then you would have to delete the local cache yourself.
- **The separate check that #822 adds to review requests loses two of its three parts** (recommended), because the shared fix covers them. The third stays: it stops a request when your forge list names only GitHub, and the shared fix does not read that list. Alternative: keep all three; harmless, but the same rule is then written twice.

With `ATEAM_FORGE` unset, the choice of forge stays exactly as it is.

## Why

#823. I ran the commands in scratch repositories with dummy tokens; every request was recorded and none was sent. With GitHub chosen and an origin on a server named "gitea", seven commands sent the token to that server: the merge check, `review check`, `review notify`, sync, pickup, handoff and `doctor --models`. With Gitea chosen and an origin on github.com, the same seven and `init --gitea` sent it to github.com. Handoff, `review notify` and `init` can send the write token. `review request` sends nothing once #822 lands. The tables are in `design.md`.

## What Changes

1. `internal/review/` (gate files): `ATEAM_FORGE` is tested before the host name, and one check refuses github.com as a Gitea address.
2. `internal/state` and `internal/bootstrap`: the same check where they accept an address; the remembered second forge.
3. `cmd/ateam/reviewlaunch.go`: the two parts of #822's check go.
4. `docs/adoption.md` and the spec delta.

## Scope & Non-Goals

- **Non-goals:** what an origin of unknown kind is taken for (Gitea, as today); an origin that moves with nothing explicit set (#818); making the merge check read the forge list; GitHub Enterprise; a value of `ATEAM_FORGE` other than the two names.
- No code until #822 has merged, the owner has approved this and the coordinator has said so.

## Definition of Done

- Tests cover every combination of the setting, the Gitea address and the kind of origin; those with the setting unset pass on today's code too.
- Each route in `design.md`'s table is replayed on the built binary, and no request carries a token to a forge that was not chosen, or to github.com as a Gitea.
- Mutants of each new rule are killed; `task verify` and `ateam doctor --check` green; owner's gate-file yes at the live head; change archived per the Close rule.
