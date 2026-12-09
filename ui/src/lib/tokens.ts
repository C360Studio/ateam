// Per-run token counts (#745): types mirroring internal/usage/tokens.go and pure formatting for the selected
// worktree. A count the host did not record renders "unknown", never 0; a recorded 0 renders 0 (design D6).
import { relativeAge } from './board';
import { createJsonLoader, hostName, usageHosts } from './usage';

export interface TokenHost {
	host: string;
	status: string;
	reason?: string;
	source?: string;
	stability?: string;
	read_at?: string;
	sessions?: number;
	input_tokens?: number;
	cache_creation_input_tokens?: number;
	cache_read_input_tokens?: number;
	cached_input_tokens?: number;
	output_tokens?: number;
}

export interface WorktreeTokens {
	path: string;
	hosts: TokenHost[];
}

export interface TokenReport {
	worktrees: WorktreeTokens[];
}

export type TokenState = { report: TokenReport } | { error: string };

export interface TokenFigure {
	label: string;
	value: string;
}

export interface TokenRow {
	key: string;
	name: string;
	known: boolean;
	reason?: string;
	source?: string;
	stability?: string;
	age?: string;
	sessions?: string;
	figures: TokenFigure[];
	note?: string;
}

// Each host's counts as it recorded them (design D6): Codex's cached input is part of its input.
const hostFigures: Record<string, [keyof TokenHost, string][]> = {
	claude: [
		['input_tokens', 'input'],
		['cache_creation_input_tokens', 'cache write'],
		['cache_read_input_tokens', 'cache read'],
		['output_tokens', 'output']
	],
	codex: [
		['input_tokens', 'input'],
		['cached_input_tokens', 'of which cached'],
		['output_tokens', 'output']
	]
};

// Claude Code deletes old transcripts, so its counts are totals of the ones it still keeps (design D1).
export const retainedNote = 'totals of the transcripts Claude Code still keeps, not lifetime spending';

export function formatCount(v: unknown): string {
	return typeof v === 'number' && Number.isSafeInteger(v) && v >= 0 ? v.toLocaleString('en-US') : 'unknown';
}

function unknownRows(reason: string): TokenRow[] {
	return usageHosts.map((key) => ({ key, name: hostName(key), known: false, reason, figures: [] }));
}

// tokenRows is one row per host, in the report's fixed order, for the worktree at path. A failed request, or a
// report without that worktree, lists the four hosts as unknown with the reason.
export function tokenRows(state: TokenState | undefined, path: string, now: number): TokenRow[] {
	if (!state) return unknownRows('loading');
	if ('error' in state) return unknownRows(state.error);
	const wt = state.report.worktrees.find((w) => w.path === path);
	if (!wt) return unknownRows('no token report for this worktree');
	return wt.hosts.map((h) => {
		const base = { key: h.host, name: hostName(h.host), source: h.source, stability: h.stability };
		if (h.status !== 'ok') return { ...base, known: false, reason: h.reason || 'no reading', figures: [] };
		const figures = (hostFigures[h.host] ?? []).map(([field, label]) => ({ label, value: formatCount(h[field]) }));
		const n = h.sessions ?? 0;
		return {
			...base,
			known: true,
			age: relativeAge(h.read_at, now),
			sessions: `${n} session${n === 1 ? '' : 's'}`,
			figures,
			note: h.host === 'claude' ? retainedNote : undefined
		};
	});
}

export function createTokensLoader(publish: (state: TokenState) => void, fetcher: typeof fetch = fetch) {
	const check = (body: unknown) =>
		body && Array.isArray((body as TokenReport).worktrees) ? undefined : 'token response has no worktree list';
	return createJsonLoader<TokenReport>('/api/tokens', check, publish, fetcher);
}
