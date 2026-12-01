<script lang="ts">
  import { tick } from 'svelte'
  import type { Line } from '../types'
  import { clock } from '../format'

  let { lines }: { lines: Line[] } = $props()

  let rows = $state<HTMLDivElement>()
  let pinned = true // following the newest line until you scroll up

  function scrolled() {
    if (rows) pinned = rows.scrollHeight - rows.scrollTop - rows.clientHeight < 24
  }

  $effect(() => {
    void lines.length
    if (pinned)
      tick().then(() => {
        if (rows) rows.scrollTop = rows.scrollHeight
      })
  })
</script>

<section class="panel feed" aria-label="Events">
  <h2 class="panel-title">Events <span>scroll for older</span></h2>
  <div class="rows" bind:this={rows} onscroll={scrolled} role="log" aria-live="polite">
    {#each lines as l, i (i)}
      <div class="ev {l.tone}">
        <time>{clock(l.at)}</time>
        <span>{l.text}</span>
      </div>
    {/each}
  </div>
</section>

<style>
  .panel-title span {
    font-weight: 400;
  }
  .rows {
    height: 196px;
    overflow-y: auto;
    margin: 0 -8px;
  }
  .ev {
    display: grid;
    grid-template-columns: 40px minmax(0, 1fr);
    gap: 8px;
    padding: 4px 8px;
    border-radius: 6px;
    font-size: 15px;
  }
  .ev time {
    font-size: 13px;
    padding-top: 2px;
    color: var(--muted);
    font-variant-numeric: tabular-nums;
  }
  .ev.bell {
    background: var(--bellbg);
    color: var(--bell);
    font-weight: 600;
  }
  .ev.bell time {
    color: var(--bell);
  }
  .ev.warn span {
    color: var(--warn);
  }
  .ev.found span {
    color: var(--mag);
    font-weight: 700;
  }
  .ev.result span {
    font-weight: 800;
  }
</style>
