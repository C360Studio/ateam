// Svelte action for a <dialog>: showModal gives native focus containment and
// Escape. Svelte runs destroy after it has detached the node, and closing a
// detached dialog restores no focus, so the opener is refocused here.
export function openModal(node: HTMLDialogElement) {
	const opener = document.activeElement as HTMLElement | null;
	node.showModal();
	return {
		destroy() {
			node.close();
			opener?.focus();
		}
	};
}
