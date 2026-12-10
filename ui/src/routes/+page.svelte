<script lang="ts">
	import { onMount, tick } from 'svelte';
	import {
		createApprovals,
		actionBanner,
		boardWarnings,
		createCardMover,
		createCardPoster,
		createDashboardLoader,
		forRepo,
		postAction,
		settleMove,
		createSpecPanel,
		emptyApprovals,
		emptySpecPanel,
		type ApprovalState,
		type Banner,
		type SpecPanelState
	} from '$lib/dashboard';
	const dashboardLoader = createDashboardLoader();
	const cardPoster = createCardPoster();
	let movingCards = $state<string[]>([]);
	const cardMover = createCardMover((ids) => (movingCards = ids));
	import ModelRoutingPanel from '$lib/ModelRoutingPanel.svelte';
	import UsagePanel from '$lib/UsagePanel.svelte';
	import SessionFacts from '$lib/SessionFacts.svelte';
	import RunTokens from '$lib/RunTokens.svelte';
	import GatesPanel from '$lib/GatesPanel.svelte';
	import { openModal } from '$lib/modal';
	import {
		BOARD_COLUMNS,
		buildOpsItems,
		doneShown,
		filterCards,
		formatUserBadge,
		groupCardsByColumn,
		ownerGates,
		recentRulings,
		resolveCardRelations,
		resolveConfiguredForges,
		resolveRequirementCards,
		safeHref,
		specPanelRows,
		statusCounts,
		syncAge,
		type BoardCard,
		type DashboardPayload,
		type OpenSpecRequirement
	} from '$lib/board';

	let payload = $state<DashboardPayload | null>(null);
	let loading = $state(true);
	let errorMsg = $state('');
	let creatingCard = $state(false);
	const stateWarnings = $derived(boardWarnings(payload?.state));
	let statusNotice = $state('');
	let apiToken = $state('');

	// Four tabs, Needs you first on every load (#767 D3); Work switches between its Board and Table views.
	type Tab = 'you' | 'work' | 'specs' | 'harness';
	const TABS: { id: Tab; label: string }[] = [
		{ id: 'you', label: 'Needs you' },
		{ id: 'work', label: 'Work' },
		{ id: 'specs', label: 'Specs' },
		{ id: 'harness', label: 'Harness' }
	];
	let activeTab = $state<Tab>('you');
	let workView = $state<'board' | 'table'>('board');
	let showDone = $state(false);
	let showTokens = $state(false);
	let now = $state(Date.now());
	let spec = $state<SpecPanelState>(emptySpecPanel);
	const specPanel = createSpecPanel((next) => (spec = next));
	let searchQuery = $state('');
	let filterAgent = $state('all');
	let filterForge = $state('all');
	let filterColumn = $state('all');

	// The session the drawer shows (#767 D4): set only by Details on a Running now row or a card's worktree action.
	let selectedOpsId = $state('');

	let drawerCardId = $state<string | null>(null);
	let drawerReqId = $state<string | null>(null);

	let showNewCardModal = $state(false);
	let newCardTitle = $state('');
	let newCardColumn = $state('backlog');
	let newCardType = $state('issue');
	let newCardAgent = $state('');
	let newCardForge = $state('github');
	let newCardLabels = $state('');
	let newCardHold = $state('');

	let showSettingsModal = $state(false);

	let newRepoPath = $state('');
	let cfgForgeProvider = $state<'github' | 'gitea'>('gitea');
	let cfgForgeBaseURL = $state('');
	let cfgForgeOwner = $state('');
	let cfgForgeRepo = $state('');

	const cards = $derived(payload?.state?.cards ?? []);
	const filtered = $derived(
		filterCards(cards, {
			query: searchQuery,
			agent: filterAgent,
			forge: filterForge,
			column: filterColumn
		})
	);
	const grouped = $derived(groupCardsByColumn(filtered));
	const doneVisible = $derived(doneShown(showDone, filterColumn));
	const boardColumns = $derived(doneVisible ? BOARD_COLUMNS : BOARD_COLUMNS.filter((c) => c.id !== 'done'));
	const tableCards = $derived(doneVisible ? filtered : filtered.filter((c) => c.column !== 'done'));
	const shortcuts = $derived(payload?.state?.shortcuts ?? []);
	const holds = $derived(payload?.state?.holds ?? []);
	const specRows = $derived(specPanelRows(spec.changes, payload?.state?.cards ?? []));
	const openspecQueue = $derived(payload?.state?.openspec_queue ?? []);
	const openspecSpecs = $derived(payload?.state?.openspec_specs ?? []);
	const allRequirements = $derived<OpenSpecRequirement[]>(
		openspecSpecs.flatMap((sp) => sp.requirements ?? [])
	);
	const gates = $derived(ownerGates(payload?.state?.cards ?? [], payload?.sessions ?? [], spec.changes));
	const rulings = $derived(recentRulings(payload?.state?.cards ?? []));
	const opsItems = $derived(buildOpsItems(payload?.state, payload?.active_repo, payload?.sessions));
	const selectedOps = $derived(selectedOpsId ? (opsItems.find((item) => item.id === selectedOpsId) ?? null) : null);
	const counts = $derived(statusCounts(cards, gates));
	const tokenWorktrees = $derived(
		(payload?.sessions ?? []).map((s) => ({ path: s.path, label: s.branch || s.path }))
	);
	const drawerCard = $derived(
		drawerCardId ? (cards.find((c) => c.id === drawerCardId) ?? null) : null
	);
	const drawerCardRel = $derived(
		drawerCard ? resolveCardRelations(drawerCard, payload?.state, opsItems) : null
	);
	const drawerReq = $derived(
		drawerReqId ? (allRequirements.find((r) => r.id === drawerReqId) ?? null) : null
	);
	const drawerReqCards = $derived(
		drawerReq ? resolveRequirementCards(drawerReq, cards) : []
	);
	const drawerOpen = $derived(Boolean(drawerCard || drawerReq || selectedOps));
	const userBadge = $derived(formatUserBadge(payload?.state?.git));
	const configuredForges = $derived(
		resolveConfiguredForges(payload?.state?.forge, payload?.state?.forges)
	);
	const repos = $derived(payload?.repos ?? []);

	function openCardDrawer(id: string) {
		selectedOpsId = '';
		drawerReqId = null;
		drawerCardId = id;
	}

	function openReqDrawer(id: string) {
		selectedOpsId = '';
		drawerCardId = null;
		drawerReqId = id;
	}

	// A card's worktree action opens the session in the same drawer, so the dialog stays open and focus returns to
	// the control that first opened it (#767 D4).
	function openOpsDrawer(opsId: string) {
		drawerCardId = null;
		drawerReqId = null;
		selectedOpsId = opsId;
	}

	function closeDrawer() {
		drawerCardId = null;
		drawerReqId = null;
		selectedOpsId = '';
	}

	async function selectTab(tab: Tab, focus: boolean) {
		activeTab = tab;
		if (tab === 'specs') loadSpecPanel();
		if (!focus) return;
		await tick();
		document.getElementById(`tab-${tab}`)?.focus();
	}

	// WAI-ARIA tabs: arrows wrap, Home and End jump, and selection follows focus (#767 D2).
	function onTabKey(e: KeyboardEvent) {
		const i = TABS.findIndex((t) => t.id === activeTab);
		const next =
			e.key === 'ArrowRight' ? (i + 1) % TABS.length
			: e.key === 'ArrowLeft' ? (i - 1 + TABS.length) % TABS.length
			: e.key === 'Home' ? 0
			: e.key === 'End' ? TABS.length - 1
			: -1;
		if (next < 0) return;
		e.preventDefault();
		selectTab(TABS[next].id, true);
	}

	function authHeaders(json = false): Record<string, string> {
		const h: Record<string, string> = {};
		if (json) {
			h['Content-Type'] = 'application/json';
			if (payload?.active_repo) h['X-ATeam-Repo'] = payload.active_repo;
		}
		if (apiToken.trim()) {
			h['X-ATeam-Token'] = apiToken.trim();
		}
		return h;
	}

	function saveApiToken(val: string) {
		apiToken = val;
		try {
			if (val.trim()) {
				localStorage.setItem('ateam_api_token', val.trim());
			} else {
				localStorage.removeItem('ateam_api_token');
			}
		} catch {
			// localStorage unavailable
		}
		loadDashboard();
	}

	async function loadDashboard(): Promise<boolean> {
		loading = true;
		errorMsg = '';
		const result = await dashboardLoader.load(authHeaders());
		if (result.status === 'stale') return false;
		loading = false;
		if (result.status === 'failure') {
			payload = null;
			errorMsg = result.error;
			return false;
		}
		payload = result.payload;
		// The Gates panel lists proposals from every worktree's changes, which /api/openspec reads (#741 D1).
		loadSpecPanel();
		return true;
	}

	async function changeRepository(action: Record<string, string>, notice: string) {
		if (loading) return;
		const headers = authHeaders(true);
		dashboardLoader.invalidate();
		specPanel.reset();
		approvalRunner.reset();
		payload = null;
		loading = true;
		errorMsg = '';
		statusNotice = '';
		closeDrawer();
		showNewCardModal = false;
		try {
			const res = await fetch('/api/repos', { method: 'POST', headers, body: JSON.stringify(action) });
			const data = await res.json();
			if (!res.ok) throw new Error(data.error || `HTTP ${res.status}`);
			if (await loadDashboard()) {
				flashNotice(notice);
				if (activeTab === 'specs') loadSpecPanel();
			}
		} catch (err) {
			loading = false;
			errorMsg = err instanceof Error ? err.message : 'Failed to change repository';
		}
	}

	function loadSpecPanel() {
		return specPanel.load(authHeaders(false), spec);
	}

	// The panel reads each worktree from disk, so an approval written to the forge shows only once that worktree's
	// agent pulls; until then the row says so instead of offering Approve again.
	let approvals = $state<ApprovalState>(emptyApprovals);
	const approvalRunner = createApprovals((next) => (approvals = next));

	// digest is what the panel showed, so the server refuses to sign a forge copy the owner did not read (#464).
	// The row's <summary> is read before the request: on success the button unmounts and takes focus with it (#622).
	async function approve(change: string, branch: string, digest: string, button: HTMLElement) {
		const summary = button.closest('details')?.querySelector('summary');
		if (await approvalRunner.approve(authHeaders(true), change, branch, digest, approvals, summary)) {
			flashNotice(`Approved ${change} on ${branch}; the agent pulls the commit`);
		}
	}

	async function switchRepo(targetPath: string) {
		await changeRepository({ active: targetPath }, `Switched active repository to ${targetPath.split('/').pop() || targetPath}`);
	}

	async function addRepo(e: SubmitEvent) {
		e.preventDefault();
		if (!newRepoPath.trim()) return;
		await changeRepository({ add_path: newRepoPath.trim() }, 'Added and activated repository');
		if (payload) newRepoPath = '';
	}

	async function removeRepo(targetPath: string) {
		await changeRepository({ remove_path: targetPath }, 'Removed repository from switcher');
	}

	async function saveForgeConfig(e: SubmitEvent) {
		e.preventDefault();
		if (!cfgForgeOwner.trim() || !cfgForgeRepo.trim()) return;
		const selectedRepo = payload?.active_repo;
		if (!selectedRepo || loading) return;
		try {
			const res = await fetch('/api/forges', {
				method: 'POST',
				headers: authHeaders(true),
				body: JSON.stringify({
					action: 'upsert',
					provider: cfgForgeProvider,
					base_url: cfgForgeBaseURL.trim(),
					owner: cfgForgeOwner.trim(),
					repo: cfgForgeRepo.trim()
				})
			});
			if (payload?.active_repo !== selectedRepo) return;
			const data = await res.json();
			if (payload?.active_repo !== selectedRepo) return;
			if (!res.ok) {
				throw new Error(data.error || `HTTP ${res.status}`);
			}
			cfgForgeBaseURL = '';
			cfgForgeOwner = '';
			cfgForgeRepo = '';
			if (!(await loadDashboard())) return;
			flashNotice(`Configured ${cfgForgeProvider} forge connection`);
		} catch (err) {
			if (payload?.active_repo !== selectedRepo) return;
			errorMsg = err instanceof Error ? err.message : 'Failed to configure forge';
		}
	}
	async function removeForgeConfig(provider: string) {
		const selectedRepo = payload?.active_repo;
		if (!selectedRepo || loading) return;
		try {
			const res = await fetch('/api/forges', {
				method: 'POST',
				headers: authHeaders(true),
				body: JSON.stringify({ action: 'remove', provider })
			});
			if (payload?.active_repo !== selectedRepo) return;
			const data = await res.json();
			if (payload?.active_repo !== selectedRepo) return;
			if (!res.ok) {
				throw new Error(data.error || `HTTP ${res.status}`);
			}
			if (!(await loadDashboard())) return;
			flashNotice(`Removed ${provider} forge connection`);
		} catch (err) {
			if (payload?.active_repo !== selectedRepo) return;
			errorMsg = err instanceof Error ? err.message : 'Failed to remove forge';
		}
	}
	async function updateMode(mode: string) {
		const selectedRepo = payload?.active_repo;
		if (!selectedRepo || loading) return;
		const result = await forRepo(
			() => payload?.active_repo,
			selectedRepo,
			postAction(fetch, '/api/mode', authHeaders(true), { mode })
		);
		if (!result) return;
		if (result.status === 'ok' && payload) payload.state.mode = mode;
		showBanner(
			actionBanner(result, 'Failed to switch discipline mode', () => `Agent discipline mode switched to ${mode.toUpperCase()}`)
		);
	}
	// agent undefined keeps the assignee and '' clears it (#473). One move per card is in flight at a time (its selects
	// are disabled meanwhile), and select is set to what settleMove says the card now holds, since the DOM otherwise
	// keeps the user's choice after a move that did not happen.
	async function moveCard(id: string, column: string, agent: string | undefined, select: HTMLSelectElement, field: 'agent' | 'column') {
		const selectedRepo = payload?.active_repo;
		if (!selectedRepo || loading) {
			if (payload) select.value = settleMove(payload.state.cards, id, field, { status: 'busy' }).shown;
			return;
		}
		const result = await forRepo(() => payload?.active_repo, selectedRepo, cardMover.move(authHeaders(true), id, column, agent));
		if (!result || !payload) return;
		const settled = settleMove(payload.state.cards, id, field, result);
		payload.state.cards = settled.cards;
		select.value = settled.shown;
		if (settled.banner) showBanner(settled.banner);
	}
	async function createCard(e: SubmitEvent) {
		e.preventDefault();
		if (!newCardTitle.trim()) return;
		const labels = newCardLabels
			.split(',')
			.map((s) => s.trim())
			.filter(Boolean);
		const selectedRepo = payload?.active_repo;
		if (!selectedRepo || loading) return;
		creatingCard = true;
		const result = await cardPoster.create(authHeaders(true), {
			title: newCardTitle.trim(),
			column: newCardColumn,
			type: newCardType,
			agent: newCardAgent.trim(),
			forge: newCardForge,
			labels,
			hold_reason: newCardHold.trim()
		});
		if (result.status === 'busy') return;
		creatingCard = false;
		if (payload?.active_repo !== selectedRepo) return;
		if (result.status === 'ok') {
			if (payload) payload.state.cards = [...payload.state.cards, result.data];
			newCardTitle = '';
			newCardLabels = '';
			newCardHold = '';
			showNewCardModal = false;
		}
		showBanner(actionBanner(result, 'Failed to create card', (card) => `Created card ${card.id}`));
	}
	async function syncForge(provider: string) {
		const selectedRepo = payload?.active_repo;
		if (!selectedRepo || loading) return;
		const result = await forRepo(
			() => payload?.active_repo,
			selectedRepo,
			postAction<{ synced?: number }>(fetch, '/api/sync', authHeaders(true), { provider })
		);
		if (!result) return;
		if (result.status === 'ok' && !(await loadDashboard())) return;
		showBanner(actionBanner(result, `Forge sync failed (${provider})`, (data) => `Synced ${data.synced ?? 0} items from ${provider}`));
	}
	function showBanner(banner: Banner) {
		if (banner.kind === 'error') errorMsg = banner.text;
		else flashNotice(banner.text);
	}
	// A success means an earlier error no longer describes the board, so its alert banner goes (#622).
	function flashNotice(msg: string) {
		errorMsg = '';
		statusNotice = msg;
		setTimeout(() => {
			if (statusNotice === msg) statusNotice = '';
		}, 3500);
	}

	onMount(() => {
		try {
			apiToken = localStorage.getItem('ateam_api_token') ?? '';
		} catch {
			apiToken = '';
		}
		loadDashboard();
		// The status bar's sync age moves on while the page stays open.
		const ageTimer = setInterval(() => (now = Date.now()), 30_000);
		return () => clearInterval(ageTimer);
	});
</script>

<div class="shell">
	<header class="statusbar">
		<span class="logo-badge">ATeam</span>
		{#if payload && repos.length > 0}
			<div class="status-chip repo-switcher">
				<label for="repo-switcher-select" class="muted">Repo:</label>
				<select
					id="repo-switcher-select"
					aria-label="Active repository"
					value={payload.active_repo}
					onchange={(e) => switchRepo((e.currentTarget as HTMLSelectElement).value)}
				>
					{#each repos as r}
						<option value={r.path}>{r.name}</option>
					{/each}
				</select>
				<button
					type="button"
					class="link-btn"
					onclick={() => (showSettingsModal = true)}
					data-focus-key="settings"
					title="Add or manage repositories"
				>
					+ Repo
				</button>
			</div>
		{/if}
		{#if payload}
			<button type="button" class="count-pill{counts.needYou > 0 ? ' hot' : ''}" onclick={() => selectTab('you', true)}>
				<b>{counts.needYou}</b> need you
			</button>
			<button type="button" class="count-pill" onclick={() => selectTab('work', true)}>
				<b>{counts.inProgress}</b> in progress
			</button>
			<button type="button" class="count-pill" onclick={() => selectTab('work', true)}>
				<b>{counts.inReview}</b> in review
			</button>
			<button type="button" class="count-pill" onclick={() => selectTab('work', true)}>
				<b>{counts.blocked}</b> blocked
			</button>
			<span class="grow"></span>
			<span class="muted sync-age" title={payload.state.board_synced_at ?? 'This board has not synced a forge'}>
				{syncAge(payload.state.board_synced_at, now)}
			</span>
			{#each configuredForges as f}
				<button
					type="button"
					class="btn secondary compact"
					onclick={() => syncForge(f.provider)}
					title={f.owner && f.repo ? `Sync ${f.provider} (${f.owner}/${f.repo})` : `Sync ${f.provider}`}
				>
					↻ Sync {f.provider === 'github' ? 'GitHub' : 'Gitea'}
				</button>
			{/each}
		{/if}
		<button
			type="button"
			class="user-btn"
			onclick={() => (showSettingsModal = true)}
			data-focus-key="settings"
			aria-label="User profile and settings"
			title={userBadge.email ? `${userBadge.name} (${userBadge.email}) — Settings` : `${userBadge.name} — Settings`}
		>
			<span class="user-avatar" aria-hidden="true">{userBadge.initials}</span>
			<span class="user-name">{userBadge.name}</span>
			<span class="user-gear" aria-hidden="true">⚙</span>
		</button>
	</header>

	<div role="status">
		{#if statusNotice && !showSettingsModal && !showNewCardModal && !drawerOpen}
			<div class="banner info">{statusNotice}</div>
		{/if}
	</div>
	{#if errorMsg && !showSettingsModal && !showNewCardModal && !drawerOpen}
		<div class="banner error" role="alert">{errorMsg} <button type="button" class="btn" onclick={loadDashboard} disabled={loading}>Reload state</button></div>
	{/if}
	{#each stateWarnings as warning (warning)}
		<div class="banner warn" role="alert">{warning}</div>
	{/each}

	{#if payload}
		<div class="tabs-bar" role="tablist" aria-label="Board views">
			{#each TABS as t (t.id)}
				<button
					type="button"
					role="tab"
					id="tab-{t.id}"
					class="tab-btn {activeTab === t.id ? 'active' : ''}"
					aria-selected={activeTab === t.id}
					aria-controls="panel-{t.id}"
					tabindex={activeTab === t.id ? 0 : -1}
					onclick={() => selectTab(t.id, false)}
					onkeydown={onTabKey}
				>
					{t.label}{#if t.id === 'you'} ({counts.needYou}){:else if t.id === 'work'} ({cards.filter((c) => c.column !== 'done').length} open){/if}
				</button>
			{/each}
		</div>

		<main class="main-area" tabindex="-1">
			<div role="tabpanel" id="panel-you" aria-labelledby="tab-you" class="tab-panel" hidden={activeTab !== 'you'}>
				{#if activeTab === 'you'}
					<GatesPanel {gates} {rulings} proposalsError={spec.error} skipped={spec.skipped} />
					<section class="panel running-now" aria-label="Running now: worktrees and agent claims">
						<div class="strip-header">
							<div>
								<h2>Running now ({opsItems.length})</h2>
								<div class="muted">Worktrees and agent claims. Details opens the session context: lease, prune verdict, handoff and tokens.</div>
							</div>
							<div class="status-chip" title={payload.state.git.dirty ? 'Working tree has uncommitted changes' : 'Working tree clean'}>
								<span class="dot {payload.state.git.dirty ? 'warn' : 'ok'}"></span>
								<span class="sr-only">{payload.state.git.dirty ? 'Uncommitted changes:' : 'Working tree clean:'}</span>
								<code>{payload.state.git.branch || 'main'}@{payload.state.git.head_sha || 'HEAD'}</code>
							</div>
						</div>
						<div class="ops-list" role="list" aria-label="Active worktrees and agent claims">
						{#each opsItems as item (item.id)}
							<div role="listitem" class="ops-row {item.mergeStatus === 'merged' ? 'merged-stale' : ''}">
								<div class="ops-row-main">
									<span class="agent-tag {item.agent}">{item.agent}</span>
									<span class="badge">{item.kind === 'worktree' ? 'worktree' : 'claim'}</span>
									<span class="ops-row-title">{item.title}</span>
								</div>
								<div class="ops-row-meta">
									{#if item.mergeStatus === 'merged'}
										<span
											class="badge merged-badge"
											title={item.mergeEvidence ? `${item.mergeEvidence} — worktree already merged` : 'Worktree already merged'}
											aria-label="Merged worktree ({item.mergeEvidence || 'already merged into main'})"
										>
											✓ Merged
										</span>
									{:else if item.mergeStatus === 'closed-unmerged'}
										<span class="badge warn" title={item.mergeEvidence || 'PR closed without merging'}>
											Closed (unmerged)
										</span>
									{/if}
									{#if item.prNumber}
										<span class="badge pr-badge">{item.prNumber}</span>
									{/if}
									<code>{item.branch}{item.kind === 'worktree' ? `@${item.head}` : ''}</code>
									{#if item.dirty}
										<span class="dot warn" title="Uncommitted changes"></span><span class="sr-only">Uncommitted changes</span>
									{/if}
								</div>
								<button
									type="button"
									class="btn secondary compact"
									onclick={() => openOpsDrawer(item.id)}
									data-focus-key="ops:{item.id}"
									aria-label="Details for {item.title}"
								>
									Details
								</button>
							</div>
						{/each}
						</div>
					</section>
				{/if}
			</div>
			<div role="tabpanel" id="panel-work" aria-labelledby="tab-work" class="tab-panel" hidden={activeTab !== 'work'}>
				{#if activeTab === 'work'}
					<div class="filters work-toolbar">
						<input
							type="search"
							placeholder="Filter cards, branches, labels, holds..."
							bind:value={searchQuery}
							aria-label="Filter cards"
						/>
						<select bind:value={filterAgent} aria-label="Filter by agent">
							<option value="all">All Agents</option>
							<option value="claude">Claude</option>
							<option value="codex">Codex</option>
							<option value="gemini">Gemini</option>
							<option value="unassigned">Unassigned</option>
						</select>
						<select bind:value={filterForge} aria-label="Filter by forge">
							<option value="all">All Forges</option>
							<option value="github">GitHub</option>
							<option value="gitea">Gitea</option>
							<option value="local">Local</option>
						</select>
						<select bind:value={filterColumn} aria-label="Filter by column">
							<option value="all">All Columns</option>
							{#each BOARD_COLUMNS as col}
								<option value={col.id}>{col.label}</option>
							{/each}
						</select>
						<button type="button" class="btn secondary" aria-pressed={workView === 'board'} onclick={() => (workView = 'board')}>
							Board View
						</button>
						<button type="button" class="btn secondary" aria-pressed={workView === 'table'} onclick={() => (workView = 'table')}>
							Table View
						</button>
						<button type="button" class="btn secondary" aria-pressed={showDone} onclick={() => (showDone = !showDone)}>
							Show done ({grouped['done']?.length ?? 0})
						</button>
						<button type="button" class="btn primary" onclick={() => (showNewCardModal = true)}>
							+ New Card
						</button>
					</div>
					{#if workView === 'board'}
					<div class="kanban-grid" style="--columns: {boardColumns.length}">
						{#each boardColumns as col}
							{@const colCards = grouped[col.id] ?? []}
							<section class="kanban-col {colCards.length === 0 ? 'empty' : ''}" aria-label={col.label}>
								<header class="col-header" style="border-top-color: {col.accent}">
									<span class="col-title">{col.label}</span>
									<span class="col-count">{colCards.length}</span>
								</header>
								<div class="col-body">
									{#each colCards as card (card.id)}
										{@const rel = resolveCardRelations(card, payload.state, opsItems)}
										<button
											type="button"
											class="card {drawerCardId === card.id ? 'selected' : ''}"
											onclick={() => openCardDrawer(card.id)}
											data-focus-key="card:{card.id}"
											aria-label="Inspect card {card.id}: {card.title}"
										>
											<div class="card-top">
												<span class="card-id">{card.id}</span>
												<div class="card-badges">
													<span class="badge forge-{card.forge || 'local'}">{card.forge || 'local'}</span>
													<span class="badge type-{card.type}">{card.type}</span>
													{#if card.agent}
														<span class="agent-tag {card.agent}">{card.agent}</span>
													{/if}
												</div>
											</div>
											<h3 class="card-title">{card.title}</h3>
											{#if card.branch}
												<div class="card-branch"><code>{card.branch}</code></div>
											{/if}
											{#if card.hold_reason}
												<div class="hold-alert">{card.hold_reason}</div>
											{/if}
											{#if rel.requirements.length > 0 || (card.labels && card.labels.length > 0)}
												<div class="label-row">
													{#each rel.requirements as req}
														<span class="lbl spec-pill" title="OpenSpec requirement: {req.name}">
															📜 {req.id}
														</span>
													{/each}
													{#each card.labels ?? [] as lbl}
														<span class="lbl">{lbl}</span>
													{/each}
												</div>
											{/if}
										</button>
									{/each}
								</div>
							</section>
						{/each}
					</div>
					{:else}
					<!-- A scrolled region must take keyboard focus so it can be scrolled without a mouse (WCAG 2.1.1). -->
					<!-- svelte-ignore a11y_no_noninteractive_tabindex -->
					<div class="panel table-scroll" role="region" aria-label="Cards table" tabindex="0">
						<table class="data-table">
							<thead>
								<tr>
									<th>ID</th>
									<th>Title</th>
									<th>Status Column</th>
									<th>Type</th>
									<th>Forge</th>
									<th>Claimed by</th>
									<th>Linked Spec / Branch</th>
									<th>Labels / Hold</th>
								</tr>
							</thead>
							<tbody>
								{#each tableCards as card (card.id)}
									{@const rel = resolveCardRelations(card, payload.state, opsItems)}
									<tr>
										<td>
											<button type="button" class="link-btn" onclick={() => openCardDrawer(card.id)} data-focus-key="card:{card.id}">
												<code>{card.id}</code>
											</button>
										</td>
										<td>
											<button type="button" class="table-title-btn" onclick={() => openCardDrawer(card.id)} data-focus-key="card:{card.id}">
												<strong>{card.title}</strong>
											</button>
										</td>
										<td>
											<select
												aria-label="Column for {card.id}"
												value={card.column}
												disabled={movingCards.includes(card.id)}
												onchange={(e) => moveCard(card.id, e.currentTarget.value, undefined, e.currentTarget, 'column')}
											>
												{#each BOARD_COLUMNS as dest}
													<option value={dest.id}>{dest.label}</option>
												{/each}
											</select>
										</td>
										<td><span class="badge type-{card.type}">{card.type}</span></td>
										<td><span class="badge forge-{card.forge || 'local'}">{card.forge || 'local'}</span></td>
										<td>
											<select
												aria-label="Agent for {card.id}"
												value={card.agent || ''}
												disabled={movingCards.includes(card.id)}
												onchange={(e) => moveCard(card.id, card.column, e.currentTarget.value, e.currentTarget, 'agent')}
											>
												<option value="">Unassigned</option>
												<option value="claude">claude</option>
												<option value="codex">codex</option>
												<option value="gemini">gemini</option>
											</select>
										</td>
										<td>
											<div class="label-row">
												{#each rel.requirements as req}
													<button
														type="button"
														class="lbl spec-pill clickable-pill"
														onclick={() => openReqDrawer(req.id)}
													>
														📜 {req.id}
													</button>
												{/each}
												{#if card.branch}<code>{card.branch}</code>{/if}
											</div>
										</td>
										<td>
											{#if card.hold_reason}
												<span class="hold-inline">{card.hold_reason}</span>
											{/if}
											{#each card.labels ?? [] as lbl}
												<span class="lbl">{lbl}</span>
											{/each}
										</td>
									</tr>
								{/each}
							</tbody>
						</table>
					</div>
					{/if}
				{/if}
			</div>
			<div role="tabpanel" id="panel-specs" aria-labelledby="tab-specs" class="tab-panel" hidden={activeTab !== 'specs'}>
				{#if activeTab === 'specs'}
					<div class="openspec-stack">
					<div class="panel">
						<div class="spec-head">
							<h2>In-Flight Changes Across Worktrees ({specRows.length})</h2>
							<button type="button" class="btn" onclick={loadSpecPanel} disabled={spec.loading}>
								{spec.loading ? 'Loading…' : 'Refresh'}
							</button>
						</div>
						<p class="muted">
							Each worktree's <code>openspec/changes/</code>, read from disk. Changes awaiting approval (<code>OPEN-Q</code>) come first.
						</p>
						{#if spec.error}
							<div class="empty-box" role="alert">Could not load in-flight changes: {spec.error}</div>
						{:else if specRows.length === 0}
							<div class="empty-box">{spec.loading ? 'Loading…' : 'No in-flight change in any worktree.'}</div>
						{:else}
							{#each specRows as row (row.change.branch + '/' + row.change.name)}
								<details class="spec-card" open={row.openQ}>
									<summary class="spec-head">
										<strong>{row.change.name}</strong>
										{#if row.openQ}<span class="badge warn">OPEN-Q</span>{/if}
										<span class="badge {row.change.approval?.state === 'approved' ? 'ok' : 'warn'}">
											{row.change.approval?.state ?? 'no proposal'}
										</span>
										<code>{row.change.branch}</code>
										<span>{row.change.completed_tasks}/{row.change.total_tasks} tasks complete</span>
										{#if safeHref(row.prUrl)}<a href={safeHref(row.prUrl)} target="_blank" rel="noopener noreferrer">pull request</a>{/if}
									</summary>
									<div role="status">
										{#if row.openQ && approvals.done[`${row.change.branch}/${row.change.name}`]}
											<p class="muted">
												Approved on the forge. This worktree still shows the old files until its agent pulls
												<code>{row.change.branch}</code>.
											</p>
										{/if}
									</div>
									{#if row.openQ && !approvals.done[`${row.change.branch}/${row.change.name}`]}
										<p>
											<button
												type="button"
												class="btn primary"
												onclick={(e) => approve(row.change.name, row.change.branch, row.change.approval?.current ?? '', e.currentTarget)}
												aria-disabled={approvals.pending !== ''}
											>
												{approvals.pending === `${row.change.branch}/${row.change.name}` ? 'Approving…' : 'Approve'}
											</button>
											<span class="muted">Commits the approval on {row.change.branch} through the forge as your login.</span>
										</p>
										{#if approvals.errors[`${row.change.branch}/${row.change.name}`]}
											<p class="muted" role="alert">Approve failed: {approvals.errors[`${row.change.branch}/${row.change.name}`]}</p>
										{/if}
									{/if}
									<p class="muted">
										Approved-by: {row.change.approved_by || '(empty)'}
										{#if row.change.approval?.state === 'stale'}
											— {row.change.approval.file} changed at {row.change.approval.at}; the digest needs re-approval
										{/if}
									</p>
									{#if row.change.caveats && row.change.caveats.length > 0}
										<ul class="caveat-list">
											{#each row.change.caveats as cav}
												<li>
													<span class="badge warn">{cav.marker}</span>
													<code>L{cav.line}</code>
													{cav.text}
												</li>
											{/each}
										</ul>
									{/if}
									{#if row.change.proposal}
										<pre class="proposal-text">{row.change.proposal}</pre>
									{:else}
										<p class="muted">No <code>proposal.md</code> in {row.change.worktree}.</p>
									{/if}
								</details>
							{/each}
						{/if}
						{#if spec.skipped.length > 0}
							<h3>Worktrees not read ({spec.skipped.length})</h3>
							<ul class="caveat-list">
								{#each spec.skipped as skip}
									<li><code>{skip}</code></li>
								{/each}
							</ul>
						{/if}
					</div>

					<div class="panel">
						<h2>OpenSpec In-Flight Queue (`task spec:queue`)</h2>
						<p class="muted">
							Native Go parser for `openspec/changes/*/tasks.md` — surfaces `WONTDO`, `HALT`, `RED`, `BLOCKED`, `OPEN-Q`, and `Hold:` items without Node.
						</p>
						{#if openspecQueue.length === 0}
							<div class="empty-box">
								Queue is empty (`0 change(s) in flight`). Canonical specs under `openspec/specs/harness/spec.md` are active and validated by `task spec:check`.
							</div>
						{:else}
							{#each openspecQueue as ch}
								<div class="spec-card">
									<div class="spec-head">
										<strong>{ch.name}</strong>
										<span>{ch.completed_tasks}/{ch.total_tasks} tasks complete</span>
									</div>
									{#if ch.caveats && ch.caveats.length > 0}
										<ul class="caveat-list">
											{#each ch.caveats as cav}
												<li>
													<span class="badge warn">{cav.marker}</span>
													<code>L{cav.line}</code>
													{cav.text}
												</li>
											{/each}
										</ul>
									{:else}
										<p class="muted">ok — no halt/hold/deliberate marker in open tasks</p>
									{/if}
								</div>
							{/each}
						{/if}

						{#if holds.length > 0}
							<h3>Active `Hold:` Markers ({holds.length})</h3>
							<ul class="caveat-list">
								{#each holds as h}
									<li>
										<code>{h.file}:{h.line}</code> — {h.text}
									</li>
								{/each}
							</ul>
						{/if}
					</div>

					<details class="panel">
						<summary class="spec-panel-header">
							<div>
								<h2>Canonical OpenSpec Specifications ({allRequirements.length} Requirements)</h2>
								<p class="muted">
									Parsed live from <code>openspec/specs/*/spec.md</code>. Click any requirement or linked card to inspect scenarios, acceptance criteria, and active worktrees.
								</p>
							</div>
						</summary>

						{#if openspecSpecs.length === 0}
							<div class="empty-box">No canonical specs found under <code>openspec/specs/</code>.</div>
						{:else}
							{#each openspecSpecs as sp}
								<div class="canon-spec-block">
									<div class="canon-spec-header">
										<div>
											<span class="badge ok">{sp.name}</span>
											<code>{sp.path}</code>
										</div>
										<span class="muted">{sp.requirements?.length ?? 0} requirements</span>
									</div>
									{#if sp.purpose}
										<p class="canon-spec-purpose">{sp.purpose}</p>
									{/if}
									<div class="req-grid">
										{#each sp.requirements ?? [] as req (req.id)}
											{@const linkedCards = resolveRequirementCards(req, cards)}
											<div class="req-card {drawerReqId === req.id ? 'selected' : ''}">
												<button
													type="button"
													class="req-card-main"
													onclick={() => openReqDrawer(req.id)}
												>
													<div class="req-card-top">
														<span class="lbl spec-pill">📜 {req.id}</span>
														<span class="muted">{req.scenarios?.length ?? 0} scenario(s)</span>
													</div>
													<strong class="req-card-title">{req.name}</strong>
													{#if req.statement}
														<p class="req-card-stmt">{req.statement}</p>
													{/if}
												</button>
												<div class="req-card-links">
													<span class="muted">Linked Cards:</span>
													{#if linkedCards.length === 0}
														<span class="muted">None</span>
													{:else}
														{#each linkedCards as lc}
															<button
																type="button"
																class="link-btn card-pill"
																onclick={() => openCardDrawer(lc.id)}
																data-focus-key="card:{lc.id}"
																title={lc.title}
															>
																{lc.id} · {lc.column}
															</button>
														{/each}
													{/if}
												</div>
											</div>
										{/each}
									</div>
								</div>
							{/each}
						{/if}
					</details>

					</div>
				{/if}
			</div>
			<div role="tabpanel" id="panel-harness" aria-labelledby="tab-harness" class="tab-panel" hidden={activeTab !== 'harness'}>
				{#if activeTab === 'harness'}
					<div class="openspec-stack">
						<ModelRoutingPanel routing={payload.model_routing} />
						<UsagePanel headers={() => authHeaders()} />
						<details class="panel" bind:open={showTokens}>
							<summary><h2 class="inline-h2">Tokens by worktree ({tokenWorktrees.length})</h2></summary>
							{#if showTokens}
								<RunTokens worktrees={tokenWorktrees} labelled headers={() => authHeaders()} />
							{/if}
						</details>
					<div class="panel">
						<h2>`// shortcut:` Tech Debt Inventory ({shortcuts.length})</h2>
						<p class="muted">
							Scanned live across the repository by `ateam state debt`. Every intentional deferral records its limit and upgrade trigger.
						</p>
						<!-- svelte-ignore a11y_no_noninteractive_tabindex -->
						<div class="table-scroll" role="region" aria-label="Shortcut inventory table" tabindex="0">
						<table class="data-table">
							<thead>
								<tr>
									<th>Location</th>
									<th>Known Limit</th>
									<th>When to Upgrade</th>
								</tr>
							</thead>
							<tbody>
								{#each shortcuts as item}
									<tr>
										<td><code>{item.file}:{item.line}</code></td>
										<td>{item.limit}</td>
										<td>{item.revisit_trigger}</td>
									</tr>
								{/each}
							</tbody>
						</table>
						</div>
					</div>
					</div>
				{/if}
			</div>
		</main>
	{:else if loading}
		<div class="loading">Loading ATeam harness state...</div>
	{/if}

	{#if showNewCardModal}
		<dialog class="modal-backdrop" use:openModal onclose={() => (showNewCardModal = false)} aria-label="New board card">
			<form class="modal" onsubmit={createCard}>
				{#if errorMsg}<div class="banner error" role="alert">{errorMsg} <button type="button" class="btn" onclick={loadDashboard} disabled={loading}>Reload state</button></div>{/if}
				<div role="status">{#if statusNotice}<div class="banner info">{statusNotice}</div>{/if}</div>
				<h2>Create PM Board Card</h2>
				<label>
					Title
					<input type="text" required bind:value={newCardTitle} placeholder="e.g., Add Gitea PR webhook verification" />
				</label>
				<div class="form-row">
					<label>
						Column
						<select bind:value={newCardColumn}>
							{#each BOARD_COLUMNS as col}
								<option value={col.id}>{col.label}</option>
							{/each}
						</select>
					</label>
					<label>
						Type
						<select bind:value={newCardType}>
							<option value="issue">issue</option>
							<option value="epic">epic</option>
							<option value="pr">pr</option>
							<option value="spec">spec</option>
						</select>
					</label>
				</div>
				<div class="form-row">
					<label>
						Forge
						<select bind:value={newCardForge}>
							<option value="github">github</option>
							<option value="gitea">gitea</option>
							<option value="local">local</option>
						</select>
					</label>
					<label>
						Assigned Agent
						<select bind:value={newCardAgent}>
							<option value="">Unassigned</option>
							<option value="claude">claude</option>
							<option value="codex">codex</option>
							<option value="gemini">gemini</option>
						</select>
					</label>
				</div>
				<label>
					Labels (comma-separated)
					<input type="text" bind:value={newCardLabels} placeholder="openspec, gitea, type:epic" />
				</label>
				<label>
					Optional Hold Reason
					<input type="text" bind:value={newCardHold} placeholder="Hold: waiting on #42" />
				</label>
				<div class="modal-actions">
					<button type="button" class="btn secondary" onclick={() => (showNewCardModal = false)}>Cancel</button>
					<button type="submit" class="btn primary" disabled={creatingCard}>Create Card</button>
				</div>
			</form>
		</dialog>
	{/if}

	{#if showSettingsModal}
		<dialog class="modal-backdrop" use:openModal onclose={() => (showSettingsModal = false)} aria-label="User profile and settings">
			<div class="modal modal-wide">
				{#if errorMsg}<div class="banner error" role="alert">{errorMsg} <button type="button" class="btn" onclick={loadDashboard} disabled={loading}>Reload state</button></div>{/if}
				<div role="status">{#if statusNotice}<div class="banner info">{statusNotice}</div>{/if}</div>
				<h2>User Profile &amp; Settings</h2>

				<div class="user-card">
					<span class="user-avatar large" aria-hidden="true">{userBadge.initials}</span>
					<div class="user-card-info">
						<strong>{userBadge.name}</strong>
						{#if userBadge.email}
							<span class="muted">{userBadge.email}</span>
						{:else}
							<span class="muted">Auto-detected from local git / OS user</span>
						{/if}
					</div>
				</div>

				{#if payload}
					<div class="settings-section">
						<span class="settings-label">Repositories ({repos.length})</span>
						<div class="settings-list">
							{#each repos as r, idx}
								<div class="settings-item">
									<div>
										<strong>{r.name}</strong>
										<code class="muted">{r.path}</code>
									</div>
									<div class="settings-item-actions">
										{#if r.active}
											<span class="badge ok">Active</span>
										{:else}
											<button type="button" class="link-btn" onclick={() => switchRepo(r.path)}>Switch</button>
										{/if}
										{#if idx > 0}
											<button type="button" class="link-btn" onclick={() => removeRepo(r.path)}>Remove</button>
										{/if}
									</div>
								</div>
							{/each}
						</div>
						<form class="inline-form" onsubmit={addRepo}>
							<input
								type="text"
								bind:value={newRepoPath}
								placeholder="/path/to/another/repo"
								aria-label="Local repository path"
							/>
							<button type="submit" class="btn secondary compact">+ Add Repo</button>
						</form>
					</div>

					<div class="settings-section">
						<span class="settings-label">Connected Forges ({configuredForges.length})</span>
						{#if configuredForges.length === 0}
							<span class="settings-hint">No remote forge configured (local board mode).</span>
						{:else}
							<div class="settings-list">
								{#each configuredForges as f}
									<div class="settings-item">
										<div>
											<span class="badge forge-{f.provider}">{f.provider}</span>
											<code>{f.owner || '?'}/{f.repo || '?'}</code>
											{#if f.base_url && f.provider === 'gitea'}
												<span class="muted">({f.base_url})</span>
											{/if}
										</div>
										<div class="settings-item-actions">
											<button type="button" class="link-btn" onclick={() => syncForge(f.provider)}>Sync</button>
											<button type="button" class="link-btn" onclick={() => removeForgeConfig(f.provider)}>Remove</button>
										</div>
									</div>
								{/each}
							</div>
						{/if}
						<form class="forge-config-form" onsubmit={saveForgeConfig}>
							<div class="form-row">
								<select bind:value={cfgForgeProvider} aria-label="Forge provider">
									<option value="gitea">Gitea</option>
									<option value="github">GitHub</option>
								</select>
								{#if cfgForgeProvider === 'gitea'}
									<input
										type="url"
										required
										bind:value={cfgForgeBaseURL}
										placeholder="https://gitea.example.com"
										aria-label="Gitea base URL"
									/>
								{:else}
									<input
										type="url"
										bind:value={cfgForgeBaseURL}
										placeholder="https://api.github.com (default)"
										aria-label="GitHub API URL"
									/>
								{/if}
							</div>
							<div class="inline-form">
								<input
									type="text"
									required
									bind:value={cfgForgeOwner}
									placeholder="Owner / Org"
									aria-label="Forge owner"
								/>
								<input
									type="text"
									required
									bind:value={cfgForgeRepo}
									placeholder="Repo name"
									aria-label="Forge repository"
								/>
								<button type="submit" class="btn secondary compact">Save Forge</button>
							</div>
						</form>
					</div>

					<div class="settings-section">
						<span class="settings-label">Agent Discipline Mode</span>
						<div class="pill-group" role="group" aria-label="Agent discipline mode">
							{#each ['on', 'off'] as m}
								<button
									type="button"
									class="mode-btn {payload.state.mode === m ? 'active' : ''}"
									aria-pressed={payload.state.mode === m}
									onclick={() => updateMode(m)}
								>
									{m}
								</button>
							{/each}
						</div>
						<span class="settings-hint">
							Turns the Ponytail decision-ladder reminder injected by <code>ateam hook</code> on or off. Effort is set by the OpenSpec quick/design track.
						</span>
					</div>
				{/if}

				<label>
					API Token (ATEAM_API_TOKEN)
					<input
						id="api-token-input"
						type="password"
						placeholder="Optional token for authenticated API calls"
						value={apiToken}
						onchange={(e) => saveApiToken((e.currentTarget as HTMLInputElement).value)}
						aria-label="API token"
					/>
					<span class="settings-hint">Stored in browser localStorage and sent via <code>X-ATeam-Token</code>.</span>
				</label>

				<div class="modal-actions">
					<button type="button" class="btn primary" onclick={() => (showSettingsModal = false)}>Done</button>
				</div>
			</div>
		</dialog>
	{/if}

	{#if drawerOpen}
		<dialog
			class="drawer-backdrop"
			use:openModal
			onclose={closeDrawer}
			aria-label={drawerCard ? `Card details for ${drawerCard.id}` : drawerReq ? `OpenSpec requirement ${drawerReq.name}` : `Session context for ${selectedOps?.title ?? ''}`}
		>
			<button
				type="button"
				class="drawer-dismiss"
				aria-label="Close detail drawer"
				onclick={closeDrawer}
			></button>

			<aside class="drawer-panel">
				{#if errorMsg}<div class="banner error" role="alert">{errorMsg}</div>{/if}
				<div role="status">{#if statusNotice}<div class="banner info">{statusNotice}</div>{/if}</div>
				{#if drawerCard && drawerCardRel}
					<header class="drawer-header">
						<div class="drawer-title-meta">
							<span class="card-id">{drawerCard.id}</span>
							<span class="badge forge-{drawerCard.forge || 'local'}">{drawerCard.forge || 'local'}</span>
							<span class="badge type-{drawerCard.type}">{drawerCard.type}</span>
							{#if drawerCard.agent}
								<span class="agent-tag {drawerCard.agent}">{drawerCard.agent}</span>
							{/if}
						</div>
						<button type="button" class="btn secondary compact" onclick={closeDrawer}>
							✕ Close
						</button>
					</header>

					<h2 class="drawer-title">{drawerCard.title}</h2>

					{#if safeHref(drawerCard.url)}
						<a href={safeHref(drawerCard.url)} target="_blank" rel="noreferrer" class="pr-link">
							Open on {drawerCard.forge || 'remote forge'} ({drawerCard.id}) ↗
						</a>
					{/if}

					{#if drawerCard.hold_reason}
						<div class="hold-alert">{drawerCard.hold_reason}</div>
					{/if}

					<div class="drawer-section">
						<span class="settings-label">Workflow Status &amp; Agent Assignment</span>
						<div class="form-row">
							<label class="drawer-field-label">
								Status Column
								<select
									aria-label="Move {drawerCard.id} to column"
									value={drawerCard.column}
									disabled={movingCards.includes(drawerCard.id)}
									onchange={(e) => drawerCard && moveCard(drawerCard.id, e.currentTarget.value, undefined, e.currentTarget, 'column')}
								>
									{#each BOARD_COLUMNS as dest}
										<option value={dest.id}>{dest.label}</option>
									{/each}
								</select>
							</label>
							<label class="drawer-field-label">
								Assigned Agent
								<select
									aria-label="Assign agent for {drawerCard.id}"
									value={drawerCard.agent || ''}
									disabled={movingCards.includes(drawerCard.id)}
									onchange={(e) => drawerCard && moveCard(drawerCard.id, drawerCard.column, e.currentTarget.value, e.currentTarget, 'agent')}
								>
									<option value="">Unassigned</option>
									<option value="claude">claude</option>
									<option value="codex">codex</option>
									<option value="gemini">gemini</option>
								</select>
							</label>
						</div>
					</div>

					<div class="drawer-section">
						<span class="settings-label">Branch, Milestone &amp; Labels</span>
						<div class="drawer-kv-grid">
							<div class="context-field">
								<dt>Branch</dt>
								<dd><code>{drawerCard.branch || '—'}</code></dd>
							</div>
							<div class="context-field">
								<dt>Milestone</dt>
								<dd>{drawerCard.milestone || '—'}</dd>
							</div>
						</div>
						{#if drawerCard.labels && drawerCard.labels.length > 0}
							<div class="label-row">
								{#each drawerCard.labels as lbl}
									<span class="lbl">{lbl}</span>
								{/each}
							</div>
						{/if}
					</div>

					<div class="drawer-section">
						<span class="settings-label">
							Linked OpenSpec Requirements ({drawerCardRel.requirements.length})
						</span>
						{#if drawerCardRel.requirements.length === 0}
							<div class="empty-box">
								No OpenSpec requirement directly linked to {drawerCard.id}.
							</div>
						{:else}
							<div class="drawer-list">
								{#each drawerCardRel.requirements as req}
									<div class="drawer-linked-card">
										<div class="drawer-linked-head">
											<button
												type="button"
												class="lbl spec-pill clickable-pill"
												onclick={() => openReqDrawer(req.id)}
											>
												📜 {req.id} ↗
											</button>
											<code class="muted">openspec/specs/{req.spec}/spec.md</code>
										</div>
										<strong>{req.name}</strong>
										{#if req.statement}
											<p class="drawer-stmt">{req.statement}</p>
										{/if}
										{#if req.scenarios && req.scenarios.length > 0}
											<div class="scenario-list">
												{#each req.scenarios as sc}
													<div class="scenario-box">
														<strong>Scenario: {sc.name}</strong>
														{#each sc.steps ?? [] as step}
															<div class="scenario-line">{step}</div>
														{/each}
													</div>
												{/each}
											</div>
										{/if}
									</div>
								{/each}
							</div>
						{/if}
					</div>

					<div class="drawer-section">
						<span class="settings-label">
							Linked Worktree / Active Session ({drawerCardRel.opsItems.length})
						</span>
						{#if drawerCardRel.opsItems.length === 0}
							<div class="empty-box">
								No active git worktree or session claim currently matches {drawerCard.id}.
							</div>
						{:else}
							<div class="drawer-list">
								{#each drawerCardRel.opsItems as op}
									<div class="drawer-linked-card">
										<div class="drawer-linked-head">
											<div>
												<span class="agent-tag {op.agent}">{op.agent}</span>
												<span class="badge">{op.kind}</span>
												{#if op.prNumber}
													<span class="badge pr-badge">{op.prNumber}</span>
												{/if}
											</div>
											<button
												type="button"
												class="link-btn"
												onclick={() => openOpsDrawer(op.id)}
											>
												Open session →
											</button>
										</div>
										<strong>{op.title}</strong>
										<code class="muted">{op.writerStatus}</code>
									</div>
								{/each}
							</div>
						{/if}
					</div>
				{:else if drawerReq}
					<header class="drawer-header">
						<div class="drawer-title-meta">
							<span class="lbl spec-pill">📜 {drawerReq.id}</span>
							<code class="muted">openspec/specs/{drawerReq.spec}/spec.md</code>
						</div>
						<button type="button" class="btn secondary compact" onclick={closeDrawer}>
							✕ Close
						</button>
					</header>

					<h2 class="drawer-title">Requirement: {drawerReq.name}</h2>

					{#if drawerReq.statement}
						<div class="drawer-section">
							<span class="settings-label">Specification Statement</span>
							<p class="drawer-stmt">{drawerReq.statement}</p>
						</div>
					{/if}

					<div class="drawer-section">
						<span class="settings-label">
							Acceptance Scenarios ({drawerReq.scenarios?.length ?? 0})
						</span>
						{#if !drawerReq.scenarios || drawerReq.scenarios.length === 0}
							<div class="empty-box">No scenarios defined for this requirement.</div>
						{:else}
							<div class="scenario-list">
								{#each drawerReq.scenarios as sc}
									<div class="scenario-box">
										<strong>Scenario: {sc.name}</strong>
										{#each sc.steps ?? [] as step}
											<div class="scenario-line">{step}</div>
										{/each}
									</div>
								{/each}
							</div>
						{/if}
					</div>

					<div class="drawer-section">
						<span class="settings-label">
							Linked Board Cards ({drawerReqCards.length})
						</span>
						{#if drawerReqCards.length === 0}
							<div class="empty-box">No board cards currently linked to this requirement.</div>
						{:else}
							<div class="drawer-list">
								{#each drawerReqCards as lc}
									<button
										type="button"
										class="drawer-linked-card clickable-card"
										onclick={() => openCardDrawer(lc.id)}
									>
										<div class="drawer-linked-head">
											<div>
												<span class="card-id">{lc.id}</span>
												<span class="badge">{lc.column}</span>
												{#if lc.agent}
													<span class="agent-tag {lc.agent}">{lc.agent}</span>
												{/if}
											</div>
											<span class="muted">Inspect Card →</span>
										</div>
										<strong>{lc.title}</strong>
										{#if lc.branch}
											<code class="muted">{lc.branch}</code>
										{/if}
									</button>
								{/each}
							</div>
						{/if}
					</div>
				{:else if selectedOps}
					<header class="drawer-header">
						<div class="drawer-title-meta">
							<span class="agent-tag {selectedOps.agent}">{selectedOps.agent}</span>
							{#if selectedOps.mergeStatus === 'merged'}
								<span
									class="badge merged-badge"
									title={selectedOps.mergeEvidence || 'Branch already merged into main'}
									aria-label="Merged or potentially stale worktree"
								>
									✓ Merged / potentially stale
								</span>
							{/if}
							{#if selectedOps.drifted}
								<span class="badge warn">HEAD DRIFTED</span>
							{:else if selectedOps.kind === 'worktree' && selectedOps.mergeStatus !== 'merged'}
								<span class="badge ok">Active Worktree</span>
							{:else if selectedOps.kind !== 'worktree'}
								<span class="badge">{selectedOps.statusColumn || 'Claim'}</span>
							{/if}
						</div>
						<button type="button" class="btn secondary compact" onclick={closeDrawer}>
							✕ Close
						</button>
					</header>

					<h2 class="drawer-title">Session context: {selectedOps.title}</h2>
					<dl class="context-grid">
						<div class="context-field">
							<dt>Card / Last Commit</dt>
							<dd>{selectedOps.goal}</dd>
						</div>
						<div class="context-field">
							<dt>Linked PR / Card</dt>
							<dd>
								{#if selectedOps.prNumber && safeHref(selectedOps.prUrl)}
									<a href={safeHref(selectedOps.prUrl)} target="_blank" rel="noreferrer" class="pr-link">
										{selectedOps.prNumber} ↗
									</a>
									<span class="muted"> · {selectedOps.addresses}</span>
								{:else if selectedOps.prNumber}
									<span class="badge pr-badge">{selectedOps.prNumber}</span>
									<span> {selectedOps.addresses}</span>
								{:else}
									{selectedOps.addresses}
								{/if}
							</dd>
						</div>
						<div class="context-field">
							<dt>Branch &amp; Writer Status</dt>
							<dd><code>{selectedOps.writerStatus}</code></dd>
						</div>
						<div class="context-field">
							<dt>Holds</dt>
							<dd>{selectedOps.constraints}</dd>
						</div>
					</dl>
					<SessionFacts session={selectedOps.session} handoffs={selectedOps.handoffs} />
					{#if selectedOps.session}
						<RunTokens worktrees={[{ path: selectedOps.session.path, label: selectedOps.branch }]} headers={() => authHeaders()} />
					{/if}
				{/if}
			</aside>
		</dialog>
	{/if}
</div>

<style>
	:global(body) {
		margin: 0;
		font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, Oxygen, Ubuntu, sans-serif;
		background: #0b0f19;
		color: #e2e8f0;
	}
	.shell {
		min-height: 100vh;
		display: flex;
		flex-direction: column;
	}
	.statusbar {
		display: flex;
		justify-content: space-between;
		align-items: center;
		flex-wrap: wrap;
		gap: 1rem;
		padding: 0.9rem 1.4rem;
		background: #111827;
		border-bottom: 1px solid #1e293b;
	}
	.logo-badge {
		background: linear-gradient(135deg, #3b82f6, #8b5cf6);
		color: #fff;
		font-weight: 800;
		font-size: 0.95rem;
		padding: 0.45rem 0.7rem;
		border-radius: 0.5rem;
		letter-spacing: 0.04em;
	}
	.pill-group {
		display: flex;
		align-items: center;
		background: #1e293b;
		padding: 0.25rem;
		border-radius: 0.45rem;
		gap: 0.25rem;
		width: fit-content;
	}
	.mode-btn {
		background: transparent;
		border: none;
		color: #cbd5e1;
		font-size: 0.75rem;
		font-weight: 600;
		padding: 0.32rem 0.65rem;
		border-radius: 0.35rem;
		cursor: pointer;
		text-transform: uppercase;
	}
	.mode-btn.active {
		background: #2563eb;
		color: #fff;
	}
	.user-btn {
		display: inline-flex;
		align-items: center;
		gap: 0.5rem;
		background: #1e293b;
		border: 1px solid #334155;
		color: #f8fafc;
		padding: 0.28rem 0.65rem 0.28rem 0.35rem;
		border-radius: 999px;
		font-size: 0.8rem;
		font-weight: 600;
		cursor: pointer;
	}
	.user-btn:hover {
		border-color: #475569;
		background: #263349;
	}
	.user-avatar {
		width: 24px;
		height: 24px;
		border-radius: 50%;
		background: linear-gradient(135deg, #3b82f6, #8b5cf6);
		color: #fff;
		font-size: 0.68rem;
		font-weight: 800;
		display: inline-flex;
		align-items: center;
		justify-content: center;
		letter-spacing: 0.02em;
	}
	.user-avatar.large {
		width: 38px;
		height: 38px;
		font-size: 0.9rem;
	}
	.user-name {
		max-width: 140px;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.user-gear {
		color: #94a3b8;
		font-size: 0.82rem;
	}
	.user-card {
		display: flex;
		align-items: center;
		gap: 0.75rem;
		background: #0b0f19;
		border: 1px solid #1e293b;
		border-radius: 0.5rem;
		padding: 0.75rem;
	}
	.user-card-info {
		display: flex;
		flex-direction: column;
		gap: 0.15rem;
	}
	.settings-section {
		display: flex;
		flex-direction: column;
		gap: 0.45rem;
		padding-top: 0.25rem;
		border-top: 1px solid #1e293b;
	}
	.settings-label {
		font-size: 0.78rem;
		font-weight: 600;
		color: #cbd5e1;
	}
	.settings-hint {
		font-size: 0.72rem;
		color: #94a3b8;
	}
	.settings-list {
		display: flex;
		flex-direction: column;
		gap: 0.35rem;
	}
	.settings-item {
		display: flex;
		justify-content: space-between;
		align-items: center;
		gap: 0.5rem;
		background: #0b0f19;
		border: 1px solid #1e293b;
		border-radius: 0.4rem;
		padding: 0.4rem 0.6rem;
		font-size: 0.78rem;
	}
	.settings-item-actions {
		display: flex;
		align-items: center;
		gap: 0.35rem;
	}
	.inline-form {
		display: flex;
		gap: 0.45rem;
		align-items: center;
	}
	.inline-form input {
		flex: 1;
	}
	.forge-config-form {
		display: flex;
		flex-direction: column;
		gap: 0.45rem;
	}
	/* A select is as wide as its longest option, and option text is each checkout's folder name, so one long name
	 * would widen the page whether or not it is selected (#777 round 2). The cap keeps the switcher, its label and
	 * + Repo inside the bar from 760px up. */
	.repo-switcher select {
		padding: 0.2rem 0.45rem;
		font-weight: 600;
		max-width: 18rem;
	}
	.status-chip {
		display: flex;
		align-items: center;
		gap: 0.4rem;
		background: #1e293b;
		padding: 0.32rem 0.65rem;
		border-radius: 0.45rem;
		font-size: 0.78rem;
	}
	.dot {
		width: 8px;
		height: 8px;
		border-radius: 50%;
		display: inline-block;
	}
	.dot.ok {
		background: #10b981;
	}
	.dot.warn {
		background: #f59e0b;
	}
	.link-btn {
		background: #334155;
		border: none;
		color: #e2e8f0;
		font-size: 0.72rem;
		padding: 0.18rem 0.45rem;
		border-radius: 0.3rem;
		cursor: pointer;
	}
	.btn {
		border: none;
		border-radius: 0.45rem;
		padding: 0.45rem 0.85rem;
		font-size: 0.8rem;
		font-weight: 600;
		cursor: pointer;
	}
	.btn.compact {
		padding: 0.3rem 0.65rem;
		font-size: 0.74rem;
		white-space: nowrap;
	}
	.sr-only {
		position: absolute;
		width: 1px;
		height: 1px;
		padding: 0;
		margin: -1px;
		overflow: hidden;
		clip: rect(0, 0, 0, 0);
		white-space: nowrap;
		border: 0;
	}
	.btn.primary {
		background: #2563eb;
		color: #fff;
	}
	.btn.secondary {
		background: #1e293b;
		color: #e2e8f0;
		border: 1px solid #334155;
	}
	/* Server error text can carry an unbroken path; it wraps rather than widening the page (#777 round 2). */
	.banner {
		padding: 0.55rem 1.4rem;
		font-size: 0.82rem;
		font-weight: 600;
		overflow-wrap: anywhere;
	}
	.banner.info {
		background: #1e3a8a;
		color: #dbeafe;
	}
	.banner.error {
		background: #7f1d1d;
		color: #fecaca;
	}
	.banner.warn {
		background: #78350f;
		color: #fde68a;
	}
	.strip-header {
		display: flex;
		justify-content: space-between;
		align-items: center;
		font-size: 0.8rem;
		margin-bottom: 0.55rem;
		gap: 0.6rem;
	}
	.ops-list {
		display: flex;
		flex-direction: column;
		gap: 0.38rem;
		max-height: 8.5rem;
		overflow-y: auto;
	}
	.ops-row {
		display: flex;
		flex-wrap: wrap;
		justify-content: space-between;
		align-items: center;
		gap: 0.6rem;
		background: #0b0f19;
		border: 1px solid #1e293b;
		border-radius: 0.42rem;
		padding: 0.45rem 0.65rem;
		color: #e2e8f0;
		font-size: 0.78rem;
		text-align: left;
	}
	.ops-row.merged-stale {
		opacity: 0.85;
	}
	.badge.merged-badge {
		background: rgba(16, 185, 129, 0.16);
		border: 1px solid rgba(16, 185, 129, 0.45);
		color: #6ee7b7;
	}
	.ops-row-main {
		display: flex;
		align-items: center;
		gap: 0.4rem;
		min-width: 0;
		flex: 1 1 auto;
	}
	.ops-row-title {
		font-weight: 600;
		color: #f8fafc;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.ops-row-meta {
		display: flex;
		align-items: center;
		flex-wrap: wrap;
		gap: 0.4rem;
		min-width: 0;
		font-size: 0.74rem;
		color: #94a3b8;
	}
	.badge.pr-badge {
		background: rgba(139, 92, 246, 0.25);
		color: #c4b5fd;
	}
	.pr-link {
		color: #93c5fd;
		font-weight: 700;
		text-decoration: none;
	}
	.pr-link:hover {
		text-decoration: underline;
	}
	.context-grid {
		display: grid;
		grid-template-columns: 1fr 1fr;
		gap: 0.45rem 0.85rem;
		margin: 0;
	}
	.context-field {
		background: #0b0f19;
		border: 1px solid #1e293b;
		border-radius: 0.4rem;
		padding: 0.4rem 0.6rem;
	}
	.context-field-wide {
		grid-column: 1 / -1;
	}
	.context-field dt {
		font-size: 0.68rem;
		font-weight: 700;
		text-transform: uppercase;
		color: #94a3b8;
		margin-bottom: 0.15rem;
	}
	.context-field dd {
		margin: 0;
		font-size: 0.78rem;
		color: #f1f5f9;
		line-height: 1.35;
	}
	.tabs-bar {
		display: flex;
		justify-content: space-between;
		align-items: center;
		flex-wrap: wrap;
		gap: 0.75rem;
		padding: 0.65rem 1.4rem;
		background: #111827;
		border-bottom: 1px solid #1e293b;
	}
	.tab-btn {
		background: transparent;
		border: 1px solid transparent;
		color: #94a3b8;
		padding: 0.42rem 0.8rem;
		border-radius: 0.4rem;
		font-size: 0.82rem;
		font-weight: 600;
		cursor: pointer;
	}
	.tab-btn.active {
		background: #1e293b;
		color: #fff;
		border-color: #334155;
	}
	.filters {
		display: flex;
		gap: 0.5rem;
		flex-wrap: wrap;
	}
	input,
	select {
		background: #0b0f19;
		border: 1px solid #334155;
		color: #e2e8f0;
		padding: 0.38rem 0.6rem;
		border-radius: 0.38rem;
		font-size: 0.78rem;
	}
	.main-area {
		padding: 1rem 1.4rem;
		flex: 1;
	}
	.kanban-grid {
		display: grid;
		grid-template-columns: repeat(var(--columns, 6), minmax(220px, 1fr));
		gap: 0.8rem;
		overflow-x: auto;
		padding-bottom: 0.5rem;
	}
	.kanban-col {
		background: #111827;
		border: 1px solid #1e293b;
		border-radius: 0.55rem;
		display: flex;
		flex-direction: column;
		min-height: 420px;
		min-width: 0;
		overflow: hidden;
	}
	.col-header {
		padding: 0.65rem 0.8rem;
		border-top: 3px solid #64748b;
		border-bottom: 1px solid #1e293b;
		display: flex;
		justify-content: space-between;
		align-items: center;
		font-weight: 700;
		font-size: 0.82rem;
	}
	.col-count {
		background: #1e293b;
		color: #cbd5e1;
		font-size: 0.72rem;
		padding: 0.12rem 0.45rem;
		border-radius: 999px;
	}
	.col-body {
		padding: 0.65rem;
		display: flex;
		flex-direction: column;
		gap: 0.6rem;
		min-width: 0;
	}
	.card {
		background: #0b0f19;
		border: 1px solid #1e293b;
		border-radius: 0.48rem;
		padding: 0.7rem;
		display: flex;
		flex-direction: column;
		gap: 0.45rem;
		min-width: 0;
		width: 100%;
		box-sizing: border-box;
		overflow: hidden;
		text-align: left;
		color: inherit;
		font: inherit;
		cursor: pointer;
		transition: border-color 0.12s ease, background 0.12s ease;
	}
	.card:hover {
		border-color: #3b82f6;
		background: #131c2e;
	}
	.card.selected {
		border-color: #3b82f6;
		background: rgba(59, 130, 246, 0.14);
	}
	.card-top {
		display: flex;
		justify-content: space-between;
		align-items: center;
		gap: 0.3rem;
		min-width: 0;
		width: 100%;
	}
	.card-id {
		font-family: monospace;
		font-size: 0.74rem;
		color: #94a3b8;
		font-weight: 700;
	}
	.card-badges {
		display: flex;
		gap: 0.25rem;
		flex-wrap: wrap;
	}
	.card-title {
		margin: 0;
		font-size: 0.84rem;
		line-height: 1.35;
		color: #f8fafc;
		overflow-wrap: anywhere;
	}
	.card-branch {
		font-size: 0.72rem;
		color: #38bdf8;
		overflow-wrap: anywhere;
	}
	.hold-alert {
		background: rgba(239, 68, 68, 0.14);
		border-left: 3px solid #ef4444;
		color: #fca5a5;
		padding: 0.3rem 0.45rem;
		font-size: 0.73rem;
		border-radius: 0.25rem;
	}
	.label-row {
		display: flex;
		flex-wrap: wrap;
		gap: 0.25rem;
		align-items: center;
	}
	.lbl {
		background: #1e293b;
		color: #cbd5e1;
		font-size: 0.68rem;
		padding: 0.12rem 0.4rem;
		border-radius: 0.25rem;
	}
	.lbl.spec-pill {
		background: rgba(59, 130, 246, 0.2);
		border: 1px solid rgba(59, 130, 246, 0.4);
		color: #93c5fd;
		font-weight: 600;
	}
	.clickable-pill {
		cursor: pointer;
		font-family: inherit;
	}
	.clickable-pill:hover {
		background: rgba(59, 130, 246, 0.32);
	}
	.table-title-btn {
		background: transparent;
		border: none;
		color: #f8fafc;
		padding: 0;
		font: inherit;
		text-align: left;
		cursor: pointer;
	}
	.table-title-btn:hover {
		color: #60a5fa;
		text-decoration: underline;
	}
	.badge {
		font-size: 0.68rem;
		font-weight: 700;
		padding: 0.12rem 0.4rem;
		border-radius: 0.25rem;
		background: #1e293b;
		color: #cbd5e1;
		text-transform: uppercase;
	}
	.badge.ok {
		background: rgba(16, 185, 129, 0.2);
		color: #6ee7b7;
	}
	.badge.warn {
		background: rgba(245, 158, 11, 0.2);
		color: #fcd34d;
	}
	.badge.forge-github {
		background: #1e293b;
		color: #f8fafc;
	}
	.badge.forge-gitea {
		background: rgba(16, 185, 129, 0.2);
		color: #6ee7b7;
	}
	.agent-tag {
		font-size: 0.68rem;
		font-weight: 700;
		padding: 0.12rem 0.4rem;
		border-radius: 0.25rem;
		text-transform: uppercase;
	}
	.agent-tag.claude {
		background: rgba(217, 119, 6, 0.25);
		color: #fcd34d;
	}
	.agent-tag.codex {
		background: rgba(16, 185, 129, 0.25);
		color: #6ee7b7;
	}
	.agent-tag.gemini {
		background: rgba(59, 130, 246, 0.25);
		color: #93c5fd;
	}
	.panel {
		background: #111827;
		border: 1px solid #1e293b;
		border-radius: 0.55rem;
		padding: 1rem;
	}
	.panel h2 {
		margin: 0 0 0.35rem;
		font-size: 1rem;
	}
	.openspec-stack {
		display: flex;
		flex-direction: column;
		gap: 1rem;
	}
	.spec-panel-header {
		display: flex;
		justify-content: space-between;
		align-items: flex-start;
		gap: 1rem;
	}
	.canon-spec-block {
		margin-top: 0.75rem;
		padding-top: 0.75rem;
		border-top: 1px solid #1e293b;
	}
	.canon-spec-header {
		display: flex;
		justify-content: space-between;
		align-items: center;
		gap: 0.5rem;
		margin-bottom: 0.35rem;
	}
	.canon-spec-purpose {
		margin: 0 0 0.75rem;
		font-size: 0.8rem;
		color: #cbd5e1;
		line-height: 1.4;
	}
	.req-grid {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(290px, 1fr));
		gap: 0.7rem;
	}
	.req-card {
		background: #0b0f19;
		border: 1px solid #1e293b;
		border-radius: 0.48rem;
		padding: 0.7rem;
		display: flex;
		flex-direction: column;
		justify-content: space-between;
		gap: 0.55rem;
	}
	.req-card.selected {
		border-color: #3b82f6;
		background: rgba(59, 130, 246, 0.12);
	}
	.req-card-main {
		background: transparent;
		border: none;
		color: inherit;
		font: inherit;
		padding: 0;
		text-align: left;
		display: flex;
		flex-direction: column;
		gap: 0.35rem;
		cursor: pointer;
	}
	.req-card-main:hover .req-card-title {
		color: #60a5fa;
	}
	.req-card-top {
		display: flex;
		justify-content: space-between;
		align-items: center;
		gap: 0.4rem;
	}
	.req-card-title {
		font-size: 0.84rem;
		color: #f8fafc;
	}
	.req-card-stmt {
		margin: 0;
		font-size: 0.76rem;
		color: #cbd5e1;
		line-height: 1.35;
	}
	.req-card-links {
		display: flex;
		align-items: center;
		flex-wrap: wrap;
		gap: 0.3rem;
		padding-top: 0.4rem;
		border-top: 1px solid #1e293b;
	}
	.card-pill {
		font-family: monospace;
	}
	.data-table {
		width: 100%;
		border-collapse: collapse;
		font-size: 0.8rem;
		margin-top: 0.6rem;
	}
	.data-table th,
	.data-table td {
		text-align: left;
		padding: 0.55rem 0.65rem;
		border-bottom: 1px solid #1e293b;
	}
	.data-table th {
		color: #94a3b8;
		font-size: 0.74rem;
		text-transform: uppercase;
	}
	.muted {
		color: #94a3b8;
		font-size: 0.78rem;
	}
	.proposal-text {
		white-space: pre-wrap;
		overflow-wrap: anywhere;
		max-height: 28rem;
		overflow-y: auto;
		font-size: 0.8rem;
	}
	.empty-box {
		background: #0b0f19;
		border: 1px dashed #334155;
		padding: 0.9rem;
		border-radius: 0.45rem;
		font-size: 0.82rem;
		color: #cbd5e1;
		margin-top: 0.65rem;
	}
	dialog.modal-backdrop, dialog.drawer-backdrop {
		margin: 0;
		padding: 0;
		border: 0;
		color: inherit;
		width: 100%;
		height: 100dvh;
		max-width: none;
		max-height: none;
		box-sizing: border-box;
	}

	.modal-backdrop {
		position: fixed;
		inset: 0;
		background: rgba(0, 0, 0, 0.7);
		display: flex;
		align-items: center;
		justify-content: center;
		z-index: 50;
	}
	.modal {
		background: #111827;
		border: 1px solid #334155;
		border-radius: 0.6rem;
		padding: 1.25rem;
		width: 100%;
		max-width: 480px;
		display: flex;
		flex-direction: column;
		gap: 0.75rem;
	}
	.modal.modal-wide {
		max-width: 540px;
		max-height: 88vh;
		overflow-y: auto;
	}
	.modal h2 {
		margin: 0;
		font-size: 1.05rem;
	}
	.modal label {
		display: flex;
		flex-direction: column;
		gap: 0.3rem;
		font-size: 0.78rem;
		color: #cbd5e1;
	}
	.form-row {
		display: grid;
		grid-template-columns: 1fr 1fr;
		gap: 0.65rem;
	}
	.modal-actions {
		display: flex;
		justify-content: flex-end;
		gap: 0.5rem;
		margin-top: 0.4rem;
	}
	.drawer-backdrop {
		position: fixed;
		inset: 0;
		z-index: 60;
		display: flex;
		justify-content: flex-end;
		background: rgba(0, 0, 0, 0.65);
	}
	.drawer-dismiss {
		flex: 1;
		background: transparent;
		border: none;
		cursor: pointer;
	}
	.drawer-panel {
		width: 100%;
		max-width: 520px;
		height: 100vh;
		box-sizing: border-box;
		background: #111827;
		border-left: 1px solid #334155;
		padding: 1.2rem 1.35rem;
		overflow-y: auto;
		display: flex;
		flex-direction: column;
		gap: 0.85rem;
		box-shadow: -12px 0 32px rgba(0, 0, 0, 0.5);
	}
	.drawer-header {
		display: flex;
		justify-content: space-between;
		align-items: center;
		gap: 0.5rem;
	}
	.drawer-title-meta {
		display: flex;
		align-items: center;
		gap: 0.4rem;
		flex-wrap: wrap;
	}
	.drawer-title {
		margin: 0;
		font-size: 1.05rem;
		line-height: 1.35;
		color: #f8fafc;
	}
	.drawer-section {
		display: flex;
		flex-direction: column;
		gap: 0.45rem;
		padding-top: 0.65rem;
		border-top: 1px solid #1e293b;
	}
	.drawer-field-label {
		display: flex;
		flex-direction: column;
		gap: 0.28rem;
		font-size: 0.75rem;
		color: #cbd5e1;
	}
	.drawer-kv-grid {
		display: grid;
		grid-template-columns: 1fr 1fr;
		gap: 0.5rem;
	}
	.drawer-list {
		display: flex;
		flex-direction: column;
		gap: 0.55rem;
	}
	.drawer-linked-card {
		background: #0b0f19;
		border: 1px solid #1e293b;
		border-radius: 0.45rem;
		padding: 0.65rem 0.75rem;
		display: flex;
		flex-direction: column;
		gap: 0.38rem;
		text-align: left;
		color: inherit;
		font: inherit;
	}
	.drawer-linked-card.clickable-card {
		cursor: pointer;
		width: 100%;
		box-sizing: border-box;
	}
	.drawer-linked-card.clickable-card:hover {
		border-color: #3b82f6;
		background: #131c2e;
	}
	.drawer-linked-head {
		display: flex;
		justify-content: space-between;
		align-items: center;
		gap: 0.4rem;
	}
	.drawer-stmt {
		margin: 0;
		font-size: 0.78rem;
		color: #cbd5e1;
		line-height: 1.4;
	}
	.scenario-list {
		display: flex;
		flex-direction: column;
		gap: 0.4rem;
		margin-top: 0.2rem;
	}
	.scenario-box {
		background: #111827;
		border: 1px solid #1e293b;
		border-radius: 0.38rem;
		padding: 0.45rem 0.6rem;
		font-size: 0.75rem;
		display: flex;
		flex-direction: column;
		gap: 0.2rem;
	}
	.scenario-line {
		color: #cbd5e1;
		line-height: 1.35;
	}
	.statusbar {
		position: sticky;
		top: 0;
		z-index: 2;
	}
	.count-pill {
		background: transparent;
		border: 1px solid #334155;
		border-radius: 999px;
		color: #e2e8f0;
		padding: 0.2rem 0.7rem;
		font-size: 0.8rem;
		white-space: nowrap;
		cursor: pointer;
	}
	.count-pill b {
		font-variant-numeric: tabular-nums;
	}
	.count-pill.hot {
		border-color: #f5b942;
		color: #fde68a;
	}
	.grow {
		flex: 1;
	}
	.sync-age {
		font-size: 0.78rem;
		white-space: nowrap;
	}
	.tabs-bar {
		overflow-x: auto;
		flex-wrap: nowrap;
		justify-content: flex-start;
	}
	.tab-btn[aria-selected='true'] {
		background: #1e293b;
		color: #fff;
		border-color: #334155;
	}
	.tab-btn:focus-visible,
	.count-pill:focus-visible {
		outline: 2px solid #93c5fd;
		outline-offset: 2px;
	}
	.tab-panel {
		display: flex;
		flex-direction: column;
		gap: 1rem;
		min-width: 0;
	}
	/* The author display above would otherwise beat the hidden attribute's UA display: none. */
	.tab-panel[hidden] {
		display: none;
	}
	.work-toolbar {
		align-items: center;
	}
	.btn[aria-pressed='true'] {
		background: #1e293b;
		border-color: #3b82f6;
		color: #fff;
	}
	/* A wide table (an unbroken branch or file name) scrolls inside its own region, never the page (#767 R4). */
	.table-scroll {
		overflow-x: auto;
		max-width: 100%;
	}
	.running-now .ops-list {
		max-height: none;
	}
	/* #766's .strip carried this: overflow-wrap is inherited, so a branch or path with no break opportunity wraps
	 * instead of widening the page. Running now and the session drawer now hold what .strip held, and Specs and
	 * Harness (.openspec-stack) show branches, worktree paths and caveats from the same sources (#767). */
	.running-now,
	.drawer-panel,
	.openspec-stack {
		overflow-wrap: anywhere;
	}
	.inline-h2 {
		display: inline;
	}
	details.panel > summary {
		cursor: pointer;
	}
	/* Beside herdr or Enjoy the window is often narrow: one board column, and an empty column keeps only its
	   header (#767). */
	@media (max-width: 999px) {
		.kanban-grid {
			grid-template-columns: minmax(0, 1fr);
			overflow-x: visible;
		}
		.kanban-col.empty {
			min-height: 0;
		}
		.kanban-col.empty .col-body {
			display: none;
		}
		.statusbar,
		.main-area,
		.tabs-bar {
			padding-left: 1rem;
			padding-right: 1rem;
		}
	}
</style>
