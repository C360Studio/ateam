<script lang="ts">
 import { onMount, untrack } from 'svelte';
 import { createUsageLoader, hostRows, startUsageRefresh, type UsageState } from './usage';

 let { headers = () => ({}), initial }: { headers?: () => Record<string, string>; initial?: UsageState } = $props();
 let usage = $state<UsageState | undefined>(untrack(() => initial));
 let now = $state(Date.now());
 const rows = $derived(hostRows(usage, now));

 onMount(() => {
  const loader = createUsageLoader((state) => {
   now = Date.now();
   usage = state;
  });
  const load = () => loader.load(headers());
  return startUsageRefresh(
   { document, setInterval: (fn, ms) => window.setInterval(fn, ms), clearInterval: (id) => window.clearInterval(id as number) },
   load,
   () => (now = Date.now())
  );
 });
</script>

<section class="usage-panel" aria-labelledby="usage-title">
 <div class="heading">
  <h2 id="usage-title">Subscription usage</h2>
  <p>Read-only; refreshed every minute while this page is visible</p>
 </div>
 <ul class="hosts">
  {#each rows as row (row.key)}
   <li class="host" aria-label={row.name}>
    <div class="host-head">
     <h3>{row.name}</h3>
     {#if row.known}
      <span class="age">read {row.age}</span>
     {:else}
      <strong class="unknown">unknown</strong>
     {/if}
    </div>
    {#if row.source || row.stability}
     <p class="source">
      {#if row.source}<span>{row.source}</span>{/if}
      {#if row.stability}<span class="stability">{row.stability}</span>{/if}
     </p>
    {/if}
    {#if row.known}
     {#if row.plan}<p class="plan">plan {row.plan}</p>{/if}
     <dl>
      {#each row.windows as w}
       <div>
        <dt>{w.label}</dt>
        <dd>
         <span class="figure" title={w.exact}>{w.figure}</span>
         · {#if w.resetAt}<time datetime={w.resetAt}>{w.reset}</time>{:else}{w.reset}{/if}
        </dd>
       </div>
      {/each}
     </dl>
    {:else}
     <p class="reason">{row.reason}</p>
    {/if}
   </li>
  {/each}
 </ul>
</section>

<style>
 .usage-panel { margin: 0 1.4rem 1rem; padding: 1rem; background: #111827; border: 1px solid #334155; border-radius: 12px; color: #e2e8f0; }
 .heading { display: flex; align-items: baseline; justify-content: space-between; flex-wrap: wrap; gap: .75rem; }
 h2 { font-size: 1rem; margin: 0; }
 h3 { font-size: .9rem; margin: 0; }
 p { font-size: .85rem; line-height: 1.5; margin: .3rem 0; }
 .heading p, .source, .age, .plan, dt { color: #cbd5e1; }
 .hosts { list-style: none; padding: 0; margin: .8rem 0 0; display: grid; grid-template-columns: repeat(auto-fit, minmax(14rem, 1fr)); gap: .75rem; }
 .host { padding: .8rem; background: #0f172a; border: 1px solid #334155; border-radius: 8px; min-width: 0; }
 .host-head { display: flex; justify-content: space-between; align-items: baseline; gap: .5rem; flex-wrap: wrap; }
 .age { font-size: .8rem; }
 .unknown { font-size: .8rem; color: #fde68a; }
 .source { display: flex; gap: .5rem; flex-wrap: wrap; overflow-wrap: anywhere; }
 .stability { border: 1px solid #64748b; border-radius: 999px; padding: 0 .5rem; font-size: .75rem; }
 .reason { overflow-wrap: anywhere; }
 dl { margin: .4rem 0 0; font-size: .85rem; }
 dl div { margin-top: .35rem; }
 dd { margin: 0; overflow-wrap: anywhere; }
 .figure { font-weight: 600; }
</style>
