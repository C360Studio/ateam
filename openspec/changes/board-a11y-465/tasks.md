# Tasks: board-a11y-465

## 1. Approval

- [ ] 1.1 Owner approves the proposal. Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 Contrast (premise: `.mode-btn.active` at `ui/src/routes/+page.svelte:1643-1646` and `.btn.primary` at `:1815-1818` set `background: #3b82f6; color: #fff`). Accept: both use `#2563eb`; contrast ratio stated in the PR from the WCAG formula.
- [ ] 2.2 Selected state (premise: tabs at `:621-647` mark selection with the `.active` class only; Current Ops at `:508-517` is `role="listbox"` with `role="option"` buttons and no arrow-key handler). Accept: tabs carry `aria-pressed={activeTab === …}`; rows are buttons with `aria-pressed={isSelected}` and the list has no `listbox`/`option` roles.
- [ ] 2.3 Colour-only state (premise: the dot in the status chip at `:503-505` and the row dot at `:541-543` convey dirty/clean by colour plus `title`). Accept: each carries `.sr-only` text; `.sr-only` defined once in the page styles.
- [ ] 2.4 Focus return (premise: `openModal` at `:169-172` calls `node.close()` in `destroy`, which Svelte runs after detaching the `<dialog>`, so close-by-button never restores focus; Escape closes first, while attached). Accept: `openModal` in `ui/src/lib/modal.ts` saves `document.activeElement` at open, and `destroy` closes the dialog when it is open and focuses the saved element; the three dialogs (`:1056`, `:1120`, `:1316`) use it; `ui/src/lib/modal.test.ts` with stubs proves both, citing the harness Requirement *Board state and authenticated API access*; mutation of the refocus and of `showModal`→`show` each detected.
- [ ] 2.5 Live regions (premise: `role="status"` banners at `:488`, `:1059`, `:1123`, `:1331` and the approval note at `:854` are inserted already holding their text). Accept: each `role="status"` element renders whenever its container does and only its contents are conditional.
- [ ] 2.6 Browser check in a real browser (`ateam serve`) recorded in the PR; `task verify`, `ateam doctor --check`, `ateam bench --selftest`.

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit, then arm auto-merge when the coordinator says so.
