import type { View } from './types'

// the key comes in the link the game shows; every call carries it
const key = new URLSearchParams(location.search).get('key') ?? ''

// the link's key is not this match's
export class WrongKey extends Error {}

// the game answered but the match is no longer running
export class Closed extends Error {}

async function call(path: string, init: RequestInit = {}): Promise<unknown> {
  const res = await fetch(path, {
    ...init,
    cache: 'no-store',
    headers: { ...init.headers, Authorization: 'Bearer ' + key },
  })
  if (res.status === 403) throw new WrongKey()
  if (res.status === 503) throw new Closed()
  if (!res.ok) throw new Error(`${path}: ${res.status}`)
  return res.json()
}

export async function getView(since: number): Promise<View> {
  return (await call('/api/view?since=' + since)) as View
}

export interface Answer {
  ok: boolean
  reason?: string
}

export interface Ask {
  kind: string
  via?: string
  person?: string
}

let sent = 0

// each click gets its own name, so the game acts on it once even if the
// request arrives twice
function newReq(): string {
  sent++
  if (crypto.randomUUID) return crypto.randomUUID()
  return `${Date.now()}-${sent}-${Math.random().toString(36).slice(2)}`
}

export async function ask(a: Ask): Promise<Answer> {
  const body = JSON.stringify({ req: newReq(), kind: a.kind, via: a.via ?? '', person: a.person ?? '' })
  return (await call('/api/do', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body,
  })) as Answer
}
