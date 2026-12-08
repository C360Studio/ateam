import { describe, expect, it } from 'vitest';
import { render } from 'svelte/server';
import GatesPanel from './GatesPanel.svelte';
import { ownerGates, recentRulings, type BoardCard, type WorktreeChange, type WorktreeSession } from './board';

const head = 'abcdef0123456789abcdef0123456789abcdef01';
const oldHead = '1111111111111111111111111111111111111111';
const handoff = { addresses: '', constraints: '', done_when: '', checks_to_run: '', dirty: false, checkpoint_sha: '' };
const prune = { candidate: false, reason: 'open PR', checkout: '/r' };
const pr = (n: number, branch: string, extra: Partial<BoardCard> = {}): BoardCard => ({
	id: `GH-PR-${n}`,
	number: n,
	type: 'pr',
	title: `pr ${n}`,
	column: 'in-review',
	branch,
	head_sha: head,
	url: `https://github.com/o/r/pull/${n}`,
	...extra
});
const session = (branch: string, extra: Partial<WorktreeSession> = {}): WorktreeSession => ({
	path: `/r/${branch}`,
	branch,
	lease: { state: 'none', reason: '' },
	pr_status: 'open PR',
	prune,
	...extra
});
const rejections = (n: number) => Array.from({ length: n }, (_, i) => ({ url: `https://github.com/o/r/pull/x#c${i}` }));

const cards: BoardCard[] = [
	pr(10, 'claude/prop'),
	pr(11, 'claude/ask'),
	pr(12, 'claude/gate-old', { labels: ['gate-change-approved'], gate_approved_sha: oldHead.slice(0, 7), review: { verdict: 'APPROVE', sha: head } }),
	pr(13, 'claude/gate-ok', { labels: ['gate-change-approved'], gate_approved_sha: head.slice(0, 7) }),
	pr(14, 'claude/gate-nolabel', { gate_approved_sha: head }),
	pr(15, 'claude/gate-unknown'),
	pr(20, 'codex/r3', { rejections: rejections(3) }),
	pr(21, 'codex/r2', { rejections: rejections(2) }),
	pr(22, 'codex/r3c', { rejections: rejections(3), rounds_continue: 3 }),
	pr(23, 'codex/r4', { rejections: rejections(4), rounds_continue: 3 }),
	pr(24, 'codex/r3closed', { rejections: rejections(3), column: 'done' }),
	{ id: 'GH-30', number: 30, type: 'issue', title: 'Pick a cap', column: 'needs-decision', labels: ['status:needs-decision'], url: 'https://github.com/o/r/issues/30' },
	{ id: 'GH-31', number: 31, type: 'issue', title: 'Waits on #30', column: 'blocked', labels: ['status:blocked'], url: 'https://github.com/o/r/issues/31' },
	{ id: 'GH-32', number: 32, type: 'issue', title: 'Closed', column: 'done', labels: ['status:blocked'] },
	{
		id: 'GH-40',
		number: 40,
		type: 'issue',
		title: 'ruled',
		column: 'backlog',
		url: 'https://github.com/o/r/issues/40',
		rulings: [
			{ question: 'Older?', ruling: 'No.', url: 'https://github.com/o/r/issues/40#c1', at: '2026-12-08T10:00:00Z' },
			{ question: 'Approve at sha256:abc?', ruling: 'Yes.', url: 'https://github.com/o/r/issues/40#c2', at: '2026-12-08T11:00:00Z' }
		]
	}
];
const sessions: WorktreeSession[] = [
	session('claude/ask', {
		handoffs: [
			{ ...handoff, key: 'claude@claude/ask', branch: 'claude/ask', goal: 'blocked: earlier', updated_at: '2026-12-08T09:00:00Z' },
			{ ...handoff, key: 'claude@claude/ask#2', branch: 'claude/ask', goal: 'question: keep the cap at 10? See PR #99', updated_at: '2026-12-08T10:00:00Z' }
		]
	}),
	session('claude/answered', {
		handoffs: [
			{ ...handoff, key: 'a', branch: 'claude/answered', goal: 'question: old', updated_at: '2026-12-08T09:00:00Z' },
			{ ...handoff, key: 'b', branch: 'claude/answered', goal: 'ready: done', updated_at: '2026-12-08T10:00:00Z' }
		]
	}),
	session('claude/gate-old', { gate_files: ['Taskfile.yml'], gate_head: head }),
	session('claude/gate-ok', { gate_files: ['Taskfile.yml'], gate_head: head }),
	session('claude/gate-nolabel', { gate_files: ['internal/review/gate.go'], gate_head: head }),
	session('claude/gate-unknown', { gate_files_unknown: true, gate_head: head }),
	session('claude/prop')
];
const changes: WorktreeChange[] = [
	{
		name: 'gates-panel-741',
		branch: 'claude/prop',
		worktree: '/r/claude/prop',
		completed_tasks: 0,
		total_tasks: 5,
		caveats: [{ marker: 'OPEN-Q', line: 5, text: 'Hold: OPEN-Q proposal awaits owner approval' }],
		approval: { state: 'unapproved', current: '6c3319de411b' }
	},
	{
		name: 'other-question',
		branch: 'claude/other',
		worktree: '/r/claude/other',
		completed_tasks: 1,
		total_tasks: 2,
		caveats: [{ marker: 'OPEN-Q', line: 9, text: 'still open: which flag name' }]
	}
];

describe('ownerGates', () => {
	// spec: harness / Read-only owner gates and judge rulings on the board
	it('lists each gate kind with its link, and nothing that is cleared', () => {
		const got = ownerGates(cards, sessions, changes).map((g) => [g.kind, g.ref, g.link ?? '', g.facts.join(' | ')]);
		expect(got).toEqual([
			['proposal', 'gates-panel-741 (PR #10)', 'https://github.com/o/r/pull/10', 'digest sha256:6c3319de411b | branch claude/prop'],
			['question', 'PR #11', 'https://github.com/o/r/pull/11', 'branch claude/ask | handoff claude@claude/ask#2'],
			['gate-files', 'PR #12', 'https://github.com/o/r/pull/12', `live head ${head} | gate files: Taskfile.yml | newest review record: APPROVE at abcdef0`],
			['gate-files', 'PR #14', 'https://github.com/o/r/pull/14', `live head ${head} | gate files: internal/review/gate.go | no review record yet; the yes is asked last`],
			['gate-files', 'PR #15', 'https://github.com/o/r/pull/15', 'head abcdef0 | the head, its merge base or scripts/gate-files.sh could not be read'],
			['round-limit', 'PR #20', 'https://github.com/o/r/pull/20', '3 REQUEST CHANGES records | review-rounds-continue: 0'],
			['round-limit', 'PR #23', 'https://github.com/o/r/pull/23', '4 REQUEST CHANGES records | review-rounds-continue: 3'],
			['needs-decision', '#30', 'https://github.com/o/r/issues/30', 'Pick a cap'],
			['blocked', '#31', 'https://github.com/o/r/issues/31', 'Waits on #30']
		]);
	});

	// spec: harness / Read-only owner gates and judge rulings on the board
	it('keeps the handoff goal as agent text, out of the facts', () => {
		const q = ownerGates(cards, sessions, changes).find((g) => g.kind === 'question');
		expect(q?.agentText).toBe('question: keep the cap at 10? See PR #99');
		expect(q?.facts.join(' ')).not.toContain('#99');
	});
});

describe('recentRulings', () => {
	// spec: harness / Read-only owner gates and judge rulings on the board
	it('lists rulings newest first, capped', () => {
		expect(recentRulings(cards).map((r) => [r.ref, r.question])).toEqual([
			['#40', 'Approve at sha256:abc?'],
			['#40', 'Older?']
		]);
		expect(recentRulings(cards, 1)).toHaveLength(1);
	});
});

describe('GatesPanel', () => {
	const now = Date.parse('2026-12-08T12:00:00Z');

	// spec: harness / Read-only owner gates and judge rulings on the board
	it('renders gates and rulings with agent text fenced and no write control', () => {
		const { body } = render(GatesPanel, { props: { gates: ownerGates(cards, sessions, changes), rulings: recentRulings(cards), now } });
		expect(body).toContain('Waiting on you (9)');
		expect(body).toContain('sha256:6c3319de411b');
		expect(body).toContain('Gate files not checked');
		expect(body).toContain('href="https://github.com/o/r/issues/40#c2"');
		expect(body).not.toMatch(/<button|<form|<input|<select|<textarea/);
		// The handoff goal and ruling text appear only inside agent-written regions.
		const fenced = body.replace(/<blockquote class="agent-text[^"]*" aria-label="Agent-written[^"]*">[\s\S]*?<\/blockquote>/g, '');
		expect(fenced).not.toContain('keep the cap at 10');
		expect(fenced).not.toContain('Approve at sha256:abc?');
		expect(body).toContain('keep the cap at 10');
	});

	// spec: harness / Read-only owner gates and judge rulings on the board
	it('reads "Nothing is waiting on you." when empty and names unread proposals', () => {
		const { body } = render(GatesPanel, { props: { proposalsError: 'HTTP 500', now } });
		expect(body).toContain('Nothing is waiting on you.');
		expect(body).toContain('Proposals not read: HTTP 500');
		expect(body).toContain('No ruling read.');
	});
});
