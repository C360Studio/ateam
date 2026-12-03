# Proposal: gate-event-head-593
Approved-by: Coby Leuschke (2026-12-03) sha256:4cf2a771a26f

## Track

`design`: it changes `scripts/gate-files.sh`, both forges' `gate-files.yml` and `merge-check.yml`, and `internal/review/`, all gate files (protocol § 4 *Gate files*), and adds a spec Requirement and an option on `ateam review gate`. It needs the owner's `gate-change-approved` before it can merge.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **D1. Both gate checks judge only the commit their run was started for** (recommended). When the forge still shows an older commit, or a newer one, than the push or label that started the check, the check reads again for about a minute and then reports "unavailable" instead of a verdict. Today it can say "no gate file" or "documents only" about a commit it never saw.
- **D2. A check started by a push that the forge has not caught up with waits and reads again** (recommended) rather than going red at once, so an ordinary push does not leave a red check you must rerun by hand.
- **D3. When you run `scripts/gate-files.sh` by hand, you pass the commit you pushed** (recommended), and the developer contract says so. Without it the script still answers, naming the commit it judged.
- **D4. The rule is written as one new spec Requirement** (recommended), so it does not collide with PR #626's edit of the merge-gate Requirement.

## Why

#593 (split from #547 item 8; widened by the owner on 2026-12-03 to the Go gate): right after a push, `gate-files.sh` reported "touches no gate file" for a PR whose new head did touch one; a rerun was correct. Both the script (`scripts/gate-files.sh:97`) and `ateam review gate` (`internal/review/gate.go:383`, `:418`) check only that the file list agrees with `changed_files` from the same read, never which head they describe, so a stale view can pass under the new head's check.

## What Changes

1. `scripts/gate-files.sh <pr> [<head-sha>]`: with a head, reread until the PR's live head equals it, else exit 2; every verdict line names the head judged.
2. `ateam review gate --head <sha>` (and `--awaiting --head`): the same rule for the probe and the merge check.
3. Both forges' `gate-files.yml` and `merge-check.yml` pass `github.event.pull_request.head.sha`.
4. The developer contract (`.agents/contracts/developer.md` and its template in `internal/bootstrap/review.go`) passes the pushed head on a hand run.
5. One ADDED Requirement in `harness`; tests for the script and the gate on both forges.

## Scope & Non-Goals

- **In-bounds:** the files above, their tests (`internal/bootstrap/gatefiles_test.go`, `internal/review/gate_test.go`, `internal/review/gatecmd`), this change.
- **Non-goals:** a file list bound to a commit by the forge (design D1 option B); the draft race (#605, PR #627); base/retarget rules (#604/#603, PR #626), which merge first.

## Definition of Done

- A fixture whose live head differs from the given head exits 2 (script, probe and merge check, both forges); `task mutate:check` dropping the comparison reports `detection`.
- `task verify`, `ateam doctor --check`, `ateam bench --selftest` green; change archived after the approving record; owner's gate approval at the live head.
