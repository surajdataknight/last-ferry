<script lang="ts">
  import type { Option, View } from '../types'
  import { clock, secs } from '../format'

  let {
    view,
    numbers,
    pending,
    flash,
    onpick,
  }: {
    view: View
    numbers: Record<string, number>
    pending: boolean
    flash: string
    onpick: (o: Option) => void
  } = $props()

  // each group in the order of its number keys, which stay put while you
  // stay in the room
  const groups = $derived.by(() => {
    const byKey = (a: Option, b: Option) => (numbers[a.id] ?? 99) - (numbers[b.id] ?? 99)
    const of = (kinds: string[]) => view.options.filter((o) => kinds.includes(o.kind)).sort(byKey)
    return { walk: of(['move']), here: of(['talk', 'search', 'take', 'board']), watch: of(['watch']) }
  })

  const off = $derived(view.state !== 'running' || !!view.doing || pending)

  const note = $derived.by(() => {
    if (view.state === 'waiting') return 'These wait until the clock starts.'
    if (view.doing) return `One action at a time: these wait until ${clock(view.doing.ends)}, or press Stop.`
    return ''
  })

  const compass: Record<string, string> = { north: 'N', east: 'E', south: 'S', west: 'W' }
</script>

{#snippet row(o: Option)}
  {@const n = numbers[o.id]}
  <button
    class="act"
    type="button"
    disabled={off}
    aria-keyshortcuts={n && n < 10 ? String(n) : undefined}
    onclick={() => onpick(o)}
  >
    <kbd>{n && n < 10 ? n : ''}</kbd>
    <span class="label">
      {#if o.kind === 'move'}<span class="dir" title={o.dir}>{compass[o.dir] ?? ''}</span>{/if}{o.label}
    </span>
    <span class="takes">{secs(o.takes)}</span>
  </button>
{/snippet}

<section class="panel acts" aria-label="Actions">
  <h2 class="panel-title">Actions</h2>
  {#if groups.walk.length}
    <h3 class="g">Walk</h3>
    {#each groups.walk as o (o.id)}{@render row(o)}{/each}
  {/if}
  {#if groups.here.length}
    <h3 class="g">Here</h3>
    {#each groups.here as o (o.id)}{@render row(o)}{/each}
  {/if}
  {#if groups.watch.length}
    <h3 class="g">
      Watch an entrance: {secs(groups.watch[0].takes)} to get ready, then set until {clock(groups.watch[0].until)}
    </h3>
    {#each groups.watch as o (o.id)}{@render row(o)}{/each}
  {/if}
  {#if note}
    <p class="note">{note}</p>
  {/if}
  {#if flash}
    <p class="note flash" role="status">{flash}</p>
  {/if}
</section>

<style>
  .acts {
    padding-bottom: 8px;
  }
  .g {
    margin: 12px 0 4px;
    font-size: 13px;
    font-weight: 600;
    color: var(--muted);
  }
  .panel-title + .g {
    margin-top: 0;
  }
  .act {
    display: grid;
    grid-template-columns: 26px minmax(0, 1fr) auto;
    gap: 12px;
    align-items: center;
    width: calc(100% + 16px);
    margin: 0 -8px;
    padding: 6px 8px;
    min-height: 38px;
    font-size: 15px;
    text-align: left;
    border: 0;
    border-radius: 8px;
    background: none;
    cursor: pointer;
  }
  .act:hover:not(:disabled) {
    background: var(--raise);
  }
  .act:disabled {
    opacity: 0.45;
    cursor: default;
  }
  kbd {
    font: 800 13px/1 Overpass, system-ui, sans-serif;
    border: 1.5px solid var(--ink);
    border-radius: 6px;
    text-align: center;
    padding: 5px 0 4px;
  }
  .dir {
    display: inline-block;
    width: 18px;
    font-weight: 800;
    color: var(--muted);
  }
  .takes {
    font-size: 13px;
    color: var(--muted);
    white-space: nowrap;
    font-variant-numeric: tabular-nums;
  }
  .note {
    margin: 8px 0 4px;
    font-size: 13px;
    color: var(--mag);
  }
  .flash {
    color: var(--warn);
    font-weight: 600;
  }
</style>
