// Where things sit in the town drawing. The drawing is W x H units; rooms
// sit on the town's grid, where neighbouring rooms are 2 apart.
import type { Dir, MapPassage } from '../../types'

export const W = 1200
export const H = 840

export type Pt = [number, number]

export type Pose = 'idle' | 'walk' | 'talk' | 'search' | 'watch'
export type Badge = '' | 'talk' | 'search' | 'watch' | 'take'

export function anchor(r: { x: number; y: number }): Pt {
  return [150 + r.x * 150, 250 + r.y * 100]
}

const vertical = (d: Dir) => d === 'north' || d === 'south'

// a passage leaves each room the way the compass says, with a bend where the
// rooms are not in line
export function route(p: MapPassage, a: Pt, b: Pt): Pt[] {
  if (a[0] === b[0] || a[1] === b[1]) return [a, b]
  const va = vertical(p.from_a)
  const vb = vertical(p.from_b)
  if (va && !vb) return [a, [a[0], b[1]], b]
  if (!va && vb) return [a, [b[0], a[1]], b]
  if (va) {
    const my = (a[1] + b[1]) / 2
    return [a, [a[0], my], [b[0], my], b]
  }
  const mx = (a[0] + b[0]) / 2
  return [a, [mx, a[1]], [mx, b[1]], b]
}

// an SVG path through the points, with rounded corners
export function smooth(pts: Pt[], r = 26): string {
  let d = `M${pts[0][0]} ${pts[0][1]}`
  for (let i = 1; i < pts.length - 1; i++) {
    const [px, py] = pts[i - 1]
    const [x, y] = pts[i]
    const [nx, ny] = pts[i + 1]
    const k1 = Math.min(r / Math.hypot(x - px, y - py), 0.5)
    const k2 = Math.min(r / Math.hypot(nx - x, ny - y), 0.5)
    d += ` L${x - (x - px) * k1} ${y - (y - py) * k1} Q${x} ${y} ${x + (nx - x) * k2} ${y + (ny - y) * k2}`
  }
  const [lx, ly] = pts[pts.length - 1]
  return d + ` L${lx} ${ly}`
}

export function length(pts: Pt[]): number {
  let n = 0
  for (let i = 1; i < pts.length; i++) n += Math.hypot(pts[i][0] - pts[i - 1][0], pts[i][1] - pts[i - 1][1])
  return n
}

// the point a share f of the way along, and which way it heads (1 east, -1 west)
export function along(pts: Pt[], f: number): { at: Pt; facing: 1 | -1 } {
  let t = Math.min(Math.max(f, 0), 1) * length(pts)
  let facing: 1 | -1 = 1
  for (let i = 1; i < pts.length; i++) {
    const [ax, ay] = pts[i - 1]
    const [bx, by] = pts[i]
    const seg = Math.hypot(bx - ax, by - ay)
    if (bx !== ax) facing = bx > ax ? 1 : -1
    if (t <= seg || i === pts.length - 1) {
      const k = seg ? Math.min(t / seg, 1) : 0
      return { at: [ax + (bx - ax) * k, ay + (by - ay) * k], facing }
    }
    t -= seg
  }
  return { at: pts[pts.length - 1], facing }
}

// the point d units along from the start
export function reach(pts: Pt[], d: number): Pt {
  const n = length(pts)
  return along(pts, n ? d / n : 0).at
}

// where a passage's name may go, best first: beside the middle of its
// longest stretch, then further along it, then beside the other stretches;
// right or left of an up-and-down stretch, above or below an across one
export type Side = 'right' | 'left' | 'above' | 'below'
export function labelSpots(pts: Pt[]): { at: Pt; side: Side }[] {
  const legs = pts.slice(1).map((p, i) => ({ a: pts[i], b: p, n: Math.hypot(p[0] - pts[i][0], p[1] - pts[i][1]) }))
  legs.sort((x, y) => y.n - x.n)
  const out: { at: Pt; side: Side }[] = []
  for (const { a, b } of legs) {
    const v = Math.abs(b[0] - a[0]) < Math.abs(b[1] - a[1])
    for (const f of [0.5, 0.32, 0.68]) {
      const x = a[0] + (b[0] - a[0]) * f
      const y = a[1] + (b[1] - a[1]) * f
      if (v) out.push({ at: [x + 22, y], side: 'right' }, { at: [x - 22, y], side: 'left' })
      else out.push({ at: [x, y - 24], side: 'above' }, { at: [x, y + 24], side: 'below' })
    }
  }
  return out
}

// where people stand in a room, by who they are; feet positions from the
// room's centre
const slots: Record<string, Pt> = {
  you: [-56, 16],
  rival: [56, 16],
  porter: [0, 46],
  clerk: [106, 42],
  lamplighter: [-106, 42],
}
const spare: Pt[] = [
  [-6, 50],
  [100, 46],
  [-100, 46],
]

export function slot(who: string, room: Pt, i = 0): Pt {
  const s = slots[who] ?? spare[i % spare.length]
  return [room[0] + s[0], room[1] + s[1]]
}
