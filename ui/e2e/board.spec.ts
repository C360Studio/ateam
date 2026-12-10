import { test, expect } from './fixtures';

const columns = ['Needs Decision', 'Backlog', 'In Progress', 'In Review', 'Blocked / Hold', 'Done'];

// spec: openspec/specs/harness/spec.md#Requirement: Board state and authenticated API access
test('built board loads, renders every column and responds to a click once hydrated', async ({ page }) => {
	await page.goto('/');
	await expect(page.getByRole('heading', { name: 'Universal Agentic Harness & PM Board' })).toBeVisible();
	for (const name of columns) {
		await expect(page.getByRole('region', { name, exact: true })).toBeVisible();
	}
	// Server-rendered HTML alone would not react: only the hydrated app flips the pressed tab.
	const table = page.getByRole('button', { name: 'Table View' });
	await expect(table).toHaveAttribute('aria-pressed', 'false');
	await table.click();
	await expect(table).toHaveAttribute('aria-pressed', 'true');
	await expect(page.getByRole('region', { name: 'Backlog', exact: true })).toHaveCount(0);
});

// spec: openspec/specs/harness/spec.md#Requirement: Board state and authenticated API access
test('a created card moves between columns and the move survives a reload', async ({ page }) => {
	await page.goto('/');
	await page.getByRole('button', { name: '+ New Card' }).click();
	const dialog = page.getByRole('dialog', { name: 'New board card' });
	await dialog.getByLabel('Title').fill('E2E journey card');
	await dialog.getByRole('button', { name: 'Create Card' }).click();
	await expect(dialog).toBeHidden();

	const backlog = page.getByRole('region', { name: 'Backlog', exact: true });
	const card = backlog.getByRole('button', { name: /^Inspect card .+: E2E journey card$/ });
	await expect(card).toBeVisible();
	await card.click();
	await page.getByRole('combobox', { name: /^Move .+ to column$/ }).selectOption({ label: 'In Progress' });

	const inProgress = page.getByRole('region', { name: 'In Progress', exact: true });
	await expect(inProgress.getByRole('button', { name: /: E2E journey card$/ })).toBeVisible();
	await page.reload();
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
	await expect(page.getByRole('region', { name: 'Backlog', exact: true })).toHaveCount(0);

	await alert.getByRole('button', { name: 'Reload state' }).click();
	await expect(alert).toHaveCount(0);
	await expect(page.getByRole('region', { name: 'Backlog', exact: true })).toBeVisible();
});

// spec: openspec/specs/harness/spec.md#Requirement: Board state and authenticated API access
test('the new-card dialog works from the keyboard and returns focus to its opener', async ({ page }) => {
	await page.goto('/');
	const opener = page.getByRole('button', { name: '+ New Card' });
	await expect(page.getByRole('region', { name: 'Backlog', exact: true })).toBeVisible();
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
	// The fixture repository has no forge, so the served state gains one labelled issue and one ruling on its way
	// to the built board; everything else is the real server's answer.
	await page.route('**/api/state', async (route) => {
		const res = await route.fetch();
		const body = await res.json();
		body.state.cards = [
			...(body.state.cards ?? []),
			{ id: 'GH-30', number: 30, type: 'issue', title: 'Pick a cap', column: 'needs-decision', labels: ['status:needs-decision'], url: 'https://example.invalid/issues/30' },
			{
				id: 'GH-40',
				number: 40,
				type: 'issue',
				title: 'ruled',
				column: 'backlog',
				url: 'https://example.invalid/issues/40',
				rulings: [{ question: 'Keep the cap?', ruling: 'Yes.', url: 'https://example.invalid/issues/40#c1', at: '2026-12-08T11:00:00Z' }]
			}
		];
		await route.fulfill({ response: res, json: body });
	});
	await page.goto('/');
	const panel = page.getByRole('region', { name: 'Gates: what waits on the owner' });
	await expect(panel.getByRole('heading', { name: 'Waiting on you (1)' })).toBeVisible();
	await expect(panel.getByRole('link', { name: '#30' })).toHaveAttribute('href', 'https://example.invalid/issues/30');
	await expect(panel.getByRole('link', { name: 'ruling' })).toHaveAttribute('href', 'https://example.invalid/issues/40#c1');
	await expect(panel.getByLabel('Agent-written ruling')).toContainText('Keep the cap?');
	await expect(panel.getByRole('button')).toHaveCount(0);
	await expect(panel.getByRole('textbox')).toHaveCount(0);
});

// WCAG 2.x relative luminance and contrast ratio of two computed `rgb(r, g, b)` colours.
function contrast(fg: string, bg: string): number {
	const lum = (rgb: string) => {
		const [r, g, b] = (rgb.match(/\d+(\.\d+)?/g) ?? []).slice(0, 3).map((v) => {
			const c = Number(v) / 255;
			return c <= 0.03928 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4;
		});
		return 0.2126 * r + 0.7152 * g + 0.0722 * b;
	};
	const [hi, lo] = [lum(fg), lum(bg)].sort((a, b) => b - a);
	return (hi + 0.05) / (lo + 0.05);
}

// A ref git accepts (`git check-ref-format --branch`) with no break opportunity after its slash: wider than either
// viewport in the board's monospace font, so it widens the page unless the text holding it may wrap anywhere.
const unbrokenBranch = `claude/${'x'.repeat(160)}`;

// Pairs of overlapping boxes among an ops row's visible badges, title, branch and dots, as `row i: a / b`.
function overlappingRowParts(): string[] {
	const out: string[] = [];
	document.querySelectorAll('.ops-row').forEach((row, i) => {
		const parts = Array.from(row.querySelectorAll('.ops-row-main > *, .ops-row-meta > *'))
			.map((el) => ({ el, r: el.getBoundingClientRect() }))
			.filter(({ r }) => r.width > 1 && r.height > 1);
		for (let a = 0; a < parts.length; a++)
			for (let b = a + 1; b < parts.length; b++) {
				const [p, q] = [parts[a].r, parts[b].r];
				if (p.left < q.right - 0.5 && q.left < p.right - 0.5 && p.top < q.bottom - 0.5 && q.top < p.bottom - 0.5)
					out.push(`row ${i}: ${parts[a].el.textContent?.trim()} / ${parts[b].el.textContent?.trim()}`);
			}
	});
	return out;
}

for (const width of [760, 960, 1280]) {
	// spec: openspec/specs/harness/spec.md#Requirement: Board state and authenticated API access
	test(`at ${width}px the Gates panel is a card with readable links and the page does not scroll sideways`, async ({ page }) => {
		// A claim whose title, like a real commit subject, is wider than the window, on a branch with no break
		// opportunity, and the checkout's own branch in the Current Ops header likewise: at build 96343b6 the bare 1fr
		// tracks could not shrink below them and widened the document (#766). Assertions are soft so that a build
		// failing one still reports the others.
		await page.route('**/api/state', async (route) => {
			const res = await route.fetch();
			const body = await res.json();
			body.state.git.branch = unbrokenBranch;
			body.state.cards = [
				...(body.state.cards ?? []),
				{
					id: 'GH-31',
					number: 31,
					type: 'issue',
					title: 'review-policy: rank codex:gpt-6.2-astra in frontier, ahead of gpt-6-astra, and record why the ranking moved',
					column: 'needs-decision',
					agent: 'claude',
					branch: unbrokenBranch,
					labels: ['status:needs-decision'],
					url: 'https://example.invalid/issues/31'
				}
			];
			await route.fulfill({ response: res, json: body });
		});
		await page.setViewportSize({ width, height: 900 });
		await page.goto('/');
		const gates = page.getByRole('region', { name: 'Gates: what waits on the owner' });
		const link = gates.getByRole('link', { name: '#31' });
		await expect(link).toBeVisible();
		const claim = page.getByRole('group', { name: 'Active worktrees and agent claims' }).getByRole('button', { name: /GH-31: review-policy/ });
		await expect(claim).toBeVisible();
		await expect(page.getByText(`${unbrokenBranch}@`)).toBeVisible();

		// Same card as the Usage panel, and a link at WCAG AA (4.5:1) against the panel's own background.
		const cardStyle = (el: Element) => {
			const s = getComputedStyle(el);
			return [s.backgroundColor, s.borderTopStyle, s.borderTopWidth, s.borderTopColor, s.borderRadius, s.paddingLeft];
		};
		const usage = page.locator('section[aria-labelledby="usage-title"]');
		const gatesCard = await gates.evaluate(cardStyle);
		expect.soft(gatesCard[0], 'Gates panel background').toBe('rgb(17, 24, 39)');
		expect.soft(gatesCard, 'Gates panel card matches the Usage panel').toEqual(await usage.evaluate(cardStyle));
		const linkColor = await link.evaluate((el) => getComputedStyle(el).color);
		expect.soft(contrast(linkColor, 'rgb(17, 24, 39)'), 'Gates link contrast').toBeGreaterThanOrEqual(4.5);

		// The document is no wider than the window with the long branch in the header, and again once the claim on
		// it is selected and its context fields show it; no ops row paints one part over another.
		const docWidth = () => page.evaluate(() => document.documentElement.scrollWidth);
		expect.soft(await docWidth(), 'document width, header branch').toBeLessThanOrEqual(width);
		expect.soft(await page.evaluate(overlappingRowParts), 'overlapping ops-row parts').toEqual([]);
		await claim.click();
		await expect(page.getByText(`Board claim (needs-decision) · branch ${unbrokenBranch}`)).toBeVisible();
		expect.soft(await docWidth(), 'document width, selected claim').toBeLessThanOrEqual(width);

		// The six board columns scroll inside their own container.
		const grid = page.getByRole('region', { name: 'Backlog', exact: true }).locator('xpath=..');
		expect.soft(await grid.evaluate((el) => el.scrollWidth > el.clientWidth && getComputedStyle(el).overflowX === 'auto'), 'columns scroll in their container').toBe(true);
	});
}
