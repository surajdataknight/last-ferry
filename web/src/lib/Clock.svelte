<script lang="ts">
  import type { View } from '../types'
  import { clock, countdown } from '../format'

  // the bar that stays on top: time left, the bells, and a flash when one
  // rings
  let { view, ringing }: { view: View; ringing: boolean } = $props()

  const names = ['1st bell', '2nd bell', 'last bell']
  const long = ['first bell', 'second bell', 'last bell']

  // labels under the bar never touch: when they would (a short match, or a
  // narrow window), the last bell's label joins the departure's; when even
  // that does not fit, only the departure keeps its label, and the line under
  // the countdown names the next bell
  let barW = $state(0)
  const pen = document.createElement('canvas').getContext('2d')
  // a label's width on screen, as its bold (rung) form, with a little spare
  const width = (s: string) => {
    if (!pen) return s.length * 7
    pen.font = '600 13px Overpass, system-ui, sans-serif'
    return pen.measureText(s).width * 1.06
  }
  type Mark = { at: number; label: string; left: number; end: boolean; rung: boolean }
  const fits = (ms: Mark[]) => {
    const spans = ms
      .filter((m) => m.label)
      .map((m) => {
        const w = width(m.label)
        const x = (m.left / 100) * barW
        return m.end ? [x - w, x] : [x - w / 2, x + w / 2]
      })
    return spans.every((s, i) => i === 0 || s[0] - spans[i - 1][1] >= 12)
  }
  const marks = $derived.by((): Mark[] => {
    const rung = (at: number) => view.state !== 'waiting' && view.clock >= at
    const bells = view.bells.map((at, i) => ({
      at,
      label: `${names[i] ?? 'bell'} ${clock(at)}`,
      left: (at / view.departs) * 100,
      end: false,
      rung: rung(at),
    }))
    const sails = `sails ${clock(view.departs)}`
    const end = { at: view.departs, label: sails, left: 100, end: true, rung: rung(view.departs) }
    let out = [...bells, end]
    if (fits(out)) return out
    const last = bells[bells.length - 1]
    if (last) {
      out = [...bells.slice(0, -1), { ...last, label: '' }, { ...end, label: `${last.label} ·  ${sails}` }]
      if (fits(out)) return out
    }
    return [...bells.map((b) => ({ ...b, label: '' })), end]
  })

  const left = $derived(
    view.state === 'waiting' ? view.departs : view.state === 'over' ? 0 : view.departs - view.clock,
  )

  const next = $derived.by(() => {
    if (view.state === 'waiting') return view.ready ? 'waiting for your rival' : 'press Ready to start the clock'
    if (view.state === 'over') return 'the ferry has sailed'
    const i = view.bells.findIndex((at) => at > view.clock)
    if (ringing) {
      const rang = view.bells.filter((at) => at <= view.clock).length - 1
      return `the ${long[rang] ?? 'bell'} is ringing`
    }
    return i < 0 ? 'no more bells' : `next: ${long[i]} at ${clock(view.bells[i])}`
  })

  const done = $derived(view.state === 'waiting' ? 0 : Math.min(view.clock / view.departs, 1) * 100)
</script>

<header class="top" class:ringing>
  <div class="brand">
    <b>Last Ferry</b>
    <span>{view.match.match} ·&thinsp; {view.match.against}</span>
  </div>
  <div class="count" aria-live="off">
    <span>Ferry sails in</span>
    <b>{countdown(left)}</b>
    <span class="next">{next}</span>
  </div>
  <div class="tl" aria-hidden="true" bind:clientWidth={barW}>
    <div class="rail"><i style:width="{done}%"></i></div>
    {#each marks as m (m.at)}
      <div class="mark" class:end={m.end} class:rung={m.rung} style:left={m.end ? undefined : `${m.left}%`}>
        <b></b><span>{m.label}</span>
      </div>
    {/each}
    {#if view.state === 'running'}
      <div class="now" style:left="{done}%"></div>
    {/if}
  </div>
</header>

<style>
  .top {
    position: sticky;
    top: 0;
    z-index: 5;
    display: grid;
    grid-template-columns: auto auto minmax(0, 1fr);
    align-items: center;
    gap: 32px;
    padding: 12px 24px;
    background: var(--bg);
    border-bottom: 1px solid var(--line);
    transition:
      background 0.3s,
      box-shadow 0.3s;
  }
  .top.ringing {
    background: #1d2a22;
    box-shadow: inset 0 -3px 0 var(--bell);
  }
  .brand b {
    display: block;
    font-size: 22px;
    font-weight: 800;
    letter-spacing: -0.01em;
    line-height: 1.2;
  }
  .brand span,
  .count span {
    display: block;
    font-size: 13px;
    color: var(--muted);
  }
  .count b {
    display: block;
    font-size: 40px;
    font-weight: 800;
    line-height: 1;
    letter-spacing: -0.02em;
    font-variant-numeric: tabular-nums;
    margin: 2px 0 3px;
  }
  .count .next {
    color: var(--bell);
    font-weight: 600;
  }
  .tl {
    position: relative;
    height: 50px;
    margin: 0 8px;
  }
  .rail {
    position: absolute;
    left: 0;
    right: 0;
    top: 15px;
    height: 6px;
    border-radius: 3px;
    background: var(--line);
  }
  .rail i {
    display: block;
    height: 6px;
    border-radius: 3px;
    background: var(--mag);
    transition: width 0.25s linear;
  }
  .mark {
    position: absolute;
    top: 9px;
    transform: translateX(-50%);
    text-align: center;
    white-space: nowrap;
    font-size: 13px;
    color: var(--muted);
  }
  .mark b {
    display: block;
    width: 18px;
    height: 18px;
    margin: 0 auto 6px;
    border-radius: 50%;
    border: 3px solid var(--bell);
    background: var(--bg);
  }
  .mark.rung b {
    background: var(--bell);
  }
  .mark.rung {
    color: var(--bell);
    font-weight: 600;
  }
  .mark.end {
    right: -9px;
    transform: none;
    text-align: right;
  }
  .mark.end b {
    margin: 0 0 6px auto;
    border-color: var(--ink);
  }
  .ringing .mark.rung:not(.end) b {
    animation: pulse 0.5s ease-in-out infinite alternate;
  }
  @keyframes pulse {
    to {
      transform: scale(1.3);
      box-shadow: 0 0 0 6px rgba(255, 215, 94, 0.25);
    }
  }
  .now {
    position: absolute;
    top: 10px;
    width: 3px;
    height: 16px;
    border-radius: 2px;
    background: var(--ink);
    transform: translateX(-50%);
    transition: left 0.25s linear;
  }

  @media (max-width: 760px) {
    .top {
      grid-template-columns: auto minmax(0, 1fr);
      gap: 20px;
      padding: 10px 16px;
    }
    .brand {
      display: none;
    }
    .count b {
      font-size: 32px;
    }
    .mark span {
      display: none;
    }
    .tl {
      height: 32px;
    }
  }
  @media (prefers-reduced-motion: reduce) {
    .mark b {
      animation: none !important;
    }
  }
</style>
