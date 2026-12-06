# Proposal: web-limits-474
Approved-by:
Judged-by: codex (gpt-6-astra, medium) sha256:c07a48afd9e0

## Track

`design`: D3 changes webhook acknowledgement behaviour (a remembered body is answered as delivered without being applied), an explicit design trigger. `design.md` covers authentication before duplicate detection, the atomic check, apply and record, success versus failed attempts, and eviction and restart. It adds scenarios to three existing `harness` Requirements and no new one.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **D1. Any board write or forge webhook larger than 1 MiB is refused as too large before anything changes, and slow connections are closed** (recommended). The whole body is read and checked first, so a small valid request padded past the limit is refused too, and a body holding more than one value is rejected. Connections get time limits: 30 seconds to send a request, 90 to write a reply, 120 idle. A request whose body stops arriving may already be in the board's hands; its read then fails and nothing changes, and that is not a too-large answer. These limits cut stalled connections, they do not stop work already running or prove the other side read the reply. The other option closes slow senders and idle connections but never a slow reader.
- **D2. Approving a proposal from the board no longer freezes the board while it waits on the forge** (recommended). Two approvals racing on one change are still refused by the forge's own conflict check. The other option keeps the freeze with a shorter wait.
- **D3. A webhook the board has already applied is answered as delivered and changes nothing** (recommended). Identity is the signed body, never the forge's unsigned delivery number. Only requests that pass authentication are checked or remembered; a delivery is remembered only once it has been applied, so a failed one is applied when the forge retries, and of two identical deliveries at once exactly one applies. The board remembers its last 1024 deliveries until it restarts; older or post-restart replays still apply, at worst showing a stale card until the next sync. The rate limiter also forgets clients that went quiet. This lands after PR #647. The other options answer a repeat with a failure status, which forges show as a failed delivery, or drop replay memory and keep only the limiter cleanup.
- **D4. `ateam serve` prints the address it actually listens on and warns when other machines can reach it** (recommended). The other option fixes the printed address without the warning.
- **D5. The MCP server serves only the prompts it lists** (recommended). Any other name is refused before a file is read. The other option cleans the name as a path, which still exposes every skill folder.

## Why

#474, from the 2026-11-28 whole-repository review (`review/whole/2026-11-28-7629666`), class non-blocking. Read at `4816b3a`: JSON mutations use bare `json.NewDecoder(r.Body)` (`internal/web/server.go`); `cmd/ateam/main.go` `runServe` sets only `ReadHeaderTimeout` and rewrites `:port` to `127.0.0.1:port` for printing; `handleOpenSpecApprove` holds `s.mu` from repository check to forge write; `webhookLimiter.hits` never deletes a key; `handlePromptGet` (`internal/mcpserver/server.go`) joins `name` into `.agents/skills/<name>/SKILL.md`.

## What Changes

1. One helper reads the whole body through a 1 MiB `http.MaxBytesReader` (413 on overflow) before any mutation, used by every board JSON mutation and both webhook routes; board callers then accept exactly one JSON value. `Read`/`Write`/`IdleTimeout` on the `http.Server`.
2. `runServe` listens with `net.Listen`, prints `ln.Addr()`, warns when its IP is not loopback.
3. Approve takes `s.mu` only to check the repository selection and load state.
4. Limiter sweeps idle keys once per window; under the handler's existing lock, webhook checks, applies and then records the SHA-256 of each successfully handled body, last 1024 kept.
5. `prompts/get` looks the name up in `listPrompts()` first.

## Scope & Non-Goals

- **In-bounds:** `internal/web/server.go`, `internal/web/webhook.go`, `cmd/ateam/main.go` `runServe`, `internal/mcpserver/server.go` `handlePromptGet`, their tests, this change's spec delta.
- **Non-goals:** the issue's benchmark single-flight item (#565 / PR #646 deletes `GET /api/benchmarks`, per the 2026-12-02 note on #474); `handleSyncForge`'s lock (it writes the state cache under it); persisting replay memory across restarts; payload timestamp checks.

## Definition of Done

- A test per item (413 on an oversized and on a padded body, board and webhook; timeouts set; bound-address print and warning; a board read served while an approval blocks; idle-key sweep; D3 histories against a reference model per `design.md`; unknown prompt name), each shown able to fail by `task mutate:check` (`detection`).
- `task verify`, `ateam doctor --check`, `ateam bench --selftest` (while it exists) green; change archived per the Close rule.
