# Proposal: state-gaps-623
Approved-by:

## Track

`quick`: it edits four existing `harness` Requirements and adds none, touches one capability, adds no exported surface reachable from an adopting repository, and touches no gate file, durability path or `design_paths` glob (the policy declares none). `Load` gains a warning field only: it reads nothing new and its error result is unchanged.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **D1. A pull request is always a `pr` card, whatever its labels** (recommended). Today a PR labelled `type:epic` becomes an `epic` card, so `next` and queue-check ignore its `Closes #n` claim and list it as an unplaced issue, and the webhook, `review request` and the board miss it as a PR. After: `type:epic` marks only issues. Alternative: switch each `Type == "pr"` test to `isPRCard` (4 Go sites plus the board's 5 TypeScript ones).
- **D2. A PR claims an issue named by URL or `owner/repo#n` when it is this repository's** (recommended (a)). Today only `Closes #5` counts, so a PR saying `Closes https://github.com/o/r/issues/5` leaves #5 free for `next` to hand out again. After (a): the URL and `owner/repo#n` forms count when owner and repository match the PR's own URL (case ignored); another repository's issue is not claimed. (b) count every such form whatever the repository: a cross-repository `Closes` would wrongly claim a same-numbered issue here.
- **D3. `Approved-by: sha256:<digest>` with no name is not an approval** (recommended (a)). Today it counts as approved. After (a): `spec-check` exits 1 naming `Approved-by: names no approver`, and spec-queue labels the change `approval unnamed`. (b) treat it like a missing digest: a warning, exit 0.
- **D4. The GitHub handoff comment goes to the configured repository** (no alternative). Its `gh pr list/view/comment` calls carry the same `--repo` the sync uses.
- **D5. An unreadable writer lease is shown, not hidden** (recommended (a)). Today `Load` drops the read error, so a corrupt `.ateam/writer.json` reads as no other writer. After (a): pickup prints `WARNING: writer lease unreadable: <error>`; nothing fails. (b) fail `Load`: every hook and pickup would then stop on one bad file.
- **D6. A failed `git rev-list` prints `since-review=unknown`, not `never`** (no alternative).
- **D7. `next --milestone` matches a title prefix case-insensitively**, as it already matches the whole title (recommended). Today `--milestone v0.4` finds `v0.4.17 Cleanup` but `--milestone V0.4` does not.
- **D8. The board refuses moving a GitHub or Gitea card into or out of `done`** (recommended (a)). Today such a move makes `next` read an open issue as closed (or the reverse) until the next sync. After (a): the move errors `close or reopen #n on the forge`; local cards move freely. (b) no change: the next sync corrects it.
- **D9. Three cleanups**: Gitea sync stops fetching comments for closed issues (nothing reads them); delete the uncalled `staleForgeCacheAgeFor`; drop the `--` comment marker from the shortcut scanner, since no scanned extension uses it.

## Why

#623, from the 2026-12-03 whole-repository review; every item was re-read against `main` at `d54584a`.

## What Changes

`internal/state/` (`forge.go`, `next.go`, `approval.go` and its spec-check caller, `state.go`, `wholereview.go`, `shortcut.go`) and their tests; the four Requirements in the spec delta. No UI or doc change.

## Scope & Non-Goals

- **Non-goals:** the two notions of a finished milestone (`next` against queue-check Q6): the review marks it an owner decision matching `harness/spec.md` *Shared computed next issue*, so it stays; any other `Type == "pr"` reader; `review.DetectForge` (a gate path).

## Definition of Done

- One test per D1–D9 item with an independent oracle; mutation evidence for D1, D2, D3, D5, D6, D7, D8.
- `task verify` and `ateam doctor --check` green; change archived per the Close rule.
