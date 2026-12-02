import { create } from 'zustand'
import { api } from '../api'
import type { DisplayState, LayoutConfig, LiveSnapshot, NetdataNode, WidgetLiveData } from '../types'

interface AppState {
  layout: LayoutConfig | null
  savedLayoutJson: string
  historyPast: LayoutConfig[]
  historyFuture: LayoutConfig[]
  nodes: NetdataNode[]
  live: LiveSnapshot
  draftPreviews: Record<string, WidgetLiveData>
  display: DisplayState | null
  streamConnected: boolean
  status: string
  statusKind: 'info' | 'ok' | 'error'

  setLayout: (l: LayoutConfig, recordHistory?: boolean) => void
  applySavedLayoutPatch: (patch: Partial<LayoutConfig>) => void
  undo: () => void
  redo: () => void
  setNodes: (n: NetdataNode[]) => void
  setLive: (snap: LiveSnapshot) => void
  setDraftPreview: (key: string, data: WidgetLiveData) => void
  setDisplay: (st: DisplayState) => void
  setStreamConnected: (ok: boolean) => void
  setStatus: (s: string, kind?: 'info' | 'ok' | 'error') => void

  loadLayout: () => Promise<void>
  saveLayout: () => Promise<void>
  loadNodes: () => Promise<void>
  saveNodes: () => Promise<void>
  renameNodeId: (oldId: string, newId: string) => void
  isDirty: () => boolean
}

const MAX_HISTORY = 40

export const useAppStore = create<AppState>((set, get) => ({
  layout: null,
  savedLayoutJson: '',
  historyPast: [],
  historyFuture: [],
  nodes: [],
  live: { timestamp: 0, widgets: {} },
  draftPreviews: {},
  display: null,
  streamConnected: false,
  status: '',
  statusKind: 'info',

  setLayout: (next, recordHistory = true) =>
    set((state) => {
      if (!recordHistory || !state.layout) {
        return { layout: next }
      }
      const past = [...state.historyPast, structuredClone(state.layout)]
      if (past.length > MAX_HISTORY) past.shift()
      return { layout: next, historyPast: past, historyFuture: [] }
    }),

  applySavedLayoutPatch: (patch) =>
    set((state) => {
      if (!state.layout) return state
      const wasClean = JSON.stringify(state.layout) === state.savedLayoutJson
      const next = { ...state.layout, ...patch }
      return {
        layout: next,
        savedLayoutJson: wasClean ? JSON.stringify(next) : state.savedLayoutJson,
      }
    }),

  undo: () =>
    set((state) => {
      if (state.historyPast.length === 0 || !state.layout) return state
      const prev = state.historyPast[state.historyPast.length - 1]
      return {
        layout: prev,
        historyPast: state.historyPast.slice(0, -1),
        historyFuture: [structuredClone(state.layout), ...state.historyFuture].slice(0, MAX_HISTORY),
      }
    }),

  redo: () =>
    set((state) => {
      if (state.historyFuture.length === 0 || !state.layout) return state
      const next = state.historyFuture[0]
      return {
        layout: next,
        historyPast: [...state.historyPast, structuredClone(state.layout)].slice(-MAX_HISTORY),
        historyFuture: state.historyFuture.slice(1),
      }
    }),

  setNodes: (nodes) => set({ nodes }),
  setLive: (live) => set({ live }),
  setDraftPreview: (key, data) =>
    set((state) => ({
      draftPreviews: { ...state.draftPreviews, [key]: data },
    })),
  setDisplay: (display) => set({ display }),
  setStreamConnected: (streamConnected) => set({ streamConnected }),
  setStatus: (status, kind = 'info') => set({ status, statusKind: kind }),

  isDirty: () => {
    const { layout, savedLayoutJson } = get()
    if (!layout) return false
    return JSON.stringify(layout) !== savedLayoutJson
  },

  loadLayout: async () => {
    const layout = await api.getLayout()
    set({
      layout,
      savedLayoutJson: JSON.stringify(layout),
      historyPast: [],
      historyFuture: [],
      draftPreviews: {},
    })
  },

  saveLayout: async () => {
    const l = get().layout
    if (!l) return
    await api.putLayout(l)
    set({
      savedLayoutJson: JSON.stringify(l),
      draftPreviews: {},
      status: '已保存并实时推送至屏幕 / Saved & pushed to display',
      statusKind: 'ok',
    })
  },

  loadNodes: async () => {
    const f = await api.getNodes()
    set({ nodes: f.nodes ?? [] })
  },

  saveNodes: async () => {
    await api.putNodes({ nodes: get().nodes })
    set({ status: '数据源已保存 / Nodes saved', statusKind: 'ok' })
  },

  renameNodeId: (oldId, newId) => {
    const l = get().layout
    if (!l || !oldId || oldId === newId) return
    let changed = false
    const next = structuredClone(l)
    for (const sc of next.scenes) {
      for (const w of sc.widgets) {
        if (w.node_id === oldId) {
          w.node_id = newId
          changed = true
        }
      }
    }
    if (changed) set({ layout: next })
  },
}))
