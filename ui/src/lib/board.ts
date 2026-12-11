export interface BoardCard {
	id: string;
	number?: number;
	title: string;
	column: string;
	type: string;
	merged?: boolean;
	head_sha?: string;
	labels?: string[];
	agent?: string;
	branch?: string;
	spec?: string;
	milestone?: string;
	hold_reason?: string;
	decision?: string;
	forge?: string;
	url?: string;
	updated_at?: string;
	/** Newest review record and the REQUEST CHANGES records the last sync read on an open PR with a worktree. */
	review?: { verdict?: string; sha?: string };
	rejections?: { url?: string }[];
	rounds_continue?: number;
	/** Lowercased sha the newest `gate-change-approved:` comment names, as scripts/gate-files.sh reads it (#741). */
	gate_approved_sha?: string;
	rulings?: Ruling[];
}

/** A judge ruling comment: first line `Question:`, an unfenced `Ruling:` line (#741 D5). */
export interface Ruling {
	question: string;
	ruling: string;
	url?: string;
	at?: string;
}

export interface Handoff {
	goal: string;
	addresses: string;
	constraints: string;
	done_when: string;
	checks_to_run: string;
	agent?: string;
	branch: string;
	checkpoint_sha: string;
	dirty: boolean;
	auto_compacted?: boolean;
	updated_at?: string;
}

/** A worktree's writer lease as `ReadWriterStatus` classifies it (`/api/state` `sessions`, #273). */
export interface SessionLease {
	state: 'live' | 'stale' | 'unknown' | 'none' | string;
	reason: string;
	agent?: string;
	session_id?: string;
	pid?: number;
	last_seen?: string;
}

export interface SessionHandoff extends Handoff {
	key: string;
	stale_reasons?: string[];
}

/** One worktree's session facts, computed by the server from the selected checkout (#273). */
export interface WorktreeSession {
	path: string;
	branch: string;
	lease: SessionLease;
	lease_place?: string;
	handoffs?: SessionHandoff[];
	handoff_error?: string;
	pr_status: string;
	prune: { owner?: string; candidate: boolean; reason: string; checkout: string; command?: string };
	/** Gate files the open PR on this branch changes at the forge head `gate_head`; unknown is never "none" (#741). */
	gate_files?: string[];
	gate_head?: string;
	gate_files_unknown?: boolean;
}

export interface Worktree {
	path: string;
	head: string;
	branch: string;
	agent?: string;
	subject?: string;
	dirty?: boolean;
	ahead_count?: number;
	behind_count?: number;
	merged_into_main?: boolean;
}

export interface GitStatus {
	branch: string;
	head_sha: string;
	dirty: boolean;
	dirty_files?: string[];
	remote_url?: string;
	user_name?: string;
	user_email?: string;
	worktrees?: Worktree[];
}

export interface ShortcutItem {
	file: string;
	line: number;
	limit: string;
	revisit_trigger: string;
	raw: string;
}

export interface HoldItem {
	file: string;
	line: number;
	task_number?: string;
	text: string;
}

export interface OpenSpecCaveat {
	marker: string;
	line: number;
	text: string;
}

export interface OpenSpecChange {
	name: string;
	completed_tasks: number;
	total_tasks: number;
	caveats?: OpenSpecCaveat[];
	stray_holds?: number[];
	approved_by?: string;
	approval?: { name?: string; digest?: string; current?: string; state?: string; file?: string; at?: string };
}

/** An in-flight change as one worktree's branch holds it (`/api/openspec` `worktree_changes`, #181). */
export interface WorktreeChange extends OpenSpecChange {
	branch: string;
	worktree: string;
	proposal?: string;
}

export interface SpecPanelRow {
	change: WorktreeChange;
	openQ: boolean;
	prUrl?: string;
}

/**
 * Orders the spec panel: changes holding on OPEN-Q first, then by name and branch. A row links to the pull
 * request card on the change's branch, preferring an unmerged one, and has no link when no card has that branch.
 */
export function specPanelRows(changes: WorktreeChange[], cards: BoardCard[]): SpecPanelRow[] {
	const rows = changes.map((change) => {
		const prs = cards.filter((c) => c.type === 'pr' && c.url && c.branch === change.branch);
		const pr = prs.find((c) => !c.merged) ?? prs[0];
		return {
			change,
			openQ: (change.caveats ?? []).some((c) => c.marker === 'OPEN-Q'),
			prUrl: pr?.url
		};
	});
	return rows.sort(
		(a, b) =>
			Number(b.openQ) - Number(a.openQ) ||
			a.change.name.localeCompare(b.change.name) ||
			a.change.branch.localeCompare(b.change.branch)
	);
}

export interface OpenSpecScenario {
	name: string;
	steps?: string[];
}

export interface OpenSpecRequirement {
	id: string;
	name: string;
	spec: string;
	statement: string;
	scenarios?: OpenSpecScenario[];
}

export interface OpenSpecSpec {
	name: string;
	path: string;
	purpose: string;
	requirements?: OpenSpecRequirement[];
}

export interface ForgeConfig {
	provider: string;
	base_url?: string;
	owner?: string;
	repo?: string;
}

export interface TaskTarget {
	name: string;
	desc: string;
}

export interface ConfiguredModel {
	model: string;
	provider: string;
	effort: string;
}

export interface LiveGate {
	tiers: { frontier?: string[]; workhorse?: string[]; light?: string[] };
	cross_provider: boolean;
	hold_my_beer: boolean;
	review_launch: string;
}

export interface ModelRouting {
	status: 'live' | 'eligible' | 'blocked' | 'unconfigured' | 'invalid' | 'unavailable';
	reason?: string;
	developer?: ConfiguredModel;
	reviewer?: ConfiguredModel;
	policy_digest?: string;
	gate?: LiveGate;
}

export interface RepoEntry {
	id: string;
	name: string;
	path: string;
	active: boolean;
}

export interface DashboardPayload {
	model_routing?: ModelRouting;
	state: {
		mode: string;
		forge: ForgeConfig;
		forges?: ForgeConfig[];
		last_handoff?: Handoff;
		handoffs?: Record<string, Handoff>;
		git: GitStatus;
		cards: BoardCard[];
		board_synced_at?: string;
		board_sync_error?: string;
		status_write_error?: string;
		hold_scan_error?: string;
		shortcuts?: ShortcutItem[];
		holds?: HoldItem[];
		openspec_queue?: OpenSpecChange[];
		openspec_specs?: OpenSpecSpec[];
		updated_at: string;
	};
	pickup_text: string;
	tasks: TaskTarget[];
	repos?: RepoEntry[];
	active_repo?: string;
	sessions?: WorktreeSession[];
}

export const BOARD_COLUMNS = [
	{ id: 'needs-decision', label: 'Needs Decision', accent: '#f97316' },
	{ id: 'backlog', label: 'Backlog', accent: '#64748b' },
	{ id: 'in-progress', label: 'In Progress', accent: '#3b82f6' },
	{ id: 'in-review', label: 'In Review', accent: '#a855f7' },
	{ id: 'blocked', label: 'Blocked / Hold', accent: '#ef4444' },
	{ id: 'done', label: 'Done', accent: '#10b981' }
] as const;

export interface FilterCriteria {
	query: string;
	agent: string;
	forge: string;
	column: string;
}

export function filterCards(cards: BoardCard[], filter: FilterCriteria): BoardCard[] {
	const q = filter.query.trim().toLowerCase();
	return cards.filter((c) => {
		if (filter.agent && filter.agent !== 'all' && (c.agent || 'unassigned') !== filter.agent) {
			return false;
		}
		if (filter.forge && filter.forge !== 'all' && (c.forge || 'local') !== filter.forge) {
			return false;
		}
		if (filter.column && filter.column !== 'all' && c.column !== filter.column) {
			return false;
		}
		if (!q) {
			return true;
		}
		const haystack = [
			c.id,
			c.title,
			c.branch || '',
			c.agent || '',
			c.milestone || '',
			c.hold_reason || '',
			...(c.labels || [])
		]
			.join(' ')
			.toLowerCase();
		return haystack.includes(q);
	});
}

export function groupCardsByColumn(cards: BoardCard[]): Record<string, BoardCard[]> {
	const grouped: Record<string, BoardCard[]> = {};
	for (const col of BOARD_COLUMNS) {
		grouped[col.id] = [];
	}
	for (const card of cards) {
		const key = grouped[card.column] ? card.column : 'backlog';
		grouped[key].push(card);
	}
	return grouped;
}

export interface UserBadge {
	name: string;
	email: string;
	initials: string;
}

export function formatUserBadge(git?: Partial<GitStatus>): UserBadge {
	const email = git?.user_email?.trim() ?? '';
	let name = git?.user_name?.trim() ?? '';
	if (!name && email.includes('@')) {
		name = email.split('@')[0].trim();
	}
	if (!name) {
		name = 'Local User';
	}
	const parts = name.split(/[\s._-]+/).filter(Boolean);
	let initials = 'LU';
	if (parts.length >= 2) {
		initials = (parts[0][0] + parts[parts.length - 1][0]).toUpperCase();
	} else if (parts.length === 1) {
		initials = parts[0].slice(0, 2).toUpperCase();
	}
	return { name, email, initials };
}

export function resolveConfiguredForges(
	primary?: ForgeConfig,
	forges?: ForgeConfig[]
): ForgeConfig[] {
	const out: ForgeConfig[] = [];
	const seen = new Set<string>();
	const add = (f?: ForgeConfig) => {
		const p = f?.provider?.trim().toLowerCase() ?? '';
		if ((p !== 'github' && p !== 'gitea') || seen.has(p)) {
			return;
		}
		seen.add(p);
		out.push({
			provider: p,
			base_url: f?.base_url,
			owner: f?.owner,
			repo: f?.repo
		});
	};
	for (const f of forges ?? []) {
		add(f);
	}
	add(primary);
	return out;
}

export type WorktreeMergeStatus = 'merged' | 'active' | 'closed-unmerged' | 'unknown';

export interface OpsItem {
	id: string;
	kind: 'worktree' | 'claim';
	agent: string;
	branch: string;
	head: string;
	dirty: boolean | null;
	path?: string;
	title: string;
	cardId?: string;
	statusColumn?: string;
	prNumber?: string;
	prUrl?: string;
	mergeStatus?: WorktreeMergeStatus;
	mergeEvidence?: string;
	/** Factual fields: card, git and forge only, never handoff text (#273 D2). */
	goal: string;
	addresses: string;
	constraints: string;
	writerStatus: string;
	drifted: boolean;
	/** Agent-written: rendered only inside the labelled handoff region. */
	handoffs: SessionHandoff[];
	session?: WorktreeSession;
}

// sameCommitSHA, isPRCard and cardPRNumber follow SameCommitSHA, isPRCard and cardPRNumber in
// internal/state/state.go, so the board and the CLI classify a worktree's pull request alike (#476).
export function sameCommitSHA(a?: string, b?: string): boolean {
	const ca = a?.trim().toLowerCase() ?? '';
	const cb = b?.trim().toLowerCase() ?? '';
	if (!ca || !cb || ca === 'uncommitted' || cb === 'uncommitted') {
		return ca === cb;
	}
	return ca.startsWith(cb) || cb.startsWith(ca);
}

function isPRCard(c: BoardCard): boolean {
	return c.type === 'pr' || c.id.includes('-PR-') || c.id.startsWith('PR-');
}

// goMaxInt is the largest Go int on the 64-bit platforms ateam ships for; strconv.Atoi rejects larger values.
const goMaxInt = 9223372036854775807n;

// cardPRNumber returns the card's pull request number, 0n for none. It is a bigint so an ID number above
// Number.MAX_SAFE_INTEGER keeps every digit in labels and ordering, as Go's int does (#476).
export function cardPRNumber(c: BoardCard): bigint {
	if (c.number && Number.isInteger(c.number) && c.number > 0) return BigInt(c.number);
	for (const prefix of ['GH-PR-', 'GT-PR-', 'PR-']) {
		if (!c.id.startsWith(prefix)) continue;
		const raw = c.id.slice(prefix.length);
		// Go's strconv.Atoi: an optional sign and decimal digits only, within int range.
		if (!/^[+-]?\d+$/.test(raw)) continue;
		const n = BigInt(raw);
		if (n > 0n && n <= goMaxInt) return n;
	}
	return 0n;
}

function formatPRLabel(c: BoardCard): string {
	const num = cardPRNumber(c);
	return num ? `PR #${num}` : c.id;
}

function selectDoneBranchPR(
	branchPRs: BoardCard[],
	wtHead: string | undefined,
	wantMerged: boolean
): BoardCard | undefined {
	const head = wtHead?.trim() ?? '';
	const better = (cand: BoardCard, cur?: BoardCard) => {
		if (!cur) return true;
		const candNum = cardPRNumber(cand);
		const curNum = cardPRNumber(cur);
		if (candNum !== curNum) return candNum > curNum;
		return true;
	};
	let headMatched: BoardCard | undefined;
	let fallback: BoardCard | undefined;
	for (const c of branchPRs) {
		if (c.column !== 'done' || Boolean(c.merged) !== wantMerged) continue;
		if (head && c.head_sha && sameCommitSHA(head, c.head_sha)) {
			if (better(c, headMatched)) headMatched = c;
		} else if (better(c, fallback)) {
			fallback = c;
		}
	}
	return headMatched ?? fallback;
}

function classifyWorktreeMergeStatus(
	wt: Worktree,
	cards: BoardCard[],
	state: DashboardPayload['state']
): { mergeStatus: WorktreeMergeStatus; mergeEvidence?: string } {
	const branch = wt.branch || 'detached';
	if (branch === 'main' || branch === 'master' || branch === 'detached') {
		return { mergeStatus: 'active' };
	}
	const branchPRs = cards.filter((c) => isPRCard(c) && c.branch === branch);
	if (branchPRs.some((c) => c.column !== 'done')) {
		return { mergeStatus: 'active' };
	}
	const mergedPR = selectDoneBranchPR(branchPRs, wt.head, true);
	if (mergedPR) {
		if (mergedPR.head_sha && wt.head && !sameCommitSHA(wt.head, mergedPR.head_sha)) {
			if (wt.merged_into_main !== true || (wt.ahead_count ?? 0) > 0) {
				return {
					mergeStatus: 'active',
					mergeEvidence: `New commits ahead of merged ${formatPRLabel(mergedPR)}`
				};
			}
		} else if (!mergedPR.head_sha && (wt.ahead_count ?? 0) > 0 && wt.merged_into_main !== true) {
			return {
				mergeStatus: 'active',
				mergeEvidence: `Unmerged commits ahead of main`
			};
		}
		return {
			mergeStatus: 'merged',
			mergeEvidence: `Merged via ${formatPRLabel(mergedPR)}`
		};
	}
	const closedUnmergedPR = selectDoneBranchPR(branchPRs, wt.head, false);
	if (closedUnmergedPR) {
		return {
			mergeStatus: 'closed-unmerged',
			mergeEvidence: `${formatPRLabel(closedUnmergedPR)} closed without merge`
		};
	}
	if (wt.merged_into_main === true && (wt.ahead_count ?? 0) === 0) {
		return {
			mergeStatus: 'merged',
			mergeEvidence: 'Branch ancestor of main'
		};
	}
	const remoteConfigured =
		state.forge?.provider === 'github' || state.forge?.provider === 'gitea';
	if (remoteConfigured && !state.board_synced_at && branchPRs.length === 0 && wt.merged_into_main === undefined) {
		return {
			mergeStatus: 'unknown',
			mergeEvidence: 'Forge merge status not synced'
		};
	}
	return { mergeStatus: 'active' };
}

function inferAgentFromBranch(branch?: string): string {
	const b = branch?.trim().toLowerCase() ?? '';
	if (b.startsWith('claude/')) return 'claude';
	if (b.startsWith('codex/')) return 'codex';
	if (b.startsWith('gemini/')) return 'gemini';
	return '';
}

function extractPRRef(
	cards: BoardCard[],
	branch?: string,
	...texts: (string | undefined)[]
): { prNumber?: string; prUrl?: string } {
	if (branch) {
		const prCard = cards.find((c) => c.type === 'pr' && c.branch === branch);
		if (prCard) {
			const num = cardPRNumber(prCard);
			return {
				prNumber: num ? `PR #${num}` : prCard.id,
				prUrl: prCard.url
			};
		}
	}
	for (const raw of texts) {
		if (!raw) continue;
		const m = raw.match(/\bPR\s*#(\d+)\b/i) ?? raw.match(/\/pull\/(\d+)\b/i);
		const urlMatch = raw.match(/https?:\/\/[^\s)]+\/pull\/\d+/i);
		if (m) {
			return {
				prNumber: `PR #${m[1]}`,
				prUrl: urlMatch ? urlMatch[0] : undefined
			};
		}
	}
	return {};
}

// safeHref returns url only when it is an http(s) URL with a host, so a javascript: or data: link already in the
// cache or synced from a forge is never rendered as a clickable href (#473).
export function safeHref(url?: string): string | undefined {
	if (!url) return undefined;
	try {
		const u = new URL(url);
		return (u.protocol === 'http:' || u.protocol === 'https:') && u.host ? url : undefined;
	} catch {
		return undefined;
	}
}

// compareInstants orders two RFC 3339 timestamps chronologically to the nanosecond (#473 review). Go writes
// time.Time with a variable-width fraction (".1Z", ".11Z", none), so string order is wrong and Date.parse alone keeps
// only milliseconds: whole seconds (with the zone) go through Date.parse and the fraction is compared right-padded
// to nine digits. A missing or unparsable timestamp sorts before every valid one.
export function compareInstants(a?: string, b?: string): number {
	const [secA, fracA] = splitInstant(a);
	const [secB, fracB] = splitInstant(b);
	if (secA !== secB) return secA < secB ? -1 : 1;
	return fracA === fracB ? 0 : fracA < fracB ? -1 : 1;
}

function splitInstant(ts?: string): [number, string] {
	const m = ts ? /^(.+T\d{2}:\d{2}:\d{2})(?:\.(\d{1,9}))?(Z|[+-]\d{2}:\d{2})$/i.exec(ts) : null;
	const sec = m ? Date.parse(m[1] + m[3]) : NaN;
	if (!m || Number.isNaN(sec)) return [-Infinity, ''];
	return [sec, (m[2] ?? '').padEnd(9, '0')];
}

// worktreeHandoff picks the handoff Current Ops shows for one worktree (#473, design D4): the slot keyed
// <agent>@<branch>, else the newest handoff on that branch (ties by key order), else last_handoff on that branch
// when the state predates the handoffs map.
export function worktreeHandoff(
	state: DashboardPayload['state'],
	agent: string,
	branch: string
): Handoff | undefined {
	const slots = state.handoffs;
	if (!slots) {
		return state.last_handoff?.branch === branch ? state.last_handoff : undefined;
	}
	if (agent && slots[`${agent}@${branch}`]) return slots[`${agent}@${branch}`];
	let best: Handoff | undefined;
	for (const key of Object.keys(slots).sort()) {
		const h = slots[key];
		if (!h || h.branch !== branch) continue;
		if (!best || compareInstants(h.updated_at, best.updated_at) > 0) best = h;
	}
	return best;
}

function newestHandoff(handoffs: SessionHandoff[]): SessionHandoff | undefined {
	let best: SessionHandoff | undefined;
	for (const h of handoffs) {
		if (!best || compareInstants(h.updated_at, best.updated_at) > 0) best = h;
	}
	return best;
}

export function buildOpsItems(
	state?: DashboardPayload['state'],
	activeRepo?: string,
	sessions?: WorktreeSession[]
): OpsItem[] {
	if (!state) return [];
	const cards = state.cards ?? [];
	const rawWorktrees =
		state.git?.worktrees && state.git.worktrees.length > 0
			? state.git.worktrees
			: [
					{
						path: '.',
						branch: state.git?.branch || 'main',
						head: state.git?.head_sha || 'HEAD',
						agent: inferAgentFromBranch(state.git?.branch)
					}
				];

	const matchedCardIds = new Set<string>();
	const items: OpsItem[] = [];
	rawWorktrees.forEach((wt) => {
		const branch = wt.branch || 'detached';
		const isSelectedWorktree = activeRepo ? wt.path === activeRepo : branch === state.git?.branch;
		const session = sessions?.find((s) => s.path === wt.path);
		const fallback = worktreeHandoff(state, wt.agent || inferAgentFromBranch(branch), branch);
		// A server that sends sessions has read every slot for this worktree; an older one has only this checkout's.
		const handoffs: SessionHandoff[] = session
			? (session.handoffs ?? [])
			: fallback
				? [{ ...fallback, key: `${fallback.agent ?? ''}@${fallback.branch}` }]
				: [];
		const handoff = session ? newestHandoff(handoffs) : fallback;

		const matchedCard = cards.find(
			(c) =>
				c.column !== 'done' &&
				((c.branch && c.branch === branch) ||
					(!c.branch &&
						c.agent &&
						wt.agent &&
						c.agent === wt.agent &&
						(c.column === 'in-progress' || c.column === 'in-review')))
		);
		if (matchedCard) {
			matchedCardIds.add(matchedCard.id);
		}

		const agent = wt.agent || inferAgentFromBranch(branch) || matchedCard?.agent || 'local';

		// The PR badge comes from forge cards and git only; a PR named in a handoff stays handoff text (#273 D2).
		const { prNumber, prUrl } = extractPRRef(
			cards,
			branch,
			matchedCard?.type === 'pr' ? `PR #${matchedCard.number ?? matchedCard.id}` : matchedCard?.title,
			wt.subject
		);

		const dirty =
			typeof wt.dirty === 'boolean'
				? wt.dirty
				: isSelectedWorktree
					? Boolean(state.git?.dirty)
					: null;
		const { mergeStatus, mergeEvidence } = classifyWorktreeMergeStatus(wt, cards, state);
		const drifted = Boolean(
			handoff?.checkpoint_sha && wt.head && !handoff.checkpoint_sha.startsWith(wt.head) && !wt.head.startsWith(handoff.checkpoint_sha)
		);

		const title = matchedCard
			? `${matchedCard.id}: ${matchedCard.title}`
			: wt.subject?.trim()
				? wt.subject.trim()
				: `Active worktree (${branch})`;
		const goal = title;

		const addresses = (matchedCard ? matchedCard.id : '') || prNumber || `branch ${branch} @ ${wt.head || 'HEAD'}`;

		const constraintsParts: string[] = [];
		if (matchedCard?.hold_reason) constraintsParts.push(matchedCard.hold_reason);
		if (constraintsParts.length === 0 && state.holds && state.holds.length > 0) {
			constraintsParts.push(`${state.holds.length} repo Hold marker(s)`);
		}
		const constraints = constraintsParts.length > 0 ? constraintsParts.join(' · ') : 'None';

		const statusParts = [
			`${branch}@${wt.head || 'HEAD'}`,
			dirty === null ? 'worktree status not inspected' : dirty ? 'uncommitted changes' : 'clean tree'
		];
		if (mergeStatus === 'merged') {
			statusParts.push(mergeEvidence ? `merged (${mergeEvidence})` : 'merged into main');
		} else if (mergeStatus === 'closed-unmerged' && mergeEvidence) {
			statusParts.push(mergeEvidence);
		}
		if (drifted && handoff?.checkpoint_sha) {
			statusParts.push(`HEAD drifted from ${handoff.checkpoint_sha}`);
		}

		items.push({
			id: `wt:${wt.path || branch}`,
			kind: 'worktree',
			agent,
			branch,
			head: wt.head || 'HEAD',
			dirty,
			path: wt.path,
			title,
			cardId: matchedCard?.id,
			statusColumn: matchedCard?.column,
			prNumber,
			prUrl: prUrl || (matchedCard?.type === 'pr' ? matchedCard.url : undefined),
			mergeStatus,
			mergeEvidence,
			goal,
			addresses,
			constraints,
			writerStatus: statusParts.join(' · '),
			drifted,
			handoffs,
			session
		});
	});

	for (const card of cards) {
		if (matchedCardIds.has(card.id)) continue;
		const isActiveCol =
			card.column === 'in-progress' ||
			card.column === 'in-review' ||
			card.column === 'blocked' ||
			card.column === 'needs-decision';
		if (!isActiveCol) continue;
		if (!card.agent && !card.branch && card.column !== 'in-progress' && card.column !== 'in-review') {
			continue;
		}

		const { prNumber, prUrl } = extractPRRef(
			cards,
			card.branch,
			card.type === 'pr' ? `PR #${card.number ?? card.id}` : card.title,
			card.id
		);

		items.push({
			id: `claim:${card.id}`,
			kind: 'claim',
			agent: card.agent || inferAgentFromBranch(card.branch) || 'unassigned',
			branch: card.branch || 'no branch',
			head: card.column,
			dirty: false,
			title: `${card.id}: ${card.title}`,
			cardId: card.id,
			statusColumn: card.column,
			prNumber,
			prUrl: prUrl || card.url,
			goal: card.title,
			addresses: prNumber ? `${card.id} (${prNumber})` : card.id,
			constraints: card.hold_reason || 'None',
			writerStatus: `Board claim (${card.column})${card.branch ? ` · branch ${card.branch}` : ' · no local worktree'}`,
			drifted: false,
			handoffs: []
		});
	}

	return items;
}

const DOMAIN_CLUSTERS = [
	['hook', 'hooks', 'lifecycle', '10ms'],
	['mcp', 'ateam_state', 'ateam_task', '300 tokens'],
	['openspec', 'spec:queue', 'spec:check', 'spec-queue', 'spec-check'],
	['gitea', 'dual-forge'],
	['webhook', 'webhooks', 'hmac', 'merge-check'],
	['mutate', 'mutation', '-overlay', 'continuity']
];

function containsKeyword(text: string, kw: string): boolean {
	if (kw === 'hook' || kw === 'hooks') {
		return /(?:^|[^a-z])hooks?(?:$|[^a-z])/.test(text);
	}
	return text.includes(kw);
}

// containsWholeId matches id only where no letter or digit touches either end, so GH-1 does not match GH-12 (#473).
function containsWholeId(text: string, id: string): boolean {
	if (!id) return false;
	for (let at = text.indexOf(id); at !== -1; at = text.indexOf(id, at + 1)) {
		const before = at === 0 ? '' : text[at - 1];
		const after = text[at + id.length] ?? '';
		if (!/[a-z0-9]/.test(before) && !/[a-z0-9]/.test(after)) return true;
	}
	return false;
}

export function cardMatchesRequirement(card: BoardCard, req: OpenSpecRequirement): boolean {
	if (card.spec) {
		const sp = card.spec.trim().toLowerCase();
		if (sp === req.id.toLowerCase() || sp === req.name.toLowerCase()) {
			return true;
		}
	}
	const cardText = [card.id, card.title, card.branch || '', ...(card.labels || [])]
		.join(' ')
		.toLowerCase();
	const reqHeader = `${req.id} ${req.name}`.toLowerCase();
	const reqFull = `${reqHeader} ${req.statement}`.toLowerCase();

	if (containsWholeId(reqFull, card.id.toLowerCase())) {
		return true;
	}
	for (const cluster of DOMAIN_CLUSTERS) {
		const cardHit = cluster.some((kw) => containsKeyword(cardText, kw));
		const reqHit = cluster.some((kw) => containsKeyword(reqHeader, kw));
		if (cardHit && reqHit) {
			return true;
		}
	}
	return false;
}

export interface CardRelations {
	requirements: OpenSpecRequirement[];
	changes: OpenSpecChange[];
	opsItems: OpsItem[];
}

export function resolveCardRelations(
	card: BoardCard,
	state?: DashboardPayload['state'],
	opsItems: OpsItem[] = []
): CardRelations {
	if (!state) {
		return { requirements: [], changes: [], opsItems: [] };
	}
	const requirements: OpenSpecRequirement[] = [];
	for (const spec of state.openspec_specs ?? []) {
		for (const req of spec.requirements ?? []) {
			if (cardMatchesRequirement(card, req)) {
				requirements.push(req);
			}
		}
	}

	const cardText = [card.id, card.title, card.branch || '', card.spec || '', ...(card.labels || [])]
		.join(' ')
		.toLowerCase();
	const changes = (state.openspec_queue ?? []).filter((ch) => {
		const chName = ch.name.toLowerCase();
		return cardText.includes(chName) || (card.branch && card.branch.toLowerCase().includes(chName));
	});

	const cardPR = card.type === 'pr' && card.number ? `PR #${card.number}` : '';
	const matchedOps = opsItems.filter((op) => {
		if (op.cardId === card.id) return true;
		if (card.branch && op.branch === card.branch) return true;
		if (cardPR && op.prNumber === cardPR) return true;
		if (!card.branch && !card.number && card.column !== 'done' && card.agent && op.agent === card.agent) {
			return true;
		}
		return false;
	});

	return { requirements, changes, opsItems: matchedOps };
}

export function resolveRequirementCards(
	req: OpenSpecRequirement,
	cards: BoardCard[] = []
): BoardCard[] {
	return cards.filter((c) => cardMatchesRequirement(c, req));
}

// relativeAge renders an RFC 3339 timestamp as a compact age ("45s ago", "3m ago", "2h ago", "4d ago"), or
// "unknown age" when it is missing or unparsable, so the board never shows an invented time (#273).
export function relativeAge(ts: string | undefined, now: number = Date.now()): string {
	const t = ts ? Date.parse(ts) : NaN;
	if (Number.isNaN(t)) return 'unknown age';
	const s = Math.max(0, Math.floor((now - t) / 1000));
	if (s < 60) return `${s}s ago`;
	if (s < 3600) return `${Math.floor(s / 60)}m ago`;
	if (s < 86400) return `${Math.floor(s / 3600)}h ago`;
	return `${Math.floor(s / 86400)}d ago`;
}

export interface StatusCounts {
	needYou: number;
	inProgress: number;
	inReview: number;
	blocked: number;
}

// statusCounts feeds the status bar: every card, never the Work filters, so the bar reads the same on every tab (#767 D5).
export function statusCounts(cards: BoardCard[], gates: OwnerGate[]): StatusCounts {
	const inColumn = (col: string) => cards.filter((c) => c.column === col).length;
	return { needYou: gates.length, inProgress: inColumn('in-progress'), inReview: inColumn('in-review'), blocked: inColumn('blocked') };
}

// syncAge is the status bar's sync text: relativeAge of board_synced_at, which the state omits until a forge sync (#767 D5).
export function syncAge(syncedAt: string | undefined, now: number = Date.now()): string {
	return syncedAt ? `synced ${relativeAge(syncedAt, now)}` : 'not synced';
}

// doneShown says whether Work shows the Done column and done rows: only on request, or when the column filter asks
// for Done itself (#767 D6).
export function doneShown(showDone: boolean, filterColumn: string): boolean {
	return showDone || filterColumn === 'done';
}

// leaseCheckNote says what the lease state rests on (#273, PR #747 review). Only the classifications that reached
// a process check on the board's host (live, "pid exited", "pid alive past ttl") claim one; a lease recorded
// elsewhere names that place, and an unreadable, incomplete or PID-less lease says the process was not checked.
export function leaseCheckNote(lease: SessionLease, place?: string): string {
	if (place) return `recorded on ${place}, so its process cannot be checked here`;
	if (lease.state === 'live' && !lease.reason) return "process found alive on the board's host";
	if (lease.reason === 'pid exited') return "process found exited on the board's host";
	if (lease.reason === 'pid alive past ttl') return "process found alive on the board's host, past the lease TTL";
	return `process not checked: ${lease.reason || 'no reason given'}`;
}

export type GateKind = 'proposal' | 'question' | 'gate-files' | 'needs-decision' | 'blocked' | 'round-limit';

/** One owner gate on the Gates panel (#741). `facts` come from git, the forge cache or OpenSpec; `agentText` is
 * agent-written and is rendered only inside a region labelled so. */
export interface OwnerGate {
	kind: GateKind;
	label: string;
	ref: string;
	link?: string;
	facts: string[];
	agentText?: string;
}

const proposalHoldRe = /proposal awaits owner approval/i;
const questionGoalRe = /^question\b/i;
const gateApprovalLabel = 'gate-change-approved';

function cardRef(c: BoardCard): string {
	return c.number ? (c.type === 'pr' ? `PR #${c.number}` : `#${c.number}`) : c.id;
}

function openPR(cards: BoardCard[], branch: string): BoardCard | undefined {
	return cards.find((c) => c.type === 'pr' && c.branch === branch && !c.merged && c.column !== 'done');
}

/** The gate-file approval clears only as scripts/gate-files.sh passes: the label is on and the newest approval's
 * sha is a prefix of the live head. */
export function gateApprovedAtHead(card: BoardCard | undefined, head: string): boolean {
	const sha = card?.gate_approved_sha ?? '';
	return !!card && (card.labels ?? []).includes(gateApprovalLabel) && sha !== '' && head.toLowerCase().startsWith(sha);
}

/** Restates `ateam review request`'s stop (cmd/ateam/reviewlaunch.go): three or more REQUEST CHANGES records and no
 * `review-rounds-continue:` line naming their count. */
export function atRoundLimit(card: BoardCard): boolean {
	const n = card.rejections?.length ?? 0;
	return n >= 3 && (card.rounds_continue ?? 0) !== n;
}

/** Every owner gate derivable from the cards, the worktree sessions and each worktree's OpenSpec changes (#741 D1). */
export function ownerGates(cards: BoardCard[], sessions: WorktreeSession[], changes: WorktreeChange[]): OwnerGate[] {
	const gates: OwnerGate[] = [];
	for (const ch of changes) {
		if (!(ch.caveats ?? []).some((c) => c.marker === 'OPEN-Q' && proposalHoldRe.test(c.text))) continue;
		const pr = openPR(cards, ch.branch);
		const digest = ch.approval?.current;
		gates.push({
			kind: 'proposal',
			label: 'Proposal awaits approval',
			ref: pr ? `${ch.name} (${cardRef(pr)})` : ch.name,
			link: pr?.url,
			facts: [digest ? `digest sha256:${digest}` : 'no proposal.md, so no digest', `branch ${ch.branch}`]
		});
	}
	for (const s of sessions) {
		const pr = openPR(cards, s.branch);
		const h = newestHandoff(s.handoffs ?? []);
		if (h && questionGoalRe.test(h.goal.trim())) {
			gates.push({
				kind: 'question',
				label: 'Developer question',
				ref: pr ? cardRef(pr) : s.branch,
				link: pr?.url,
				facts: [`branch ${s.branch}`, `handoff ${h.key}`],
				agentText: h.goal
			});
		}
		if (!pr) continue;
		const head = s.gate_head ?? pr.head_sha ?? '';
		if (s.gate_files_unknown) {
			gates.push({
				kind: 'gate-files',
				label: 'Gate files not checked',
				ref: cardRef(pr),
				link: pr.url,
				facts: [`head ${head.slice(0, 7) || 'unknown'}`, 'the head, its merge base or scripts/gate-files.sh could not be read']
			});
			continue;
		}
		const files = s.gate_files ?? [];
		if (files.length === 0 || gateApprovedAtHead(pr, head)) continue;
		const rec = pr.review;
		gates.push({
			kind: 'gate-files',
			label: 'Gate-file approval owed',
			ref: cardRef(pr),
			link: pr.url,
			facts: [
				`live head ${head}`,
				`gate files: ${files.join(', ')}`,
				rec?.verdict ? `newest review record: ${rec.verdict} at ${(rec.sha ?? '').slice(0, 7)}` : 'no review record yet; the yes is asked last'
			]
		});
	}
	for (const c of cards) {
		if (c.column === 'done') continue;
		const labels = (c.labels ?? []).map((l) => l.toLowerCase());
		if (c.type !== 'pr') {
			if (labels.includes('status:needs-decision'))
				gates.push({ kind: 'needs-decision', label: 'Needs a decision', ref: cardRef(c), link: c.url, facts: [c.title] });
			if (labels.includes('status:blocked'))
				gates.push({ kind: 'blocked', label: 'Blocked', ref: cardRef(c), link: c.url, facts: [c.title] });
		} else if (atRoundLimit(c)) {
			gates.push({
				kind: 'round-limit',
				label: 'Review round limit',
				ref: cardRef(c),
				link: c.url,
				facts: [`${c.rejections?.length} REQUEST CHANGES records`, `review-rounds-continue: ${c.rounds_continue ?? 0}`]
			});
		}
	}
	return gates;
}

export interface RulingRow extends Ruling {
	ref: string;
	itemUrl?: string;
}

/** The newest `limit` judge rulings across the cards, newest first; a ruling without a time sorts last. */
export function recentRulings(cards: BoardCard[], limit = 10): RulingRow[] {
	const rows: RulingRow[] = [];
	for (const c of cards) for (const r of c.rulings ?? []) rows.push({ ...r, ref: cardRef(c), itemUrl: c.url });
	const t = (r: RulingRow) => {
		const v = Date.parse(r.at ?? '');
		return Number.isNaN(v) ? -Infinity : v;
	};
	return rows.sort((a, b) => t(b) - t(a)).slice(0, limit);
}
