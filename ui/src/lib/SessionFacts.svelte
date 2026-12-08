<script lang="ts">
	import { leaseCheckNote, relativeAge, type SessionHandoff, type WorktreeSession } from './board';

	let {
		session,
		handoffs = [],
		now = Date.now()
	}: { session?: WorktreeSession; handoffs?: SessionHandoff[]; now?: number } = $props();
	const lease = $derived(session?.lease);
</script>

{#if session}
	<section class="facts" aria-label="Session facts">
		<p>
			<strong>Writer lease:</strong>
			{#if !lease || lease.state === 'none'}
				none recorded in this worktree
			{:else}
				<span class="state {lease.state}">{lease.state}{lease.reason ? ` (${lease.reason})` : ''}</span>
				{#if lease.agent || lease.last_seen}
					· {lease.agent || 'unknown agent'} · pid {lease.pid || 'not recorded'} · last seen {relativeAge(lease.last_seen, now)}
				{/if}
				· {leaseCheckNote(lease, session.lease_place)}
			{/if}
		</p>
		<p>
			<strong>Prune:</strong>
			{session.prune.candidate ? 'prune candidate' : `kept: ${session.prune.reason}`}
			{#if session.prune.candidate}({session.prune.reason}){/if}
			<span class="muted">
				· advisory, from cached state as seen from the selected checkout <code>{session.prune.checkout}</code>; forge:
				{session.pr_status}
			</span>
		</p>
		{#if session.prune.command}
			<p class="muted">
				Run there for the authoritative answer: <code>{session.prune.command}</code>
			</p>
		{/if}
	</section>
{/if}

<section class="agent-text" aria-label="Agent-written handoff">
	<h3>Agent-written <span class="muted">(handoff text, not checked by ateam)</span></h3>
	{#if session?.handoff_error}
		<p class="warn" role="alert">
			Handoffs unavailable: {session.handoff_error}{handoffs.length > 0 ? '; showing only the selected checkout\'s copies' : ''}
		</p>
	{/if}
	{#if handoffs.length === 0}
		{#if !session?.handoff_error}<p class="muted">no handoff recorded</p>{/if}
	{:else}
		{#each handoffs as h (h.key)}
			<article>
				<p class="muted">
					<code>{h.key}</code> · {relativeAge(h.updated_at, now)}
					{#if h.stale_reasons && h.stale_reasons.length > 0}
						· <span class="stale">stale: {h.stale_reasons.join('; ')}</span>
					{/if}
				</p>
				<dl>
					<dt>Goal</dt>
					<dd>{h.goal || 'not stated'}</dd>
					<dt>Addresses</dt>
					<dd>{h.addresses || 'not stated'}</dd>
					<dt>Constraints</dt>
					<dd>{h.constraints || 'not stated'}</dd>
					<dt>Done when</dt>
					<dd>{h.done_when || 'not stated'}</dd>
					<dt>Checks</dt>
					<dd><code>{h.checks_to_run || 'not stated'}</code></dd>
				</dl>
			</article>
		{/each}
	{/if}
</section>

<style>
	.facts,
	.agent-text {
		font-size: 0.78rem;
		color: #f1f5f9;
		line-height: 1.35;
	}
	.facts p,
	.agent-text p {
		margin: 0.25rem 0;
	}
	.agent-text {
		margin-top: 0.5rem;
		padding: 0.5rem 0.75rem;
		border-left: 3px dashed #64748b;
		background: rgba(148, 163, 184, 0.08);
	}
	.agent-text h3 {
		margin: 0 0 0.25rem;
		font-size: 0.85rem;
	}
	.agent-text dl {
		display: grid;
		grid-template-columns: max-content 1fr;
		gap: 0.15rem 0.75rem;
		margin: 0.25rem 0 0.5rem;
	}
	.agent-text dt {
		font-weight: 600;
	}
	.agent-text dd {
		margin: 0;
		overflow-wrap: anywhere;
	}
	.muted {
		color: #94a3b8;
	}
	.state.live {
		color: #6ee7b7;
	}
	.state.stale,
	.stale,
	.warn {
		color: #fcd34d;
	}
	code {
		overflow-wrap: anywhere;
	}
</style>
