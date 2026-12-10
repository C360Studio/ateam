import { describe, expect, it } from 'vitest';
import { render } from 'svelte/server';
import RunTokens from './RunTokens.svelte';
import { createTokensLoader, formatCount, retainedNote, tokenRows, type TokenReport, type TokenState } from './tokens';

const now = Date.parse('2026-12-09T12:00:00Z');
const unimplemented = 'per-run token source not implemented';

// A report in the shape internal/usage writes: worktree a worked by both hosts, Claude with a recorded 0 cache read
// and no cache write recorded; the main checkout with no session.
const report: TokenReport = {
	worktrees: [
		{
			path: '/w',
			hosts: [
				{ host: 'claude', status: 'unknown', source: 'Claude Code session transcripts', stability: 'observed format', reason: 'no Claude Code session found in this worktree' },
				{ host: 'codex', status: 'unknown', source: 'Codex rollout token_count events', stability: 'observed format', reason: 'no Codex session found in this worktree' },
				{ host: 'antigravity', status: 'unknown', source: 'Antigravity CLI', reason: unimplemented },
				{ host: 'gemini', status: 'unknown', source: 'Gemini CLI', reason: unimplemented }
			]
		},
		{
			path: '/w/.worktrees/a',
			hosts: [
				{
					host: 'claude',
					status: 'ok',
					source: 'Claude Code session transcripts',
					stability: 'observed format',
					read_at: '2026-12-09T11:58:00Z',
					sessions: 2,
					input_tokens: 1234567,
					cache_read_input_tokens: 0,
					output_tokens: 896
				},
				{
					host: 'codex',
					status: 'ok',
					source: 'Codex rollout token_count events',
					stability: 'observed format',
					read_at: '2026-12-09T11:00:00Z',
					sessions: 1,
					input_tokens: 49370,
					cached_input_tokens: 36864,
					output_tokens: 230
				},
				{ host: 'antigravity', status: 'unknown', source: 'Antigravity CLI', reason: unimplemented },
				{ host: 'gemini', status: 'unknown', source: 'Gemini CLI', reason: unimplemented }
			]
		}
	]
};

function reply(status: number, body: unknown): Response {
	return new Response(typeof body === 'string' ? body : JSON.stringify(body), { status });
}

describe('per-run token counts', () => {
	// spec: harness / Per-run token counts on the board
	it('formats a recorded count, a recorded 0, and anything else as unknown', () => {
		expect(formatCount(1234567)).toBe('1,234,567');
		expect(formatCount(0)).toBe('0');
		expect(formatCount(undefined)).toBe('unknown');
		expect(formatCount(null)).toBe('unknown');
		expect(formatCount(-1)).toBe('unknown');
		expect(formatCount(1.5)).toBe('unknown');
		// Review R2 on PR #762: past 2^53-1 a JavaScript number is no longer exact, so it is not shown as a count.
		expect(formatCount(9007199254740991)).toBe('9,007,199,254,740,991');
		expect(formatCount(JSON.parse('9007199254740993'))).toBe('unknown');
		expect(formatCount(2 ** 63)).toBe('unknown');
	});

	// spec: harness / Per-run token counts on the board
	it('shows both hosts of a worktree with their own figures, and the two unknown hosts beside them', () => {
		const rows = tokenRows({ report }, '/w/.worktrees/a', now);
		expect(rows.map((r) => r.name)).toEqual(['Claude Code', 'Codex', 'Antigravity', 'Gemini CLI']);
		expect(rows[0]).toMatchObject({
			known: true,
			sessions: '2 sessions',
			age: '2m ago',
			note: retainedNote,
			figures: [
				{ label: 'input', value: '1,234,567' },
				{ label: 'cache write', value: 'unknown' },
				{ label: 'cache read', value: '0' },
				{ label: 'output', value: '896' }
			]
		});
		expect(rows[1]).toMatchObject({
			known: true,
			sessions: '1 session',
			note: undefined,
			figures: [
				{ label: 'input', value: '49,370' },
				{ label: 'of which cached', value: '36,864' },
				{ label: 'output', value: '230' }
			]
		});
		for (const r of rows.slice(2)) expect(r).toMatchObject({ known: false, reason: unimplemented, figures: [] });
	});

	// spec: harness / Per-run token counts on the board
	it('shows unknown with the reason for a worktree with no session, a missing worktree and a failed request', () => {
		const main = tokenRows({ report }, '/w', now);
		expect(main.every((r) => !r.known && r.figures.length === 0)).toBe(true);
		expect(main[0].reason).toBe('no Claude Code session found in this worktree');
		expect(tokenRows({ report }, '/elsewhere', now).every((r) => r.reason === 'no token report for this worktree')).toBe(true);
		expect(tokenRows({ error: 'boom (HTTP 500)' }, '/w/.worktrees/a', now).every((r) => !r.known && r.reason === 'boom (HTTP 500)')).toBe(true);
		expect(tokenRows(undefined, '/w', now).map((r) => r.reason)).toEqual(['loading', 'loading', 'loading', 'loading']);
	});

	// spec: harness / Per-run token counts on the board
	it('loads /api/tokens, fails a body with no worktree list, and keeps no earlier report after a failure', async () => {
		const published: TokenState[] = [];
		const urls: string[] = [];
		const answers = [reply(200, report), reply(200, { hosts: [] }), reply(500, { error: 'boom' })];
		const fetcher = (async (url: string) => {
			urls.push(url);
			return answers.shift()!;
		}) as unknown as typeof fetch;
		const loader = createTokensLoader((s) => published.push(s), fetcher);
		await loader.load({});
		await loader.load({});
		await loader.load({});
		expect(urls).toEqual(['/api/tokens', '/api/tokens', '/api/tokens']);
		expect(published[0]).toEqual({ report });
		expect(published[1]).toEqual({ error: 'token response has no worktree list' });
		expect(published[2]).toEqual({ error: 'boom (HTTP 500)' });
	});

	// spec: harness / Per-run token counts on the board
	it('renders figures, the retained-transcripts note and unknowns, with no 0 for a missing count', () => {
		const { body } = render(RunTokens, { props: { worktrees: [{ path: '/w/.worktrees/a', label: 'claude/a' }], initial: { report }, now } });
		expect(body).toContain('1,234,567');
		expect(body).toContain(retainedNote);
		expect(body).toContain('observed format');
		expect(body.match(new RegExp(unimplemented, 'g'))).toHaveLength(2);
		expect(body).toMatch(/cache write<\/dt><dd[^>]*>unknown</);
		expect(body).toMatch(/cache read<\/dt><dd[^>]*>0</);
		const main = render(RunTokens, { props: { worktrees: [{ path: '/w', label: 'main' }], initial: { report }, now } }).body;
		expect(main).not.toMatch(/>0</);
		expect(main).toContain('no Codex session found in this worktree');
	});

	// spec: harness / Board status bar and tabs
	it('labels every worktree on Harness, a lone one included, from one report; the drawer stays unlabelled', () => {
		const worktrees = [
			{ path: '/w', label: 'main' },
			{ path: '/w/.worktrees/a', label: 'claude/a' }
		];
		const { body } = render(RunTokens, { props: { worktrees, labelled: true, initial: { report }, now } });
		expect(body).toContain('aria-label="Token counts by worktree"');
		const at = (html: string, label: string) => html.search(new RegExp(`<h4[^>]*>${label}</h4>`));
		expect(at(body, 'main')).toBeGreaterThan(0);
		expect(at(body, 'claude/a')).toBeGreaterThan(at(body, 'main'));
		expect(body).toContain('aria-label="Tokens for claude/a"');
		// The main checkout's rows come before worktree a's figures, so each label heads its own rows.
		expect(body.indexOf('no Codex session found in this worktree')).toBeLessThan(at(body, 'claude/a'));
		expect(at(body, 'claude/a')).toBeLessThan(body.indexOf('1,234,567'));
		expect(body.match(/<li /g)).toHaveLength(8);
		// Harness on a repository with only its primary checkout still names it.
		const lone = render(RunTokens, { props: { worktrees: [worktrees[0]], labelled: true, initial: { report }, now } }).body;
		expect(lone).toContain('aria-label="Token counts by worktree"');
		expect(at(lone, 'main')).toBeGreaterThan(0);
		expect(lone).toContain('aria-label="Tokens for main"');
		// The drawer passes its one session unlabelled: it already names the session.
		const drawer = render(RunTokens, { props: { worktrees: [worktrees[1]], initial: { report }, now } }).body;
		expect(drawer).toContain('aria-label="Token counts for this worktree"');
		expect(drawer).not.toContain('<h4');
	});
});
