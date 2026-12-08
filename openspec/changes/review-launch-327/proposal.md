# Proposal: review-launch-327
Approved-by:
Judged-by: codex (gpt-6-astra, medium) sha256:794f2a9119df

## Track

`design`: it adds a Requirement to `harness`. It touches one capability and no gate file (`cmd/ateam/reviewlaunch.go` and `internal/state/` only; `cmd/ateam/review.go`, `internal/review/` and `.agents/hosts/` stay unchanged), adds no exported surface beyond one pickup line and one cache field, and is off every boot and durability path.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **A review request is remembered on this machine** (D1). When an agent asks ateam to start a reviewer, ateam notes the pull request, the commit, the reviewer run it chose, the host and who asked, in the asking checkout's local cache. Nothing new is posted to GitHub or Gitea, so a request made on another machine stays invisible here.
- **Only requests ateam actually handed to a host are remembered** (D2). That is a launch ateam started, launch text it printed for the agent to follow, and a re-review sent back to a reviewer's session. A dry run, or a repository where people start reviewers by hand, records nothing.
- **ateam records the reviewer's session only when it already knows it** (D3). For a re-review sent back to a reviewer's session, that session is recorded. For a fresh launch the agent follows printed text, so ateam never learns the new pane or conversation; it records who asked instead. No host file changes, so no owner gate-file approval is needed.
- **A failed note never undoes or repeats a launch** (D4). If the cache cannot be written after the reviewer started, ateam warns and still reports success, so the agent does not start a second reviewer.
- **Pickup lists outstanding requests in one block** (D5, as the judge ruled). One line per pull request names it, the commit, the reviewer run, how long ago it was asked, from which checkout, and whether the launch was run or only printed. A request shows even when no checkout of that pull request exists here and the asking session has died. It disappears once a review record for that commit is cached or the pull request is known to be closed; not knowing about the pull request at all does not hide it.

## Why

#327 (HAAG R4, R5, finding F7): `ateam review request` (`cmd/ateam/reviewlaunch.go:159-279`) writes no state. When the requester dies, no ateam surface lists the outstanding review until its record appears, and nothing says which reviewer run was asked for.

## What Changes

1. `cmd/ateam/reviewlaunch.go`: after a launch is printed or executed, or a same-session re-review is sent, record it in the requester's `.ateam/state.json`.
2. `internal/state/`: a per-pull-request request field on `State`; pickup reads it from this cache and each local worktree's cache and prints one `Review requests:` block, dropping a request once a record at its commit is cached or its PR card is done.
3. Tests, spec delta, and the pickup wording in `docs/` where the record line is described.

## Scope & Non-Goals

- **In-bounds:** the files above and this change.
- **Non-goals:** posting anything to the forge; CI completion on an exited lease (the #273 Sessions panel); the board UI; capturing a fresh reviewer's pane or conversation id; changing host manifests or any gate file; cancelling a request.

## Definition of Done

- Tests with literal expected lines for: request recorded on printed, executed and same-session; nothing on dry-run, manual or a failed launch; a write failure warns and keeps exit 0; pickup shows the line from another worktree's cache, and for a PR with no local worktree and no cached card; hides it once a record at that sha is cached or the card is done. Each new branch shown able to fail by mutation (`detection`).
- `task verify` and `ateam doctor --check` green, hook latency still under budget; change archived per the Close rule.
