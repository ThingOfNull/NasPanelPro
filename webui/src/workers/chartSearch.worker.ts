import type { ChartDiscoveryRow } from '../types'

let rows: ChartDiscoveryRow[] = []

self.onmessage = (e: MessageEvent<{ type: string; rows?: ChartDiscoveryRow[]; q?: string; max?: number }>) => {
  const msg = e.data
  if (msg.type === 'load' && Array.isArray(msg.rows)) {
    rows = msg.rows
    self.postMessage({ type: 'loaded', n: rows.length })
    return
  }
  if (msg.type === 'search') {
    const q = (msg.q ?? '').trim().toLowerCase()
    const max = msg.max ?? 2000
    const tokens = q ? q.split(/\s+/).filter(Boolean) : []
    const indices: number[] = []
    for (let i = 0; i < rows.length; i++) {
      const r = rows[i]
      if (tokens.length > 0) {
        const hay = `${r.id} ${r.title} ${r.family} ${r.context} ${r.units}`.toLowerCase()
        let ok = true
        for (const tk of tokens) {
          if (!hay.includes(tk)) {
            ok = false
            break
          }
        }
        if (!ok) continue
      }
      indices.push(i)
      if (indices.length >= max) break
    }
    self.postMessage({ type: 'result', indices })
  }
}
