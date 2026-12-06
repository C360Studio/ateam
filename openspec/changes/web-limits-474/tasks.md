# Tasks: web-limits-474

## 1. Approval

- [ ] 1.1 Owner approves the proposal. Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 D1: one helper wraps `r.Body` in `http.MaxBytesReader(w, r.Body, 1<<20)` before each JSON mutation decode in `internal/web/server.go`, and a decode returning `*http.MaxBytesError` answers 413 (premise: bare `json.NewDecoder(r.Body)` at every mutation handler). `runServe` sets `ReadTimeout` 30 s, `WriteTimeout` 90 s, `IdleTimeout` 120 s. Accept: a test posts a 1 MiB + 1 byte card body and gets 413 with state unchanged, and a 1 KiB body still succeeds; mutation dropping the wrap shows `detection`.
- [ ] 2.2 D4: `runServe` calls `net.Listen("tcp", addr)`, prints `http://<ln.Addr()>`, writes a not-loopback warning to stderr when the bound IP is not loopback, then `Serve(ln)`. Accept: a test of the print/warn helper on `127.0.0.1:0` (no warning) and `:0` (warning naming the bound address); mutation inverting the loopback check shows `detection`.
- [ ] 2.3 D2: `handleOpenSpecApprove` holds `s.mu` only around `validateRepoSelection`, `currentRepo` and `state.Load`. Accept: with a fake forge blocking in `Login`, `GET /api/state` returns while the approval waits; the existing stale-file 409 tests still pass; mutation restoring `defer s.mu.Unlock()` shows `detection`.
- [ ] 2.4 D3 (after PR #647 merges; merge `main` first): `webhookLimiter.allow` deletes keys with no hit inside the window once per window; the webhook handler records the SHA-256 of each accepted body in a 1024-entry ring with a set, and a repeat returns 200 `{"duplicate": true}` before any state refresh or card write, with `// shortcut: replay memory is the last 1024 bodies in process memory, persist it or check payload timestamps if replays beyond that are seen`. Accept: tests for the sweep (an idle key is gone after one window) and the duplicate (second identical signed body leaves the card as a different body set it); each mutation shows `detection`.
- [ ] 2.5 D5: `handlePromptGet` returns JSON-RPC error `-32602` `unknown prompt: <name>` unless `name` is one of `listPrompts()`. Accept: `../../README`, `""` and `nope` are refused; `pickup` still returns its skill; mutation removing the check shows `detection`.
- [ ] 2.6 Spec delta applied; `task verify`, `ateam doctor --check`, `ateam bench --selftest` (while present) green; evidence recorded here. Generated checks: not needed; the body cap is one boundary driven at limit and limit + 1, the replay ring's order-dependent history is driven by examples at 1024 and 1025 entries against a literal expectation, and no stated law is involved. Gate files: this change will touch none (`internal/web/`, `internal/mcpserver/`, `cmd/ateam/main.go`, `openspec/`).

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit, hand off `holding`, and arm auto-merge when the coordinator says so.
