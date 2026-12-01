// The page's view of the match, as internal/web/view.go sends it. Every time
// is in milliseconds of match time.

export interface Info {
  match: string
  against: string
  solo: boolean
  rival_at: string
}

export interface Room {
  id: string
  name: string
  description: string
}

export interface Person {
  id: string
  name: string
}

export interface Other {
  name: string
  carrying: boolean
  doing: string
  watching: string
  // a walk they set off on in front of you
  via: string
  since: number
  ends: number
}

export interface Doing {
  kind: string
  what: string
  since: number
  ends: number
  set: boolean
  via: string
}

export interface Option {
  id: string
  kind: string
  dir: string
  via: string
  person: string
  label: string
  takes: number
  until: number
}

export interface Entry {
  at: number
  from: string
  text: string
}

export type Tone = 'plain' | 'bell' | 'warn' | 'found' | 'result'

export interface Event {
  seq: number
  at: number
  tone: Tone
  text: string
  // whom the event shows coming (in), going or speaking, and by which passage
  who: string
  via: string
  in: boolean
  said: string
}

export interface Outcome {
  won: boolean
  headline: string
  facts: string[]
}

export interface MapRoom {
  id: string
  name: string
  x: number
  y: number
  been: boolean
}

export type Dir = 'north' | 'east' | 'south' | 'west'

export interface MapPassage {
  name: string
  a: string
  b: string
  from_a: Dir
  from_b: Dir
}

export interface TownMap {
  width: number
  height: number
  rooms: MapRoom[]
  passages: MapPassage[]
}

export interface View {
  match: Info
  state: 'waiting' | 'running' | 'over'
  ready: boolean
  clock: number
  departs: number
  bells: number[]
  room: Room
  arrived_by: string
  people: Person[]
  others: Other[]
  carrying: boolean
  aboard: boolean
  doing: Doing | null
  options: Option[]
  journal: Entry[]
  events: Event[]
  cursor: number
  outcome: Outcome | null
  map: TownMap
}

// a line in the events feed: one of the match's events, or a note the page
// adds itself (a refused action)
export interface Line {
  at: number
  tone: Tone
  text: string
  who?: string
  via?: string
  in?: boolean
  said?: string
}
