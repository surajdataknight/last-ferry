<script lang="ts">
  import type { Line, View } from '../../types'
  import { W, H, anchor, route, smooth, along, reach, labelSpots, slot } from './geometry'
  import type { Badge, Pose, Pt, Side } from './geometry'
  import Place from './Place.svelte'
  import Figure from './Figure.svelte'
  import Ferry from './Ferry.svelte'

  // the town as a picture: the places and passages you have found, the people
  // in your room, and the ferry. at is when this view arrived, so walks move
  // smoothly between the game's answers.
  let { view, lines, at }: { view: View; lines: Line[]; at: number } = $props()

  const MOVE = 2600 // someone walking in or out of sight
  const SAID = 9000 // an answer stays up this long
  const BELL = 5000
  const BANG = 3500

  let tick = $state(performance.now())
  $effect(() => {
    let id = 0
    const step = (t: number) => {
      tick = t
      id = requestAnimationFrame(step)
    }
    id = requestAnimationFrame(step)
    return () => cancelAnimationFrame(id)
  })
  const now = $derived(
    view.state === 'running' ? view.clock + Math.min(Math.max(tick - at, 0), 1500) : view.clock,
  )

  const rooms = $derived(view.map.rooms.map((r) => ({ ...r, at: anchor(r) })))
  const byId = $derived(Object.fromEntries(rooms.map((r) => [r.id, r])))
  const lanes = $derived(
    view.map.passages
      .filter((p) => byId[p.a] && byId[p.b])
      .map((p) => {
        const pts = route(p, byId[p.a].at, byId[p.b].at)
        return { name: p.name, a: p.a, b: p.b, pts, d: smooth(pts), spots: labelSpots(pts) }
      }),
  )
  const home = $derived<Pt>(byId[view.room.id]?.at ?? [W / 2, H / 2])
  const dock = $derived<Pt | null>(byId['dock']?.at ?? null)

  // a passage out of a room, starting there
  function out(room: string, via: string): Pt[] | null {
    const l = lanes.find((x) => x.name === via && (x.a === room || x.b === room))
    if (!l) return null
    return l.a === room ? l.pts : [...l.pts].reverse()
  }

  const share = (since: number, ends: number) => Math.min(Math.max((now - since) / Math.max(ends - since, 1), 0), 1)
  const ease = (t: number) => (t <= 0 ? 0 : t >= 1 ? 1 : t * t * (3 - 2 * t))

  // the ferry leaves once the match is over
  let sailFrom = $state(0)
  $effect(() => {
    if (view.outcome && sailFrom === 0) sailFrom = performance.now()
  })
  const shift = $derived(sailFrom ? 820 * ease((tick - sailFrom - 1500) / 9000) : 0)
  const deck = (dx: number): Pt => [(dock?.[0] ?? 0) + dx + shift, (dock?.[1] ?? 0) + 112]

  // events from the last few seconds, newest last
  const recent = $derived.by(() => {
    const out: Line[] = []
    for (let i = lines.length - 1; i >= 0 && now - lines[i].at < SAID; i--) out.unshift(lines[i])
    return out
  })
  const latest = (pick: (l: Line) => boolean, within: number) => {
    for (let i = recent.length - 1; i >= 0; i--) {
      const l = recent[i]
      if (now - l.at < within && pick(l)) return l
    }
    return null
  }

  interface Fig {
    key: string
    kind: string
    at: Pt
    facing: 1 | -1
    pose: Pose
    badge: Badge
    progress: number
    carrying: boolean
    fade: number
    tag: string
  }
  const fig = (key: string, at: Pt, tag: string, more: Partial<Fig> = {}): Fig => ({
    key,
    kind: key,
    at,
    facing: 1,
    pose: 'idle',
    badge: '',
    progress: -1,
    carrying: false,
    fade: 1,
    tag,
    ...more,
  })

  // walking in from a passage, the last stretch into the room
  function walkIn(via: string, to: Pt, since: number): { at: Pt; facing: 1 | -1; fade: number } | null {
    const lane = out(view.room.id, via)
    if (!lane) return null
    const f = (now - since) / MOVE
    const g = along([reach(lane, 150), lane[0], to], f)
    return { at: g.at, facing: g.facing, fade: Math.min(1, f * 3) }
  }

  const me = $derived.by((): Fig => {
    const base = slot('you', home)
    const f = fig('you', base, 'You', { carrying: view.carrying })
    const d = view.doing
    if (view.aboard && dock) return { ...f, at: deck(-100) }
    if (!d) return f
    const p = share(d.since, d.ends)
    if (d.kind === 'move' && d.via) {
      const lane = out(view.room.id, d.via)
      if (lane) {
        const g = along([base, ...lane, slot('you', lane[lane.length - 1])], p)
        return { ...f, at: g.at, facing: g.facing, pose: 'walk' }
      }
    }
    if (d.kind === 'board' && dock) {
      const g = along([base, [dock[0] - 21, dock[1] + 26], [dock[0] - 21, dock[1] + 112], deck(-100)], p)
      return { ...f, at: g.at, facing: g.facing, pose: 'walk' }
    }
    if (d.kind === 'watch' && d.via) {
      const lane = out(view.room.id, d.via)
      if (lane) {
        const mouth = reach(lane, 56)
        const ahead = reach(lane, 100)
        return { ...f, at: mouth, facing: ahead[0] < mouth[0] ? -1 : 1, pose: 'watch', badge: 'watch', progress: p }
      }
    }
    if (d.kind === 'talk') {
      const who = view.people.find((x) => d.what.endsWith(x.name))
      const t = who ? slot(who.id, home) : base
      return { ...f, facing: t[0] < base[0] ? -1 : 1, pose: 'talk', badge: 'talk', progress: p }
    }
    if (d.kind === 'search') return { ...f, pose: 'search', badge: 'search', progress: p }
    if (d.kind === 'take') return { ...f, pose: 'search', badge: 'take', progress: p }
    return { ...f, badge: '', progress: p }
  })

  const rival = $derived.by((): Fig | null => {
    const o = view.others[0]
    if (!o) return null
    const base = slot('rival', home)
    const f = fig('rival', base, 'Rival', { facing: -1, carrying: o.carrying })
    if (o.doing === 'aboard the ferry' && dock) return { ...f, at: deck(-60) }
    if (o.via && o.ends > o.since) {
      const lane = out(view.room.id, o.via)
      if (lane) {
        const p = share(o.since, o.ends)
        const g = along([base, ...lane], p)
        return { ...f, at: g.at, facing: g.facing, pose: 'walk', fade: p > 0.7 ? Math.max(0, 1 - (p - 0.7) / 0.3) : 1 }
      }
    }
    if (o.doing.startsWith('boarding') && dock) return { ...f, at: [dock[0] - 21, dock[1] + 26] }
    if (o.watching) {
      const lane = out(view.room.id, o.watching)
      if (lane) {
        const mouth = reach(lane, 56)
        const ahead = reach(lane, 100)
        return { ...f, at: mouth, facing: ahead[0] < mouth[0] ? -1 : 1, pose: 'watch', badge: 'watch' }
      }
    }
    if (o.doing.includes('watch')) return { ...f, pose: 'watch', badge: 'watch' }
    if (o.doing.startsWith('searching')) return { ...f, pose: 'search', badge: 'search' }
    if (o.doing.startsWith('reaching')) return { ...f, pose: 'search', badge: 'take' }
    if (o.doing.startsWith('questioning')) {
      const who = view.people.find((x) => o.doing.endsWith(x.name))
      const t = who ? slot(who.id, home) : base
      return { ...f, facing: t[0] < base[0] ? -1 : 1, pose: 'talk', badge: 'talk' }
    }
    const came = latest((l) => l.who === 'rival' && !!l.in, MOVE)
    if (came?.via) {
      const w = walkIn(came.via, base, came.at)
      if (w) return { ...f, ...w, pose: 'walk' }
    }
    return f
  })

  const folk = $derived.by((): Fig[] => {
    const all: Fig[] = []
    view.people.forEach((p, i) => {
      const base = slot(p.id, home, i)
      const asked =
        (view.doing?.kind === 'talk' && view.doing.what.endsWith(p.name)) ||
        view.others.some((o) => o.doing === 'questioning ' + p.name) ||
        !!latest((l) => l.who === p.id && !!l.said, SAID)
      const f = fig(p.id, base, short(p.name), { facing: me.at[0] < base[0] ? -1 : 1, pose: asked ? 'talk' : 'idle' })
      const came = latest((l) => l.who === p.id && !!l.in, MOVE)
      const w = came?.via ? walkIn(came.via, base, came.at) : null
      all.push(w ? { ...f, ...w, pose: 'walk' } : f)
    })
    // someone who just left, walking off down the passage
    for (const l of recent) {
      if (!l.who || l.who === 'rival' || l.in || !l.via || now - l.at > MOVE) continue
      if (view.people.some((p) => p.id === l.who)) continue
      const lane = out(view.room.id, l.via)
      if (!lane) continue
      const f = (now - l.at) / MOVE
      const g = along([slot(l.who, home), lane[0], reach(lane, 170)], f)
      all.push(fig(l.who, g.at, '', { facing: g.facing, pose: 'walk', fade: f > 0.5 ? 1 - (f - 0.5) * 2 : 1 }))
    }
    return all
  })

  // drawn back to front
  const people = $derived([...folk, ...(rival ? [rival] : []), me].sort((a, b) => a.at[1] - b.at[1]))

  const head = (f: Fig): Pt => [f.at[0], f.at[1] - (f.badge ? 112 : 74)]

  interface Bubble {
    key: string
    at: Pt
    text: string
    from: string
    tone: 'say' | 'you' | 'bell' | 'bang'
  }
  const bubbles = $derived.by((): Bubble[] => {
    const b: Bubble[] = []
    if (view.doing?.kind === 'talk') b.push({ key: 'ask', at: head(me), text: 'Seen a stranger with a parcel?', from: '', tone: 'you' })
    const said = latest((l) => !!l.said && !!l.who, SAID)
    const speaker = said ? folk.find((f) => f.key === said.who && f.fade === 1) : null
    if (said && speaker) {
      const name = view.people.find((p) => p.id === said.who)?.name ?? ''
      b.push({ key: 'said', at: head(speaker), text: said.said ?? '', from: name, tone: 'say' })
    }
    const bell = latest((l) => l.tone === 'bell', BELL)
    if (bell) b.push({ key: 'bell', at: dock ? [dock[0] - 128 + shift, dock[1] + 60] : [W / 2, 90], text: bell.text, from: '', tone: 'bell' })
    const came = latest((l) => l.who === 'rival' && !!l.in, BANG)
    if (came && view.others[0]?.carrying && !view.doing) b.push({ key: 'bang', at: head(me), text: '!', from: '', tone: 'bang' })
    return b
  })
  const ringing = $derived(!!latest((l) => l.tone === 'bell', 4000))

  // the camera. A wide frame shows all you have found, as large as fits; a
  // phone's frame shows the town at a set size and follows you. The town
  // always fills the frame, so no empty band shows at an edge.
  let frameW = $state(0)
  let frameH = $state(0)
  const narrow = $derived(frameW > 0 && frameW < 700)
  // the camera glides only once the page has its size, so it does not swoop
  // in when the page opens
  let glide = $state(false)
  $effect(() => {
    if (frameW && !glide) {
      const t = setTimeout(() => (glide = true), 300)
      return () => clearTimeout(t)
    }
  })
  const clamp = (v: number, lo: number, hi: number) => Math.min(Math.max(v, lo), hi)
  const known = $derived.by(() => {
    if (!rooms.length) return { x0: 0, x1: W, y0: 0, y1: H }
    let x0 = Infinity
    let x1 = -Infinity
    let y0 = Infinity
    let y1 = -Infinity
    for (const r of rooms) {
      x0 = Math.min(x0, r.at[0] - 190)
      x1 = Math.max(x1, r.at[0] + (r.id === 'customs' ? 210 : 190))
      y0 = Math.min(y0, r.at[1] - 215)
      y1 = Math.max(y1, r.at[1] + (r.id === 'dock' ? 190 : 90))
    }
    return { x0, x1, y0, y1 }
  })
  const k = $derived.by(() => {
    if (!frameW || !frameH) return frameW / W || 0.7
    const cover = Math.max(frameW / W, frameH / H)
    if (narrow) return Math.max(0.68, cover)
    const fit = Math.min(frameW / (known.x1 - known.x0), frameH / (known.y1 - known.y0))
    return clamp(fit, cover, 1.15)
  })
  const cam = $derived.by(() => {
    const vw = frameW / k
    const vh = frameH / k
    let cx = narrow ? me.at[0] : (known.x0 + known.x1) / 2
    let cy = narrow ? me.at[1] - 40 : (known.y0 + known.y1) / 2
    // you stay well inside the frame
    cx = clamp(cx, me.at[0] - vw / 2 + 140, me.at[0] + vw / 2 - 140)
    cy = clamp(cy, me.at[1] - vh / 2 + 130, me.at[1] + vh / 2 - 60)
    return {
      x: clamp(cx * k - frameW / 2, 0, Math.max(W * k - frameW, 0)),
      y: clamp(cy * k - frameH / 2, 0, Math.max(H * k - frameH, 0)),
    }
  })

  // a bubble stays inside the visible frame; its tail still points at the
  // speaker
  let widths = $state<Record<string, number>>({})
  function place(b: Bubble) {
    const w = widths[b.key] ?? 200
    const x = b.at[0] * k
    const lo = cam.x + w / 2 + 8
    const hi = cam.x + frameW - w / 2 - 8
    const left = hi > lo ? clamp(x, lo, hi) : x
    return `left:calc(${(b.at[0] / W) * 100}% + ${left - x}px);top:${(b.at[1] / H) * 100}%;--tail:${x - left + w / 2}px`
  }

  // a townsperson's name tag: "the porter" is "Porter"
  const short = (name: string) => {
    const n = name.replace(/^the /, '')
    return n.charAt(0).toUpperCase() + n.slice(1)
  }

  const pct = (p: Pt) => `left:${(p[0] / W) * 100}%;top:${(p[1] / H) * 100}%`

  // where each place's name sign hangs, from its centre
  const signs: Record<string, Pt> = {
    market: [-62, -114],
    inn: [0, -178],
    ropewalk: [0, -136],
    bridge: [0, -144],
    warehouse: [0, -168],
    customs: [102, -128],
    dock: [0, -100],
  }
  const sign = (id: string, p: Pt): Pt => {
    const s = signs[id] ?? [0, -150]
    return [p[0] + s[0], p[1] + s[1]]
  }

  // passage names go where they cover no place's sign and no other name.
  // Their sizes are in screen pixels, so where they fit depends on the zoom.
  interface Box {
    x0: number
    x1: number
    y0: number
    y1: number
  }
  const hit = (p: Box, q: Box) => p.x0 < q.x1 && q.x0 < p.x1 && p.y0 < q.y1 && q.y0 < p.y1
  const names = $derived.by(() => {
    const u = 1 / (k || 0.7)
    const taken: Box[] = rooms.map((r) => {
      const [x, y] = sign(r.id, r.at)
      const w = (r.name.length * 8.6 + 28) * u
      return { x0: x - w / 2, x1: x + w / 2, y0: y - 15 * u, y1: y + 15 * u }
    })
    return lanes.map((l) => {
      const w = (l.name.length * 7.2 + 20) * u
      const h = 22 * u
      const boxOf = (s: { at: Pt; side: Side }): Box => {
        const [x, y] = s.at
        const x0 = s.side === 'right' ? x : s.side === 'left' ? x - w : x - w / 2
        return { x0, x1: x0 + w, y0: y - h / 2, y1: y + h / 2 }
      }
      const pick = l.spots.find((s) => !taken.some((t) => hit(t, boxOf(s)))) ?? l.spots[0]
      taken.push(boxOf(pick))
      return { name: l.name, ...pick }
    })
  })

  // the scenery: fixed, and under the mist wherever you have not been
  const trees: Pt[] = [
    [70, 62], [236, 50], [392, 60], [626, 54], [900, 64], [1136, 56],
    [46, 300], [298, 316], [44, 560], [236, 566], [118, 640],
    [612, 360], [952, 420], [1112, 392], [1004, 566], [1150, 600], [300, 640],
  ]
  const grass: [number, number, number, number][] = [
    [160, 200, 90, 30], [610, 440, 70, 26], [300, 560, 110, 36], [1010, 470, 120, 42],
    [80, 400, 60, 24], [880, 600, 90, 30], [1120, 320, 70, 26], [560, 90, 120, 26],
  ]
  let seed = 7
  const rnd = () => (seed = (seed * 16807) % 2147483647) / 2147483647
  const puffs = Array.from({ length: 46 }, () => ({
    x: Math.round(rnd() * W),
    y: Math.round(rnd() * 700),
    r: Math.round(60 + rnd() * 90),
  }))

  const summary = $derived(
    `The town as you have found it. You are in the ${view.room.name}` +
      (view.people.length ? ` with ${view.people.map((p) => p.name).join(' and ')}` : '') +
      (view.others.length ? ', and your rival is here' : '') +
      '.',
  )
</script>

<div class="frame" bind:clientWidth={frameW} bind:clientHeight={frameH}>
  <div class="stage" class:glide style:width="{W * k}px" style:transform="translate({-cam.x}px, {-cam.y}px)">
    <svg viewBox="0 0 {W} {H}" role="img" aria-label={summary}>
      <defs>
        <pattern id="cobble" width="18" height="14" patternUnits="userSpaceOnUse">
          <rect width="18" height="14" fill="#d9ccae" />
          <rect x="1" y="1" width="15" height="11" rx="4" fill="#e5d9bd" stroke="#c6b48c" stroke-width="1" />
        </pattern>
        <pattern id="awnRed" width="14" height="10" patternUnits="userSpaceOnUse">
          <rect width="7" height="10" fill="#d64545" /><rect x="7" width="7" height="10" fill="#fff4e6" />
        </pattern>
        <pattern id="awnBlue" width="14" height="10" patternUnits="userSpaceOnUse">
          <rect width="7" height="10" fill="#3b78b5" /><rect x="7" width="7" height="10" fill="#fff4e6" />
        </pattern>
        <pattern id="brick" width="24" height="12" patternUnits="userSpaceOnUse">
          <path d="M0 0.5 H24 M0 6.5 H24 M6 0 V6 M18 6 V12" stroke="#93492d" stroke-width="1" />
        </pattern>
        <pattern id="planks" width="14" height="56" patternUnits="userSpaceOnUse">
          <path d="M0.5 0 V56" stroke="#8a6440" stroke-width="1.2" />
        </pattern>
        <linearGradient id="sea" x1="0" y1="0" x2="0" y2="1">
          <stop offset="0" stop-color="#63b5d5" /><stop offset="1" stop-color="#2f7fa8" />
        </linearGradient>
        <linearGradient id="mistfill" x1="0" y1="0" x2="0" y2="1">
          <stop offset="0" stop-color="#e3e9eb" />
          <stop offset="0.9" stop-color="#e3e9eb" />
          <stop offset="1" stop-color="#e3e9eb" stop-opacity="0" />
        </linearGradient>
        <radialGradient id="puff">
          <stop offset="0" stop-color="#ffffff" stop-opacity="0.85" />
          <stop offset="1" stop-color="#ffffff" stop-opacity="0" />
        </radialGradient>
        <filter id="soften" filterUnits="userSpaceOnUse" x="-200" y="-200" width="1600" height="1200">
          <feGaussianBlur stdDeviation="26" />
        </filter>
        <mask id="found" maskUnits="userSpaceOnUse" x="0" y="0" width={W} height={H}>
          <rect width={W} height={H} fill="white" />
          <g filter="url(#soften)">
            {#each lanes as l (l.name)}
              <path d={l.d} fill="none" stroke="black" stroke-width="120" stroke-linecap="round" />
            {/each}
            {#each rooms as r (r.id)}
              <ellipse cx={r.at[0] + (r.id === 'customs' ? 50 : 0)} cy={r.at[1] - 44} rx="170" ry="140" fill="black" />
            {/each}
          </g>
        </mask>
      </defs>

      <rect width={W} height={H} fill="#e4d7ae" />
      {#each grass as [cx, cy, rx, ry] (`${cx},${cy}`)}
        <ellipse {cx} {cy} {rx} {ry} fill="#c9cf8d" />
      {/each}

      <path
        d="M-20 118 C250 118 460 116 560 160 S690 206 760 206 S940 196 1000 160 S1110 118 1220 118"
        class="bank"
      />
      <path
        d="M-20 118 C250 118 460 116 560 160 S690 206 760 206 S940 196 1000 160 S1110 118 1220 118"
        class="canal"
      />
      <path
        d="M-20 118 C250 118 460 116 560 160 S690 206 760 206 S940 196 1000 160 S1110 118 1220 118"
        class="ripple"
      />

      <path d="M-10 694 C200 684 380 704 600 692 S1000 682 1210 696 V850 H-10 Z" fill="url(#sea)" />
      <path d="M-10 694 C200 684 380 704 600 692 S1000 682 1210 696" class="foam" />
      <g class="waves">
        {#each [[60, 752], [250, 806], [880, 770], [1040, 812], [1150, 744], [170, 778]] as [wx, wy] (`${wx}`)}
          <path class="wave" d="M{wx} {wy} q14 -8 28 0 t28 0" />
        {/each}
      </g>

      {#each trees as [tx, ty] (`${tx},${ty}`)}
        <g transform="translate({tx} {ty})">
          <ellipse cx="8" cy="22" rx="26" ry="9" class="shade" />
          <rect x="-4" y="0" width="8" height="22" rx="2" fill="#7a5638" class="o1" />
          <circle r="24" cy="-8" fill="#7fa35a" class="o1" />
          <circle r="12" cx="-8" cy="-16" fill="#93b86b" />
        </g>
      {/each}

      {#each lanes as l (l.name)}
        <path d={l.d} class="lane-edge" />
        <path d={l.d} class="lane" />
        <path d={l.d} class="lane-stones" />
      {/each}
      {#each lanes as l (l.name)}
        {#if l.name.includes('stairs')}
          {@const top = reach(l.pts, 70)}
          {#each Array.from({ length: 8 }, (_, i) => i) as i (i)}
            <path d="M{top[0] - 14} {top[1] + i * 9} h28" class="step" />
          {/each}
        {:else if l.name.includes('gate')}
          {@const g = reach(l.pts, 64)}
          <g transform="translate({g[0]} {g[1]})">
            <rect x="-30" y="-14" width="12" height="26" rx="2" fill="#bdb29c" class="o1" />
            <rect x="18" y="-14" width="12" height="26" rx="2" fill="#bdb29c" class="o1" />
            <path d="M-26 -14 Q0 -40 26 -14" fill="none" stroke="#3b2f25" stroke-width="5" />
            <path d="M-26 -14 Q0 -40 26 -14" fill="none" stroke="#6d6a66" stroke-width="2.5" />
          </g>
        {/if}
      {/each}

      {#each rooms as r (r.id)}
        <Place id={r.id} x={r.at[0]} y={r.at[1]} />
      {/each}

      {#if dock}
        <Ferry x={dock[0]} y={dock[1] + 44} {ringing} {shift} />
      {/if}

      <g mask="url(#found)" class="mist">
        <rect width={W} height="740" fill="url(#mistfill)" />
        {#each puffs as m (`${m.x},${m.y}`)}
          <circle cx={m.x} cy={m.y} r={m.r} fill="url(#puff)" />
        {/each}
      </g>
    </svg>

    <!-- names of places and passages, under the people so a sign never hides
         anyone -->
    <div class="over" aria-hidden="true">
      {#each names as n (n.name)}
        <span class="lane-name {n.side}" style={pct(n.at)}>{n.name}</span>
      {/each}
      {#each rooms as r (r.id)}
        <span class="sign" class:seen={!r.been} style={pct(sign(r.id, r.at))}>{r.name}</span>
      {/each}
    </div>

    <svg viewBox="0 0 {W} {H}" aria-hidden="true">
      {#each people as p (p.key)}
        <Figure
          kind={p.kind}
          x={p.at[0]}
          y={p.at[1]}
          facing={p.facing}
          pose={p.pose}
          carrying={p.carrying}
          badge={p.badge}
          progress={p.progress}
          fade={p.fade}
        />
      {/each}
    </svg>

    <div class="over" aria-hidden="true">
      {#each people as p (p.key)}
        {#if p.tag && p.fade > 0.6}
          <span class="tag" class:you={p.key === 'you'} style={pct([p.at[0], p.at[1] + 8])}>{p.tag}</span>
        {/if}
      {/each}
    </div>
    {#each bubbles as b (b.key)}
      <div class="bubble {b.tone}" style={place(b)} bind:offsetWidth={widths[b.key]}>
        {#if b.from}<small>{b.from}</small>{/if}{b.text}
      </div>
    {/each}
  </div>
</div>
<!-- the key to the picture, under it so it never covers anything -->
<div class="legend" aria-hidden="true">
  <span><i class="been"></i>been there</span>
  <span><i class="seen"></i>not visited yet</span>
  <span><i class="fog"></i>mist: not found yet</span>
</div>

<style>
  .frame {
    position: relative;
    overflow: hidden;
    border-radius: 14px;
    background: #e4d7ae;
    border: 1px solid var(--line);
    height: clamp(420px, calc(100vh - 180px), 820px);
  }
  .stage {
    position: absolute;
    left: 0;
    top: 0;
    aspect-ratio: 1200 / 840;
  }
  .stage.glide {
    transition:
      transform 0.6s ease,
      width 0.6s ease;
  }
  svg {
    position: absolute;
    inset: 0;
    width: 100%;
    height: 100%;
    display: block;
  }
  .o {
    stroke: #3b2f25;
    stroke-width: 2;
    stroke-linejoin: round;
  }
  .o1 {
    stroke: #3b2f25;
    stroke-width: 1.4;
  }
  .shade {
    fill: rgba(40, 28, 18, 0.18);
  }
  .bank {
    fill: none;
    stroke: #b4a582;
    stroke-width: 58;
  }
  .canal {
    fill: none;
    stroke: #6fb3cc;
    stroke-width: 44;
  }
  .ripple {
    fill: none;
    stroke: rgba(255, 255, 255, 0.55);
    stroke-width: 2.5;
    stroke-dasharray: 18 46;
    animation: flow 5s linear infinite;
  }
  @keyframes flow {
    to {
      stroke-dashoffset: -128;
    }
  }
  .foam {
    fill: none;
    stroke: #f6f0dc;
    stroke-width: 8;
  }
  .wave {
    fill: none;
    stroke: rgba(255, 255, 255, 0.6);
    stroke-width: 3;
    stroke-linecap: round;
    animation: drift 5s ease-in-out infinite alternate;
  }
  @keyframes drift {
    to {
      transform: translateX(24px);
    }
  }
  .lane-edge {
    fill: none;
    stroke: #b39d6e;
    stroke-width: 34;
    stroke-linecap: round;
    stroke-linejoin: round;
  }
  .lane {
    fill: none;
    stroke: #d6c296;
    stroke-width: 27;
    stroke-linecap: round;
    stroke-linejoin: round;
  }
  .lane-stones {
    fill: none;
    stroke: #c2ac7d;
    stroke-width: 4;
    stroke-dasharray: 1 11;
    stroke-linecap: round;
  }
  .step {
    stroke: #a8925f;
    stroke-width: 2.5;
    stroke-linecap: round;
  }
  .mist {
    pointer-events: none;
  }
  .over {
    position: absolute;
    inset: 0;
    pointer-events: none;
  }
  .over span {
    position: absolute;
    transform: translate(-50%, -50%);
    white-space: nowrap;
  }
  .lane-name {
    font: 600 13px/1 Overpass, system-ui, sans-serif;
    color: #5e4a2c;
    background: rgba(246, 238, 214, 0.92);
    padding: 4px 8px 3px;
    border-radius: 999px;
  }
  .over .lane-name.right {
    transform: translate(0, -50%);
  }
  .over .lane-name.left {
    transform: translate(-100%, -50%);
  }
  .sign {
    font: 800 14px/1 Overpass, system-ui, sans-serif;
    color: #3a2a1c;
    background: #fbf3dc;
    border: 2px solid #6b4a2b;
    padding: 5px 10px 4px;
    border-radius: 6px;
    box-shadow: 0 2px 0 rgba(59, 47, 37, 0.35);
  }
  .sign.seen {
    border-style: dashed;
    color: #5e4a2c;
    box-shadow: none;
  }
  .tag {
    transform: translate(-50%, 0) !important;
    font: 700 13px/1 Overpass, system-ui, sans-serif;
    color: #fff;
    background: rgba(27, 41, 48, 0.82);
    padding: 3px 7px 2px;
    border-radius: 999px;
  }
  .tag.you {
    background: #c40f6e;
  }
  .bubble {
    position: absolute;
    transform: translate(-50%, calc(-100% - 12px));
    max-width: 320px;
    width: max-content;
    padding: 8px 12px 7px;
    border-radius: 12px;
    background: #fffdf6;
    color: #1b2930;
    border: 2px solid #1b2930;
    font: 600 15px/1.35 Overpass, system-ui, sans-serif;
    animation: pop 0.22s ease-out;
    z-index: 2;
  }
  .bubble::after {
    content: '';
    position: absolute;
    left: var(--tail);
    bottom: -11px;
    margin-left: -9px;
    border: 9px solid transparent;
    border-top-color: #1b2930;
    border-bottom: 0;
  }
  .bubble small {
    display: block;
    font-size: 13px;
    font-weight: 600;
    color: #5b6a70;
    margin-bottom: 2px;
  }
  .bubble.you {
    border-color: #c40f6e;
  }
  .bubble.you::after,
  .bubble.bang::after {
    border-top-color: #c40f6e;
  }
  .bubble.bell {
    background: #fff1b8;
    max-width: 260px;
  }
  .bubble.bang {
    font: 800 22px/1 Overpass, system-ui, sans-serif;
    color: #c40f6e;
    border-color: #c40f6e;
    padding: 6px 13px;
  }
  @keyframes pop {
    from {
      opacity: 0;
      transform: translate(-50%, calc(-100% - 4px)) scale(0.85);
    }
  }
  .legend {
    display: flex;
    flex-wrap: wrap;
    gap: 8px 16px;
    margin-top: 8px;
    color: var(--muted);
    font: 600 13px/1 Overpass, system-ui, sans-serif;
  }
  .legend span {
    display: flex;
    align-items: center;
    gap: 6px;
    white-space: nowrap;
  }
  /* small signs, as over the places; a light edge, since the page is dark */
  .legend i {
    width: 28px;
    height: 16px;
    border-radius: 4px;
    background: #fbf3dc;
  }
  .legend .been {
    border: 2px solid #d9b98c;
  }
  .legend .seen {
    background: transparent;
    border: 2px dashed #d9b98c;
  }
  .legend .fog {
    background: #e3e9eb;
  }
  @media (max-width: 760px) {
    .frame {
      height: 400px;
    }
  }
  @media (prefers-reduced-motion: reduce) {
    .ripple,
    .wave,
    .bubble {
      animation: none;
    }
  }
</style>
