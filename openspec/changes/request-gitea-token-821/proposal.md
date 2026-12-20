# Proposal: request-gitea-token-821
Approved-by: cglusky (2026-12-20) sha256:39c825b98727

## Track

`design`, as the judge ordered after the third rejected review. `design.md` is the outside architect's read, committed unchanged; *Where this departs from the read* below says where the code shows otherwise.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **Asking for a review reads the repository your forge list names, if you have one, committed or saved** (recommended). This is the repository sync and pickup already use. Today the request ignores the list and reads the one your git origin or Gitea address names. With no list nothing changes. You notice it in three cases. If list and origin name different Gitea repositories, the listed one is reviewed; the merge check still reads origin's, so the same number can then mean two pull requests until you make them agree. If the list names only GitHub and the checkout is on Gitea, the request stops, where a public repository works today. If the list gives a Gitea address starting with `http:`, the request stops, because it refuses unencrypted addresses. Alternative: keep reading origin's repository and compare it with the list before sending a token; that is the second rule the judge removed.
- **A request to a Gitea sends your read token, chosen in the merge check's order** (recommended), so private repositories can be reviewed. Without a token it reads anonymously, as today. Alternative: none; this is the issue.
- **When the list names only a Gitea and `ATEAM_FORGE` says GitHub, the list wins** (recommended), and the token goes to the Gitea you listed. The adoption guide says so today, and sync does it. Alternative, the architect's choice: stop with an error. Safer if you forgot the list, but only this command would do it.
- **If the settings file is invalid or the saved state cannot be opened, or you removed every forge in the board, the request stops and says why** (recommended); without a host file it can launch today. A damaged state file is different: ateam already sets it aside, says so and carries on as if nothing was saved, and the token then goes to the address your environment or origin names. Alternative: stop there too, which the judge ruled is not needed.
- **On GitHub nothing changes** (recommended): `gh` picks the repository from the checkout, even when your list names another. Alternative: make it follow the list; that changes a merge-gate file and needs your separate yes, and nothing in #821 needs it.
- **#823 lands first** (recommended). Until then a private Gitea review keeps failing as it does today, and no token is sent. Alternative: one pull request for both, with one approval, but the routing fix then waits for this one.

## Why

#821: the request reads its pull request without a token, so a private Gitea answers 404. Three review rounds on #822 found ways for the new token to reach a server you had not chosen, because the request picked the server one way and checked the choice another. One selection removes the second rule.

## What Changes

1. `internal/state`: one function returns the forge list's active repository, using the selection a refresh already makes, in memory.
2. `cmd/ateam/reviewlaunch.go`: the request reads that repository, or what detection resolves without a list, and sets the token there. #822's own checks go (`notChosen`, `parseForgeAddress`, the two refusals).
3. `docs/adoption.md`: the promise those checks made goes; the forge list's row says the request follows it.

About 35 lines of code against `main`, where #822 now adds about 90. #819's comments read takes its repository and token from the same function.

## What this needs from #823

With no list, `ATEAM_FORGE` decides over a host name; every Gitea read refuses github.com and its subdomains, compared after the conversion the transport applies to internationalized names. Neither is repeated here.

## Where this departs from the read

- **Conflicting choices:** it recommends a stop. The shared selection has none (run: GitHub explicit, a Gitea-only list, the Gitea entry is selected), so a stop would be a rule of this command alone.
- **GitHub repository:** it would bind the read to the listed one. No caller needs that today, and #819, approved, keeps `gh`'s choice.
- **Selection:** nothing needs factoring out; the existing function works in memory and leaves the state file as it was (run).
- **Not in the read:** a listed `http:` address, accepted by the settings and refused by the reader (run).

## Scope & Non-Goals

- **Non-goals:** the merge check's choice of repository; any gate file; a signal for a recovered cache; #819's cached cards; an origin of unknown kind, still taken as Gitea.

## Definition of Done

- With a different pull request head at the listed and the origin target, each kind of list reads the right one, and the other gets no request.
- #821's own list holds, with and without `--implementer`; no token in output, errors, launch command or stored state; redirects not followed.
- Mutants killed, `task verify` and `ateam doctor --check` green, change archived per the Close rule.
