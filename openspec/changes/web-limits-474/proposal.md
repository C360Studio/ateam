# Proposal: web-limits-474
Approved-by:

## Track

`quick`: it adds scenarios to three existing `harness` Requirements (*Constant-time forge webhook verification and rate limiting*, *Approve an OpenSpec change from the board*, *Two-tool MCP context budget*), adds no Requirement, touches one capability, adds no command, flag, file or setting, and touches no hook or session boot path, durability or ack behaviour, gate file or `design_paths` glob (the policy sets none).

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **D1. Board request bodies are capped at 1 MiB and connections time out** (recommended). A larger JSON body to any board write gets 413; a request not read in 30 s, a response not written in 90 s (approve may wait 60 s on the forge) and an idle connection after 120 s are closed. The other option sets only the read and idle timeouts and no write timeout, so a slow forge never cuts a response but a stalled reader holds a connection forever.
- **D2. Approve releases the board lock before it calls the forge** (recommended). Today one approval freezes every other board request for up to 60 s. Two approvals racing on one change are still safe: the forge write already refuses with 409 when a file it read has changed.
- **D3. A replayed webhook is ignored by its body, not its delivery ID** (recommended). The delivery-ID header is not covered by the signature, so an attacker can change it; a byte-identical signed body among the last 1024 accepted ones returns `duplicate: true` and changes nothing. Older replays and replays after a restart still apply, marked as a `shortcut:` (their worst effect is a stale card until the next sync). The limiter also drops clients idle longer than its window. This lands after #647 (PR #647), which rewrites the same handler. The other option drops replay protection and does only the limiter cleanup.
- **D4. `ateam serve` prints the address it actually bound and warns when it is not loopback** (recommended). `--addr :8420` today binds every interface but prints `127.0.0.1:8420`.
- **D5. MCP `prompts/get` accepts only names `prompts/list` returns** (recommended). Today the name is joined into a file path unchecked.

## Why

#474, from the 2026-11-28 whole-repository review (`review/whole/2026-11-28-7629666`), class non-blocking. Read at `4816b3a`: JSON mutations use bare `json.NewDecoder(r.Body)` (`internal/web/server.go`); `cmd/ateam/main.go` `runServe` sets only `ReadHeaderTimeout` and rewrites `:port` to `127.0.0.1:port` for printing; `handleOpenSpecApprove` holds `s.mu` from repository check to forge write; `webhookLimiter.hits` never deletes a key; `handlePromptGet` (`internal/mcpserver/server.go`) joins `name` into `.agents/skills/<name>/SKILL.md`.

## What Changes

1. A shared 1 MiB `http.MaxBytesReader` on every JSON mutation decode, 413 on overflow; `Read`/`Write`/`IdleTimeout` on the `http.Server`.
2. `runServe` listens with `net.Listen`, prints `ln.Addr()`, warns when its IP is not loopback.
3. Approve takes `s.mu` only to check the repository selection and load state.
4. Limiter sweeps idle keys once per window; webhook remembers the SHA-256 of the last 1024 accepted bodies.
5. `prompts/get` looks the name up in `listPrompts()` first.

## Scope & Non-Goals

- **In-bounds:** `internal/web/server.go`, `internal/web/webhook.go`, `cmd/ateam/main.go` `runServe`, `internal/mcpserver/server.go` `handlePromptGet`, their tests, this change's spec delta.
- **Non-goals:** the issue's benchmark single-flight item (#565 / PR #646 deletes `GET /api/benchmarks`, per the 2026-12-02 note on #474); `handleSyncForge`'s lock (it writes the state cache under it); persisting replay memory across restarts; payload timestamp checks.

## Definition of Done

- A test per item (413 on an oversized body; bound-address print and warning; a board read served while an approval blocks on a fake forge; idle-key sweep and duplicate body; unknown prompt name), each shown able to fail by `task mutate:check` (`detection`).
- `task verify`, `ateam doctor --check`, `ateam bench --selftest` (while it exists) green; change archived per the Close rule.
