import { describe, expect, it } from 'vitest';
import { render } from 'svelte/server';
import UsagePanel from './UsagePanel.svelte';
import {
	createUsageLoader,
	hostRows,
	startUsageRefresh,
	windowFigure,
	windowLabel,
	windowReset,
	type HostRow,
	type RefreshEnv,
	type UsageReport,
	type UsageState
} from './usage';

const now = Date.parse('2026-12-08T12:00:00Z');

// A report in the shape internal/usage writes: two ok hosts, two unknown, one ok window with no reset.
const report: UsageReport = {
	hosts: [
		{ host: 'claude', status: 'unknown', source: 'Claude Code status line', reason: 'no authorized source yet (#743)' },
		{
			host: 'codex',
			status: 'ok',
			source: 'Codex rollout token_count events',
			stability: 'observed format',
			read_at: '2026-12-08T11:57:00Z',
			plan_type: 'pro',
			windows: [
				{ window: 'primary', window_minutes: 300, used_percent: 120, resets_at: '2026-12-08T15:00:00Z' },
				{ window_minutes: 10080, used_percent: 0, resets_at: '2026-12-12T00:00:00Z' }
			]
		},
		{
			host: 'antigravity',
			status: 'ok',
			source: 'agy usage --json',
			stability: 'documented',
			read_at: '2026-12-08T11:59:15Z',
			windows: [
				{ group: 'Gemini Models', window: 'weekly', remaining_fraction: 0.62, resets_at: '2026-12-13T11:08:50Z' },
				{ group: 'Claude and GPT models', window: '5h', remaining_fraction: 1 }
			]
		},
		{ host: 'gemini', status: 'unknown', source: 'Gemini CLI', reason: 'Gemini CLI exposes no readable usage' }
	]
};

function row(rows: HostRow[], key: string): HostRow {
	const r = rows.find((x) => x.key === key);
	if (!r) throw new Error(`no row for ${key}`);
	return r;
}

describe('usage formatting', () => {
	// spec: harness / Subscription usage panel on the board
	it('shows each figure the way its host gave it, real zero and over-limit kept', () => {
		expect(windowFigure({ remaining_fraction: 0.62 }).figure).toBe('62% left');
		expect(windowFigure({ remaining_fraction: 0.62 }).exact).toBe('remaining fraction 0.62');
		expect(windowFigure({ used_percent: 38 }).figure).toBe('38% used');
		expect(windowFigure({ used_percent: 120 }).figure).toBe('120% used');
		expect(windowFigure({ used_percent: 0 }).figure).toBe('0% used');
		expect(windowFigure({ remaining_fraction: 0 }).figure).toBe('0% left');
	});

	// spec: harness / Subscription usage panel on the board
	it('shows unknown for a window with no figure and reset unknown with no reset time', () => {
		expect(windowFigure({ window: '5h' })).toEqual({ figure: 'unknown' });
		expect(windowReset({})).toEqual({ reset: 'reset unknown' });
		expect(windowReset({ resets_at: 'not a time' })).toEqual({ reset: 'reset unknown' });
		const r = windowReset({ resets_at: '2026-12-13T11:08:50Z' });
		expect(r.resetAt).toBe('2026-12-13T11:08:50Z');
		expect(r.reset).toMatch(/^resets .*2026/);
	});

	// spec: harness / Subscription usage panel on the board
	it('labels windows by group and host name, adding the length when given', () => {
		expect(windowLabel({ window_minutes: 300 })).toBe('5h');
		expect(windowLabel({ window_minutes: 10080 })).toBe('7d');
		expect(windowLabel({ window_minutes: 45 })).toBe('45 min');
		expect(windowLabel({ group: 'Gemini Models', window: 'weekly' })).toBe('Gemini Models · weekly');
		expect(windowLabel({ window: 'five_hour' })).toBe('five_hour');
		expect(windowLabel({ window: 'primary', window_minutes: 10080 })).toBe('primary · 7d');
		expect(windowLabel({})).toBe('window');
	});
});

describe('usage host rows', () => {
	// spec: harness / Subscription usage panel on the board
	it('lists every host with source, stability, age and windows, and unknown hosts with their reason', () => {
		const rows = hostRows({ report }, now);
		expect(rows.map((r) => r.name)).toEqual(['Claude Code', 'Codex', 'Antigravity', 'Gemini CLI']);

		const codex = row(rows, 'codex');
		expect(codex.known).toBe(true);
		expect(codex.stability).toBe('observed format');
		expect(codex.source).toBe('Codex rollout token_count events');
		expect(codex.age).toBe('3m ago');
		expect(codex.plan).toBe('pro');
		expect(codex.windows.map((w) => [w.label, w.figure])).toEqual([['primary · 5h', '120% used'], ['7d', '0% used']]);

		const agy = row(rows, 'antigravity');
		expect(agy.age).toBe('45s ago');
		expect(agy.windows.map((w) => [w.label, w.figure, w.reset])).toEqual([
			['Gemini Models · weekly', '62% left', agy.windows[0].reset],
			['Claude and GPT models · 5h', '100% left', 'reset unknown']
		]);

		const claude = row(rows, 'claude');
		expect(claude).toMatchObject({ known: false, reason: 'no authorized source yet (#743)', windows: [] });
		expect(claude.age).toBeUndefined();
		expect(row(rows, 'gemini')).toMatchObject({ known: false, reason: 'Gemini CLI exposes no readable usage' });
	});

	// spec: harness / Subscription usage panel on the board
	it('shows unknown age for an ok host with no reading time and unknown for one with no windows', () => {
		const rows = hostRows(
			{
				report: {
					hosts: [
						{ host: 'codex', status: 'ok', windows: [{ used_percent: 5 }] },
						{ host: 'antigravity', status: 'ok', read_at: '2026-12-08T11:00:00Z', windows: [] }
					]
				}
			},
			now
		);
		expect(row(rows, 'codex').age).toBe('unknown age');
		expect(row(rows, 'antigravity')).toMatchObject({ known: false, reason: 'no windows reported' });
	});

	// spec: harness / Subscription usage panel on the board
	it('shows all four hosts unknown with the request error and nothing from an earlier report', () => {
		const rows = hostRows({ error: 'HTTP 401: unauthorized' }, now);
		expect(rows.map((r) => [r.name, r.known, r.reason])).toEqual([
			['Claude Code', false, 'HTTP 401: unauthorized'],
			['Codex', false, 'HTTP 401: unauthorized'],
			['Antigravity', false, 'HTTP 401: unauthorized'],
			['Gemini CLI', false, 'HTTP 401: unauthorized']
		]);
		expect(rows.every((r) => r.windows.length === 0 && r.age === undefined)).toBe(true);
	});
});

function reply(status: number, body: unknown): Response {
	return new Response(typeof body === 'string' ? body : JSON.stringify(body), { status });
}

describe('usage loader', () => {
	// spec: harness / Subscription usage panel on the board
	it('success, then failure, then success: the published state is always the latest request alone', async () => {
		const answers = [reply(200, report), reply(500, { error: 'boom' }), reply(200, { hosts: [] })];
		const published: UsageState[] = [];
		const loader = createUsageLoader((s) => published.push(s), (async () => answers.shift()!) as unknown as typeof fetch);
		await loader.load({});
		expect(published[0]).toEqual({ report });
		await loader.load({});
		expect(published[1]).toEqual({ error: 'boom (HTTP 500)' });
		const failed = hostRows(published[1], now);
		expect(failed.every((r) => !r.known && r.windows.length === 0 && r.reason === 'boom (HTTP 500)')).toBe(true);
		await loader.load({});
		expect(published[2]).toEqual({ report: { hosts: [] } });
		expect(published).toHaveLength(3);
	});

	// spec: harness / Subscription usage panel on the board
	it('fails a response with no host list, bad JSON or a network error, and drops a reply overtaken by a newer request', async () => {
		const published: UsageState[] = [];
		const keep = (s: UsageState) => published.push(s);
		await createUsageLoader(keep, (async () => reply(200, { nope: 1 })) as unknown as typeof fetch).load({});
		await createUsageLoader(keep, (async () => reply(200, '{')) as unknown as typeof fetch).load({});
		await createUsageLoader(keep, (async () => { throw new TypeError('Failed to fetch'); }) as unknown as typeof fetch).load({});
		expect(published[0]).toEqual({ error: 'usage response has no host list' });
		expect('error' in published[1]).toBe(true);
		expect(published[2]).toEqual({ error: 'Failed to fetch' });

		published.length = 0;
		let release: (r: Response) => void = () => {};
		const calls: Promise<Response>[] = [new Promise((r) => (release = r)), Promise.resolve(reply(200, report))];
		const loader = createUsageLoader(keep, (() => calls.shift()!) as unknown as typeof fetch);
		const first = loader.load({});
		await loader.load({});
		release(reply(500, { error: 'late' }));
		await first;
		expect(published).toEqual([{ report }]);
	});
});

// A fake page: visibility, its listeners and one interval driven by advance(ms).
function fakeEnv() {
	let visibility = 'visible';
	const listeners = new Set<() => void>();
	let interval: { fn: () => void; ms: number; elapsed: number } | undefined;
	const env: RefreshEnv = {
		document: {
			get visibilityState() {
				return visibility;
			},
			addEventListener: (_, fn) => void listeners.add(fn),
			removeEventListener: (_, fn) => void listeners.delete(fn)
		},
		setInterval: (fn, ms) => {
			interval = { fn, ms, elapsed: 0 };
			return 1;
		},
		clearInterval: () => (interval = undefined)
	};
	return {
		env,
		listeners,
		setVisible(v: boolean) {
			visibility = v ? 'visible' : 'hidden';
			for (const fn of listeners) fn();
		},
		advance(ms: number) {
			if (!interval) return;
			interval.elapsed += ms;
			while (interval && interval.elapsed >= interval.ms) {
				interval.elapsed -= interval.ms;
				interval.fn();
			}
		}
	};
}

describe('usage refresh', () => {
	// spec: harness / Subscription usage panel on the board
	it('loads on mount, each visible minute, never while hidden, at once on return, and never after destroy', () => {
		const page = fakeEnv();
		let loads = 0;
		const stop = startUsageRefresh(page.env, () => loads++);
		expect(loads).toBe(1); // mount
		page.advance(59_999);
		expect(loads).toBe(1);
		page.advance(1);
		expect(loads).toBe(2); // one visible minute
		page.setVisible(false);
		page.advance(120_000);
		expect(loads).toBe(2); // hidden: no request
		page.setVisible(true);
		expect(loads).toBe(3); // back: at once
		page.advance(60_000);
		expect(loads).toBe(4);
		stop();
		expect(page.listeners.size).toBe(0);
		page.advance(120_000);
		page.setVisible(true);
		expect(loads).toBe(4); // destroyed: nothing
	});

	// spec: harness / Subscription usage panel on the board
	it('makes no request when mounted hidden, and ticks the age clock every interval', () => {
		const page = fakeEnv();
		page.setVisible(false);
		let loads = 0;
		let ticks = 0;
		startUsageRefresh(page.env, () => loads++, () => ticks++);
		expect(loads).toBe(0);
		page.advance(60_000);
		expect([loads, ticks]).toEqual([0, 1]);
		page.setVisible(true);
		expect([loads, ticks]).toEqual([1, 2]);
	});
});

describe('usage panel', () => {
	// spec: harness / Subscription usage panel on the board
	it('renders the four hosts in order with stability, and no percentage on an unknown host', () => {
		const html = render(UsagePanel, { props: { initial: { report } } }).body;
		const order = ['Claude Code', 'Codex', 'Antigravity', 'Gemini CLI'].map((n) => html.indexOf(`aria-label="${n}"`));
		expect(order.every((i) => i >= 0)).toBe(true);
		expect([...order].sort((a, b) => a - b)).toEqual(order);
		expect(html).toContain('observed format');
		expect(html).toContain('documented');
		expect(html).toContain('120% used');
		expect(html).toContain('62% left');
		expect(html).toContain('reset unknown');
		expect(html).toContain('datetime="2026-12-13T11:08:50Z"');
		const claude = html.slice(order[0], order[1]);
		expect(claude).toContain('unknown');
		expect(claude).toContain('no authorized source yet (#743)');
		expect(claude).not.toContain('%');
		const gemini = html.slice(order[3]);
		expect(gemini).not.toContain('%');
		expect(html).not.toMatch(/<(button|input|select|textarea)\b/);
	});

	// spec: harness / Subscription usage panel on the board
	it('renders a failed request as four unknown hosts with the error', () => {
		const html = render(UsagePanel, { props: { initial: { error: 'HTTP 404: not found' } } }).body;
		expect(html.match(/HTTP 404: not found/g)).toHaveLength(4);
		expect(html).not.toContain('%');
	});
});
