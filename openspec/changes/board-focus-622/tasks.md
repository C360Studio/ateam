# Tasks: board-focus-622

## 1. Approval

- [x] 1.1 Owner approves the proposal.

## 2. Implementation

- [x] 2.1 D1: on close, focus the connected opener; otherwise its connected keyed replacement; otherwise the board's main region with tabindex=-1 when present; if that region is absent, focus the persistent user settings button (premise: `ui/src/lib/modal.ts:5-11`). Add `data-focus-key` to the card-drawer openers and both settings openers (the persistent user button is the last fallback, found by the same `settings` key) and `tabindex="-1"` to `<main class="main-area">` in `+page.svelte`; dashboard failure keeps clearing the stale payload. Accept: cover attached opener, keyed replacement, missing replacement with main present, and missing replacement with main absent, with mutation detection.
- [x] 2.2 D2: `createApprovals.approve` returns false without publishing while `current.pending` is set, and on success focuses the element it is given (premise: `ui/src/lib/dashboard.ts:235-243`); the page passes the row's `<summary>`, captured before the await, and the button uses `aria-disabled`. Accept: Vitest asserts focus on success, none on failure or a stale generation, and no request while pending; mutations of each give `detection`.
- [x] 2.3 D3: `flashNotice` clears `errorMsg` (premise: `+page.svelte:371`). Accept: `task ui:check`, `task ui:test` and `task verify` green; evidence recorded here.

### Evidence

- Mutation (non-destructive: `cp` backup, SHA-256 matched after restore; baseline and after-run passed for each): M1 `opener?.isConnected` → `opener`, M2 keyed lookup removed, M3 `<main>` fallback removed, M4 settings fallback removed (`modal.test.ts`); M5 pending guard removed, M6 focus on failure too, M7 focus before the generation check (`dashboard.test.ts`). All seven: `detection`.
- Generated checks: not used. The ordering inputs are the approval's completion relative to a repository reset and a second click while pending; the deferred-response examples cover success, failure, completion after reset and a click while pending, which are every ordering the generation and pending guards distinguish. The focus fallback is a fixed four-step chain, each step covered with the steps before it absent.
- D3 (`flashNotice` clears `errorMsg`) is a single assignment in `+page.svelte`, which has no component test harness (a non-goal); checked by `task ui:check` only.

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit, then arm auto-merge on the coordinator's message.
