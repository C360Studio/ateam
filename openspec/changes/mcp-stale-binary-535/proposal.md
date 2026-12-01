# Proposal: mcp-stale-binary-535
Approved-by: Coby Leuschke (2026-12-01) sha256:125f49931af8

## Track

`quick`: it adds no Requirement (it modifies the scenario *MCP server build provenance and stale binary warning in pickup* under *Two-tool MCP context budget* and adds one scenario there), touches one capability (`harness`), adds no exported surface reachable from an adopting repository (the go.mod check moves from `internal/bootstrap` to `internal/state`, both internal), and touches no gate file, boot path or durability path. The session-start hook is not edited.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **Outside the ateam checkout, MCP pickup stops comparing its build with `HEAD`** (recommended). After this, `ateam_state {"action":"pickup"}` in an adopting repository prints no `MCP server binary is stale` warning for a `go install …@vX` (module) build, nor for a `dev`, `unknown` or commit build, because none of them was built from that repository's commits. It is the same guard #150 gave the hook and doctor, and #151 gave the hook's MCP line. Version drift in an adopter is already doctor's `ateam_version` pin check (`internal/bootstrap/pin.go`). The other option, from the issue, is to compare the module tag with the `ateam_version` pin in pickup too; it duplicates doctor's check and needs the settings file read on every pickup.
- **The disk-binary comparison stays everywhere** (recommended). When a `./bin/ateam` exists and its build differs from the running server's, pickup still warns naming the disk build, in any repository, as #150 left it. The other option is to gate that comparison too, which would hide a real mismatch in the rare adopter that builds `./bin/ateam`.
- **In the ateam checkout nothing changes**, including a module build reading stale against `HEAD`. Its advice still says "restart the client", which cannot clear a module build; rewording it is not in this change (non-goal below).

## Why

#535: `PopulateMCPProvenance` (`internal/state/state.go:2365-2403`) treats the label `module` as a commit, so with no `./bin/ateam` it sets `MCPStaleTarget` to the adopter's `HEAD` on every pickup. Restarting the client cannot clear it.

## What Changes

1. `IsAteamCheckout`'s go.mod line scan moves into `internal/state` (state cannot import bootstrap); `bootstrap.IsAteamCheckout` delegates to it, so its callers are not edited.
2. `PopulateMCPProvenance` runs its `HEAD` comparison only when `root` is the ateam checkout. With #534 (PR #548) the MCP server's `root` becomes the caller's worktree; the guard reads whatever `root` it is given, so it follows that change.
3. Spec delta for the scenario above plus *MCP stale warning checks only the ateam checkout*.

## Scope & Non-Goals

- **In-bounds:** `internal/state/state.go`, `internal/state/state_test.go`, `internal/bootstrap/bootstrap.go`, this change's spec delta.
- **Non-goals:** the warning's advice text in the ateam checkout; `internal/mcpserver/` (PR #548 is editing it); the hook and doctor (#150, #151 already guard them).

## Definition of Done

- A test in a temp repo with a foreign `go.mod` and no `./bin/ateam` gets no stale target for `module`, `dev`, `unknown` and a commit label; with an ateam `go.mod` the existing cases still warn; a foreign repo with a differing `./bin/ateam` still warns. `task mutate:check` shows `detection` with the guard removed.
- `task verify`, `ateam doctor --check`, `ateam bench --selftest` green; change archived per the Close rule.
