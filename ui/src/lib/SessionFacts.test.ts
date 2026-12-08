import { describe, expect, it } from 'vitest';
import { render } from 'svelte/server';
import SessionFacts from './SessionFacts.svelte';
import { buildOpsItems, relativeAge, type DashboardPayload, type OpsItem, type WorktreeSession } from './board';

const now = Date.parse('2026-12-08T12:00:00Z');
const agentGoal = 'Fixed it, see PR #77 merged and green';
const handoffBase = { addresses: '', constraints: '', done_when: '', checks_to_run: '', dirty: false, checkpoint_sha: '' };

const state: DashboardPayload['state'] = {
	mode: 'on',
	forge: { provider: 'github', owner: 'o', repo: 'r' },
	git: {
		branch: 'main',
		head_sha: '0000000',
		dirty: false,
		worktrees: [
			{ path: '/r', branch: 'main', head: '0000000' },
			{ path: '/r/live', branch: 'claude/live', head: '1111111' },
			{ path: '/r/stale', branch: 'codex/stale', head: '2222222' },
			{ path: '/r/done', branch: 'claude/done', head: '3333333' }
		]
	},
	cards: [{ id: 'GH-PR-5', number: 5, type: 'pr', title: 'Done work', column: 'done', merged: true, branch: 'claude/done', head_sha: '3333333', url: 'https://github.com/o/r/pull/5' }] as never,
	updated_at: '2026-12-08T12:00:00Z'
};

const sessions: WorktreeSession[] = [
	{ path: '/r', branch: 'main', lease: { state: 'none', reason: '' }, pr_status: 'default branch', prune: { candidate: false, reason: 'default branch', checkout: '/r' } },
	{
		path: '/r/live',
		branch: 'claude/live',
		lease: { state: 'live', reason: '', agent: 'claude', pid: 4242, last_seen: '2026-12-08T11:58:00Z' },
		pr_status: 'no PR',
		prune: { owner: 'claude', candidate: false, reason: 'no PR', checkout: '/r', command: 'ateam state prune --agent claude --dry-run' }
	},
	{
		path: '/r/stale',
		branch: 'codex/stale',
		lease: { state: 'stale', reason: 'past ttl', agent: 'codex', pid: 7, last_seen: '2026-12-08T09:00:00Z' },
		lease_place: 'other host',
		handoffs: [
			{
				...handoffBase,
				key: 'codex@codex/stale',
				agent: 'codex',
				branch: 'codex/stale',
				goal: agentGoal,
				addresses: 'PR #77 (https://github.com/o/r/pull/77)',
				constraints: 'agent-said constraint',
				updated_at: '2026-12-08T10:00:00Z',
				stale_reasons: ['HEAD drifted from 1234567 -> 2222222']
			}
		],
		pr_status: 'no PR',
		prune: { owner: 'codex', candidate: false, reason: 'no PR', checkout: '/r', command: 'ateam state prune --agent codex --dry-run' }
	},
	{
		path: '/r/done',
		branch: 'claude/done',
		lease: { state: 'none', reason: '' },
		pr_status: 'merged via #5 (cache 2h)',
		prune: { owner: 'claude', candidate: true, reason: 'merged via #5', checkout: '/r', command: 'ateam state prune --agent claude --dry-run' }
	}
];

describe('session facts on Current Ops', () => {
	const items = buildOpsItems(state, '/r', sessions);
	const byPath: Record<string, OpsItem> = Object.fromEntries(items.map((i) => [i.path, i]));

	// spec: harness / Read-only session facts per worktree on the board
	it('keeps every handoff field out of the factual Current Ops fields', () => {
		const stale = byPath['/r/stale'];
		// Unmatched worktree with no forge PR: generated label, no PR badge, even though its handoff names PR #77.
		expect(stale.title).toBe('Active worktree (codex/stale)');
		expect(stale.prNumber).toBeUndefined();
		expect(stale.prUrl).toBeUndefined();
		expect(stale.handoffs.map((h) => h.goal)).toEqual([agentGoal]);
		// Every field the row list, detail and card drawer read outside the agent-written region.
		for (const item of items) {
			const factual = [item.title, item.goal, item.addresses, item.constraints, item.writerStatus, item.agent, item.prNumber ?? '', item.prUrl ?? ''].join('\n');
			expect(factual, item.id).not.toMatch(/PR #77|pull\/77|Fixed it|agent-said/);
		}
		// The forge association still yields the factual badge.
		expect(byPath['/r/done'].prNumber).toBe('PR #5');
	});

	// spec: harness / Read-only session facts per worktree on the board
	it('renders lease, prune and handoff with their sources, handoff text only in the agent-written region', () => {
		const html = (path: string) => {
			const item = byPath[path];
			return render(SessionFacts, { props: { session: item.session, handoffs: item.handoffs, now } }).body;
		};
		const live = html('/r/live');
		expect(live).toContain('live');
		expect(live).toContain('pid 4242');
		expect(live).toContain('last seen 2m ago');
		expect(live).toContain("process checked on the board's host");

		const stale = html('/r/stale');
		expect(stale).toContain('stale (past ttl)');
		expect(stale).toContain('recorded on other host, so its process cannot be checked here');
		expect(stale).not.toContain('pid exited');
		const [outside, inside] = stale.split('aria-label="Agent-written handoff"');
		expect(inside).toContain(agentGoal);
		expect(inside).toContain('PR #77');
		expect(inside).toContain('stale: HEAD drifted from 1234567 -> 2222222');
		expect(inside).toContain('2h ago');
		expect(outside).not.toMatch(/PR #77|Fixed it|agent-said/);

		const done = html('/r/done');
		expect(done).toContain('prune candidate');
		expect(done).toContain('(merged via #5)');
		expect(done).toContain('advisory, from cached state as seen from the selected checkout');
		expect(done).toMatch(/selected checkout <code[^>]*>\/r<\/code>/);
		expect(done).toContain('merged via #5 (cache 2h)');
		expect(done).toMatch(/<code[^>]*>ateam state prune --agent claude --dry-run<\/code>/);
		expect(done).toContain('no handoff recorded');

		// Read-only: no control on any row.
		for (const body of [live, stale, done]) expect(body).not.toMatch(/<(button|input|select|textarea|form)\b/);
	});

	// spec: harness / Read-only session facts per worktree on the board
	it('relativeAge never invents a time', () => {
		expect(relativeAge('2026-12-08T11:59:15Z', now)).toBe('45s ago');
		expect(relativeAge('2026-12-08T11:57:00Z', now)).toBe('3m ago');
		expect(relativeAge('2026-12-08T10:00:00Z', now)).toBe('2h ago');
		expect(relativeAge('2026-12-04T12:00:00Z', now)).toBe('4d ago');
		// Unit boundaries: 59s/60s, 59m59s/60m, 23h59m/24h, and a future time clamps to 0s.
		expect(relativeAge('2026-12-08T11:59:01Z', now)).toBe('59s ago');
		expect(relativeAge('2026-12-08T11:59:00Z', now)).toBe('1m ago');
		expect(relativeAge('2026-12-08T11:00:01Z', now)).toBe('59m ago');
		expect(relativeAge('2026-12-08T11:00:00Z', now)).toBe('1h ago');
		expect(relativeAge('2026-12-07T12:01:00Z', now)).toBe('23h ago');
		expect(relativeAge('2026-12-07T12:00:00Z', now)).toBe('1d ago');
		expect(relativeAge('2026-12-08T12:05:00Z', now)).toBe('0s ago');
		expect(relativeAge(undefined, now)).toBe('unknown age');
		expect(relativeAge('not a time', now)).toBe('unknown age');
	});
});
