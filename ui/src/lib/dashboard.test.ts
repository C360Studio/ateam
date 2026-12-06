import { expect, it } from 'vitest';
import { approveChange, createApprovals, emptyApprovals, type ApprovalState, createDashboardLoader, createSpecPanel, emptySpecPanel, responseError, createCardPoster, type SpecPanelState } from './dashboard';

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
	expect(await poster.create({}, { title: 'once' })).toEqual({ status: 'busy' });
	release(new Response(JSON.stringify({ id: 'ATEAM-1', title: 'once' }), { status: 200 }));
	expect(await first).toEqual({ status: 'created', card: { id: 'ATEAM-1', title: 'once' } });
	expect(calls).toBe(1);
	// After the first settles, the next submit is sent again, and a refusal carries the server's text.
	const refused = createCardPoster(async () => new Response(JSON.stringify({ error: 'card title is required' }), { status: 400 }));
	expect(await refused.create({}, {})).toEqual({ status: 'failure', error: 'Failed to create card: card title is required (HTTP 400)' });
	expect((await refused.create({}, {})).status).toBe('failure');
});
