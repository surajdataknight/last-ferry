<script lang="ts">
  import type { View } from '../types'
  import { clock, secs, upper } from '../format'

  let {
    view,
    pending,
    onstop,
    onready,
  }: {
    view: View
    pending: boolean
    onstop: () => void
    onready: () => void
  } = $props()

  const d = $derived(view.doing)
  const share = $derived(d ? Math.min(Math.max((view.clock - d.since) / Math.max(d.ends - d.since, 1), 0), 1) * 100 : 0)
</script>

<section class="panel doing" class:busy={!!d} class:start={view.state === 'waiting' && !view.ready} aria-label="Your action">
  <h2 class="panel-title">Your action</h2>
  {#if view.state === 'waiting'}
    {#if view.ready}
      <div class="row"><b>You are ready</b></div>
      <p class="small">The clock starts when your rival is ready too.</p>
    {:else}
      <div class="row">
        <b>The clock is stopped</b>
        <button class="btn primary" type="button" disabled={pending} onclick={onready}>Ready</button>
      </div>
      <p class="small">It starts when you {view.match.solo ? 'are' : 'are both'} ready, then runs whatever you do.</p>
    {/if}
    {#if view.match.rival_at}
      <p class="small">Your rival connects at <code>{view.match.rival_at}</code></p>
    {/if}
  {:else if view.aboard}
    <div class="row"><b>Aboard the ferry</b></div>
    <p class="small">She sails at {clock(view.departs)}; nothing to do but wait.</p>
  {:else if d}
    <div class="row">
      <b>{upper(d.what)}</b>
      <button class="btn" type="button" disabled={pending} onclick={onstop}>Stop</button>
    </div>
    <div class="bar"><i style:width="{share}%"></i></div>
    <p class="small">
      {clock(d.since)} to {clock(d.ends)} ·&thinsp; {secs(d.ends - view.clock)} left{d.kind === 'watch' && !d.set
        ? ', then the watch is set'
        : ''}
    </p>
  {:else}
    <div class="row"><b class="idle">Nothing in progress</b></div>
    <p class="small">Pick an action below: click it or press its number.</p>
  {/if}
</section>

<style>
  .doing {
    min-height: 112px;
  }
  .doing.busy {
    border-color: var(--mag);
  }
  .doing.start {
    border-color: var(--mag);
    background: var(--raise);
  }
  .row {
    display: flex;
    justify-content: space-between;
    align-items: center;
    gap: 12px;
    min-height: 36px;
  }
  .row b {
    font-size: 17px;
    line-height: 1.25;
  }
  .idle {
    color: var(--muted);
  }
  .bar {
    height: 8px;
    border-radius: 4px;
    background: var(--line);
    margin: 8px 0 6px;
  }
  .bar i {
    display: block;
    height: 8px;
    border-radius: 4px;
    background: var(--mag);
    transition: width 0.25s linear;
  }
  p {
    margin: 4px 0 0;
  }
  code {
    font-size: 13px;
    color: var(--ink);
    user-select: all;
    overflow-wrap: anywhere;
  }
</style>
