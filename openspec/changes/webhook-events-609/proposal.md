# Proposal: webhook-events-609
Approved-by:
Judged-by: codex (gpt-6-astra, medium) sha256:4f82fd663113

## Track

`design`: D2 changes which webhook deliveries are acknowledged with 200 without updating the board. The change remains within the existing harness webhook Requirement and touches no gate files. See `design.md`.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **A webhook updates only what it carries** (D1). When an event arrives for a card the last sync already wrote, the board changes only the title, column, labels, branch, head commit, merged flag and link; the milestone, its order, the issue's dependencies, the issues a pull request claims and its review records stay as the sync left them, so `next=` stays right between syncs. The other option skips any event for an existing card, which keeps those fields but leaves the column stale until the next sync.
- **Only issue and pull request events change the board** (D2). Comments, pings, pushes and every other event, and issue or pull request actions the board has no column for (deleted, transferred, assigned and the like), are answered 200 and change nothing; a deleted issue leaves the board at the next sync. Such a delivery counts as received, so the forge does not send it again. A comment on a pull request no longer creates a stray issue card. The other option deletes the card on a delete event, one more write path for a rare event the sync already handles.
- **Unsigned webhooks are taken only from this machine** (D3). With unsigned webhooks switched on and no secret, a request must come from a loopback address, name the server by a loopback host, carry no foreign `Origin`, and not be marked cross-site by the browser; anything else is refused 403. A web page you visit can no longer write the board. The other option removes unsigned mode, which breaks local testing without a secret.
- **Board reads refuse cross-site browser requests** (D4). A read the browser marks cross-site is refused 403, as mutations already are; the board's own page is same-origin and unaffected.

## Why

#609, from the 2026-12-03 whole-repository review, all three reproduced: a pull-request webhook replaced the cached card whole and `next=` named the issue that pull request claims; a comment on PR #77 created an issue card `GH-77`; in unsigned mode a cross-site `text/plain` POST returned 200 and stored a `javascript:` link.

## What Changes

1. `internal/web/webhook.go`: read `X-GitHub-Event` / `X-Gitea-Event` and `action`; skip anything outside D2; on an existing card, copy only the webhook's fields onto it; in unsigned mode apply D3.
2. `internal/web/server.go`: `validateReadRequest` refuses `Sec-Fetch-Site: cross-site`.
3. Tests in `internal/web/server_test.go`; the `harness` webhook Requirement gains scenarios; README's webhook line names the events handled.

## Scope & Non-Goals

- **In-bounds:** the two files above, their tests, `README.md`, this change's spec delta.
- **Non-goals:** the stored `javascript:` link and how the board renders card links (#473); the signed path's checks, which already stand; `state.UpsertCard`, whose other callers (board edits) mean to replace the card.

## Definition of Done

- A test for each of the three defects with an independent expected value, each shown able to fail by `task mutate:check` (`detection`).
- `task verify`, `ateam doctor --check`, `ateam bench --selftest` green; change archived per the Close rule.
