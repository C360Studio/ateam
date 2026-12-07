// Svelte action for a <dialog>: showModal gives native focus containment and
// Escape. Svelte runs destroy after it has detached the node, and closing a
// detached dialog restores no focus, so focus is restored here (#465, #622).
export function openModal(node: HTMLDialogElement) {
	const opener = document.activeElement as HTMLElement | null;
	const key = opener?.dataset?.focusKey;
	node.showModal();
	return {
		destroy() {
			node.close();
			returnFocus(opener, key);
		}
	};
}

// The opener is often re-rendered while the dialog is open (a card moved to another column, the repository
// switched), so a detached opener hands focus to the first connected element sharing its data-focus-key. When the
// card is filtered out there is none, so focus goes to the board's <main>; a failed dashboard load removes <main>
// too, leaving the header's user settings button, which is always rendered.
function returnFocus(opener: HTMLElement | null, key: string | undefined) {
	if (opener?.isConnected) {
		opener.focus();
		return;
	}
	const target =
		(key ? keyed(key) : null) ?? document.querySelector<HTMLElement>('main') ?? keyed('settings');
	target?.focus();
}

function keyed(key: string): HTMLElement | null {
	for (const el of document.querySelectorAll<HTMLElement>('[data-focus-key]')) {
		if (el.dataset.focusKey === key) return el;
	}
	return null;
}
