# Design: web-limits-474

Drafted by claude (opus, medium) with the design skill, on the judge ruling of 2026-12-06 on PR #654 (codex gpt-6-astra, medium). Read at `4816b3a`; webhook lines also checked on PR #647's head.

## Context

- Board JSON mutations decode the raw body with no size limit: `internal/web/server.go:365, 454, 512, 556, 594, 659, 782, 893` (`json.NewDecoder(r.Body).Decode`). A single `Decode` stops after the first value, so a body of one valid object plus padding decodes cleanly however long it is (judge's probe: 1 048 590 bytes, no error).
- Webhooks read `io.ReadAll(io.LimitReader(r.Body, 1<<20))` (`internal/web/webhook.go:109`; PR #647 line 111): an oversized body is cut at 1 MiB, then fails as a bad signature (401) or bad JSON (400), never as too large.
- `runServe` (`cmd/ateam/main.go:787-797`) sets only `ReadHeaderTimeout: 5s`, and prints `127.0.0.1` + addr when addr starts with `:` (`main.go:792-796`) while `ListenAndServe` binds every interface.
- Approve takes `s.mu` at `server.go:796-797` and holds it through `files.Login` (`:820`) to `files.Write`, under a 60 s context.
- Webhook order today: method, rate limit (`webhook.go:104`), body read, secret/signature, JSON, then `s.mu` (`:140`), `state.Refresh` (`:143`), `state.Update` of one card (`:151`). `state.Update` (`internal/state/state.go:1773`) loads, applies and saves under the file lock, so a failed save leaves no card change.
- `webhookLimiter.allow` (`webhook.go:35-51`) trims a key's slice but never deletes a key.
- `handlePromptGet` joins `name` into a path (`internal/mcpserver/server.go:517`); `listPrompts` (`:503`) is the one list of names.

## Goals / Non-Goals

Goals: a board or webhook request over 1 MiB gets 413 and changes nothing; slow clients cannot hold connections; approve never blocks the board; the limiter no longer keeps inactive client keys indefinitely across continuing traffic; a replayed signed webhook body changes nothing while it is remembered; `serve` reports its real address; prompt names are a closed set.
Non-goals: replay memory across restarts or beyond the window below (no persistent storage); payload timestamp checks; `handleSyncForge`'s lock; benchmark single-flight (#565 removes the endpoint).

## Decisions

**1. Whole-body limit (D1).**
- A (recommended): one helper reads `io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))`; a `*http.MaxBytesError` answers 413; it then decodes exactly one JSON value and answers 400 when anything but whitespace follows. Every board JSON mutation and both webhook routes use it (webhooks need the raw bytes for the HMAC, so they take the bytes, the board takes the decoded value). Cost: one helper, eight call sites, one webhook line. Forecloses streaming bodies over 1 MiB, which no caller sends.
- B: wrap with `MaxBytesReader`, `Decode`, then drain the rest. Same limit, but two reads to get right per handler and the webhook still needs its own path.
- Adopter seam: a client sending over 1 MiB, or a value followed by a second value, now gets 413 or 400 where it once succeeded. Doing nothing leaves the board's memory open to any loopback or token holder.

**2. Timeouts (D1).**
- A (recommended): configure `ReadTimeout 30s`, `WriteTimeout 90s` (above approve's 60 s forge wait) and `IdleTimeout 120s` using `net/http`. These are connection I/O deadlines, not handler execution deadlines or proof the peer consumed the response: `net/http` dispatches after headers with a streaming body, so a handler may already have started, and a body read that hits the read deadline fails inside the Decision 1 helper. That read returns without mutation and is not classified as overflow (413); it answers 400 if the connection can still carry a reply. Idle keep-alive connections expire after 120 s. No middleware pre-reads before dispatch and no watchdog stops a handler.
- B: read and idle only. A stalled reader of a response holds its connection indefinitely.
- Adopter seam: none unless a response takes over 90 s; then the client sees a closed connection.

**3. Approve lock (D2).**
- A (recommended): hold `s.mu` only for `validateRepoSelection`, `currentRepo` and `state.Load`, as `handleOpenSpec` does (`server.go:690-692`). Concurrent approvals rely on the forge write's existing SHA check (409).
- B: keep the lock, shorten the 60 s timeout. Still blocks the board for its length.
- Adopter seam: none.

**4. Replay acknowledgement (D3).** Order: method → rate limit → whole body (Decision 1) → authentication (signature, or #647's loopback unsigned rule) → JSON → `s.mu` → duplicate check → refresh and apply → record → respond. Rejected requests (405, 429, 413, 401, 403, 400) are never checked against or recorded in the memory, so an unauthenticated sender cannot evict or poison it.
- The key is SHA-256 of the body alone: the delivery-ID and event headers are not signed, so they cannot be part of identity.
- Check, apply and record happen under the one `s.mu` the handler already takes, so of two simultaneous identical deliveries exactly one applies; the other waits and gets the duplicate answer.
- A body is recorded only when its handling reaches the success response; a refresh or save failure (500) records nothing, so the forge's retry applies it.
- Memory: the last 1024 recorded bodies, oldest evicted first; a restart empties it, so an older or post-restart replay applies again (`shortcut:`). Worst effect: a card shows a stale column until the next sync.
- A (recommended): a duplicate answers 200 `{"duplicate": true}` with no refresh or write. Forges count 2xx as delivered, so a manual redelivery after success shows green and changes nothing.
- B: answer 409. Forges mark it failed and may retry; their delivery log turns red for a delivery that did land.
- C: drop replay memory; keep only the limiter sweep.
- Adopter seam: a hook sender that relies on a resent identical body re-applying will see `duplicate: true`; a changed body always applies.

**5. Limiter sweep (D3).** A (recommended): a lazy sweep: on the first `allow` call when a sweep is due (at least one window since the previous sweep), under its own mutex, remove all keys with no hit inside the current window. With no further calls, expired keys may remain until that sweep; no timer or goroutine. B: a cap on keys, which needs a second eviction rule. Seam: none.

**6. Bound address (D4).** A (recommended): `net.Listen`, print `ln.Addr()`, warn on stderr when its IP is not loopback (`net.IP.IsLoopback`). B: only fix the print. Seam: a new stderr line for non-loopback binds.

**7. Prompt names (D5).** A (recommended): membership in `listPrompts()`, else JSON-RPC `-32602`. B: path sanitising, which still allows any skill directory. Seam: none; all listed names keep working.

## Risks / Trade-offs

- Replay protection is bounded and in-process; it is not a guarantee and is not described as one.
- A board client that streams more than 1 MiB breaks; the board UI sends small objects (`ui/src/routes/+page.svelte:183-400`, `ui/src/lib/dashboard.ts:81`).
- The duplicate check runs under `s.mu`, adding one map lookup to a lock already held.

## Migration Plan

None: no file, flag or setting. Task 2.4 waits for PR #647 and merges `main` first, since both edit the webhook handler.

## Test plan for the replay history (D3)

A test-owned reference model derived from Decision 4: an ordered list of recorded bodies capped at 1024, where a delivery that succeeds and is absent is applied and appended, one present answers duplicate, and a failed one changes neither. Tests drive the handler and the model with the same history and compare every answer and the card write count:
- deterministic histories: accept → resend (duplicate); failure (make `.ateam/state.json` unwritable) → retry after repair (applied once); 1025 distinct bodies → resend the first (applied, evicted) and the 1025th (duplicate); a new `Server` on the same root → resend (applied, restart);
- a seeded random history over a small body pool with injected failures, replayed from the seed, compared step by step with the model;
- concurrency: 16 goroutines send one body; exactly one 200 without `duplicate`, the rest `duplicate: true`, one card write; run under `-race`;
- rejection: a bad-signature and an oversized copy of a body, then the signed body: applied, so rejects did not record.

## Open Questions

- OQ1 (owner ruling): duplicate answer — 200 `{"duplicate": true}` (recommended) or 409. Recommended: 200.
- OQ2 (owner ruling): memory size — 1024 bodies (recommended, about 32 KiB of hashes) or a time window. Recommended: 1024.
