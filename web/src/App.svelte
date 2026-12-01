<script lang="ts">
  import { onMount } from 'svelte'
  import type { Line, Option, View } from './types'
  import { ask, Closed, getView, WrongKey, type Ask } from './api'
  import { upper } from './format'
  import Clock from './lib/Clock.svelte'
  import Scene from './lib/scene/Scene.svelte'
  import Here from './lib/Here.svelte'
  import Doing from './lib/Doing.svelte'
  import Actions from './lib/Actions.svelte'
  import Feed from './lib/Feed.svelte'
  import Journal from './lib/Journal.svelte'
  import Result from './lib/Result.svelte'

  // how often the page asks the game for your view
  const REFRESH = 250
  // a click this soon after the actions changed may have hit a row that moved
  const SETTLE = 500

  let view = $state<View | null>(null)
  let viewAt = $state(0) // when the view arrived, so the picture can move between answers
  let feed = $state<Line[]>([])
  let lost = $state<'' | 'gone' | 'key' | 'closed'>('')
  let pending = $state(false)
  let flash = $state('')

  // number keys: each action keeps its number while you stay in the room, so
  // a number never moves to another action under your finger; known holds
  // every action that had a number here, to say why a gone one did nothing
  let numbers = $state<Record<string, number>>({})
  let known: Record<string, Option> = {}
  let room = ''
  let lastSeq = 0
  let listKey = ''
  let listChangedAt = 0
  let failures = 0
  let flashTimer = 0

  function apply(v: View) {
    for (const e of v.events) {
      if (e.seq > lastSeq) {
        feed.push({ at: e.at, tone: e.tone, text: e.text, who: e.who, via: e.via, in: e.in, said: e.said })
        lastSeq = e.seq
      }
    }
    if (v.room.id !== room) {
      room = v.room.id
      numbers = {}
      known = {}
      flash = ''
    }
    let next = Math.max(0, ...Object.values(numbers)) + 1
    for (const o of v.options) {
      if (!(o.id in numbers)) numbers[o.id] = next++
      known[o.id] = o
    }
    const ids = v.options.map((o) => o.id).join('|')
    if (ids !== listKey) {
      listKey = ids
      listChangedAt = performance.now()
    }
    view = v
    viewAt = performance.now()
  }

  // a bell rang in the last few seconds
  const ringing = $derived.by(() => {
    if (!view) return false
    for (let i = feed.length - 1; i >= 0 && view.clock - feed[i].at < 5000; i--) {
      if (feed[i].tone === 'bell') return true
    }
    return false
  })

  let busy = false
  let again = false

  // one request for the view at a time; a call while one is out asks again
  // once it is back
  async function refresh() {
    if (busy) {
      again = true
      return
    }
    busy = true
    try {
      apply(await getView(lastSeq))
      failures = 0
      lost = ''
    } catch (e) {
      if (e instanceof WrongKey) lost = 'key'
      else if (e instanceof Closed) lost = 'closed'
      else if (++failures >= 3) lost = 'gone'
    } finally {
      busy = false
      if (again) {
        again = false
        refresh()
      }
    }
  }

  onMount(() => {
    let stopped = false
    let timer = 0
    const loop = async () => {
      await refresh()
      if (!stopped) timer = window.setTimeout(loop, lost ? 2000 : REFRESH)
    }
    loop()
    return () => {
      stopped = true
      clearTimeout(timer)
    }
  })

  function note(text: string) {
    feed.push({ at: view?.clock ?? 0, tone: 'warn', text })
    flash = text
    clearTimeout(flashTimer)
    flashTimer = window.setTimeout(() => (flash = ''), 6000)
  }

  async function act(a: Ask) {
    if (!view || pending || view.outcome) return
    if (view.state === 'waiting' && a.kind !== 'ready') {
      note(
        view.ready
          ? 'The clock has not started: it starts when your rival is ready.'
          : 'The clock has not started: press Ready when you are ready.',
      )
      return
    }
    pending = true
    try {
      const res = await ask(a)
      if (res.ok) flash = ''
      else note(res.reason ?? 'Refused.')
    } catch (e) {
      if (e instanceof WrongKey) lost = 'key'
      else if (e instanceof Closed) lost = 'closed'
      else note('The game did not answer: nothing may have been done. Look at the events before trying again.')
    } finally {
      pending = false
      refresh()
    }
  }

  function pick(o: Option) {
    act({ kind: o.kind, via: o.via, person: o.person })
  }

  function clicked(o: Option) {
    if (performance.now() - listChangedAt < SETTLE) {
      note('The actions changed as you clicked: nothing was done. Click again if you still want it.')
      return
    }
    pick(o)
  }

  function key(e: KeyboardEvent) {
    if (e.ctrlKey || e.metaKey || e.altKey || e.repeat || !/^[1-9]$/.test(e.key)) return
    if (e.target instanceof HTMLElement && e.target.closest('input, textarea, select')) return
    if (!view || view.outcome) return
    const n = Number(e.key)
    const id = Object.keys(numbers).find((k) => numbers[k] === n)
    if (!id) return
    e.preventDefault()
    const o = view.options.find((x) => x.id === id)
    if (o) {
      pick(o)
      return
    }
    if (view.aboard) {
      note('You are aboard the ferry; all that is left is to wait for her to sail.')
      return
    }
    const gone = known[id]
    if (gone?.kind === 'talk') note(`${upper(gone.label.replace(/^question /, ''))} is not here any more: nothing was done.`)
    else if (gone) note(`You cannot ${gone.label} here any more: nothing was done.`)
  }
</script>

<svelte:window onkeydown={key} />

{#snippet lostNotice()}
  {#if lost}
    <div class="lost" role="alert">
      {#if lost === 'key'}
        This link's key is not this match's. Open the link the game showed when it started.
      {:else if lost === 'closed'}
        The match has closed. Start the game again for a new match and a new link.
      {:else}
        Lost the game: this page cannot reach it. If you closed it, start it again and open the new link it shows.
      {/if}
    </div>
  {/if}
{/snippet}

{#if view}
  <Clock {view} {ringing} />
  <main>
    {@render lostNotice()}
    <div class="grid">
      <div class="col">
        <div class="slot scene-slot"><Scene {view} lines={feed} at={viewAt} /></div>
        <div class="slot here-slot"><Here {view} /></div>
        <div class="slot feed-slot"><Feed lines={feed} /></div>
      </div>
      <div class="col">
        {#if view.outcome}
          <div class="slot doing-slot"><Result outcome={view.outcome} departs={view.departs} /></div>
        {:else}
          <div class="slot doing-slot">
            <Doing {view} {pending} onstop={() => act({ kind: 'stop' })} onready={() => act({ kind: 'ready' })} />
          </div>
          {#if view.options.length}
            <div class="slot acts-slot">
              <Actions {view} {numbers} {pending} {flash} onpick={clicked} />
            </div>
          {/if}
        {/if}
        <div class="slot jr-slot"><Journal entries={view.journal} /></div>
      </div>
    </div>
  </main>
{:else if lost}
  <main>{@render lostNotice()}</main>
{:else}
  <main><p class="small">Looking for the game…</p></main>
{/if}

<style>
  main {
    max-width: 1440px;
    margin: 0 auto;
    padding: 16px 24px 32px;
    display: flex;
    flex-direction: column;
    gap: 16px;
  }
  .grid {
    display: grid;
    grid-template-columns: minmax(0, 1fr) 360px;
    gap: 24px;
    align-items: start;
  }
  .col {
    display: flex;
    flex-direction: column;
    gap: 16px;
  }
  .lost {
    border: 2px solid var(--warn);
    border-radius: 12px;
    padding: 12px 16px;
    font-weight: 600;
    color: var(--warn);
    background: var(--panel);
  }

  /* a middle-sized window: the picture across the top, the panels in two
     columns under it */
  @media (max-width: 1100px) {
    .grid {
      grid-template-columns: minmax(0, 1fr) minmax(0, 1fr);
      gap: 16px;
    }
    .col {
      display: contents;
    }
    .here-slot,
    .scene-slot {
      grid-column: 1 / -1;
    }
    .doing-slot {
      grid-column: 1;
      grid-row: 3;
    }
    .acts-slot {
      grid-column: 1;
      grid-row: 4 / span 2;
    }
    .jr-slot {
      grid-column: 2;
      grid-row: 3 / span 2;
    }
    .feed-slot {
      grid-column: 2;
      grid-row: 5;
    }
  }

  /* a phone: one column, the picture first, then where you are and what you
     can do */
  @media (max-width: 760px) {
    main {
      padding: 12px 12px 24px;
      gap: 12px;
    }
    .grid {
      display: flex;
      flex-direction: column;
      align-items: stretch;
      gap: 12px;
    }
    .scene-slot {
      order: 1;
    }
    .here-slot {
      order: 2;
    }
    .doing-slot {
      order: 3;
    }
    .acts-slot {
      order: 4;
    }
    .jr-slot {
      order: 5;
    }
    .feed-slot {
      order: 6;
    }
  }
</style>
