<script lang="ts">
  import type { View } from '../types'

  // where you are, in words, above the picture
  let { view }: { view: View } = $props()

  // what you can see of the other player, as the terminal says it
  function seen(o: View['others'][number]): string {
    const bits: string[] = []
    if (o.carrying) bits.push('carrying a wrapped bundle')
    if (o.doing) bits.push(o.doing)
    return bits.length ? `${o.name}, ${bits.join(', ')}` : o.name
  }

  const carry = $derived(
    view.aboard
      ? view.carrying
        ? 'Aboard, with the relic'
        : 'Aboard, without the relic'
      : view.carrying
        ? 'You carry the relic'
        : 'You carry nothing',
  )
</script>

<section class="here" aria-label="Where you are">
  <div class="head">
    <h2>{view.room.name}</h2>
    {#if view.arrived_by}<span class="by">you came in by the {view.arrived_by}</span>{/if}
    <span class="carry" class:relic={view.carrying}>{carry}</span>
  </div>
  <p class="desc">{view.room.description}</p>
  <p class="who">
    {#if view.people.length || view.others.length}
      <span class="label">Here:</span>
      {#each view.people as p, i (p.id)}{i ? ', ' : ''}{p.name}{/each}{#each view.others as o, i (i)}{view.people
          .length || i
          ? '; '
          : ''}<span class="rival">{seen(o)}</span>{/each}
    {:else}
      <span class="label">Nobody else is here.</span>
    {/if}
  </p>
</section>

<style>
  .here {
    padding: 0 2px;
  }
  .head {
    display: flex;
    align-items: baseline;
    gap: 12px;
    flex-wrap: wrap;
  }
  h2 {
    margin: 0;
    font-size: 22px;
    font-weight: 800;
    line-height: 1.2;
    letter-spacing: -0.01em;
  }
  .by {
    font-size: 13px;
    color: var(--muted);
  }
  .carry {
    margin-left: auto;
    font-size: 13px;
    font-weight: 600;
    color: var(--muted);
    border: 1px solid var(--line);
    border-radius: 999px;
    padding: 3px 10px 2px;
    white-space: nowrap;
  }
  .carry.relic {
    color: #1b0612;
    background: var(--mag);
    border-color: var(--mag);
    font-weight: 800;
  }
  .desc {
    margin: 4px 0 0;
    font-size: 13px;
    color: var(--muted);
  }
  .who {
    margin: 4px 0 0;
    font-size: 15px;
  }
  .label {
    color: var(--muted);
  }
  .rival {
    color: var(--warn);
    font-weight: 600;
  }
  @media (max-width: 760px) {
    .desc {
      display: none;
    }
  }
</style>
