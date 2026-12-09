<script lang="ts">
	import { onMount, untrack } from 'svelte';
	import { startUsageRefresh } from './usage';
	import { createTokensLoader, tokenRows, type TokenState } from './tokens';

	let {
		path,
		headers = () => ({}),
		initial,
		now: fixedNow
	}: { path: string; headers?: () => Record<string, string>; initial?: TokenState; now?: number } = $props();
	let tokens = $state<TokenState | undefined>(untrack(() => initial));
	let now = $state(untrack(() => fixedNow) ?? Date.now());
	const rows = $derived(tokenRows(tokens, path, now));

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

<section class="run-tokens" aria-label="Token counts for this worktree">
	<h3>Tokens <span class="muted">(sessions that worked in this worktree; refreshed every minute while visible)</span></h3>
	<ul>
		{#each rows as row (row.key)}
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
