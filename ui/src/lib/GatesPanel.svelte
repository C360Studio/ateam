<script lang="ts">
	import { relativeAge, safeHref, type OwnerGate, type RulingRow } from './board';

	// Read-only by design (#741): every row is a link, and the panel holds no button or form.
	let {
		gates = [],
		rulings = [],
		proposalsError = '',
		skipped = [],
		now = Date.now()
	}: { gates?: OwnerGate[]; rulings?: RulingRow[]; proposalsError?: string; skipped?: string[]; now?: number } = $props();
</script>

<section class="gates" aria-label="Gates: what waits on the owner">
	<h2>Waiting on you ({gates.length})</h2>
	{#if proposalsError}
		<p class="warn" role="alert">Proposals not read: {proposalsError}</p>
	{/if}
	{#if skipped.length > 0}
		<p class="warn">Proposals not read in: {skipped.join(', ')}</p>
	{/if}
	{#if gates.length === 0}
		<p class="muted">Nothing is waiting on you.</p>
	{:else}
		<ul class="gate-list">
			{#each gates as g, i (g.kind + g.ref + i)}
				<li class="gate {g.kind}">
					<strong>{g.label}</strong>
					{#if safeHref(g.link)}
						<a href={safeHref(g.link)} target="_blank" rel="noopener noreferrer">{g.ref}</a>
					{:else}
						<span>{g.ref}</span>
					{/if}
					<span class="muted">· {g.facts.join(' · ')}</span>
					{#if g.agentText}
						<blockquote class="agent-text" aria-label="Agent-written handoff goal">
							<span class="muted">Agent-written:</span>
							{g.agentText}
						</blockquote>
					{/if}
				</li>
			{/each}
		</ul>
	{/if}

	<h3>Recent judge rulings ({rulings.length})</h3>
	<p class="muted">
		From the comments the last sync read: open issues, and open pull requests with a local worktree.
	</p>
	{#if rulings.length === 0}
		<p class="muted">No ruling read.</p>
	{:else}
		<ul class="gate-list">
			{#each rulings as r, i (r.ref + (r.url ?? '') + i)}
				<li>
					{#if safeHref(r.itemUrl)}
						<a href={safeHref(r.itemUrl)} target="_blank" rel="noopener noreferrer">{r.ref}</a>
					{:else}
						<span>{r.ref}</span>
					{/if}
					<span class="muted">· {relativeAge(r.at, now)}</span>
					{#if safeHref(r.url)}
						· <a href={safeHref(r.url)} target="_blank" rel="noopener noreferrer">ruling</a>
					{/if}
					<blockquote class="agent-text" aria-label="Agent-written ruling">
						<span class="muted">Agent-written:</span>
						<span>Question: {r.question}</span><br />
						<span>Ruling: {r.ruling}</span>
					</blockquote>
				</li>
			{/each}
		</ul>
	{/if}
</section>

<style>
	/* The Usage and Model routing panels' card (#766 D1): the page's .strip is scoped to +page.svelte. */
	.gates {
		margin: 1rem 1.4rem;
		padding: 1rem;
		background: #111827;
		border: 1px solid #334155;
		border-radius: 12px;
		color: #e2e8f0;
	}
	.gates a {
		color: #93c5fd;
	}
	.gates h2 {
		font-size: 1rem;
		margin: 0 0 0.5rem;
	}
	.gates h3 {
		font-size: 0.9rem;
		margin: 1rem 0 0.25rem;
	}
	.gate-list {
		list-style: none;
		margin: 0;
		padding: 0;
		display: grid;
		gap: 0.5rem;
	}
	.gate-list li {
		overflow-wrap: anywhere;
	}
	.agent-text {
		margin: 0.25rem 0 0;
		padding-left: 0.75rem;
		border-left: 3px solid var(--border, #888);
	}
	.muted {
		opacity: 0.75;
	}
	.warn {
		color: #fde68a;
	}
</style>
