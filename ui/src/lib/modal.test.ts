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
		const opener = { focus: vi.fn() };
		vi.stubGlobal('document', { activeElement: opener });
		const dialog = stubDialog();
		const action = openModal(dialog as unknown as HTMLDialogElement);
		// Focus moves into the dialog before it closes; the opener captured at open must win.
		vi.stubGlobal('document', { activeElement: { focus: vi.fn() } });
		action.destroy();
		expect(dialog.close).toHaveBeenCalledOnce();
		expect(opener.focus).toHaveBeenCalledOnce();
	});

});
