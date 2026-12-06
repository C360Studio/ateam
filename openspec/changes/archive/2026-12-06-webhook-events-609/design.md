# Design: webhook-events-609

Drafted by the design skill in the developer run: claude, opus 5.5 (`claude-opus-5-5`), medium effort (ADR 0003's architect default is frontier/high; not routed by `.agents/review-policy.json`).

## Context

- `internal/web/server.go:108-109` routes `/api/webhooks/gitea` and `/api/webhooks/github` to `handleWebhook(forge)`, `internal/web/webhook.go:97`.
- Order in the handler today: method (`webhook.go:99`), per-IP rate limit (`:103`), body read capped at 1 MiB (`:108`), secret or unsigned switch (`:114-133`), JSON decode (`:135`), `state.Refresh` under `s.mu` (`:143`), then `state.Update` around `UpsertCard` (`:151-163`), then 200 with `card`, `merge_allowed`, `active_holds`, `hold_scan_error` (`:166-174`). Refresh or Update errors answer 500 (`:145`, `:160`).
- Unsigned mode checks only the switch (`webhook.go:117-121`); no peer, host, origin or `Sec-Fetch-Site` check.
- `webhookEventPayload` (`webhook.go:68`) decodes `action`, `issue`, `pull_request`; no event header is read anywhere in the file, and `action` is never read after decode.
- `cardFromWebhook` (`webhook.go:177`) prefers `pull_request`, else any `issue` object with a number becomes an issue card (`:213-240`), so an `issue_comment` on a pull request yields `GH-<n>` beside `GH-PR-<n>`.
- `state.Update` (`internal/state/state.go:1773`) loads, runs `fn`, and saves under `WithLock`; an `fn` error saves nothing.
- `UpsertCard` (`state.go:1804`) replaces a matching card whole (`st.Cards[i] = card`, `:1836-1841`). Its other caller, `server.go:526` (board card edit), means to replace; it stays as is.
- `BoardCard` (`state.go:578-614`): sync-owned fields `Milestone`, `MilestoneDescription`, `DependsOn`, `Claims`, `CommentsUnread`, `HoldReason`, `Decision`, `Review`, `Rejections`, `RoundsContinue`, `Agent`, `Spec`.
- Existing helpers to reuse: `isLoopbackRequest` (`server.go:215`), `loopbackAddressed` (`server.go:161`), the `Sec-Fetch-Site` check in `validateMutationRequest` (`server.go:196`). `validateReadRequest` (`server.go:183-189`) has no cross-site check.

## Goals / Non-Goals

- Goals: a webhook keeps sync-owned fields; only issue and pull request events with a board meaning write; unsigned mode accepts only local, non-cross-site requests; reads refuse cross-site.
- Non-goals: link sanitising and rendering (#473); signed-path checks; retries, queues, new persistence or configuration; `UpsertCard` semantics for board edits.

## Decisions

**D1. Patching an existing card (recommended: a).**
(a) Inside the existing `state.Update` closure, look up the card by ID in the freshly loaded state; if found, copy only the webhook-owned fields (`Title`, `Column`, `Labels`, `Branch`, `URL`, `Forge`, and for PRs `Merged`, `HeadSHA`) onto it and pass that to `UpsertCard`; if absent, upsert the webhook card as today. Cost: one small function in `webhook.go`. Blast radius: webhook only; the read-modify-write is under the same lock, so no lost update against a concurrent sync. Forecloses nothing.
(b) Skip any event whose card exists. Cost: smaller, but columns stay stale until the next sync, which is what the webhook exists to avoid.
(c) Add a field-mask patch to `state`. Cost: new exported surface for one caller; rejected by the ladder.
Adopter seam: none; the HTTP contract is unchanged for supported events. Doing nothing leaves `next=` wrong between syncs.

**D2. Event/action acceptance boundary and skipped deliveries (recommended: a).**
(a) Read `X-GitHub-Event`, else `X-Gitea-Event`. Accept only `issues` and `pull_request`. Accept actions: GitHub `opened`, `edited`, `closed`, `reopened`, `labeled`, `unlabeled`, `synchronize`, `ready_for_review`, `converted_to_draft`; Gitea `opened`, `edited`, `closed`, `reopened`, `label_updated`, `label_cleared`, `synchronized`. Skip an `issues` payload whose `issue` carries `pull_request`. Spellings are confirmed against each forge's webhook documentation in task 2.2 before the list is fixed. A skipped delivery passes every authentication check first, then answers 200 with `card: null` plus the same hold fields, and writes nothing. A missing event header is skipped the same way.
(b) Answer skipped deliveries 202 or 204. Cost: forges treat any 2xx as delivered, so it buys nothing and changes the body shape callers read.
(c) Deny-list (`deleted`, `transferred`, comments). Cost: any new forge action writes by default; fails open.
Ack consequence: a delivery acknowledged 200 and skipped is not redelivered; the next `ateam state sync` reconciles the card (a deleted issue leaves the board then). Adopter seam: an adopter whose hook sends only unsupported events sees no board change, as the README line will say. Doing nothing keeps stray `GH-<n>` cards and recreated deleted cards.

**D3. Unsigned mode boundary (recommended: a).**
(a) After the switch passes and before reading the body into state, require `isLoopbackRequest(r.RemoteAddr)`, `loopbackAddressed(r)`, and `Sec-Fetch-Site` not `cross-site`; otherwise 403. The peer check stops LAN callers; the addressed check stops DNS rebinding; the header check stops a cross-site browser POST to `127.0.0.1`. Cost: three calls to existing helpers.
(b) Remove unsigned mode. Cost: breaks local testing without a secret; larger change than #609 asks.
Adopter seam: anyone posting unsigned webhooks from another host must set `ATEAM_WEBHOOK_SECRET`; doing nothing leaves any visited page able to write the board.

**D4. Cross-site reads (recommended: a).**
(a) Copy the `Sec-Fetch-Site: cross-site` check into `validateReadRequest`, before token authorisation, answering 403. (b) Leave reads open to cross-site fetches with a token-less loopback server. The board's own page is `same-origin`; non-browser clients send no such header.

## Preserved behaviour

Method, rate limit, body cap, signature verification, 401 messages, JSON-decode 400, Refresh/Update 500s, an `UpsertCard` empty-title error (500, nothing saved), and the response fields are unchanged. The event filter runs after authentication and decode, so an unauthenticated request never learns which events are handled.

## Risks / Trade-offs

- An action spelling missed in the allow-list leaves that update to the next sync: stale, never wrong. Mitigated by task 2.2's confirmation and tests on each forge's spellings.
- Patching keeps a sync field that the event made stale (e.g. `Claims` after a PR body edit) until the next sync; that is the sync's field and is no worse than today's zeroing.

## Migration Plan

None: no stored format or configuration changes. Unsigned remote senders must switch to a secret (D3).

## Open Questions

None needing an owner ruling beyond D1-D4's recommended options; action spellings are verification, not a ruling.
