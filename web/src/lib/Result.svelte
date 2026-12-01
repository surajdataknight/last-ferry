<script lang="ts">
  import type { Outcome } from '../types'
  import { clock } from '../format'

  let { outcome, departs }: { outcome: Outcome; departs: number } = $props()
</script>

<section class="res" class:won={outcome.won} aria-label="Result" role="status">
  <div class="head">
    <span>The ferry sails at {clock(departs)}</span>
    <b>{outcome.headline}</b>
  </div>
  <ul>
    {#each outcome.facts as f, i (i)}
      <li>{f}</li>
    {/each}
  </ul>
</section>

<style>
  .res {
    border: 1px solid var(--line);
    border-radius: 12px;
    background: var(--panel);
    overflow: hidden;
  }
  .head {
    background: var(--raise);
    padding: 16px;
    border-bottom: 1px solid var(--line);
  }
  .won .head {
    background: var(--mag);
    color: #1b0612;
    border-color: var(--mag);
  }
  .head span {
    display: block;
    font-size: 13px;
    font-weight: 600;
    opacity: 0.85;
  }
  .head b {
    display: block;
    margin-top: 4px;
    font-size: 22px;
    line-height: 1.2;
    letter-spacing: -0.01em;
    font-weight: 800;
  }
  ul {
    margin: 0;
    padding: 12px 16px 14px 34px;
    font-size: 15px;
  }
  li {
    margin: 4px 0;
  }
</style>
