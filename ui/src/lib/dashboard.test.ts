import { expect, it, vi } from 'vitest';
import { approveChange, createApprovals, emptyApprovals, type ApprovalState, createDashboardLoader, createSpecPanel, emptySpecPanel, responseError, createCardPoster, createCardMover, settleMove, actionBanner, forRepo, postAction, boardWarnings, type SpecPanelState } from './dashboard';

function deferred() {
	let resolve!: (response: Response) => void;
	let reject!: (error: Error) => void;
	const promise = new Promise<Response>((yes, no) => { resolve = yes; reject = no; });
	return { promise, resolve, reject };
}

// spec: openspec/specs/harness/spec.md#Requirement: Board state and authenticated API access
it.each(['success', 'failure'] as const)('ignores a late %s after another repository load', async (outcome) => {
	const old = deferred();
	const current = deferred();
	const queue = [old, current];
	const loader = createDashboardLoader(() => queue.shift()!.promise);
	const first = loader.load({});
	loader.invalidate();
	const second = loader.load({});
	current.resolve(Response.json({ active_repo: '/new' }));
	expect(await second).toEqual({ status: 'success', payload: { active_repo: '/new' } });
	if (outcome === 'success') old.resolve(Response.json({ active_repo: '/old' }));
	else old.reject(new Error('old request failed'));
	expect(await first).toEqual({ status: 'stale' });
});

// spec: openspec/specs/harness/spec.md#Requirement: Board state and authenticated API access
it('reports the current load failure without returning previous repository data', async () => {
	const loader = createDashboardLoader(async () => new Response('', { status: 403 }));
	expect(await loader.load({})).toEqual({ status: 'failure', error: 'HTTP 403' });
});

function specBody(name: string) {
	return Response.json({ worktree_changes: [{ name, branch: `claude/${name}`, worktree: `/wt/${name}`, completed_tasks: 0, total_tasks: 1 }] });
}

function specHarness(queue: ReturnType<typeof deferred>[]) {
	const published: SpecPanelState[] = [];
	let state = emptySpecPanel;
	const panel = createSpecPanel((next) => {
		state = next;
		published.push(next);
	}, () => queue.shift()!.promise);
	return { panel, published, current: () => state };
}

// spec: openspec/specs/harness/spec.md#Requirement: Board state and authenticated API access
it('clears a completed repository A panel when the repository changes', async () => {
	const a = deferred();
	const { panel, current } = specHarness([a]);
	const load = panel.load({}, current());
	a.resolve(specBody('alpha'));
	await load;
	expect(current().changes.map((c) => c.name)).toEqual(['alpha']);
	panel.reset();
	expect(current()).toEqual(emptySpecPanel);
});

// spec: openspec/specs/harness/spec.md#Requirement: Board state and authenticated API access
it.each(['success', 'failure'] as const)('ignores a late repository A %s after B loads', async (outcome) => {
	const a = deferred();
	const b = deferred();
	const { panel, published, current } = specHarness([a, b]);
	const first = panel.load({}, current());
	panel.reset();
	const second = panel.load({}, current());
	b.resolve(specBody('beta'));
	await second;
	const afterB = published.length;
	if (outcome === 'success') a.resolve(specBody('alpha'));
	else a.reject(new Error('A failed'));
	await first;
	expect(published.length).toBe(afterB);
	expect(current()).toEqual({ ...emptySpecPanel, changes: [expect.objectContaining({ name: 'beta' })] });
});

// spec: openspec/specs/harness/spec.md#Requirement: Board state and authenticated API access
it('keeps the newer refresh when an older one completes last', async () => {
	const older = deferred();
	const newer = deferred();
	const { panel, current } = specHarness([older, newer]);
	const first = panel.load({}, current());
	const second = panel.load({}, current());
	newer.resolve(specBody('newer'));
	await second;
	older.reject(new Error('older failed'));
	await first;
	expect(current()).toEqual({ ...emptySpecPanel, changes: [expect.objectContaining({ name: 'newer' })] });
});

// spec: openspec/specs/harness/spec.md#Requirement: Approve an OpenSpec change from the board
it('posts the change, branch and shown digest, and returns the server error on a stale file', async () => {
	const sent: { url: string; init?: RequestInit }[] = [];
	const answers = [
		Response.json({ change: 'alpha' }),
		Response.json({ error: 'tasks.md: file changed on the forge since it was read; push or pull, refresh, then approve again' }, { status: 409 }),
		new Response('', { status: 502 })
	];
	const fetcher = async (url: RequestInfo | URL, init?: RequestInit) => {
		sent.push({ url: String(url), init });
		return answers.shift()!;
	};
	expect(await approveChange({ 'Content-Type': 'application/json' }, 'alpha', 'claude/alpha', '1cb65e42708c', fetcher)).toBe('');
	expect(sent[0].url).toBe('/api/openspec/approve');
	expect(sent[0].init?.method).toBe('POST');
	expect(JSON.parse(String(sent[0].init?.body))).toEqual({ change: 'alpha', branch: 'claude/alpha', digest: '1cb65e42708c' });
	expect(await approveChange({}, 'alpha', 'claude/alpha', '1cb65e42708c', fetcher)).toMatch(/changed on the forge/);
	expect(await approveChange({}, 'alpha', 'claude/alpha', '1cb65e42708c', fetcher)).toBe('HTTP 502');
});

function approvalHarness(answers: ReturnType<typeof deferred>[]) {
	let state: ApprovalState = emptyApprovals;
	const bodies: unknown[] = [];
	const runner = createApprovals(
		(next) => (state = next),
		(_url: RequestInfo | URL, init?: RequestInit) => {
			bodies.push(JSON.parse(String(init?.body)));
			return answers.shift()!.promise;
		}
	);
	return { runner, current: () => state, bodies };
}

// spec: openspec/specs/harness/spec.md#Requirement: Approve an OpenSpec change from the board
it('clears a completed approval when the repository changes', async () => {
	const a = deferred();
	const { runner, current, bodies } = approvalHarness([a]);
	const done = runner.approve({}, 'alpha', 'claude/alpha', '1cb65e42708c', current());
	a.resolve(Response.json({ change: 'alpha' }));
	expect(await done).toBe(true);
	expect(bodies).toEqual([{ change: 'alpha', branch: 'claude/alpha', digest: '1cb65e42708c' }]);
	expect(current().done['claude/alpha/alpha']).toBe(true);
	runner.reset();
	expect(current()).toEqual(emptyApprovals);
});

// spec: openspec/specs/harness/spec.md#Requirement: Approve an OpenSpec change from the board
it.each(['success', 'failure'] as const)('drops an approval %s that completes after a repository change', async (outcome) => {
	const a = deferred();
	const { runner, current } = approvalHarness([a]);
	const pending = runner.approve({}, 'alpha', 'claude/alpha', '1cb65e42708c', current());
	expect(current().pending).toBe('claude/alpha/alpha');
	runner.reset();
	if (outcome === 'success') a.resolve(Response.json({ change: 'alpha' }));
	else a.resolve(Response.json({ error: 'stale' }, { status: 409 }));
	expect(await pending).toBe(false);
	expect(current()).toEqual(emptyApprovals);
});

// spec: openspec/specs/harness/spec.md#Requirement: Approve an OpenSpec change from the board
it.each([
	['success', 1],
	['failure', 0]
] as const)('moves focus to the row summary only after an approval %s', async (outcome, focused) => {
	const a = deferred();
	const { runner, current } = approvalHarness([a]);
	const summary = { focus: vi.fn() };
	const done = runner.approve({}, 'alpha', 'claude/alpha', '1cb65e42708c', current(), summary);
	expect(summary.focus).not.toHaveBeenCalled();
	if (outcome === 'success') a.resolve(Response.json({ change: 'alpha' }));
	else a.resolve(Response.json({ error: 'stale' }, { status: 409 }));
	expect(await done).toBe(outcome === 'success');
	expect(summary.focus).toHaveBeenCalledTimes(focused);
});

// spec: openspec/specs/harness/spec.md#Requirement: Approve an OpenSpec change from the board
it('moves no focus when the approval completes after a repository change', async () => {
	const a = deferred();
	const { runner, current } = approvalHarness([a]);
	const summary = { focus: vi.fn() };
	const pending = runner.approve({}, 'alpha', 'claude/alpha', '1cb65e42708c', current(), summary);
	runner.reset();
	a.resolve(Response.json({ change: 'alpha' }));
	expect(await pending).toBe(false);
	expect(summary.focus).not.toHaveBeenCalled();
});

// spec: openspec/specs/harness/spec.md#Requirement: Approve an OpenSpec change from the board
it('refuses a second approval while one is pending, since the aria-disabled button still takes clicks', async () => {
	const a = deferred();
	const { runner, current, bodies } = approvalHarness([a]);
	const first = runner.approve({}, 'alpha', 'claude/alpha', '1cb65e42708c', current());
	const whilePending = current();
	expect(await runner.approve({}, 'beta', 'claude/beta', '9f2a1c0d3e4b', whilePending)).toBe(false);
	expect(bodies).toEqual([{ change: 'alpha', branch: 'claude/alpha', digest: '1cb65e42708c' }]);
	expect(current()).toEqual(whilePending);
	a.resolve(Response.json({ change: 'alpha' }));
	expect(await first).toBe(true);
});

// spec: openspec/specs/harness/spec.md#Requirement: Board state and authenticated API access
it('responseError and the state loader surface the server error text', async () => {
	const json = (status: number, body: unknown) =>
		new Response(JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json' } });
	expect(await responseError(json(400, { error: 'card url must be an http or https URL' }))).toBe(
		'card url must be an http or https URL (HTTP 400)'
	);
	expect(await responseError(new Response('<html>bad gateway</html>', { status: 502 }))).toBe('HTTP 502');
	expect(await responseError(json(500, { error: '  ' }))).toBe('HTTP 500');
	const loader = createDashboardLoader(async () => json(500, { error: 'state.json is corrupt' }));
	expect(await loader.load({})).toEqual({ status: 'failure', error: 'state.json is corrupt (HTTP 500)' });
});

// spec: openspec/specs/harness/spec.md#Requirement: Board state and authenticated API access
it('a second card submit while the first is in flight sends no request', async () => {
	let calls = 0;
	let release: (r: Response) => void = () => {};
	const poster = createCardPoster(async () => {
		calls++;
		return new Promise<Response>((resolve) => (release = resolve));
	});
	const first = poster.create({}, { title: 'once' });
	// Started, not awaited, so a second request fails this assertion at once rather than hanging on the fixture.
	const second = poster.create({}, { title: 'once' });
	expect(calls).toBe(1);
	expect(await second).toEqual({ status: 'busy' });
	release(new Response(JSON.stringify({ id: 'ATEAM-1', title: 'once' }), { status: 200 }));
	expect(await first).toEqual({ status: 'ok', data: { id: 'ATEAM-1', title: 'once' } });
	expect(calls).toBe(1);
	// After the first settles, the next submit is sent again, and a refusal carries the server's text.
	const refused = createCardPoster(async () => new Response(JSON.stringify({ error: 'card title is required' }), { status: 400 }));
	expect(await refused.create({}, {})).toEqual({ status: 'failure', error: 'card title is required (HTTP 400)' });
	expect((await refused.create({}, {})).status).toBe('failure');
});

type Deferred = { resolve: (r: Response) => void; reject: (e: Error) => void };
function deferredFetcher() {
	const pending: Deferred[] = [];
	const bodies: unknown[] = [];
	const fetcher = ((_url: string, init?: RequestInit) => {
		bodies.push(JSON.parse(String(init?.body)));
		return new Promise<Response>((resolve, reject) => pending.push({ resolve, reject }));
	}) as typeof fetch;
	return { fetcher, pending, bodies };
}
const ok = (body: unknown) => new Response(JSON.stringify(body), { status: 200 });
const refusedMove = () => new Response(JSON.stringify({ error: 'card "C-1" not found' }), { status: 400 });

// spec: openspec/specs/harness/spec.md#Requirement: Board state and authenticated API access
it('a move of a card whose move is in flight is refused, so no older response lands after a newer one', async () => {
	// The reviewer's sequence: agent codex, choose claude (slow, fails), then gemini before claude settles.
	const published: string[][] = [];
	const { fetcher, pending, bodies } = deferredFetcher();
	const mover = createCardMover((ids) => published.push(ids), fetcher);
	const cards = [
		{ id: 'C-1', title: 't', column: 'backlog', agent: 'codex' },
		{ id: 'C-2', title: 'u', column: 'backlog' }
	] as never[];

	const claude = mover.move({}, 'C-1', 'backlog', 'claude');
	expect(published.at(-1)).toEqual(['C-1']);
	// Started, not awaited: postAction calls the fetcher synchronously, so a second request would already be recorded
	// here, and this assertion fails at once instead of waiting on a response the fixture never releases.
	const geminiPending = mover.move({}, 'C-1', 'backlog', 'gemini');
	expect(bodies).toEqual([{ id: 'C-1', column: 'backlog', agent: 'claude' }]);
	const gemini = await geminiPending;
	expect(gemini).toEqual({ status: 'busy' });
	// The refused second choice shows the stored agent again.
	expect(settleMove(cards, 'C-1', 'agent', gemini)).toEqual({ cards, shown: 'codex' });
	// Another card is not held up, and an omitted agent is sent as omitted.
	const other = mover.move({}, 'C-2', 'in-review');
	expect(bodies[1]).toEqual({ id: 'C-2', column: 'in-review' });
	expect(published.at(-1)).toEqual(['C-1', 'C-2']);

	pending[0].resolve(refusedMove());
	const failed = await claude;
	const settled = settleMove(cards, 'C-1', 'agent', failed);
	expect(settled.shown).toBe('codex');
	expect(settled.cards).toBe(cards);
	expect(settled.banner).toEqual({ kind: 'error', text: 'Failed to move card: card "C-1" not found (HTTP 400)' });
	pending[1].resolve(ok({ id: 'C-2', title: 'u', column: 'in-review' }));
	await other;
	expect(published.at(-1)).toEqual([]);

	// Once settled, the card moves again: the column case of the same family.
	const column = mover.move({}, 'C-1', 'in-review');
	expect(bodies).toHaveLength(3);
	const donePending = mover.move({}, 'C-1', 'done');
	expect(bodies).toHaveLength(3);
	expect(await donePending).toEqual({ status: 'busy' });
	expect(settleMove(cards, 'C-1', 'column', { status: 'busy' }).shown).toBe('backlog');
	pending[2].resolve(ok({ id: 'C-1', title: 't', column: 'in-review', agent: 'codex' }));
	const moved = settleMove(cards, 'C-1', 'column', await column);
	expect(moved.shown).toBe('in-review');
	expect(moved.cards[0]).toEqual({ id: 'C-1', title: 't', column: 'in-review', agent: 'codex' });
	expect(moved.cards[1]).toBe(cards[1]);
	expect(moved.banner).toEqual({ kind: 'notice', text: 'Moved C-1 -> in-review' });
});

// spec: openspec/specs/harness/spec.md#Requirement: Board state and authenticated API access
it('a move that did not happen shows the value the cards hold now, not the one when it began', () => {
	// A dashboard reload while the move was in flight changed the agent to gemini; the failure must show gemini.
	const now = [{ id: 'C-1', title: 't', column: 'in-review', agent: 'gemini' }] as never[];
	const failure = { status: 'failure' as const, error: 'boom' };
	expect(settleMove(now, 'C-1', 'agent', failure).shown).toBe('gemini');
	expect(settleMove(now, 'C-1', 'column', failure).shown).toBe('in-review');
	// An unassigned card shows Unassigned (''); an agent cleared by a successful move shows '' too.
	const unassigned = [{ id: 'C-1', title: 't', column: 'backlog' }] as never[];
	expect(settleMove(unassigned, 'C-1', 'agent', failure).shown).toBe('');
	expect(settleMove(now, 'C-1', 'agent', { status: 'ok', data: { id: 'C-1', title: 't', column: 'in-review' } as never }).shown).toBe('');
});

// spec: openspec/specs/harness/spec.md#Requirement: Board state and authenticated API access
it('a failed action is an error banner with the server text, never a notice', async () => {
	const failing = (async () => new Response(JSON.stringify({ error: 'forge github: 401 bad credentials' }), { status: 502 })) as typeof fetch;
	const sync = await postAction<{ synced?: number }>(failing, '/api/sync', {}, { provider: 'github' });
	expect(actionBanner(sync, 'Forge sync failed (github)', (d) => `Synced ${d.synced ?? 0}`)).toEqual({
		kind: 'error',
		text: 'Forge sync failed (github): forge github: 401 bad credentials (HTTP 502)'
	});
	const offline = (async () => {
		throw new TypeError('Failed to fetch');
	}) as typeof fetch;
	const mode = await postAction(offline, '/api/mode', {}, { mode: 'on' });
	expect(actionBanner(mode, 'Failed to switch discipline mode', () => 'switched')).toEqual({
		kind: 'error',
		text: 'Failed to switch discipline mode: Failed to fetch'
	});
	const synced = await postAction<{ synced?: number }>(async () => ok({ synced: 3 }), '/api/sync', {}, {});
	expect(actionBanner(synced, 'Forge sync failed (github)', (d) => `Synced ${d.synced ?? 0} items`)).toEqual({
		kind: 'notice',
		text: 'Synced 3 items'
	});
});

// spec: openspec/specs/harness/spec.md#Requirement: Board state and authenticated API access
it('an action result for a repository the user has left is discarded', async () => {
	let repo = 'repo-a';
	let release: (v: string) => void = () => {};
	const pending = forRepo(() => repo, 'repo-a', new Promise<string>((r) => (release = r)));
	repo = 'repo-b';
	release('failure for repo-a');
	expect(await pending).toBeUndefined();
	expect(await forRepo(() => repo, 'repo-b', Promise.resolve('kept'))).toBe('kept');
});

// spec: openspec/specs/harness/spec.md#Requirement: Board state and authenticated API access
it('each recorded state error is shown as a warning', () => {
	const base = { mode: 'on', forge: {}, git: {}, cards: [], updated_at: '' } as never as Parameters<typeof boardWarnings>[0] & object;
	expect(boardWarnings(base)).toEqual([]);
	expect(boardWarnings(undefined)).toEqual([]);
	expect(
		boardWarnings({ ...base, board_sync_error: 'dial tcp: refused', status_write_error: 'ateam/handoff 403', hold_scan_error: 'invalid UTF-8' })
	).toEqual([
		'Forge board sync failed: dial tcp: refused',
		'Commit status write failed: ateam/handoff 403',
		'Hold scan failed, hold status unavailable: invalid UTF-8'
	]);
	expect(boardWarnings({ ...base, status_write_error: 'x' })).toEqual(['Commit status write failed: x']);
	expect(boardWarnings({ ...base, hold_scan_error: 'y' })).toEqual(['Hold scan failed, hold status unavailable: y']);
});
