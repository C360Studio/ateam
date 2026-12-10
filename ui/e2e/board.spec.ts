import type { Page } from '@playwright/test';
import { test, expect } from './fixtures';

const openColumns = ['Needs Decision', 'Backlog', 'In Progress', 'In Review', 'Blocked / Hold'];

// openWork selects the Work tab, where the board columns, the table and card creation live (#767).
async function openWork(page: Page) {
	await page.getByRole('tab', { name: /^Work/ }).click();
	await expect(page.getByRole('region', { name: 'Backlog', exact: true })).toBeVisible();
}

// serveState passes the real server's /api/state through edit on its way to the built board; the fixture repository
// has no forge, so a journey that needs cards, gates or handoffs adds them here.
async function serveState(page: Page, edit: (body: any) => void) {
	await page.route('**/api/state', async (route) => {
		const res = await route.fetch();
		const body = await res.json();
		edit(body);
		await route.fulfill({ response: res, json: body });
	});
}

const card = (id: string, column: string, extra: Record<string, unknown> = {}) => ({
	id,
	number: Number(id.replace(/\D/g, '')),
	type: 'issue',
	title: `card ${id}`,
	column,
	url: `https://example.invalid/issues/${id}`,
	...extra
});

// spec: openspec/specs/harness/spec.md#Requirement: Board state and authenticated API access
test('built board loads, renders every open column and responds to a click once hydrated', async ({ page }) => {
	await page.goto('/');
	await expect(page.getByRole('tab', { name: /^Needs you/ })).toHaveAttribute('aria-selected', 'true');
	await openWork(page);
	for (const name of openColumns) {
		await expect(page.getByRole('region', { name, exact: true })).toBeVisible();
	}
	// Server-rendered HTML alone would not react: only the hydrated app flips the pressed view.
	const table = page.getByRole('button', { name: 'Table View' });
	await expect(table).toHaveAttribute('aria-pressed', 'false');
	await table.click();
	await expect(table).toHaveAttribute('aria-pressed', 'true');
	await expect(page.getByRole('region', { name: 'Backlog', exact: true })).toHaveCount(0);
});

// spec: openspec/specs/harness/spec.md#Requirement: Board state and authenticated API access
test('a created card moves between columns and the move survives a reload', async ({ page }) => {
	await page.goto('/');
	await openWork(page);
	await page.getByRole('button', { name: '+ New Card' }).click();
	const dialog = page.getByRole('dialog', { name: 'New board card' });
	await dialog.getByLabel('Title').fill('E2E journey card');
	await dialog.getByRole('button', { name: 'Create Card' }).click();
	await expect(dialog).toBeHidden();

	const backlog = page.getByRole('region', { name: 'Backlog', exact: true });
	const created = backlog.getByRole('button', { name: /^Inspect card .+: E2E journey card$/ });
	await expect(created).toBeVisible();
	await created.click();
	await page.getByRole('combobox', { name: /^Move .+ to column$/ }).selectOption({ label: 'In Progress' });

	const inProgress = page.getByRole('region', { name: 'In Progress', exact: true });
	await expect(inProgress.getByRole('button', { name: /: E2E journey card$/ })).toBeVisible();
	await page.reload();
	await openWork(page);
	await expect(inProgress.getByRole('button', { name: /: E2E journey card$/ })).toBeVisible();
	await expect(backlog.getByRole('button', { name: /: E2E journey card$/ })).toHaveCount(0);
});

// spec: openspec/specs/harness/spec.md#Requirement: Board state and authenticated API access
test('a failed state load shows the server error and Reload state recovers', async ({ page }) => {
	await page.route(
		'**/api/state',
		(route) => route.fulfill({ status: 500, json: { error: 'e2e: injected state failure' } }),
		{ times: 1 }
	);
	await page.goto('/');
	const alert = page.getByRole('alert').filter({ hasText: 'e2e: injected state failure' });
	await expect(alert).toBeVisible();
	await expect(page.getByRole('tablist')).toHaveCount(0);

	await alert.getByRole('button', { name: 'Reload state' }).click();
	await expect(alert).toHaveCount(0);
	await openWork(page);
});

// spec: openspec/specs/harness/spec.md#Requirement: Board state and authenticated API access
test('the new-card dialog works from the keyboard and returns focus to its opener', async ({ page }) => {
	await page.goto('/');
	await openWork(page);
	const opener = page.getByRole('button', { name: '+ New Card' });
	await opener.focus();
	await page.keyboard.press('Enter');

	const dialog = page.getByRole('dialog', { name: 'New board card' });
	await expect(dialog).toBeVisible();
	await expect(dialog.getByLabel('Title')).toBeFocused();
	// A native modal dialog makes the page behind it inert: Tab cycles through the dialog's controls and, past the
	// last one, through the browser's own UI (activeElement is <body>), never onto the board behind it.
	const focusOutsideDialog = () =>
		dialog.evaluate((d) => document.activeElement !== document.body && !d.contains(document.activeElement));
	let returned = false;
	let leftPage = false;
	for (let i = 0; i < 20; i++) {
		await page.keyboard.press('Tab');
		expect(await focusOutsideDialog(), `focus reached the page behind the dialog after ${i + 1} Tab presses`).toBe(false);
		const inside = await dialog.evaluate((d) => d.contains(document.activeElement));
		if (!inside) leftPage = true;
		else if (leftPage) returned = true;
	}
	expect(returned, 'Tab cycled back into the dialog').toBe(true);

	await page.keyboard.press('Escape');
	await expect(dialog).toBeHidden();
	await expect(opener).toBeFocused();
});

// spec: harness / Read-only owner gates and judge rulings on the board
test('the Gates panel lists a gate and a ruling from the served state and offers no write control', async ({ page }) => {
	await serveState(page, (body) => {
		body.state.cards = [
			...(body.state.cards ?? []),
			{ ...card('GH-30', 'needs-decision', { labels: ['status:needs-decision'] }), title: 'Pick a cap' },
			{
				...card('GH-40', 'backlog'),
				title: 'ruled',
				rulings: [{ question: 'Keep the cap?', ruling: 'Yes.', url: 'https://example.invalid/issues/40#c1', at: '2026-12-08T11:00:00Z' }]
			}
		];
	});
	await page.goto('/');
	const panel = page.getByRole('region', { name: 'Gates: what waits on the owner' });
	await expect(panel.getByRole('heading', { name: 'Waiting on you (1)' })).toBeVisible();
	await expect(panel.getByRole('link', { name: '#30' })).toHaveAttribute('href', 'https://example.invalid/issues/GH-30');
	await expect(panel.getByRole('link', { name: 'ruling' })).toHaveAttribute('href', 'https://example.invalid/issues/40#c1');
	await expect(panel.getByLabel('Agent-written ruling')).toContainText('Keep the cap?');
	await expect(panel.getByRole('button')).toHaveCount(0);
	await expect(panel.getByRole('textbox')).toHaveCount(0);
});

// spec: harness / Board status bar and tabs
test('opens on Needs you, counts every card whatever the Work filter hides, and a count opens its tab', async ({ page }) => {
	await serveState(page, (body) => {
		body.state.cards = [
			...(body.state.cards ?? []),
			card('GH-30', 'needs-decision', { labels: ['status:needs-decision'] }),
			card('GH-31', 'in-progress'),
			card('GH-32', 'in-progress')
		];
	});
	await page.goto('/');
	const needsYou = page.getByRole('tab', { name: /^Needs you/ });
	await expect(needsYou).toHaveAttribute('aria-selected', 'true');
	await expect(page.getByRole('region', { name: 'Gates: what waits on the owner' }).getByRole('link', { name: '#30' })).toBeVisible();

	const bar = page.getByRole('banner');
	await expect(bar.getByRole('button', { name: '1 need you' })).toBeVisible();
	await expect(bar.getByRole('button', { name: '0 in review' })).toBeVisible();
	await expect(bar.getByRole('button', { name: '0 blocked' })).toBeVisible();
	await expect(bar).toContainText('not synced');

	await openWork(page);
	await page.getByRole('searchbox', { name: 'Filter cards' }).fill('matches no card at all');
	await expect(page.getByRole('region', { name: 'In Progress', exact: true }).getByRole('button')).toHaveCount(0);
	await page.getByRole('tab', { name: /^Needs you/ }).click();
	const inProgress = bar.getByRole('button', { name: '2 in progress' });
	await expect(inProgress).toBeVisible();
	await inProgress.click();
	const work = page.getByRole('tab', { name: /^Work/ });
	await expect(work).toHaveAttribute('aria-selected', 'true');
	await expect(work).toBeFocused();
});

// spec: harness / Board status bar and tabs
test('tabs work from the keyboard: arrows wrap, End jumps, and only the selected tab is a Tab stop', async ({ page }) => {
	await page.goto('/');
	const tab = (name: RegExp) => page.getByRole('tab', { name });
	await tab(/^Needs you/).focus();
	await page.keyboard.press('ArrowRight');
	await expect(tab(/^Work/)).toBeFocused();
	await expect(tab(/^Work/)).toHaveAttribute('aria-selected', 'true');
	await expect(page.getByRole('tabpanel', { name: /^Work/ })).toBeVisible();
	await page.keyboard.press('End');
	await expect(tab(/^Harness/)).toBeFocused();
	await expect(tab(/^Harness/)).toHaveAttribute('aria-selected', 'true');
	await page.keyboard.press('ArrowRight');
	await expect(tab(/^Needs you/)).toBeFocused();
	await expect(tab(/^Needs you/)).toHaveAttribute('aria-selected', 'true');
	await page.keyboard.press('ArrowLeft');
	await expect(tab(/^Harness/)).toBeFocused();
	await page.keyboard.press('Home');
	await expect(tab(/^Needs you/)).toBeFocused();
	await expect(page.locator('[role=tab][tabindex="0"]')).toHaveCount(1);
	await expect(page.locator('[role=tab][tabindex="-1"]')).toHaveCount(3);
});

// spec: harness / Board status bar and tabs
test('every panel the board showed is on a tab', async ({ page }) => {
	await page.goto('/');
	const panels: [RegExp, RegExp | string][] = [
		[/^Needs you/, /^Running now/],
		[/^Specs/, /^In-Flight Changes Across Worktrees/],
		[/^Specs/, /^OpenSpec In-Flight Queue/],
		[/^Specs/, /^Canonical OpenSpec Specifications/],
		[/^Harness/, /^Tokens by worktree/],
		[/^Harness/, /Tech Debt Inventory/]
	];
	for (const [tab, heading] of panels) {
		await page.getByRole('tab', { name: tab }).click();
		await expect(page.getByRole('heading', { name: heading })).toBeVisible();
	}
	await expect(page.getByRole('region', { name: 'Subscription usage' })).toBeVisible();
	await page.getByRole('tab', { name: /^Needs you/ }).click();
	await expect(page.getByRole('region', { name: 'Gates: what waits on the owner' })).toBeVisible();
});

// spec: harness / Board status bar and tabs
test('a proposal awaiting approval shows under Needs you without opening Specs', async ({ page }) => {
	await page.route('**/api/openspec', (route) =>
		route.fulfill({
			json: {
				worktree_changes: [
					{
						name: 'e2e-change',
						branch: 'claude/e2e',
						worktree: '/tmp/e2e',
						completed_tasks: 0,
						total_tasks: 3,
						caveats: [{ marker: 'OPEN-Q', line: 5, text: 'Hold: OPEN-Q proposal awaits owner approval' }],
						approval: { current: 'abcdef123456', state: 'pending' }
					}
				],
				worktree_skipped: []
			}
		})
	);
	await page.goto('/');
	const gates = page.getByRole('region', { name: 'Gates: what waits on the owner' });
	await expect(gates).toContainText('e2e-change');
	await expect(gates).toContainText('digest sha256:abcdef123456');
	await expect(page.getByRole('tab', { name: /^Specs/ })).toHaveAttribute('aria-selected', 'false');
	await expect(page.getByRole('banner').getByRole('button', { name: '1 need you' })).toBeVisible();
});

// spec: harness / Board status bar and tabs
test('session context opens in the drawer from Running now and from a card, and focus returns', async ({ page }) => {
	await serveState(page, (body) => {
		const session = body.sessions[0];
		session.handoffs = [
			{
				key: `claude@${session.branch}`,
				goal: 'e2e handoff goal text',
				addresses: '#1',
				constraints: 'none',
				done_when: 'never',
				checks_to_run: 'task verify',
				agent: 'claude',
				branch: session.branch,
				checkpoint_sha: body.state.git.head_sha,
				dirty: false,
				updated_at: new Date().toISOString()
			}
		];
		body.state.cards = [...(body.state.cards ?? []), card('GH-50', 'in-progress', { branch: session.branch })];
	});
	await page.goto('/');
	// No session context shows outside the drawer.
	await expect(page.getByRole('region', { name: 'Agent-written handoff' })).toHaveCount(0);

	const running = page.getByRole('region', { name: /^Running now/ });
	const details = running.getByRole('button', { name: /^Details for / }).first();
	await details.click();
	const drawer = page.getByRole('dialog', { name: /^Session context for / });
	await expect(drawer).toBeVisible();
	await expect(drawer.getByRole('region', { name: 'Agent-written handoff' })).toContainText('e2e handoff goal text');
	await expect(drawer.getByRole('region', { name: 'Session facts' })).toBeVisible();
	await expect(drawer.getByRole('region', { name: 'Token counts for this worktree' })).toBeVisible();
	await page.keyboard.press('Escape');
	await expect(drawer).toBeHidden();
	await expect(details).toBeFocused();

	await openWork(page);
	const opener = page.getByRole('button', { name: 'Inspect card GH-50: card GH-50' });
	await opener.click();
	const cardDrawer = page.getByRole('dialog', { name: 'Card details for GH-50' });
	await cardDrawer.getByRole('button', { name: 'Open session →' }).first().click();
	await expect(page.getByRole('dialog', { name: /^Session context for / })).toContainText('e2e handoff goal text');
	await page.getByRole('dialog', { name: /^Session context for / }).getByRole('button', { name: '✕ Close' }).click();
	await expect(page.getByRole('dialog')).toHaveCount(0);
	// The worktree action lived inside the closed card drawer, so focus goes back to the card that opened it.
	await expect(opener).toBeFocused();
});

// spec: harness / Board status bar and tabs
test('Done is collapsed in Board and Table until Show done is chosen', async ({ page }) => {
	await serveState(page, (body) => {
		body.state.cards = [...(body.state.cards ?? []), card('GH-60', 'done'), card('GH-61', 'backlog')];
	});
	await page.goto('/');
	await openWork(page);
	await expect(page.getByRole('region', { name: 'Done', exact: true })).toHaveCount(0);
	const show = page.getByRole('button', { name: /^Show done \(\d+\)$/ });
	await expect(show).toHaveText('Show done (1)');
	await page.getByRole('button', { name: 'Table View' }).click();
	await expect(page.getByRole('button', { name: 'GH-60', exact: true })).toHaveCount(0);
	await expect(page.getByRole('button', { name: 'GH-61', exact: true })).toBeVisible();
	await show.click();
	await expect(page.getByRole('button', { name: 'GH-60', exact: true })).toBeVisible();
	await page.getByRole('button', { name: 'Board View' }).click();
	await expect(page.getByRole('region', { name: 'Done', exact: true }).getByRole('button', { name: /GH-60/ })).toBeVisible();
});

// spec: harness / Board status bar and tabs
test('at 760px the columns stack, an empty column shows only its header and nothing scrolls sideways', async ({ page }) => {
	await page.setViewportSize({ width: 760, height: 900 });
	await serveState(page, (body) => {
		body.state.cards = [...(body.state.cards ?? []), card('GH-70', 'backlog')];
	});
	await page.goto('/');
	await openWork(page);
	const backlog = await page.getByRole('region', { name: 'Backlog', exact: true }).boundingBox();
	const review = page.getByRole('region', { name: 'In Review', exact: true });
	const reviewBox = await review.boundingBox();
	expect(backlog && reviewBox).toBeTruthy();
	expect(Math.round(reviewBox!.x)).toBe(Math.round(backlog!.x));
	expect(reviewBox!.y).toBeGreaterThan(backlog!.y);
	// An empty column is its header only: well under the 420px a column takes on a wide screen.
	expect(reviewBox!.height).toBeLessThan(80);
	for (const name of [/^Needs you/, /^Work/, /^Specs/, /^Harness/]) {
		await page.getByRole('tab', { name }).click();
		const wide = await page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth);
		expect(wide, `page scrolls sideways on ${name}`).toBeLessThanOrEqual(0);
	}
});
