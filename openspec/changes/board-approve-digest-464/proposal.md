# Proposal: board-approve-digest-464
Approved-by: Coby Leuschke (2026-11-28) sha256:398b461ef273

## Track

`quick`: it modifies one existing harness Requirement (its body plus one new scenario) and adds none, touches one capability, adds no exported Go surface and no gate file or boot path. The approve endpoint gains a required request field, but its only caller is the board embedded in the same binary.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **Approve refuses when the branch on the forge differs from what the board showed.** Today the board shows a proposal read from the worktree on disk, but Approve signs whatever the forge branch holds when you click, so an unpushed local edit or a newer pushed commit gets your approval without you reading it. After this, the board sends the digest of the text it showed, and the server answers "changed" (409) and writes nothing unless the forge copy has that same digest; you then push or pull, refresh, and approve again.
- **A request without a digest is refused** (recommended): the endpoint answers 400 before calling the forge. The other option is to keep accepting it as today, which leaves any other caller (an agent on the owner's machine, under the loopback trust ruled on 2026-11-10) able to approve unread bytes.
- **Both "changed" answers tell you to push or pull, refresh, then approve.** Today the existing 409, for a push between the server's read and its write, says only "refresh and approve again", but Refresh re-reads the disk, so it cannot pick up a forge change until the worktree pulls.

## Why

#464, from the whole-repository review at `review/whole/2026-11-28-7629666`. The panel shows `row.change.proposal` (`ui/src/routes/+page.svelte:892`), read from disk (`internal/state/openspec.go:451-470`); `approveChange` sends only `{change, branch}` (`ui/src/lib/dashboard.ts:79`); the handler resolves the head at click time and digests that (`internal/web/server.go:814-841`). The archived design (spec-approve-181, D3) says the read happens "so the digest covers the bytes that were shown". Traced, not reproduced.

## What Changes

1. `approveChange` sends `digest: row.change.approval.current`, the disk digest of `proposal.md` and `design.md` the scan already computes.
2. The handler refuses a missing digest (400, before any forge call) and compares it with `state.ApprovalDigest` of the forge read (409 on a mismatch, writing nothing).
3. Both 409 texts say "push or pull, refresh, then approve again".
4. Harness spec delta: the Requirement names the digest, and a new scenario covers a mismatch.

## Scope & Non-Goals

- **In-bounds:** `internal/web/server.go`, its approve tests, `ui/src/lib/dashboard.ts`, `ui/src/routes/+page.svelte` (the call site), `ui/src/lib/dashboard.test.ts`, the spec delta.
- **Non-goals:** the panel does not show `design.md`, though the digest covers it (a follow-up issue if wanted); the loopback trust ruling; the CLI approval path.

## Definition of Done

- Go tests: a matching digest writes the commit; a mismatched digest (forge proposal differs from the shown one) is 409 with no write; a missing digest is 400 with no forge call; each shown able to fail with `task mutate:check`. Vitest: the request body carries the digest.
- `task verify`, `ateam doctor --check`, `ateam bench --selftest` green; change archived per the Close rule.
