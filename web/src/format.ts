// match time as m:ss
export function clock(ms: number): string {
  const s = Math.floor(Math.max(ms, 0) / 1000)
  return `${Math.floor(s / 60)}:${String(s % 60).padStart(2, '0')}`
}

// a countdown rounds up, so the full length shows at the start
export function countdown(ms: number): string {
  return clock(Math.ceil(Math.max(ms, 0) / 1000) * 1000)
}

// a short span in whole seconds, rounded up
export function secs(ms: number): string {
  return `${Math.ceil(Math.max(ms, 0) / 1000)}s`
}

export function upper(s: string): string {
  return s.charAt(0).toUpperCase() + s.slice(1)
}

export const bellNames = ['first bell', 'second bell', 'last bell']
