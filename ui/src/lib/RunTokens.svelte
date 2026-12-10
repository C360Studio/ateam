<script lang="ts">
	import { onMount, untrack } from 'svelte';
	import { startUsageRefresh } from './usage';
	import { createTokensLoader, tokenRows, type TokenState } from './tokens';

	// One panel and one loader for any number of worktrees: /api/tokens already reports every worktree, so Harness
	// lists them all from one request a minute and the session drawer passes its own (#767 D7). Harness labels every
	// worktree, a lone one included; the drawer, which already names its session, does not.
	let {
		worktrees,
		labelled = false,
		headers = () => ({}),
		initial,
		now: fixedNow
	}: {
		worktrees: { path: string; label: string }[];
		labelled?: boolean;
		headers?: () => Record<string, string>;
		initial?: TokenState;
		now?: number;
	} = $props();
	let tokens = $state<TokenState | undefined>(untrack(() => initial));
	let now = $state(untrack(() => fixedNow) ?? Date.now());

	onMount(() => {
		const loader = createTokensLoader((state) => {
			now = Date.now();
			tokens = state;
		});
		const load = () => loader.load(headers());
		return startUsageRefresh(
			{ document, setInterval: (fn, ms) => window.setInterval(fn, ms), clearInterval: (id) => window.clearInterval(id as number) },
			load,
			() => (now = Date.now())
		);
	});
</script>

<section class="run-tokens" aria-label={labelled ? 'Token counts by worktree' : 'Token counts for this worktree'}>
	<h3>Tokens <span class="muted">(sessions that worked in {labelled ? 'each worktree' : 'this worktree'}; refreshed every minute while visible)</span></h3>
	{#each worktrees as wt (wt.path)}
		{#if labelled}<h4>{wt.label}</h4>{/if}
		<ul aria-label={labelled ? `Tokens for ${wt.label}` : undefined}>
			{#each tokenRows(tokens, wt.path, now) as row (row.key)}
				<li aria-label={row.name}>
					<strong>{row.name}</strong>
					{#if row.known}
						· {row.sessions} · read {row.age}
						{#if row.stability}<span class="stability">{row.stability}</span>{/if}
						<dl>
							{#each row.figures as f}
								<div><dt>{f.label}</dt><dd>{f.value}</dd></div>
							{/each}
						</dl>
						{#if row.note}<p class="muted">{row.note}</p>{/if}
					{:else}
						· <span class="unknown">unknown</span>: <span class="reason">{row.reason}</span>
					{/if}
				</li>
			{/each}
		</ul>
	{:else}
		<p class="muted">No worktree to report.</p>
	{/each}
</section>

<style>
	.run-tokens {
		font-size: 0.78rem;
		color: #f1f5f9;
		line-height: 1.35;
		margin-top: 0.5rem;
	}
	h3 {
		margin: 0 0 0.25rem;
		font-size: 0.85rem;
	}
	h4 {
		margin: 0.6rem 0 0.1rem;
		font-size: 0.8rem;
		overflow-wrap: anywhere;
	}
	ul {
		list-style: none;
		padding: 0;
		margin: 0;
	}
	li {
		margin: 0.25rem 0;
	}
	p {
		margin: 0.1rem 0;
	}
	dl {
		display: flex;
		flex-wrap: wrap;
		gap: 0.15rem 0.9rem;
		margin: 0.15rem 0 0;
	}
	dl div {
		display: flex;
		gap: 0.3rem;
	}
	dt {
		color: #cbd5e1;
	}
	dd {
		margin: 0;
		font-weight: 600;
	}
	.muted {
		color: #94a3b8;
	}
	.unknown {
		color: #fde68a;
	}
	.reason {
		overflow-wrap: anywhere;
	}
	.stability {
		border: 1px solid #64748b;
		border-radius: 999px;
		padding: 0 0.4rem;
		margin-left: 0.3rem;
	}
</style>
