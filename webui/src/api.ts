import type {
  ChartDiscoveryRow,
  ChartMetaResponse,
  DisplayState,
  LayoutConfig,
  LiveSnapshot,
  NodesFile,
  ProbeResult,
  Widget,
  WidgetLiveData,
} from './types'

async function req<T>(url: string, init?: RequestInit): Promise<T> {
  const res = await fetch(url, {
    ...init,
    headers: { 'Content-Type': 'application/json', ...(init?.headers ?? {}) },
  })
  const text = await res.text()
  if (!res.ok) {
    let msg = text
    try {
      const parsed = JSON.parse(text) as { error?: string }
      if (parsed.error) msg = parsed.error
    } catch {
      // keep raw text
    }
    throw new Error(msg || `${res.status} ${res.statusText}`)
  }
  return (text ? JSON.parse(text) : {}) as T
}

export const api = {
  getLayout: () => req<LayoutConfig>('/api/layout'),
  putLayout: (body: LayoutConfig) =>
    req<{ ok: boolean }>('/api/layout', { method: 'PUT', body: JSON.stringify(body) }),

  getNodes: () => req<NodesFile>('/api/nodes'),
  putNodes: (body: NodesFile) =>
    req<{ ok: boolean }>('/api/nodes', { method: 'PUT', body: JSON.stringify(body) }),
  testNode: (
    id: string,
    override?: { host: string; port: number; api_key?: string; secure?: boolean },
  ) =>
    req<ProbeResult>(`/api/nodes/${encodeURIComponent(id)}/test`, {
      method: 'POST',
      body: override ? JSON.stringify(override) : '{}',
    }),

  getLive: () => req<LiveSnapshot>('/api/live'),
  previewWidget: (widget: Widget) =>
    req<WidgetLiveData>('/api/preview/widget', {
      method: 'POST',
      body: JSON.stringify(widget),
    }),

  getDisplayStatus: () => req<DisplayState>('/api/display/status'),
  controlScene: (
    action: 'next' | 'prev' | 'set' | 'pause' | 'resume' | 'toggle_pause',
    index?: number,
  ) =>
    req<DisplayState>('/api/display/scene', {
      method: 'POST',
      body: JSON.stringify({ action, index: index ?? 0 }),
    }),
  setRotation: (rotation: number, autoRotate?: boolean, persist = true) =>
    req<DisplayState>('/api/display/rotate', {
      method: 'POST',
      body: JSON.stringify({ rotation, auto_rotate: autoRotate, persist }),
    }),
  setBrightness: (brightness: number, persist = true) =>
    req<DisplayState>('/api/display/brightness', {
      method: 'POST',
      body: JSON.stringify({ brightness, persist }),
    }),

  getDiscovery: (nodeId?: string) => {
    const q = nodeId ? `?node_id=${encodeURIComponent(nodeId)}` : ''
    return req<{ charts: ChartDiscoveryRow[] }>(`/api/netdata/discovery${q}`)
  },
  getChartMeta: (chartId: string, nodeId?: string) => {
    const params = new URLSearchParams({ id: chartId })
    if (nodeId) params.set('node_id', nodeId)
    return req<ChartMetaResponse>(`/api/netdata/chart-meta?${params.toString()}`)
  },
  getLogs: (limit = 400) => req<{ lines: string[] }>(`/api/logs?limit=${limit}`),
}

export function subscribeStream(handlers: {
  onLive?: (snap: LiveSnapshot) => void
  onDisplay?: (st: DisplayState) => void
  onLayout?: (lc: LayoutConfig) => void
  onOpen?: () => void
  onError?: () => void
}): () => void {
  const es = new EventSource('/api/stream')

  es.onopen = () => handlers.onOpen?.()
  es.onerror = () => handlers.onError?.()

  es.addEventListener('live', (e) => {
    try {
      handlers.onLive?.(JSON.parse((e as MessageEvent).data) as LiveSnapshot)
    } catch {
      // ignore malformed event
    }
  })
  es.addEventListener('display', (e) => {
    try {
      handlers.onDisplay?.(JSON.parse((e as MessageEvent).data) as DisplayState)
    } catch {
      // ignore
    }
  })
  es.addEventListener('layout', (e) => {
    try {
      handlers.onLayout?.(JSON.parse((e as MessageEvent).data) as LayoutConfig)
    } catch {
      // ignore
    }
  })

  return () => es.close()
}
