<script lang="ts">
  import type { Entry } from '../types'
  import { clock } from '../format'

  let { entries }: { entries: Entry[] } = $props()
</script>

<section class="panel jr" aria-label="Journal">
  <h2 class="panel-title">Journal</h2>
  {#each entries as e, i (i)}
    <div class="clue">
      <p>{e.text}</p>
      <p class="small">{clock(e.at)} ·&thinsp; {e.from}</p>
    </div>
  {:else}
    <p class="small">No clues yet.</p>
  {/each}
</section>

<style>
  .clue {
    padding: 8px 0;
  }
  .clue:first-of-type {
    padding-top: 0;
  }
  .clue + .clue {
    border-top: 1px solid var(--line);
  }
  p {
    margin: 0;
    font-size: 15px;
  }
  .small {
    font-size: 13px;
    margin-top: 2px;
  }
</style>
