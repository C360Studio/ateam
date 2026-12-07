import type { BoardCard, DashboardPayload, WorktreeChange } from './board';

type LoadResult =
	| { status: 'success'; payload: DashboardPayload }
	| { status: 'failure'; error: string }
	| { status: 'stale' };

// responseError returns the server's {"error": ...} text for a non-2xx response, else `HTTP <status>`, so a
// refused write shows why it was refused (#473).
export async function responseError(response: Response): Promise<string> {
	try {
		const body = await response.json();
		if (body && typeof body.error === 'string' && body.error.trim()) {
			return `${body.error.trim()} (HTTP ${response.status})`;
		}
	} catch {
		// not JSON: fall through to the status
	}
	return `HTTP ${response.status}`;
}

export type ActionResult<T> = { status: 'ok'; data: T } | { status: 'failure'; error: string };

// postAction POSTs JSON and settles to the response data or the server's error text; a network failure is a failure
// too, so no caller can mistake one for success (#473).
export async function postAction<T>(
	fetcher: typeof fetch,
	url: string,
	headers: Record<string, string>,
	body: unknown
): Promise<ActionResult<T>> {
	try {
		const res = await fetcher(url, { method: 'POST', headers, body: JSON.stringify(body) });
		if (!res.ok) return { status: 'failure', error: await responseError(res) };
		return { status: 'ok', data: (await res.json()) as T };
	} catch (error) {
		return { status: 'failure', error: error instanceof Error ? error.message : 'request failed' };
	}
}

export interface Banner {
	kind: 'error' | 'notice';
	text: string;
}

// actionBanner puts a settled action in the banner it belongs in: a failure is an error carrying the server's text,
// never a transient notice (#473).
export function actionBanner<T>(result: ActionResult<T>, failure: string, success: (data: T) => string): Banner {
	return result.status === 'ok'
		? { kind: 'notice', text: success(result.data) }
		: { kind: 'error', text: `${failure}: ${result.error}` };
}

// forRepo resolves to pending's value only while the selected repository is still the one the action started on;
// a result for a repository the user has since left is discarded (undefined).
export async function forRepo<T>(current: () => string | undefined, selected: string, pending: Promise<T>): Promise<T | undefined> {
	const value = await pending;
	return current() === selected ? value : undefined;
}

// createCardPoster sends one POST /api/cards at a time: a second submit while the first is in flight returns
// 'busy' without a request, so a double click cannot mint two ATEAM-N cards (#473).
export function createCardPoster(fetcher: typeof fetch = fetch) {
	let inFlight = false;
	return {
		async create(headers: Record<string, string>, body: Partial<BoardCard>): Promise<{ status: 'busy' } | ActionResult<BoardCard>> {
			if (inFlight) return { status: 'busy' };
			inFlight = true;
			try {
				return await postAction<BoardCard>(fetcher, '/api/cards', headers, body);
			} finally {
				inFlight = false;
			}
		}
	};
}

// createCardMover allows one move per card at a time (#473 review): a second move of a card whose move is in flight
// returns 'busy' without a request, so an older response can never land after a newer one. publish receives the
// card IDs in flight, for disabling their selects in every view.
export function createCardMover(publish: (moving: string[]) => void = () => {}, fetcher: typeof fetch = fetch) {
	const inFlight = new Set<string>();
	return {
		async move(
			headers: Record<string, string>,
			id: string,
			column: string,
			agent?: string
		): Promise<{ status: 'busy' } | ActionResult<BoardCard>> {
			if (inFlight.has(id)) return { status: 'busy' };
			inFlight.add(id);
			publish([...inFlight]);
			try {
				return await postAction<BoardCard>(fetcher, '/api/cards/move', headers, { id, column, agent });
			} finally {
				inFlight.delete(id);
				publish([...inFlight]);
			}
		}
	};
}

// settleMove applies a move's outcome to the cards and says what the select for field must show: the moved card's
// value on success, else the card's value as the cards hold it now (not as it was when the move began), so a select
// never shows a move that did not happen (#473).
export function settleMove(
	cards: BoardCard[],
	id: string,
	field: 'agent' | 'column',
	result: { status: 'busy' } | ActionResult<BoardCard>
): { cards: BoardCard[]; shown: string; banner?: Banner } {
	if (result.status === 'ok') {
		const moved = result.data;
		return {
			cards: cards.map((c) => (c.id === moved.id ? moved : c)),
			shown: moved[field] ?? '',
			banner: { kind: 'notice', text: `Moved ${id} -> ${moved.column}` }
		};
	}
	const shown = cards.find((c) => c.id === id)?.[field] ?? '';
	if (result.status === 'busy') return { cards, shown };
	return { cards, shown, banner: actionBanner(result, 'Failed to move card', () => '') };
}

// boardWarnings lists the state's recorded failures, each shown as a warning until the server clears it (#473).
export function boardWarnings(state?: DashboardPayload['state']): string[] {
	if (!state) return [];
	const warnings: string[] = [];
	if (state.board_sync_error) warnings.push(`Forge board sync failed: ${state.board_sync_error}`);
	if (state.status_write_error) warnings.push(`Commit status write failed: ${state.status_write_error}`);
	if (state.hold_scan_error) warnings.push(`Hold scan failed, hold status unavailable: ${state.hold_scan_error}`);
	return warnings;
}

// A repository change invalidates responses already in flight, including failures.
export function createDashboardLoader(fetcher: typeof fetch = fetch) {
	let generation = 0;
	return {
		invalidate() { generation++; },
		async load(headers: Record<string, string>): Promise<LoadResult> {
			const request = ++generation;
			try {
				const response = await fetcher('/api/state', { headers });
				if (!response.ok) throw new Error(await responseError(response));
				const payload: DashboardPayload = await response.json();
				return request === generation ? { status: 'success', payload } : { status: 'stale' };
			} catch (error) {
				return request === generation
					? { status: 'failure', error: error instanceof Error ? error.message : 'Failed to load state' }
					: { status: 'stale' };
			}
		}
	};
}

export interface SpecPanelState {
	changes: WorktreeChange[];
	skipped: string[];
	loading: boolean;
	error: string;
}

export const emptySpecPanel: SpecPanelState = { changes: [], skipped: [], loading: false, error: '' };

// Like the dashboard loader: reset() on a repository change drops every request in flight, and only the latest
// load may publish rows, loading or an error, so one repository's proposals never show under another (#181).
export function createSpecPanel(publish: (state: SpecPanelState) => void, fetcher: typeof fetch = fetch) {
	let generation = 0;
	return {
		reset() {
			generation++;
			publish(emptySpecPanel);
		},
		async load(headers: Record<string, string>, current: SpecPanelState) {
			const request = ++generation;
			publish({ ...current, loading: true, error: '' });
			try {
				const response = await fetcher('/api/openspec', { headers });
				if (!response.ok) throw new Error(`HTTP ${response.status}`);
				const body: { worktree_changes?: WorktreeChange[]; worktree_skipped?: string[] } = await response.json();
				if (request !== generation) return;
				publish({ changes: body.worktree_changes ?? [], skipped: body.worktree_skipped ?? [], loading: false, error: '' });
			} catch (error) {
				if (request !== generation) return;
				publish({
					...emptySpecPanel,
					error: error instanceof Error ? error.message : 'Failed to load in-flight changes'
				});
			}
		}
	};
}

// Approves a change holding on OPEN-Q through POST /api/openspec/approve (#181) and returns "" on success, else the
// server's error text: a 409 means the forge copy differs from the digest shown (#464) or changed after it was read.
// digest is the change's approval.current, the digest of the proposal.md and design.md the panel read from disk.
export async function approveChange(
	headers: Record<string, string>,
	change: string,
	branch: string,
	digest: string,
	fetcher: typeof fetch = fetch
): Promise<string> {
	try {
		const response = await fetcher('/api/openspec/approve', {
			method: 'POST',
			headers,
			body: JSON.stringify({ change, branch, digest })
		});
		if (response.ok) return '';
		const body: { error?: string } = await response.json().catch(() => ({}));
		return body.error || `HTTP ${response.status}`;
	} catch (error) {
		return error instanceof Error ? error.message : 'Approve failed';
	}
}

export interface ApprovalState {
	pending: string; // "<branch>/<change>" while its request runs
	done: Record<string, boolean>; // approved on the forge, waiting for that worktree's pull
	errors: Record<string, string>;
}

export const emptyApprovals: ApprovalState = { pending: '', done: {}, errors: {} };

// Approval results belong to the repository they were sent for: reset() on a repository change clears them and
// drops any approval still in flight, like createSpecPanel. The Approve button is aria-disabled, not disabled, while
// one runs so it keeps keyboard focus (#622), so a click then still arrives here and is refused. On success the
// button unmounts, so focus moves to returnTo (the change's <summary>, which stays rendered).
export function createApprovals(publish: (state: ApprovalState) => void, fetcher: typeof fetch = fetch) {
	let generation = 0;
	return {
		reset() {
			generation++;
			publish(emptyApprovals);
		},
		async approve(
			headers: Record<string, string>,
			change: string,
			branch: string,
			digest: string,
			current: ApprovalState,
			returnTo?: { focus(): void } | null
		) {
			if (current.pending) return false;
			const request = generation;
			const key = `${branch}/${change}`;
			publish({ ...current, pending: key });
			const error = await approveChange(headers, change, branch, digest, fetcher);
			if (request !== generation) return false;
			publish({ pending: '', done: { ...current.done, [key]: !error }, errors: { ...current.errors, [key]: error } });
			if (!error) returnTo?.focus();
			return !error;
		}
	};
}
