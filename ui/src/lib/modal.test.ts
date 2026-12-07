import { afterEach, describe, expect, it, vi } from 'vitest';
import { openModal } from './modal';

function stubDialog() {
	const dialog = {
		open: false,
		showModal: vi.fn(() => (dialog.open = true)),
		show: vi.fn(() => (dialog.open = true)),
		close: vi.fn(() => (dialog.open = false))
	};
	return dialog;
}

afterEach(() => vi.unstubAllGlobals());

function el(focusKey: string) {
	return { focus: vi.fn(), dataset: { focusKey } };
}

// The page as the action sees it at destroy: the [data-focus-key] elements in document order, and <main> or null.
function stubPage(page: { focusable: ReturnType<typeof el>[]; main: { focus: () => void } | null }) {
	vi.stubGlobal('document', {
		activeElement: null,
		querySelectorAll: (sel: string) => (sel === '[data-focus-key]' ? page.focusable : []),
		querySelector: (sel: string) => (sel === 'main' ? page.main : null)
	});
}

describe('openModal', () => {
	// spec: openspec/specs/harness/spec.md#Requirement: Board state and authenticated API access
	it('opens as a modal, so the browser contains focus and closes on Escape', () => {
		vi.stubGlobal('document', { activeElement: null });
		const dialog = stubDialog();
		openModal(dialog as unknown as HTMLDialogElement);
		expect(dialog.showModal).toHaveBeenCalledOnce();
		expect(dialog.show).not.toHaveBeenCalled();
	});

	// spec: openspec/specs/harness/spec.md#Requirement: Board state and authenticated API access
	it('refocuses the element that opened it when it is destroyed', () => {
		const opener = { focus: vi.fn(), isConnected: true, dataset: { focusKey: 'card:GH-1' } };
		vi.stubGlobal('document', { activeElement: opener });
		const dialog = stubDialog();
		const action = openModal(dialog as unknown as HTMLDialogElement);
		// Focus moves into the dialog before it closes; the opener captured at open must win.
		const replacement = el('card:GH-1');
		const main = { focus: vi.fn() };
		stubPage({ focusable: [replacement], main });
		action.destroy();
		expect(dialog.close).toHaveBeenCalledOnce();
		expect(opener.focus).toHaveBeenCalledOnce();
		expect(replacement.focus).not.toHaveBeenCalled();
		expect(main.focus).not.toHaveBeenCalled();
	});

	// spec: openspec/specs/harness/spec.md#Requirement: Board state and authenticated API access
	it('focuses the keyed replacement when the opener was re-rendered (a card moved column)', () => {
		const opener = { focus: vi.fn(), isConnected: true, dataset: { focusKey: 'card:GH-1' } };
		vi.stubGlobal('document', { activeElement: opener });
		const action = openModal(stubDialog() as unknown as HTMLDialogElement);
		opener.isConnected = false;
		const other = el('card:GH-2');
		const replacement = el('card:GH-1');
		const main = { focus: vi.fn() };
		stubPage({ focusable: [el('settings'), other, replacement], main });
		action.destroy();
		expect(opener.focus).not.toHaveBeenCalled();
		expect(other.focus).not.toHaveBeenCalled();
		expect(replacement.focus).toHaveBeenCalledOnce();
		expect(main.focus).not.toHaveBeenCalled();
	});

	// spec: openspec/specs/harness/spec.md#Requirement: Board state and authenticated API access
	it('focuses <main> when the card has no rendered replacement (filtered out after reassignment)', () => {
		const opener = { focus: vi.fn(), isConnected: true, dataset: { focusKey: 'card:GH-1' } };
		vi.stubGlobal('document', { activeElement: opener });
		const action = openModal(stubDialog() as unknown as HTMLDialogElement);
		opener.isConnected = false;
		const settings = el('settings');
		const main = { focus: vi.fn() };
		stubPage({ focusable: [settings, el('card:GH-2')], main });
		action.destroy();
		expect(opener.focus).not.toHaveBeenCalled();
		expect(main.focus).toHaveBeenCalledOnce();
		expect(settings.focus).not.toHaveBeenCalled();
	});

	// spec: openspec/specs/harness/spec.md#Requirement: Board state and authenticated API access
	it('focuses the user settings button when a failed load removed <main> as well', () => {
		const opener = { focus: vi.fn(), isConnected: true, dataset: { focusKey: 'card:GH-1' } };
		vi.stubGlobal('document', { activeElement: opener });
		const action = openModal(stubDialog() as unknown as HTMLDialogElement);
		opener.isConnected = false;
		const settings = el('settings');
		stubPage({ focusable: [settings], main: null });
		action.destroy();
		expect(opener.focus).not.toHaveBeenCalled();
		expect(settings.focus).toHaveBeenCalledOnce();
	});

});
