import { test, expect } from './fixtures';

// spec: openspec/specs/model-review/spec.md#Requirement: Read-only dashboard model routing
test('Model routing shows a tiers-only policy as the live gate, with routes optional', async ({ page }) => {
	await page.goto('/');
	await page.getByRole('tab', { name: /^Harness/ }).click();
	const panel = page.getByRole('region', { name: 'Model routing' });
	await expect(panel.getByRole('status')).toHaveText('Live gate');
	await expect(panel).toContainText('Routes are optional. This policy configures none.');
	await expect(panel).toContainText('claude:opus');
	await expect(panel).toContainText('gemini:gemini-3.8-flash');
	// e2e/repo's policy sets cross_provider and omits hold_my_beer and review_launch: effective values.
	await expect(panel.locator('dl div', { hasText: 'Cross-provider review' }).locator('dd')).toHaveText('On');
	await expect(panel.locator('dl div', { hasText: 'Hold-my-beer' }).locator('dd')).toHaveText('Off');
	await expect(panel.locator('dl div', { hasText: 'Review launch' }).locator('dd')).toHaveText('manual');
	await expect(panel).not.toContainText('Not configured');
	await expect(panel).not.toContainText('Developer');
});
