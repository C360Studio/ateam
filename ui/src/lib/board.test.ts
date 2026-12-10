import { describe, expect, it } from 'vitest';
import {
	BOARD_COLUMNS,
	buildOpsItems,
	cardPRNumber,
	cardMatchesRequirement,
	compareInstants,
	doneShown,
	filterCards,
	formatUserBadge,
	groupCardsByColumn,
	resolveCardRelations,
	resolveConfiguredForges,
	resolveRequirementCards,
	safeHref,
	sameCommitSHA,
	specPanelRows,
	statusCounts,
	syncAge,
	worktreeHandoff,
	type BoardCard,
	type OpsItem,
	type OwnerGate,
	type WorktreeChange
} from './board';

const sampleCards: BoardCard[] = [
	{
		id: 'ATEAM-1',
		title: 'Universal CLI hooks',
		column: 'done',
		type: 'epic',
		agent: 'gemini',
		forge: 'github',
		labels: ['type:epic']
	},
	{
		id: 'ATEAM-2',
		title: 'Gitea label sync & PR status',
		column: 'in-progress',
		type: 'issue',
		agent: 'codex',
		forge: 'gitea',
		labels: ['gitea']
	},
	{
		id: 'ATEAM-3',
		title: 'Owner decision on ruleset',
		column: 'needs-decision',
		type: 'issue',
		forge: 'gitea',
		hold_reason: 'Hold: awaiting owner decision'
	}
];

describe('board helpers', () => {
	// spec: openspec/specs/harness/spec.md#Requirement: Board state and authenticated API access
	it('groups cards across all 6 canonical columns', () => {
		const grouped = groupCardsByColumn(sampleCards);
		expect(Object.keys(grouped)).toHaveLength(BOARD_COLUMNS.length);
		expect(grouped['done']).toHaveLength(1);
		expect(grouped['in-progress']).toHaveLength(1);
		expect(grouped['needs-decision']).toHaveLength(1);
		expect(grouped['backlog']).toHaveLength(0);
	});

	// spec: openspec/specs/harness/spec.md#Requirement: Board state and authenticated API access
	it('filters cards by query, agent, forge, and column', () => {
		expect(
			filterCards(sampleCards, { query: 'gitea', agent: 'all', forge: 'all', column: 'all' })
		).toHaveLength(1);
		expect(
			filterCards(sampleCards, { query: '', agent: 'gemini', forge: 'all', column: 'all' })
		).toHaveLength(1);
		expect(
			filterCards(sampleCards, { query: '', agent: 'all', forge: 'gitea', column: 'all' })
		).toHaveLength(2);
		expect(
			filterCards(sampleCards, {
				query: 'awaiting owner',
				agent: 'all',
				forge: 'gitea',
				column: 'needs-decision'
			})
		).toHaveLength(1);
	});

	// spec: openspec/specs/harness/spec.md#Requirement: Board state and authenticated API access
	it('derives user badge name, email, and initials from git identity', () => {
		expect(formatUserBadge({ user_name: 'Coby B', user_email: 'coby@c360.dev' })).toEqual({
			name: 'Coby B',
			email: 'coby@c360.dev',
			initials: 'CB'
		});
		expect(formatUserBadge({ user_name: '', user_email: 'alice@example.com' })).toEqual({
			name: 'alice',
			email: 'alice@example.com',
			initials: 'AL'
		});
		expect(formatUserBadge({})).toEqual({
			name: 'Local User',
			email: '',
			initials: 'LU'
		});
	});

	// spec: openspec/specs/harness/spec.md#Requirement: Board state and authenticated API access
	it('resolves configured forges without duplicates or local placeholders', () => {
		expect(
			resolveConfiguredForges(
				{ provider: 'github', owner: 'C360Studio', repo: 'ateam' },
				[{ provider: 'github', owner: 'C360Studio', repo: 'ateam' }]
			)
		).toEqual([
			{ provider: 'github', base_url: undefined, owner: 'C360Studio', repo: 'ateam' }
		]);
		expect(resolveConfiguredForges({ provider: 'local' }, [])).toEqual([]);
	});

	// spec: openspec/specs/harness/spec.md#Requirement: Board state and authenticated API access
	it('builds Current Ops items combining worktrees, agent claims, and PR numbers', () => {
		const items = buildOpsItems({
			mode: 'on',
			forge: { provider: 'github', owner: 'C360Studio', repo: 'ateam' },
			last_handoff: {
				goal: 'Ship ATeam v0.1.0 universal harness',
				addresses: 'PR #2 (https://github.com/C360Studio/ateam/pull/2)',
				constraints: 'Zero external Go deps',
				done_when: 'PR #2 merged',
				checks_to_run: 'task verify',
				agent: 'gemini',
				branch: 'gemini/ateam-v1-universal-harness',
				checkpoint_sha: 'a8fc483',
				dirty: false
			},
			git: {
				branch: 'gemini/ateam-v1-universal-harness',
				head_sha: '095cf69',
				dirty: true,
				worktrees: [
					{
						path: '/repo',
						branch: 'gemini/ateam-v1-universal-harness',
						head: '095cf69',
						agent: 'gemini'
					}
				]
			},
			cards: sampleCards,
			updated_at: '2026-04-19T12:00:00Z'
		});
		expect(items).toHaveLength(2);
		expect(items[0].kind).toBe('worktree');
		expect(items[0].agent).toBe('gemini');
		// A PR named only in the handoff is agent text, not a forge association (#273 D2).
		expect(items[0].prNumber).toBeUndefined();
		expect(items[0].handoffs[0].addresses).toContain('PR #2');
		expect(items[0].drifted).toBe(true);
		expect(items[1].kind).toBe('claim');
		expect(items[1].cardId).toBe('ATEAM-2');
		expect(items[1].agent).toBe('codex');
	});

	// spec: openspec/specs/harness/spec.md#Requirement: Board state and authenticated API access
	it('links cards and OpenSpec requirements bidirectionally', () => {
		const reqHooks = {
			id: 'harness:1',
			name: 'Lifecycle hook normalization under 5ms',
			spec: 'harness',
			statement: 'ateam hook SHALL normalize events in under 5ms.',
			scenarios: [{ name: 'Mode switch', steps: ['WHEN /mode ultra', 'THEN updates state.json'] }]
		};
		const reqGitea = {
			id: 'harness:4',
			name: 'Dual-forge GitHub and Gitea state sync',
			spec: 'harness',
			statement: 'ateam SHALL support both GitHub and Gitea.',
			scenarios: []
		};
		const state = {
			mode: 'on',
			forge: { provider: 'github' },
			git: { branch: 'main', head_sha: 'abc', dirty: false },
			cards: sampleCards,
			openspec_specs: [
				{
					name: 'harness',
					path: 'openspec/specs/harness/spec.md',
					purpose: 'Harness spec',
					requirements: [reqHooks, reqGitea]
				}
			],
			updated_at: '2026-04-19T12:00:00Z'
		};
		const rel1 = resolveCardRelations(sampleCards[0], state, []);
		expect(rel1.requirements.map((r) => r.id)).toEqual(['harness:1']);

		const linkedCards = resolveRequirementCards(reqGitea, sampleCards);
		expect(linkedCards.map((c) => c.id)).toEqual(['ATEAM-2']);
	});
});

// spec: openspec/specs/harness/spec.md#Requirement: Board state and authenticated API access
it('attributes dirtiness only to the selected checkout and compares abbreviated checkpoints', () => {
	const state = {
		mode: 'on', forge: { provider: 'local' }, updated_at: '',
		cards: [],
		git: { branch: 'codex/feature', head_sha: 'abcdef12', dirty: true, worktrees: [
			{ path: '/main', branch: 'main', head: '12345678' },
			{ path: '/feature', branch: 'codex/feature', head: 'abcdef12' }
		]},
		last_handoff: { branch: 'codex/feature', checkpoint_sha: 'abcdef1', goal: 'Feature work', addresses: '', constraints: '', done_when: '', checks_to_run: '', dirty: false }
	};
	const items = buildOpsItems(state, '/feature');
	expect(items[0].dirty).toBeNull();
	expect(items[0].writerStatus).toContain('status not inspected');
	expect(items[1].dirty).toBe(true);
	expect(items[1].drifted).toBe(false);
	state.last_handoff.checkpoint_sha = 'fedcba9';
	expect(buildOpsItems(state, '/feature')[1].drifted).toBe(true);
	state.last_handoff.branch = 'removed-branch';
	expect(buildOpsItems(state, '/feature').every((item) => item.goal !== 'Feature work')).toBe(true);
});

// spec: openspec/specs/harness/spec.md#Requirement: Board state and authenticated API access
it('classifies worktree merge status across merged, open, closed-unmerged, post-merge commits, and unsynced forge states', () => {
	// Parse from JSON matching Go encoding/json omitempty output (false/0/"" fields omitted).
	const apiState = JSON.parse(
		JSON.stringify({
			mode: 'on',
			forge: { provider: 'github', owner: 'C360Studio', repo: 'ateam' },
			board_synced_at: '2026-10-20T12:00:00Z',
			git: {
				branch: 'main',
				head_sha: '3ec9dca',
				dirty: false,
				worktrees: [
					{
						path: '/wt/merged-squash',
						branch: 'claude/test-spec-attribution',
						head: 'a1b2c3d4',
						dirty: true,
						ahead_count: 1
					},
					{
						path: '/wt/open-pr',
						branch: 'codex/open-work',
						head: 'b2c3d4e5',
						dirty: false,
						ahead_count: 2
					},
					{
						path: '/wt/closed-unmerged',
						branch: 'gemini/abandoned',
						head: 'c3d4e5f6',
						dirty: false,
						ahead_count: 1
					},
					{
						path: '/wt/reused-after-merge',
						branch: 'claude/reused-branch',
						head: '99999999',
						dirty: false,
						ahead_count: 2
					},
					{
						path: '/wt/missing-pr-head-ahead',
						branch: 'codex/no-pr-sha',
						head: '77777777',
						dirty: false,
						ahead_count: 2
					},
					{
						path: '/wt/ancestor-main',
						branch: 'gemini/fast-forward-merged',
						head: '3ec9dca0',
						dirty: false,
						merged_into_main: true
					}
				]
			},
			cards: [
				{
					id: 'GH-PR-22',
					number: 22,
					title: 'feat: test-spec attribution',
					column: 'done',
					type: 'pr',
					merged: true,
					head_sha: 'a1b2c3d400000000',
					branch: 'claude/test-spec-attribution',
					forge: 'github'
				},
				{
					id: 'GH-PR-24',
					number: 24,
					title: 'feat: open work',
					column: 'in-review',
					type: 'pr',
					head_sha: 'b2c3d4e500000000',
					branch: 'codex/open-work',
					forge: 'github'
				},
				{
					id: 'GH-PR-25',
					number: 25,
					title: 'chore: abandoned experiment',
					column: 'done',
					type: 'pr',
					head_sha: 'c3d4e5f600000000',
					branch: 'gemini/abandoned',
					forge: 'github'
				},
				{
					id: 'GH-PR-26',
					number: 26,
					title: 'feat: first PR on branch',
					column: 'done',
					type: 'pr',
					merged: true,
					head_sha: '1111111100000000',
					branch: 'claude/reused-branch',
					forge: 'github'
				},
				{
					id: 'GH-PR-27',
					number: 27,
					title: 'feat: merged PR without head_sha',
					column: 'done',
					type: 'pr',
					merged: true,
					branch: 'codex/no-pr-sha',
					forge: 'github'
				}
			],
			updated_at: '2026-10-20T12:00:00Z'
		})
	);
	const items = buildOpsItems(apiState);

	const byPath = Object.fromEntries(items.filter((i) => i.kind === 'worktree').map((i) => [i.path, i]));
	// 1. Squash-merged PR with matching head_sha is marked merged while preserving local dirty=true.
	expect(byPath['/wt/merged-squash'].mergeStatus).toBe('merged');
	expect(byPath['/wt/merged-squash'].mergeEvidence).toBe('Merged via PR #22');
	expect(byPath['/wt/merged-squash'].dirty).toBe(true);
	expect(byPath['/wt/merged-squash'].writerStatus).toContain('uncommitted changes');
	expect(byPath['/wt/merged-squash'].writerStatus).toContain('merged (Merged via PR #22)');

	// 2. Open PR is active (not merged).
	expect(byPath['/wt/open-pr'].mergeStatus).toBe('active');

	// 3. Closed-unmerged PR is closed-unmerged (never marked merged).
	expect(byPath['/wt/closed-unmerged'].mergeStatus).toBe('closed-unmerged');
	expect(byPath['/wt/closed-unmerged'].mergeEvidence).toBe('PR #25 closed without merge');

	// 4. Branch with new commits after a merged PR is active (not stale/merged).
	expect(byPath['/wt/reused-after-merge'].mergeStatus).toBe('active');
	expect(byPath['/wt/reused-after-merge'].mergeEvidence).toContain('New commits ahead of merged PR #26');

	// 5. Merged PR lacking head_sha with ahead_count > 0 and omitted merged_into_main (Go omitempty false) stays active.
	expect(byPath['/wt/missing-pr-head-ahead'].mergeStatus).toBe('active');
	expect(byPath['/wt/missing-pr-head-ahead'].mergeEvidence).toBe('Unmerged commits ahead of main');

	// 6. Branch that is an ancestor of main with 0 ahead commits is marked merged.
	expect(byPath['/wt/ancestor-main'].mergeStatus).toBe('merged');
	expect(byPath['/wt/ancestor-main'].mergeEvidence).toBe('Branch ancestor of main');

	// 7. Unavailable forge evidence (unsynced remote forge and no local ancestry) reports unknown, not merged.
	const unsynced = buildOpsItems({
		mode: 'on',
		forge: { provider: 'github', owner: 'C360Studio', repo: 'ateam' },
		git: {
			branch: 'main',
			head_sha: '3ec9dca',
			dirty: false,
			worktrees: [{ path: '/wt/unsynced', branch: 'claude/unverified', head: 'deadbeef' }]
		},
		cards: [],
		updated_at: '2026-10-20T12:00:00Z'
	});
	expect(unsynced[0].mergeStatus).toBe('unknown');
});

describe('specPanelRows', () => {
	const change = (name: string, branch: string, openQ: boolean): WorktreeChange => ({
		name,
		branch,
		worktree: `/wt/${branch}`,
		completed_tasks: 0,
		total_tasks: 2,
		caveats: openQ ? [{ marker: 'OPEN-Q', line: 3, text: 'Hold: OPEN-Q proposal awaits owner approval' }] : []
	});

	// spec: openspec/specs/harness/spec.md#Requirement: Board state and authenticated API access
	it('sorts OPEN-Q changes first, then by name and branch', () => {
		const rows = specPanelRows(
			[change('alpha', 'claude/a', false), change('zeta', 'claude/z', true), change('beta', 'codex/b', true), change('beta', 'claude/b', true)],
			[]
		);
		expect(rows.map((r) => `${r.change.name}@${r.change.branch}:${r.openQ}`)).toEqual([
			'beta@claude/b:true',
			'beta@codex/b:true',
			'zeta@claude/z:true',
			'alpha@claude/a:false'
		]);
	});

	// spec: openspec/specs/harness/spec.md#Requirement: Board state and authenticated API access
	it('links a change to the unmerged pull request on its branch, and only when one exists', () => {
		const cards: BoardCard[] = [
			{ id: 'GH-1', title: 'old', column: 'done', type: 'pr', branch: 'claude/a', merged: true, url: 'https://forge/pr/1' },
			{ id: 'GH-2', title: 'new', column: 'review', type: 'pr', branch: 'claude/a', url: 'https://forge/pr/2' },
			{ id: 'GH-3', title: 'issue', column: 'backlog', type: 'issue', branch: 'claude/b', url: 'https://forge/issues/3' }
		];
		const rows = specPanelRows([change('alpha', 'claude/a', false), change('beta', 'claude/b', false)], cards);
		expect(rows.map((r) => r.prUrl)).toEqual(['https://forge/pr/2', undefined]);
	});

	// spec: openspec/specs/harness/spec.md#Requirement: Approve an OpenSpec change from the board
	it('offers Approve only on a change holding on OPEN-Q', () => {
		const approved = { ...change('alpha', 'claude/a', false), approval: { state: 'approved' } };
		const rows = specPanelRows([approved, change('beta', 'claude/b', true)], []);
		expect(rows.filter((r) => r.openQ).map((r) => r.change.name)).toEqual(['beta']);
	});
});

// spec: openspec/specs/harness/spec.md#Requirement: Board state and authenticated API access
it('safeHref links only http(s) URLs with a host', () => {
	expect(safeHref('https://github.com/o/r/pull/1')).toBe('https://github.com/o/r/pull/1');
	expect(safeHref('http://gitea.local:3000/o/r/issues/2')).toBe('http://gitea.local:3000/o/r/issues/2');
	for (const bad of ['javascript:alert(1)', ' JavaScript:alert(1)', 'data:text/html,x', 'vbscript:x', 'github.com/o/r', '//evil.example/x', 'https://', 'ftp://h/x', '', undefined]) {
		expect(safeHref(bad), String(bad)).toBeUndefined();
	}
});

const handoffBase = { addresses: '', constraints: '', checks_to_run: '', dirty: false, checkpoint_sha: '' };

// spec: openspec/specs/harness/spec.md#Requirement: Board state and authenticated API access
it('Current Ops shows each worktree its own handoff and says when none is recorded', () => {
	const items = buildOpsItems({
		mode: 'on',
		forge: { provider: 'local' } as never,
		git: {
			branch: 'main',
			head_sha: 'aaa',
			dirty: false,
			worktrees: [
				{ path: '/wt/a', branch: 'claude/a', head: 'a1' },
				{ path: '/wt/b', branch: 'feature-b', head: 'b1' },
				{ path: '/wt/c', branch: 'codex/c', head: 'c1' }
			]
		},
		cards: [],
		// last_handoff names another branch: it must not leak into any worktree once handoffs is present.
		last_handoff: { ...handoffBase, branch: 'codex/c', goal: 'stale alias', done_when: 'alias done' },
		handoffs: {
			'codex@claude/a': { ...handoffBase, agent: 'codex', branch: 'claude/a', goal: 'wrong agent', done_when: 'codex done', updated_at: '2026-12-06T10:00:00Z' },
			'claude@claude/a': { ...handoffBase, agent: 'claude', branch: 'claude/a', goal: 'exact slot', done_when: 'PR ready', checks_to_run: 'task ui:test', updated_at: '2026-12-01T00:00:00Z' },
			'claude@feature-b': { ...handoffBase, agent: 'claude', branch: 'feature-b', goal: 'older b', done_when: 'old', updated_at: '2026-12-01T00:00:00Z' },
			'gemini@feature-b': { ...handoffBase, agent: 'gemini', branch: 'feature-b', goal: 'newer b', done_when: 'new', updated_at: '2026-12-05T00:00:00Z' }
		},
		updated_at: '2026-12-06T12:00:00Z'
	});
	const byPath: Record<string, OpsItem> = Object.fromEntries(items.filter((i) => i.path).map((i) => [i.path, i]));
	// Exact <agent>@<branch> slot wins over a newer handoff by another agent on the same branch.
	expect(byPath['/wt/a'].handoffs.map((h) => [h.goal, h.done_when, h.checks_to_run])).toEqual([['exact slot', 'PR ready', 'task ui:test']]);
	// No agent inferable from the branch: the newest handoff on that branch.
	expect(byPath['/wt/b'].handoffs.map((h) => h.goal)).toEqual(['newer b']);
	// No handoff on this branch in the map: none shown, no last_handoff fallback.
	expect(byPath['/wt/c'].handoffs).toEqual([]);
	// Factual fields never carry handoff text (#273 D2).
	expect(byPath['/wt/a'].goal).toBe('Active worktree (claude/a)');
	expect(byPath['/wt/c'].constraints).toBe('None');
});

// spec: openspec/specs/harness/spec.md#Requirement: Board state and authenticated API access
it('Current Ops falls back to last_handoff only when the state has no handoffs map', () => {
	const items = buildOpsItems({
		mode: 'on',
		forge: { provider: 'local' } as never,
		git: { branch: 'main', head_sha: 'aaa', dirty: false, worktrees: [{ path: '/wt/c', branch: 'codex/c', head: 'c1' }] },
		cards: [],
		last_handoff: { ...handoffBase, branch: 'codex/c', goal: 'legacy', done_when: 'legacy done' },
		updated_at: '2026-12-06T12:00:00Z'
	});
	expect(items[0].handoffs.map((h) => h.done_when)).toEqual(['legacy done']);
});

// spec: openspec/specs/harness/spec.md#Requirement: Board state and authenticated API access
it('a card links to a requirement by its whole ID only', () => {
	const req = { id: 'R-1', name: 'Board', spec: 'harness', statement: 'Tracked by GH-12 and ATEAM-7.' };
	const card = (id: string): BoardCard => ({ id, title: 'unrelated words', column: 'backlog', type: 'issue' }) as BoardCard;
	expect(cardMatchesRequirement(card('GH-1'), req)).toBe(false);
	expect(cardMatchesRequirement(card('GH-12'), req)).toBe(true);
	expect(cardMatchesRequirement(card('ATEAM-7'), req)).toBe(true);
	expect(cardMatchesRequirement(card('EAM-7'), req)).toBe(false);
});

// spec: openspec/specs/harness/spec.md#Requirement: Board state and authenticated API access
it('compareInstants orders Go timestamps chronologically whatever their fraction width', () => {
	expect(compareInstants('2026-12-06T12:00:00.11Z', '2026-12-06T12:00:00.1Z')).toBe(1);
	expect(compareInstants('2026-12-06T12:00:00.1Z', '2026-12-06T12:00:00Z')).toBe(1);
	expect(compareInstants('2026-12-06T12:00:00.000000002Z', '2026-12-06T12:00:00.000000001Z')).toBe(1);
	expect(compareInstants('2026-12-06T12:00:01Z', '2026-12-06T12:00:00.999999999Z')).toBe(1);
	expect(compareInstants('2026-12-06T12:00:00.5Z', '2026-12-06T12:00:00.500Z')).toBe(0);
	// 13:00+02:00 is 11:00Z, before 12:00Z.
	expect(compareInstants('2026-12-06T13:00:00+02:00', '2026-12-06T12:00:00Z')).toBe(-1);
	expect(compareInstants(undefined, '2026-12-06T12:00:00Z')).toBe(-1);
	expect(compareInstants('garbage', '0001-01-01T00:00:00Z')).toBe(-1);
});

// spec: openspec/specs/harness/spec.md#Requirement: Board state and authenticated API access
it('the newest-on-branch handoff fallback is chronological, tie-broken by key, and independent of insertion order', () => {
	const h = (goal: string, branch: string, updated_at: string, agent = '') => ({
		goal, branch, updated_at, agent, addresses: '', constraints: '', done_when: '', checks_to_run: '', dirty: false, checkpoint_sha: ''
	});
	const state = (handoffs: Record<string, ReturnType<typeof h>>) =>
		({ mode: 'on', forge: {}, git: {}, cards: [], updated_at: '', handoffs }) as never;
	// The reviewer's cases: .1Z vs .11Z, and whole seconds vs a later fraction in that second.
	const fraction = { 'claude@main': h('older', 'main', '2026-12-06T12:00:00.1Z'), 'gemini@main': h('newer', 'main', '2026-12-06T12:00:00.11Z') };
	expect(worktreeHandoff(state(fraction), '', 'main')?.goal).toBe('newer');
	const whole = { 'claude@main': h('newer', 'main', '2026-12-06T12:00:00.1Z'), 'gemini@main': h('older', 'main', '2026-12-06T12:00:00Z') };
	expect(worktreeHandoff(state(whole), '', 'main')?.goal).toBe('newer');
	// Insertion order does not matter.
	const reversed = { 'gemini@main': fraction['gemini@main'], 'claude@main': fraction['claude@main'] };
	expect(worktreeHandoff(state(reversed), '', 'main')?.goal).toBe('newer');
	// A true tie goes to the first key in sorted order, inserted last here.
	const tie = { 'gemini@main': h('gemini', 'main', '2026-12-06T12:00:00.5Z'), 'claude@main': h('claude', 'main', '2026-12-06T12:00:00.500Z') };
	expect(worktreeHandoff(state(tie), '', 'main')?.goal).toBe('claude');
	// The exact <agent>@<branch> slot still wins over a newer handoff on the branch.
	expect(worktreeHandoff(state(fraction), 'claude', 'main')?.goal).toBe('older');
});

// The expected values are Go's SameCommitSHA and cardPRNumber results (internal/state/state.go), read by hand (#476).
// spec: openspec/specs/harness/spec.md#Requirement: Board state and authenticated API access
it('matches commits and pull request numbers by the same rules as the CLI', () => {
	const sha: [string | undefined, string | undefined, boolean][] = [
		['abc1234', 'ABC1234def', true],
		[' abc1234 ', 'abc12', true],
		['abc1234', 'abd1234', false],
		['', '', true],
		['', 'abc', false],
		[undefined, 'abc', false],
		['uncommitted', 'UNCOMMITTED', true],
		['uncommitted', 'uncommittedx', false],
		['HEAD', 'headab', true]
	];
	for (const [a, b, want] of sha) {
		expect(sameCommitSHA(a, b), `${a} vs ${b}`).toBe(want);
	}
	const card = (id: string, number?: number): BoardCard =>
		({ id, number, title: '', column: 'done', type: 'pr' }) as BoardCard;
	const nums: [BoardCard, bigint][] = [
		[card('GH-PR-7'), 7n],
		[card('GT-PR-8'), 8n],
		[card('PR-9'), 9n],
		[card('GH-PR-7', 42), 42n],
		[card('GH-PR-7', 0), 7n],
		[card('GH-PR-7', -3), 7n],
		[card('GH-12'), 0n],
		[card('ATEAM-4'), 0n],
		[card('GH-PR-x7'), 0n],
		[card('GH-PR-0'), 0n],
		[card('PR-+0'), 0n],
		[card('GH-PR--5'), 0n],
		[card('GH-PR-+6'), 6n],
		[card('GT-PR-007'), 7n],
		// Number.MAX_SAFE_INTEGER, one past it, and two adjacent IDs a JavaScript Number cannot tell apart.
		[card('GH-PR-9007199254740991'), 9007199254740991n],
		[card('GT-PR-9007199254740992'), 9007199254740992n],
		[card('PR-9007199254740993'), 9007199254740993n],
		// Go's largest int is accepted; one more overflows strconv.Atoi, so Go returns 0.
		[card('GH-PR-9223372036854775807'), 9223372036854775807n],
		[card('GH-PR-9223372036854775808'), 0n],
		[card('GT-PR-9223372036854775808'), 0n],
		[card('PR-99999999999999999999'), 0n]
	];
	for (const [c, want] of nums) {
		expect(cardPRNumber(c), `${c.id} number=${c.number}`).toBe(want);
	}
});

// Labels and ordering keep every digit of a large ID number, and an ID past Go's int range is shown as its ID, as
// the CLI's label does (#476 review R1). Expected labels are the ID digits copied by hand.
// spec: openspec/specs/harness/spec.md#Requirement: Board state and authenticated API access
it('keeps large pull request numbers exact in merge evidence and ordering', () => {
	const pr = (id: string, branch: string): BoardCard =>
		({ id, title: id, column: 'done', type: 'pr', merged: true, head_sha: 'aaaa1111', branch, forge: 'github' }) as BoardCard;
	const wt = (path: string, branch: string) => ({ path, branch, head: 'aaaa1111', dirty: false });
	const items = buildOpsItems({
		mode: 'on',
		forge: { provider: 'github', owner: 'o', repo: 'r' },
		board_synced_at: '2026-12-07T12:00:00Z',
		git: {
			branch: 'main',
			head_sha: 'ffff0000',
			dirty: false,
			worktrees: [wt('/wt/adjacent', 'claude/adjacent'), wt('/wt/overflow', 'claude/overflow'), wt('/wt/max', 'claude/max')]
		},
		cards: [
			pr('GH-PR-9007199254740993', 'claude/adjacent'),
			pr('GH-PR-9007199254740992', 'claude/adjacent'),
			pr('GH-PR-9223372036854775808', 'claude/overflow'),
			pr('GT-PR-9223372036854775807', 'claude/max')
		],
		updated_at: '2026-12-07T12:00:00Z'
	} as Parameters<typeof buildOpsItems>[0]);
	const byPath = Object.fromEntries(items.filter((i) => i.kind === 'worktree').map((i) => [i.path, i]));
	expect(byPath['/wt/adjacent'].mergeEvidence).toBe('Merged via PR #9007199254740993');
	expect(byPath['/wt/adjacent'].prNumber).toBe('PR #9007199254740993');
	expect(byPath['/wt/overflow'].mergeEvidence).toBe('Merged via GH-PR-9223372036854775808');
	expect(byPath['/wt/overflow'].prNumber).toBe('GH-PR-9223372036854775808');
	expect(byPath['/wt/max'].mergeEvidence).toBe('Merged via PR #9223372036854775807');
});

// spec: harness / Board status bar and tabs
it('status counts read every card and gate, whatever the Work filters hide', () => {
	const card = (id: string, column: string): BoardCard => ({ id, title: id, column, type: 'issue' });
	const cards = [card('a', 'in-progress'), card('b', 'in-progress'), card('c', 'in-review'), card('d', 'done'), card('e', 'backlog')];
	const gates: OwnerGate[] = [{ kind: 'needs-decision', label: 'Decision', ref: '#1', facts: [] }];
	// A filter text that matches nothing leaves no filtered card; the bar still counts them all (D5).
	expect(filterCards(cards, { query: 'zzz', agent: 'all', forge: 'all', column: 'all' })).toHaveLength(0);
	expect(statusCounts(cards, gates)).toEqual({ needYou: 1, inProgress: 2, inReview: 1, blocked: 0 });
	expect(statusCounts([], [])).toEqual({ needYou: 0, inProgress: 0, inReview: 0, blocked: 0 });
});

// spec: harness / Board status bar and tabs
it('sync age reads not synced without a sync time and the board relative age with one', () => {
	const now = Date.parse('2026-12-10T12:00:00Z');
	expect(syncAge(undefined, now)).toBe('not synced');
	expect(syncAge('', now)).toBe('not synced');
	expect(syncAge('2026-12-10T11:57:00Z', now)).toBe('synced 3m ago');
	expect(syncAge('2026-12-08T12:00:00Z', now)).toBe('synced 2d ago');
});

// spec: harness / Board status bar and tabs
it('Done shows only on request or when the column filter asks for Done', () => {
	expect(doneShown(false, 'all')).toBe(false);
	expect(doneShown(true, 'all')).toBe(true);
	expect(doneShown(false, 'done')).toBe(true);
	expect(doneShown(false, 'backlog')).toBe(false);
});
