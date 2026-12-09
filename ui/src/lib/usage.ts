// Subscription usage panel (#744): types mirroring internal/usage/usage.go, pure formatting, a loader and the
// visible-only refresh. Every missing value renders as "unknown", never as a number (HAAG R4).
import { responseError } from './dashboard';
import { relativeAge } from './board';

export interface UsageWindow {
	group?: string;
	window?: string;
	window_minutes?: number;
	remaining_fraction?: number;
	used_percent?: number;
	resets_at?: string;
}

export interface UsageHost {
	host: string;
	status: string;
	reason?: string;
	source?: string;
	stability?: string;
	read_at?: string;
	plan_type?: string;
	windows?: UsageWindow[];
}

export interface UsageReport {
	hosts: UsageHost[];
}

// UsageState is the latest successful report or the latest request error, never both (design D4(b)).
export type UsageState = { report: UsageReport } | { error: string };

export interface WindowRow {
	label: string;
	figure: string;
	exact?: string;
	reset: string;
	resetAt?: string;
}

export interface HostRow {
	key: string;
	name: string;
	known: boolean;
	reason?: string;
	source?: string;
	stability?: string;
	age?: string;
	plan?: string;
	windows: WindowRow[];
}

// The hosts /api/usage always lists, in its order (#742 D5); used to show four unknowns when the request fails.
export const usageHosts = ['claude', 'codex', 'antigravity', 'gemini'];

const hostNames: Record<string, string> = {
	claude: 'Claude Code',
	codex: 'Codex',
	antigravity: 'Antigravity',
	gemini: 'Gemini CLI'
};

export function hostName(host: string): string {
	return hostNames[host] ?? host;
}

function isNumber(v: unknown): v is number {
	return typeof v === 'number' && Number.isFinite(v);
}

// windowLabel names a window as its host did (group, then name) and adds its length when the host gave one, so
// Codex's "primary" still says how long its window is; a window with neither reads "window".
export function windowLabel(w: UsageWindow): string {
	const parts = [w.group, w.window];
	if (isNumber(w.window_minutes) && w.window_minutes > 0) {
		const m = w.window_minutes;
		parts.push(m % 1440 === 0 ? `${m / 1440}d` : m % 60 === 0 ? `${m / 60}h` : `${m} min`);
	}
	return parts.filter(Boolean).join(' · ') || 'window';
}

// windowFigure keeps each host's own quantity (design D3): a remaining share reads "left", a used share "used",
// unclamped; the exact value goes in a title. A window with neither is unknown.
export function windowFigure(w: UsageWindow): { figure: string; exact?: string } {
	if (isNumber(w.remaining_fraction)) {
		return { figure: `${Math.round(w.remaining_fraction * 100)}% left`, exact: `remaining fraction ${w.remaining_fraction}` };
	}
	if (isNumber(w.used_percent)) {
		return { figure: `${Math.round(w.used_percent)}% used`, exact: `used percent ${w.used_percent}` };
	}
	return { figure: 'unknown' };
}

export function windowReset(w: UsageWindow): { reset: string; resetAt?: string } {
	const t = w.resets_at ? Date.parse(w.resets_at) : NaN;
	if (Number.isNaN(t)) return { reset: 'reset unknown' };
	const when = new Intl.DateTimeFormat(undefined, { dateStyle: 'medium', timeStyle: 'short' }).format(t);
	return { reset: `resets ${when}`, resetAt: w.resets_at };
}

// hostRows turns the panel state into one row per host. A failed request lists the four known hosts as unknown
// with the request error; no earlier report survives it (design D4(b)).
export function hostRows(state: UsageState | undefined, now: number): HostRow[] {
	if (!state) return usageHosts.map((key) => ({ key, name: hostName(key), known: false, reason: 'loading', windows: [] }));
	if ('error' in state) {
		return usageHosts.map((key) => ({ key, name: hostName(key), known: false, reason: state.error, windows: [] }));
	}
	return state.report.hosts.map((h) => {
		const windows = (h.windows ?? []).map((w) => ({ label: windowLabel(w), ...windowFigure(w), ...windowReset(w) }));
		const base = { key: h.host, name: hostName(h.host), source: h.source, stability: h.stability };
		if (h.status !== 'ok' || windows.length === 0) {
			return { ...base, known: false, reason: h.reason || (h.status === 'ok' ? 'no windows reported' : 'no reading'), windows: [] };
		}
		return { ...base, known: true, age: relativeAge(h.read_at, now), plan: h.plan_type, windows };
	});
}

// createJsonLoader fetches url and publishes the result as the whole panel state: the checked body, or the request
// error alone, so no earlier report survives a failure (design D4(b)). Like the dashboard loader, only the latest
// request may publish, since a visibility-return load can overlap a scheduled one. check returns an error message
// for a body that is not a report.
export function createJsonLoader<T>(
	url: string,
	check: (body: unknown) => string | undefined,
	publish: (state: { report: T } | { error: string }) => void,
	fetcher: typeof fetch = fetch
) {
	let generation = 0;
	return {
		async load(headers: Record<string, string>): Promise<void> {
			const request = ++generation;
			let state: { report: T } | { error: string };
			try {
				const response = await fetcher(url, { headers });
				if (!response.ok) throw new Error(await responseError(response));
				const body = await response.json();
				const problem = check(body);
				if (problem) throw new Error(problem);
				state = { report: body as T };
			} catch (error) {
				state = { error: error instanceof Error ? error.message : `Failed to load ${url}` };
			}
			if (request === generation) publish(state);
		}
	};
}

export function createUsageLoader(publish: (state: UsageState) => void, fetcher: typeof fetch = fetch) {
	const check = (body: unknown) =>
		body && Array.isArray((body as UsageReport).hosts) ? undefined : 'usage response has no host list';
	return createJsonLoader<UsageReport>('/api/usage', check, publish, fetcher);
}

export const usageRefreshMs = 60_000;

export interface RefreshEnv {
	document: {
		readonly visibilityState: string;
		addEventListener(type: 'visibilitychange', listener: () => void): void;
		removeEventListener(type: 'visibilitychange', listener: () => void): void;
	};
	setInterval: (fn: () => void, ms: number) => unknown;
	clearInterval: (id: unknown) => void;
}

// startUsageRefresh loads now when the page is visible, then every 60 s while it stays visible (the server keeps
// a reading that long), and at once when it becomes visible again; tick runs on every interval so ages advance.
// The returned function removes the interval and the listener (design D2).
export function startUsageRefresh(env: RefreshEnv, load: () => void, tick: () => void = () => {}): () => void {
	const visible = () => env.document.visibilityState === 'visible';
	const onVisibility = () => {
		if (visible()) {
			tick();
			load();
		}
	};
	env.document.addEventListener('visibilitychange', onVisibility);
	const id = env.setInterval(() => {
		tick();
		if (visible()) load();
	}, usageRefreshMs);
	if (visible()) load();
	return () => {
		env.clearInterval(id);
		env.document.removeEventListener('visibilitychange', onVisibility);
	};
}
