import { test, expect } from './fixtures';

// spec: harness / Subscription usage panel on the board
test('usage panel shows each host from the real server: figures as given, reading age, unknown never 0', async ({ page }) => {
	await page.goto('/');
	await page.getByRole('tab', { name: /^Harness/ }).click();
	const panel = page.getByRole('region', { name: 'Subscription usage' });
	const host = (name: string) => panel.getByRole('listitem', { name, exact: true });

	// Antigravity from the fake agy: remaining shares, a reset time, and an unused window with none.
	const agy = host('Antigravity');
	await expect(agy).toContainText('Gemini Models · weekly');
	await expect(agy).toContainText('84% left');
	await expect(agy).toContainText('89% left');
	await expect(agy).toContainText('100% left');
	await expect(agy).toContainText('reset unknown');
	await expect(agy.locator('time[datetime="2026-12-13T11:08:50Z"]')).toHaveCount(1);
	await expect(agy).toContainText('documented');
	await expect(agy).toContainText(/read \d+[smhd] ago/);

	// Codex from the recorded log: a used share, marked observed format, aged from the event's own time.
	const codex = host('Codex');
	await expect(codex).toContainText('primary · 7d');
	await expect(codex).toContainText('100% used');
	await expect(codex).toContainText('observed format');
	await expect(codex).toContainText(/read \d+[smhd] ago/);

	for (const name of ['Claude Code', 'Gemini CLI']) {
		await expect(host(name)).toContainText('unknown');
		await expect(host(name)).not.toContainText('%');
	}
	await expect(host('Gemini CLI')).toContainText('Gemini CLI exposes no readable usage');
	await expect(panel.getByRole('listitem')).toHaveCount(4);
});
