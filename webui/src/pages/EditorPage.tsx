import React, { useCallback, useEffect, useRef, useState } from 'react'
import { useTranslation } from 'react-i18next'
import type { DragEndEvent } from '@dnd-kit/core'
import { DndContext, PointerSensor, useDraggable, useSensor, useSensors } from '@dnd-kit/core'
import { FixedSizeList as List, type ListChildComponentProps } from 'react-window'
import { api } from '../api'
import {
  IconCopy,
  IconPlus,
  IconRedo,
  IconSave,
  IconSparkles,
  IconTrash,
  IconUndo,
} from '../components/Icons'
import { validateLayoutConfig } from '../layoutValidate'
import { newWidgetId } from '../lib/id'
import { PanelCanvas } from '../panel/PanelCanvas'
import { useAppStore } from '../store/appStore'
import { LAYOUT_PRESETS } from '../templates/presets'
import {
  widgetKey,
  type CardStyle,
  type ChartDiscoveryRow,
  type DimensionInfo,
  type Widget,
  type WidgetType,
} from '../types'
import { widgetAllowsMultiDims, widgetAllowsMultiExpr } from '../widgetCaps'

const SNAP = 8
const snap = (v: number) => Math.round(v / SNAP) * SNAP
const HANDLE = 8
const EDGES = ['n', 's', 'e', 'w', 'nw', 'ne', 'sw', 'se'] as const
const COLOR_SWATCHES = ['#38bdf8', '#34d399', '#a78bfa', '#fb923c', '#f472b6', '#facc15', '#2dd4bf', '#f8fafc']
const UNIT_OPTIONS = [
  { value: '', label: 'auto (Netdata)' },
  { value: 'percent', label: 'percent (%)' },
  { value: 'bytes', label: 'bytes (B/KiB/GiB)' },
  { value: 'kib', label: 'KiB -> GiB' },
  { value: 'mib', label: 'MiB -> GiB' },
  { value: 'gib', label: 'GiB -> TiB' },
  { value: 'kbps', label: 'kilobits/s -> Mbps/Gbps' },
  { value: 'kibps', label: 'KiB/s -> MiB/s' },
  { value: 'mibps', label: 'MiB/s -> GiB/s' },
  { value: 'celsius', label: '°C (Temperature)' },
  { value: 'watts', label: 'W (Power)' },
  { value: 'rpm', label: 'RPM (Fan)' },
  { value: 'mhz', label: 'MHz / GHz' },
  { value: 'duration', label: 'Duration (Xd Xh)' },
  { value: 'ms', label: 'ms' },
  { value: 'none', label: 'none (Raw Number)' },
]

function parseDimsComma(s: string): string[] {
  return s
    .split(',')
    .map((x) => x.trim())
    .filter((p) => p.length > 0)
}

function applyResize(
  orig: { x: number; y: number; w: number; h: number },
  edge: string,
  dx: number,
  dy: number,
) {
  let { x, y, w, h } = orig
  if (edge.includes('e')) w = orig.w + dx
  if (edge.includes('w')) {
    x = orig.x + dx
    w = orig.w - dx
  }
  if (edge.includes('s')) h = orig.h + dy
  if (edge.includes('n')) {
    y = orig.y + dy
    h = orig.h - dy
  }
  return { x, y, w: Math.max(40, w), h: Math.max(32, h) }
}

function DraggableStageWidget({
  si,
  wi,
  w,
  selected,
  onSelect,
  onResizePointerDown,
  children,
}: {
  si: number
  wi: number
  w: Widget
  selected: boolean
  onSelect: () => void
  onResizePointerDown: (edge: string, e: React.PointerEvent) => void
  children: React.ReactNode
}) {
  const id = `w-${si}-${wi}`
  const { attributes, listeners, setNodeRef, transform, isDragging } = useDraggable({ id })

  const edgeStyle = (edge: string): React.CSSProperties => {
    const hit = HANDLE
    switch (edge) {
      case 'n':
        return { top: -2, left: hit, right: hit, height: hit, cursor: 'ns-resize' }
      case 's':
        return { bottom: -2, left: hit, right: hit, height: hit, cursor: 'ns-resize' }
      case 'w':
        return { top: hit, bottom: hit, left: -2, width: hit, cursor: 'ew-resize' }
      case 'e':
        return { top: hit, bottom: hit, right: -2, width: hit, cursor: 'ew-resize' }
      case 'nw':
        return { top: -3, left: -3, width: hit + 4, height: hit + 4, cursor: 'nwse-resize' }
      case 'ne':
        return { top: -3, right: -3, width: hit + 4, height: hit + 4, cursor: 'nesw-resize' }
      case 'sw':
        return { bottom: -3, left: -3, width: hit + 4, height: hit + 4, cursor: 'nesw-resize' }
      case 'se':
        return { bottom: -3, right: -3, width: hit + 4, height: hit + 4, cursor: 'nwse-resize' }
      default:
        return {}
    }
  }

  return (
    <div
      ref={setNodeRef}
      {...listeners}
      {...attributes}
      onClick={(e) => {
        e.stopPropagation()
        onSelect()
      }}
      style={{
        position: 'absolute',
        left: w.x,
        top: w.y,
        width: w.w,
        height: w.h,
        transform: transform ? `translate3d(${transform.x}px, ${transform.y}px, 0)` : undefined,
        zIndex: isDragging ? 40 : selected ? 20 : 2,
        cursor: isDragging ? 'grabbing' : 'grab',
      }}
      className="group"
    >
      {/* Exact PanelCanvas widget content */}
      <div className="w-full h-full pointer-events-none">{children}</div>

      {/* Selection / Hover outline overlay */}
      <div
        className={`absolute inset-0 rounded-[12px] pointer-events-none transition-opacity ${
          selected
            ? 'ring-2 ring-sky-400 shadow-[0_0_20px_-4px_rgba(56,189,248,0.65)]'
            : 'ring-1 ring-sky-400/0 group-hover:ring-sky-400/50'
        }`}
      />

      {/* Corner dots when selected */}
      {selected && (
        <>
          <span className="absolute -top-1 -left-1 w-2.5 h-2.5 rounded-full bg-sky-400 border border-slate-950 pointer-events-none z-30" />
          <span className="absolute -top-1 -right-1 w-2.5 h-2.5 rounded-full bg-sky-400 border border-slate-950 pointer-events-none z-30" />
          <span className="absolute -bottom-1 -left-1 w-2.5 h-2.5 rounded-full bg-sky-400 border border-slate-950 pointer-events-none z-30" />
          <span className="absolute -bottom-1 -right-1 w-2.5 h-2.5 rounded-full bg-sky-400 border border-slate-950 pointer-events-none z-30" />
        </>
      )}

      {/* 8-edge resize handles */}
      {EDGES.map((edge) => (
        <div
          key={edge}
          className="absolute z-20"
          style={edgeStyle(edge)}
          onPointerDownCapture={(e) => {
            e.stopPropagation()
            onResizePointerDown(edge, e)
          }}
        />
      ))}
    </div>
  )
}

function PropGroup({
  title,
  defaultOpen = true,
  children,
}: {
  title: string
  defaultOpen?: boolean
  children: React.ReactNode
}) {
  const [open, setOpen] = useState(defaultOpen)
  return (
    <div className="border border-slate-800/90 rounded-lg overflow-hidden bg-slate-950/60">
      <button
        type="button"
        className="w-full flex items-center justify-between px-3 py-2 bg-slate-900/70 hover:bg-slate-800/70 text-[11px] font-semibold text-slate-300 tracking-wide transition-colors"
        onClick={() => setOpen((v) => !v)}
      >
        <span>{title}</span>
        <span className="text-slate-500">{open ? '▾' : '▸'}</span>
      </button>
      {open && <div className="p-2.5 space-y-2.5">{children}</div>}
    </div>
  )
}

function PropLabel({ label, children }: { label: string; children: React.ReactNode }) {
  return (
    <label className="block text-[11px] text-slate-400">
      <span className="block mb-1">{label}</span>
      {children}
    </label>
  )
}

export default function EditorPage() {
  const { t, i18n } = useTranslation()
  const {
    layout,
    setLayout,
    undo,
    redo,
    historyPast,
    historyFuture,
    saveLayout,
    nodes,
    live,
    draftPreviews,
    setDraftPreview,
    setStatus,
    isDirty,
  } = useAppStore()

  const [sceneIdx, setSceneIdx] = useState(0)
  const [sel, setSel] = useState<{ si: number; wi: number } | null>(null)
  const [scale, setScale] = useState(0.68)
  const [autoFit, setAutoFit] = useState(true)
  const [chartNodeId, setChartNodeId] = useState('')
  const [searchQ, setSearchQ] = useState('')
  const [allRows, setAllRows] = useState<ChartDiscoveryRow[]>([])
  const [filteredIdx, setFilteredIdx] = useState<number[]>([])
  const [dimsEdit, setDimsEdit] = useState<{ key: string; value: string } | null>(null)
  const [dimMeta, setDimMeta] = useState<{ chartId: string; infos: DimensionInfo[] }>({ chartId: '', infos: [] })
  const [presetOpen, setPresetOpen] = useState(false)

  const workerRef = useRef<Worker | null>(null)
  const searchT = useRef<ReturnType<typeof setTimeout> | null>(null)
  const previewT = useRef<ReturnType<typeof setTimeout> | null>(null)
  const stageViewportRef = useRef<HTMLDivElement | null>(null)
  const listBoxRef = useRef<HTMLDivElement | null>(null)
  const presetRef = useRef<HTMLDivElement | null>(null)

  const sensors = useSensors(useSensor(PointerSensor, { activationConstraint: { distance: 5 } }))

  const resizeRef = useRef<{
    si: number
    wi: number
    edge: string
    cx: number
    cy: number
    orig: { x: number; y: number; w: number; h: number }
  } | null>(null)

  const saveLayoutValidated = useCallback(() => {
    const l = useAppStore.getState().layout
    if (!l) return
    const err = validateLayoutConfig(l)
    if (err) {
      setStatus(err, 'error')
      return
    }
    saveLayout().catch((e) => setStatus(String(e), 'error'))
  }, [saveLayout, setStatus])

  // Resize pointer listeners
  useEffect(() => {
    const onMove = (e: PointerEvent) => {
      const r = resizeRef.current
      if (!r) return
      const layoutNow = useAppStore.getState().layout
      if (!layoutNow) return
      const dx = (e.clientX - r.cx) / scale
      const dy = (e.clientY - r.cy) / scale
      const n = applyResize(r.orig, r.edge, dx, dy)
      const next = structuredClone(layoutNow)
      const tw = next.scenes[r.si]?.widgets[r.wi]
      if (!tw) return
      tw.x = snap(n.x)
      tw.y = snap(n.y)
      tw.w = snap(n.w)
      tw.h = snap(n.h)
      setLayout(next, false)
    }
    const onUp = () => {
      resizeRef.current = null
    }
    window.addEventListener('pointermove', onMove)
    window.addEventListener('pointerup', onUp)
    return () => {
      window.removeEventListener('pointermove', onMove)
      window.removeEventListener('pointerup', onUp)
    }
  }, [scale, setLayout])

  const onResizePointerDown = useCallback(
    (edge: string, e: React.PointerEvent, si: number, wi: number) => {
      const layoutNow = useAppStore.getState().layout
      if (!layoutNow) return
      // Record pre-resize snapshot for undo
      setLayout(structuredClone(layoutNow), true)
      const tw = layoutNow.scenes[si].widgets[wi]
      resizeRef.current = {
        si,
        wi,
        edge,
        cx: e.clientX,
        cy: e.clientY,
        orig: { x: tw.x, y: tw.y, w: tw.w, h: tw.h },
      }
    },
    [setLayout],
  )

  // Search WebWorker
  useEffect(() => {
    const w = new Worker(new URL('../workers/chartSearch.worker.ts', import.meta.url), { type: 'module' })
    workerRef.current = w
    w.onmessage = (e: MessageEvent<{ type: string; indices?: number[] }>) => {
      if (e.data.type === 'result' && e.data.indices) setFilteredIdx(e.data.indices)
    }
    return () => {
      w.terminate()
      workerRef.current = null
    }
  }, [])

  useEffect(() => {
    let cancelled = false
    api
      .getDiscovery(chartNodeId)
      .then((r) => {
        if (cancelled) return
        const charts = r.charts ?? []
        setAllRows(charts)
        workerRef.current?.postMessage({ type: 'load', rows: charts })
        workerRef.current?.postMessage({ type: 'search', q: searchQ, max: 2000 })
      })
      .catch(() => {
        if (cancelled) return
        setAllRows([])
        setFilteredIdx([])
      })
    return () => {
      cancelled = true
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [chartNodeId])

  useEffect(() => {
    if (searchT.current) clearTimeout(searchT.current)
    searchT.current = setTimeout(() => {
      workerRef.current?.postMessage({ type: 'search', q: searchQ, max: 2000 })
    }, 100)
    return () => {
      if (searchT.current) clearTimeout(searchT.current)
    }
  }, [searchQ, allRows.length])

  const safeSceneIdx = layout ? Math.min(sceneIdx, Math.max(0, layout.scenes.length - 1)) : 0
  const selectedW = layout && sel ? layout.scenes[sel.si]?.widgets[sel.wi] : undefined
  const selectedKey = sel && selectedW ? widgetKey(sel.si, sel.wi, selectedW) : ''
  const dimsDraft =
    dimsEdit && dimsEdit.key === selectedKey
      ? dimsEdit.value
      : (selectedW?.dimensions ?? []).join(', ')
  const setDimsDraft = (val: string) => setDimsEdit({ key: selectedKey, value: val })

  // Fetch chart dimension metadata for selected widget
  const selectedChartId = selectedW?.chart_id?.trim() ?? ''
  const selectedNodeId = selectedW?.node_id || chartNodeId
  useEffect(() => {
    if (!selectedChartId) return
    let cancelled = false
    api
      .getChartMeta(selectedChartId, selectedNodeId)
      .then((m) => {
        if (cancelled) return
        const infos =
          m.dimension_infos && m.dimension_infos.length > 0
            ? m.dimension_infos
            : (m.dimensions ?? []).map((d) => ({ id: d, name: d }))
        setDimMeta({ chartId: selectedChartId, infos })
      })
      .catch(() => {
        if (!cancelled) setDimMeta({ chartId: selectedChartId, infos: [] })
      })
    return () => {
      cancelled = true
    }
  }, [selectedChartId, selectedNodeId])

  const dimInfos = dimMeta.chartId === selectedChartId ? dimMeta.infos : []

  // Live backend evaluation of unsaved selected widget edits (true 100% WYSIWYG!)
  const previewTriggerSig = selectedW
    ? JSON.stringify({
        t: selectedW.type,
        n: selectedW.node_id,
        c: selectedW.chart_id,
        d: selectedW.dimensions,
        ce: selectedW.composite_dims_expr,
        ve: selectedW.value_expr,
        u: selectedW.unit,
        dec: selectedW.decimals,
        abs: selectedW.abs_values,
        lp: selectedW.line_points,
        tw: selectedW.time_window_secs,
      })
    : ''

  useEffect(() => {
    if (!selectedW || !selectedKey || selectedW.type === 'clock' || !selectedW.chart_id?.trim()) {
      return
    }
    if (previewT.current) clearTimeout(previewT.current)
    previewT.current = setTimeout(() => {
      api
        .previewWidget(selectedW)
        .then((res) => setDraftPreview(selectedKey, res))
        .catch(() => {})
    }, 220)
    return () => {
      if (previewT.current) clearTimeout(previewT.current)
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [selectedKey, previewTriggerSig])

  // Keyboard shortcuts: Ctrl+S save, Ctrl+Z undo, Ctrl+Shift+Z redo, Delete, Ctrl+D duplicate, Arrow nudge
  useEffect(() => {
    const onKeyDown = (e: KeyboardEvent) => {
      const tag = (e.target as HTMLElement)?.tagName
      const inInput = tag === 'INPUT' || tag === 'TEXTAREA' || tag === 'SELECT'
      if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 's') {
        e.preventDefault()
        saveLayoutValidated()
        return
      }
      if (inInput) return
      if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'z') {
        e.preventDefault()
        if (e.shiftKey) redo()
        else undo()
        return
      }
      if (!sel || !layout) return
      if (e.key === 'Delete' || e.key === 'Backspace') {
        e.preventDefault()
        const next = structuredClone(layout)
        if (!next.scenes[sel.si]?.widgets[sel.wi]) {
          setSel(null)
          return
        }
        next.scenes[sel.si].widgets.splice(sel.wi, 1)
        setLayout(next, true)
        setSel(null)
        return
      }
      if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'd') {
        e.preventDefault()
        const next = structuredClone(layout)
        const src = next.scenes[sel.si]?.widgets[sel.wi]
        if (!src) {
          setSel(null)
          return
        }
        const clone = structuredClone(src)
        clone.id = newWidgetId()
        clone.x += 16
        clone.y += 16
        next.scenes[sel.si].widgets.push(clone)
        setLayout(next, true)
        setSel({ si: sel.si, wi: next.scenes[sel.si].widgets.length - 1 })
        return
      }
      const step = e.shiftKey ? 1 : SNAP
      if (['ArrowLeft', 'ArrowRight', 'ArrowUp', 'ArrowDown'].includes(e.key)) {
        e.preventDefault()
        const next = structuredClone(layout)
        const w = next.scenes[sel.si]?.widgets[sel.wi]
        if (!w) return
        if (e.key === 'ArrowLeft') w.x -= step
        if (e.key === 'ArrowRight') w.x += step
        if (e.key === 'ArrowUp') w.y -= step
        if (e.key === 'ArrowDown') w.y += step
        setLayout(next, true)
      }
    }
    window.addEventListener('keydown', onKeyDown)
    return () => window.removeEventListener('keydown', onKeyDown)
  }, [layout, sel, undo, redo, setLayout, saveLayoutValidated])

  // Close presets dropdown on outside click or Escape
  useEffect(() => {
    if (!presetOpen) return
    const onPointerDown = (e: PointerEvent) => {
      if (presetRef.current && !presetRef.current.contains(e.target as Node)) {
        setPresetOpen(false)
      }
    }
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape') setPresetOpen(false)
    }
    window.addEventListener('pointerdown', onPointerDown)
    window.addEventListener('keydown', onKey)
    return () => {
      window.removeEventListener('pointerdown', onPointerDown)
      window.removeEventListener('keydown', onKey)
    }
  }, [presetOpen])

  // Accurately measure left Metric Explorer list container via ResizeObserver
  const [listH, setListH] = useState(360)
  const hasLayout = Boolean(layout)
  useEffect(() => {
    if (!hasLayout) return
    const el = listBoxRef.current
    if (!el) return
    const ro = new ResizeObserver((entries) => {
      const h = entries[0]?.contentRect.height ?? 0
      if (h > 40) setListH(Math.floor(h))
    })
    ro.observe(el)
    return () => ro.disconnect()
  }, [hasLayout])

  // Auto-fit canvas scale to available center stage viewport
  const layoutStageW = layout?.screen_width || 1280
  const layoutStageH = layout?.screen_height || 480
  const computeFitScale = useCallback(() => {
    const el = stageViewportRef.current
    if (!el) return 0.65
    const availW = Math.max(200, el.clientWidth - 40)
    const availH = Math.max(160, el.clientHeight - 60)
    const raw = Math.min(availW / layoutStageW, availH / layoutStageH, 1)
    return Math.max(0.3, Math.floor(raw * 100) / 100)
  }, [layoutStageW, layoutStageH])

  useEffect(() => {
    if (!hasLayout || !autoFit) return
    const el = stageViewportRef.current
    if (!el) return
    const ro = new ResizeObserver(() => {
      setScale(computeFitScale())
    })
    ro.observe(el)
    return () => ro.disconnect()
  }, [hasLayout, autoFit, computeFitScale])

  const onDragEnd = (e: DragEndEvent) => {
    const id = String(e.active.id)
    if (!id.startsWith('w-') || !layout) return
    const [, a, b] = id.split('-')
    const si = parseInt(a, 10)
    const wi = parseInt(b, 10)
    const dx = e.delta.x / scale
    const dy = e.delta.y / scale
    if (Math.abs(dx) < 1 && Math.abs(dy) < 1) return
    const next = structuredClone(layout)
    const ww = next.scenes[si]?.widgets[wi]
    if (!ww) return
    ww.x = snap(ww.x + dx)
    ww.y = snap(ww.y + dy)
    setLayout(next, true)
  }

  const updateSelected = (patch: Partial<Widget>) => {
    if (!layout || !sel) return
    const next = structuredClone(layout)
    const tw = next.scenes[sel.si]?.widgets[sel.wi]
    if (!tw) return
    Object.assign(tw, patch)
    setLayout(next, true)
  }

  const addWidget = (type: WidgetType) => {
    if (!layout) return
    const next = structuredClone(layout)
    const si = safeSceneIdx
    const defaults: Record<WidgetType, Partial<Widget>> = {
      text: { w: 240, h: 96, label: 'KPI 指标', chart_id: 'system.load', dimensions: ['load1'], unit: 'auto', color: '#38bdf8' },
      clock: { w: 304, h: 64, color: '#38bdf8', hide_label: true, card_style: 'minimal' },
      gauge: { w: 232, h: 232, label: 'CPU 占用', chart_id: 'system.cpu', dimensions: ['user'], unit: 'percent', min: 0, max: 100, gauge_arc_degrees: 270, color: '#38bdf8', warn_threshold: 75, critical_threshold: 90 },
      line: { w: 480, h: 184, label: 'CPU 趋势', chart_id: 'system.cpu', dimensions: ['user', 'system'], unit: 'percent', line_points: 90, time_window_secs: 180, show_y_axis: true, show_legend: true, show_grid: true, smooth: true, color: '#38bdf8' },
      progress: { w: 360, h: 64, label: 'CPU', chart_id: 'system.cpu', dimensions: ['user'], unit: 'percent', min: 0, max: 100, color: '#34d399' },
      histogram: { w: 360, h: 184, label: '负载分布', chart_id: 'system.load', dimensions: ['load1', 'load5', 'load15'], unit: 'none' },
    }
    const existing = next.scenes[si].widgets.length
    const w: Widget = {
      id: newWidgetId(),
      type,
      x: snap(32 + (existing % 6) * 24),
      y: snap(64 + (existing % 4) * 24),
      w: 240,
      h: 120,
      show_border: true,
      ...defaults[type],
    }
    next.scenes[si].widgets.push(w)
    setLayout(next, true)
    setSel({ si, wi: next.scenes[si].widgets.length - 1 })
  }

  // Smart bindChart: automatically queries chart meta & picks valid dimensions!
  const bindChart = async (row: ChartDiscoveryRow) => {
    if (!sel || !selectedW) {
      setStatus(t('editor.selectWidget'), 'info')
      return
    }
    try {
      const meta = await api.getChartMeta(row.id, chartNodeId)
      const dims = meta.dimension_infos?.map((d) => d.name) ?? meta.dimensions ?? []
      const multi = widgetAllowsMultiDims(selectedW.type)
      const picked = multi ? dims.slice(0, 3) : dims.slice(0, 1)
      const patch: Partial<Widget> = {
        chart_id: row.id,
        node_id: chartNodeId || selectedW.node_id || undefined,
        unit: '', // auto-inherit real Netdata chart unit!
      }
      if (!selectedW.composite_dims_expr && picked.length > 0) {
        patch.dimensions = picked
        setDimsDraft(picked.join(', '))
      }
      if (!selectedW.label?.trim() || selectedW.label === selectedW.chart_id) {
        patch.label = row.title || row.id
      }
      updateSelected(patch)
    } catch {
      updateSelected({ chart_id: row.id, node_id: chartNodeId || undefined })
    }
  }

  const addScene = () => {
    if (!layout) return
    const next = structuredClone(layout)
    next.scenes.push({
      id: `scene-${Date.now()}`,
      name: `场景 ${next.scenes.length + 1}`,
      duration: layout.switch_interval_secs || 12,
      widgets: [],
    })
    setLayout(next, true)
    setSceneIdx(next.scenes.length - 1)
    setSel(null)
  }

  const renameScene = () => {
    if (!layout) return
    const cur = layout.scenes[safeSceneIdx]
    const name = window.prompt(t('editor.renameScene'), cur.name || cur.id)
    if (name === null || !name.trim()) return
    const next = structuredClone(layout)
    next.scenes[safeSceneIdx].name = name.trim()
    setLayout(next, true)
  }

  const duplicateScene = () => {
    if (!layout) return
    const next = structuredClone(layout)
    const copy = structuredClone(next.scenes[safeSceneIdx])
    copy.id = `scene-${Date.now()}`
    copy.name = `${copy.name || copy.id} (Copy)`
    copy.widgets = copy.widgets.map((w) => ({ ...w, id: newWidgetId() }))
    next.scenes.splice(safeSceneIdx + 1, 0, copy)
    setLayout(next, true)
    setSceneIdx(safeSceneIdx + 1)
    setSel(null)
  }

  const deleteScene = () => {
    if (!layout || layout.scenes.length <= 1) return
    const next = structuredClone(layout)
    next.scenes.splice(safeSceneIdx, 1)
    setLayout(next, true)
    setSceneIdx(Math.max(0, safeSceneIdx - 1))
    setSel(null)
  }

  const renderChartRow = ({ index, style }: ListChildComponentProps) => {
    const row = allRows[filteredIdx[index]]
    if (!row) return <div style={style} />
    const active = selectedW?.chart_id === row.id
    return (
      <div
        style={style}
        onClick={() => bindChart(row)}
        title={`${row.title}\n${row.id} [${row.units}]`}
        className={`px-2.5 text-xs cursor-pointer border-b border-slate-800/50 flex items-center justify-between gap-2 transition-colors ${
          active ? 'bg-sky-500/20 text-sky-200' : 'hover:bg-slate-800/70 text-slate-300'
        }`}
      >
        <div className="truncate min-w-0">
          <span className="text-slate-500 text-[10px] mr-1">{row.family}</span>
          <span className="font-mono text-[11px]">{row.id}</span>
        </div>
        {row.units && (
          <span className="text-[9px] px-1.5 py-0.5 rounded bg-slate-900 text-slate-400 shrink-0 font-telemetry">
            {row.units}
          </span>
        )}
      </div>
    )
  }

  if (!layout) {
    return <div className="p-6 text-slate-400 text-sm">{t('editor.loadingLayout')}</div>
  }

  const stageW = layout.screen_width || 1280
  const stageH = layout.screen_height || 480
  const dirty = isDirty()
  const activePreview = selectedKey ? draftPreviews[selectedKey] ?? live.widgets?.[selectedKey] : undefined

  const inputCls =
    'w-full h-8 bg-slate-900 border border-slate-700/80 rounded-md px-2 text-xs text-slate-100 focus:outline-none focus:border-sky-500'
  const selectCls = `${inputCls} ui-select`
  const textareaCls =
    'w-full bg-slate-900 border border-slate-700/80 rounded-md px-2 py-1.5 text-xs text-slate-100 focus:outline-none focus:border-sky-500'

  return (
    <DndContext sensors={sensors} onDragEnd={onDragEnd}>
      <div className="flex flex-col h-[calc(100vh-52px)] min-h-[520px]">
        {/* ── Top Studio Toolbar ── */}
        <div className="flex items-center justify-between gap-2 px-3 py-2 border-b border-slate-800/90 bg-slate-950/90 shrink-0 flex-wrap">
          <div className="flex items-center gap-1.5 flex-wrap">
            <span className="text-[11px] text-slate-500 font-medium">{t('editor.scene')}</span>
            <select
              className="ui-select h-7 bg-slate-900 border border-slate-700 rounded-md pl-2.5 text-xs text-slate-100 focus:outline-none focus:border-sky-500"
              value={safeSceneIdx}
              onChange={(e) => {
                setSceneIdx(parseInt(e.target.value, 10))
                setSel(null)
              }}
            >
              {layout.scenes.map((s, i) => (
                <option key={s.id} value={i}>
                  {s.name || s.id} ({s.widgets.length})
                </option>
              ))}
            </select>
            <button
              type="button"
              onClick={addScene}
              className="h-7 px-2 rounded-md bg-slate-800 hover:bg-slate-700 text-xs text-slate-200 border border-slate-700 inline-flex items-center gap-1"
            >
              <IconPlus size={13} />
              {t('editor.addScene')}
            </button>
            <button
              type="button"
              onClick={renameScene}
              className="h-7 px-2 rounded-md bg-slate-900 hover:bg-slate-800 text-xs text-slate-300 border border-slate-800 inline-flex items-center"
            >
              {t('editor.renameScene')}
            </button>
            <button
              type="button"
              onClick={duplicateScene}
              className="h-7 w-7 rounded-md bg-slate-900 hover:bg-slate-800 text-slate-400 hover:text-slate-200 border border-slate-800 inline-flex items-center justify-center"
              title={t('editor.duplicateScene')}
            >
              <IconCopy size={13} />
            </button>
            {layout.scenes.length > 1 && (
              <button
                type="button"
                onClick={deleteScene}
                className="h-7 w-7 rounded-md bg-slate-900 hover:bg-rose-950/70 text-slate-400 hover:text-rose-400 border border-slate-800 inline-flex items-center justify-center"
                title={t('editor.deleteScene')}
              >
                <IconTrash size={13} />
              </button>
            )}

            <div className="h-4 w-px bg-slate-800 mx-1" />

            {/* Undo / Redo */}
            <button
              type="button"
              disabled={historyPast.length === 0}
              onClick={undo}
              className="h-7 w-7 rounded-md bg-slate-900 hover:bg-slate-800 text-slate-300 border border-slate-800 disabled:opacity-35 inline-flex items-center justify-center"
              title="Undo (Ctrl+Z)"
            >
              <IconUndo size={14} />
            </button>
            <button
              type="button"
              disabled={historyFuture.length === 0}
              onClick={redo}
              className="h-7 w-7 rounded-md bg-slate-900 hover:bg-slate-800 text-slate-300 border border-slate-800 disabled:opacity-35 inline-flex items-center justify-center"
              title="Redo (Ctrl+Shift+Z)"
            >
              <IconRedo size={14} />
            </button>

            {/* Templates Dropdown */}
            <div ref={presetRef} className="relative">
              <button
                type="button"
                onClick={() => setPresetOpen((v) => !v)}
                className="h-7 px-2.5 rounded-md bg-indigo-950/70 hover:bg-indigo-900/70 text-xs text-indigo-300 border border-indigo-700/50 inline-flex items-center gap-1"
              >
                <IconSparkles size={13} />
                {t('editor.presets')}
              </button>
              {presetOpen && (
                <div className="absolute left-0 top-full mt-1.5 w-72 rounded-xl border border-slate-700 bg-slate-950 shadow-2xl z-50 p-1.5 space-y-1">
                  {LAYOUT_PRESETS.map((p) => (
                    <button
                      key={p.id}
                      type="button"
                      onClick={() => {
                        setPresetOpen(false)
                        if (window.confirm(t('editor.applyPresetConfirm'))) {
                          setLayout(p.build(), true)
                          setSceneIdx(0)
                          setSel(null)
                        }
                      }}
                      className="w-full text-left p-2 rounded-lg hover:bg-slate-800/90 transition-colors"
                    >
                      <div className="text-xs font-semibold text-slate-100">
                        {i18n.language === 'zh' ? p.nameZh : p.name}
                      </div>
                      <div className="text-[11px] text-slate-400 mt-0.5 leading-snug">
                        {i18n.language === 'zh' ? p.descZh : p.desc}
                      </div>
                    </button>
                  ))}
                </div>
              )}
            </div>
          </div>

          <div className="flex items-center gap-2.5">
            <div className="flex items-center gap-1.5 text-xs text-slate-400">
              <span>{t('editor.scale')}</span>
              <input
                type="range"
                min={0.3}
                max={1.5}
                step={0.01}
                value={scale}
                onChange={(e) => {
                  setAutoFit(false)
                  setScale(parseFloat(e.target.value))
                }}
                className="w-20 accent-sky-400"
              />
              <span className="w-9 text-right font-telemetry text-slate-300">
                {Math.round(scale * 100)}%
              </span>
              <button
                type="button"
                onClick={() => {
                  setAutoFit(true)
                  setScale(computeFitScale())
                }}
                className={`px-2 py-0.5 rounded text-[11px] border transition-colors ${
                  autoFit
                    ? 'bg-sky-500/20 text-sky-300 border-sky-500/50'
                    : 'bg-slate-900 hover:bg-slate-800 text-slate-400 border-slate-700'
                }`}
              >
                {t('editor.fitZoom')}
              </button>
              <button
                type="button"
                onClick={() => {
                  setAutoFit(false)
                  setScale(1)
                }}
                className={`px-1.5 py-0.5 rounded text-[11px] font-telemetry border transition-colors ${
                  !autoFit && Math.abs(scale - 1) < 0.01
                    ? 'bg-sky-500/20 text-sky-300 border-sky-500/50'
                    : 'bg-slate-900 hover:bg-slate-800 text-slate-400 border-slate-700'
                }`}
              >
                1:1
              </button>
            </div>

            <button
              type="button"
              onClick={saveLayoutValidated}
              className={`px-3.5 py-1.5 rounded-lg text-xs font-semibold flex items-center gap-1.5 transition-all ${
                dirty
                  ? 'bg-emerald-600 hover:bg-emerald-500 text-white shadow-[0_0_16px_-2px_rgba(16,185,129,0.7)]'
                  : 'bg-sky-600 hover:bg-sky-500 text-white'
              }`}
            >
              <IconSave size={14} />
              {t('editor.saveLayout')}
              {dirty && <span className="ml-1 px-1.5 py-0.2 rounded-full bg-white/20 text-[10px]">{t('editor.unsaved')}</span>}
            </button>
          </div>
        </div>

        <div className="flex flex-1 min-h-0">
          {/* ── Left: Netdata Metric Explorer ── */}
          <aside className="w-64 border-r border-slate-800/90 flex flex-col shrink-0 bg-slate-950/90">
            <div className="p-2.5 border-b border-slate-800/80 space-y-2 shrink-0">
              <div className="text-[10px] font-semibold uppercase tracking-wider text-slate-500">
                {t('editor.metricNodeHint')}
              </div>
              <select
                className={selectCls}
                value={chartNodeId}
                onChange={(e) => setChartNodeId(e.target.value)}
              >
                <option value="">{t('editor.defaultNodeShort')}</option>
                {nodes.map((n) => (
                  <option key={n.id} value={n.id}>
                    {n.name} ({n.host}:{n.port})
                  </option>
                ))}
              </select>
              <input
                className={inputCls}
                placeholder={t('editor.searchPlaceholder')}
                value={searchQ}
                onChange={(e) => setSearchQ(e.target.value)}
              />
              <div className="text-[10px] text-slate-500 font-telemetry">
                {t('editor.chartListStats', { filtered: filteredIdx.length, total: allRows.length })}
              </div>
            </div>
            <div ref={listBoxRef} className="flex-1 min-h-0 overflow-hidden">
              {filteredIdx.length > 0 ? (
                <List height={listH} itemCount={filteredIdx.length} itemSize={30} width="100%">
                  {renderChartRow}
                </List>
              ) : (
                <div className="p-3 text-xs text-slate-500 leading-relaxed">{t('editor.noChartData')}</div>
              )}
            </div>
            <div className="p-2.5 border-t border-slate-800/80 bg-slate-950 shrink-0 text-[10px] text-slate-500 leading-snug">
              {t('editor.bindHint')}
            </div>
          </aside>

          {/* ── Center: True 100% WYSIWYG PanelCanvas Stage ── */}
          <div
            ref={stageViewportRef}
            className="flex-1 min-w-0 overflow-auto p-5 flex"
            style={{
              backgroundColor: '#03050a',
              backgroundImage: 'radial-gradient(rgba(148,163,184,0.12) 1px, transparent 0)',
              backgroundSize: '20px 20px',
            }}
            onClick={() => setSel(null)}
          >
            <div className="m-auto flex flex-col items-center gap-2 shrink-0">
              <div className="text-[11px] font-telemetry text-slate-500">
                {stageW} × {stageH} px · 1:1 WYSIWYG · {Math.round(scale * 100)}%
              </div>
              <div
                className="relative shadow-[0_0_80px_-20px_rgba(56,189,248,0.28)] border border-slate-700/80 rounded-sm overflow-hidden shrink-0"
                style={{ width: stageW * scale, height: stageH * scale }}
              >
                <div
                  className="origin-top-left"
                  style={{ width: stageW, height: stageH, transform: `scale(${scale})` }}
                >
                  <PanelCanvas
                    layout={layout}
                    sceneIndex={safeSceneIdx}
                    live={live}
                    draftPreviews={draftPreviews}
                    showSceneDots={true}
                    renderWidgetWrapper={({ widget, index, key, children }) => (
                      <DraggableStageWidget
                        key={key}
                        si={safeSceneIdx}
                        wi={index}
                        w={widget}
                        selected={sel?.si === safeSceneIdx && sel?.wi === index}
                        onSelect={() => setSel({ si: safeSceneIdx, wi: index })}
                        onResizePointerDown={(edge, ev) =>
                          onResizePointerDown(edge, ev, safeSceneIdx, index)
                        }
                      >
                        {children}
                      </DraggableStageWidget>
                    )}
                  />
                </div>
              </div>
            </div>
          </div>

          {/* ── Right: Widget Palette + Properties Inspector ── */}
          <aside className="w-[300px] border-l border-slate-800/90 flex flex-col shrink-0 bg-slate-950/90">
            <div className="p-2.5 border-b border-slate-800/80">
              <div className="text-[10px] font-semibold uppercase tracking-wider text-slate-500 mb-2">
                {t('editor.addToScene')}
              </div>
              <div className="grid grid-cols-3 gap-1.5">
                {(['text', 'clock', 'gauge', 'line', 'progress', 'histogram'] as WidgetType[]).map((tp) => (
                  <button
                    key={tp}
                    type="button"
                    onClick={() => addWidget(tp)}
                    className="px-2 py-1.5 rounded-md bg-slate-900 hover:bg-sky-950/60 hover:border-sky-500/50 text-[11px] text-slate-200 border border-slate-800 transition-colors truncate"
                  >
                    + {t(`editor.widgetTypes.${tp}`)}
                  </button>
                ))}
              </div>
            </div>

            <div className="flex-1 p-2.5 space-y-2 overflow-auto">
              {!selectedW ? (
                <div className="p-3 rounded-lg border border-dashed border-slate-800 text-xs text-slate-500 leading-relaxed">
                  {t('editor.selectWidget')}
                </div>
              ) : (
                <>
                  {/* Live backend evaluation badge */}
                  {selectedW.type !== 'clock' && selectedW.chart_id?.trim() && (
                    <div className="rounded-lg border border-slate-800 bg-slate-900/70 px-3 py-2 flex items-center justify-between gap-2">
                      <span className="text-[10px] uppercase tracking-wider text-slate-500">
                        {t('editor.liveResult')}
                      </span>
                      <span
                        className={`font-telemetry text-xs font-bold truncate ${
                          activePreview?.ok ? 'text-emerald-400' : 'text-amber-400'
                        }`}
                      >
                        {activePreview?.ok ? activePreview.formatted : activePreview?.error || '—'}
                      </span>
                    </div>
                  )}

                  {/* Data Binding */}
                  {selectedW.type !== 'clock' && (
                    <PropGroup title={t('editor.groupDataBinding')}>
                      <PropLabel label="node_id">
                        <select
                          className={selectCls}
                          value={selectedW.node_id ?? ''}
                          onChange={(e) => updateSelected({ node_id: e.target.value || undefined })}
                        >
                          <option value="">{t('editor.nodeIdDefault')}</option>
                          {nodes.map((n) => (
                            <option key={n.id} value={n.id}>
                              {n.name} ({n.id})
                            </option>
                          ))}
                        </select>
                      </PropLabel>
                      <PropLabel label="chart_id">
                        <input
                          className={`${inputCls} font-mono`}
                          value={selectedW.chart_id ?? ''}
                          onChange={(e) => updateSelected({ chart_id: e.target.value })}
                        />
                      </PropLabel>
                      {(selectedW.chart_id ?? '').trim() !== '' && (
                        <>
                          <label className="flex items-start gap-2 text-xs text-slate-300 cursor-pointer">
                            <input
                              type="checkbox"
                              className="mt-0.5 accent-sky-500"
                              checked={!!selectedW.composite_dims_expr}
                              onChange={(e) => {
                                const on = e.target.checked
                                if (on) {
                                  setDimsDraft('')
                                  updateSelected({
                                    composite_dims_expr: true,
                                    dimensions: [],
                                    value_expr: selectedW.value_expr || dimInfos[0]?.name || 'user',
                                  })
                                } else {
                                  const fallback = dimInfos[0]?.name ? [dimInfos[0].name] : ['user']
                                  setDimsDraft(fallback.join(', '))
                                  updateSelected({
                                    composite_dims_expr: false,
                                    value_expr: undefined,
                                    dimensions: fallback,
                                  })
                                }
                              }}
                            />
                            <span>
                              <span className="block font-medium">{t('editor.compositeDimsExpr')}</span>
                              <span className="block text-[10px] text-slate-500 leading-snug mt-0.5">
                                {t('editor.compositeDimsExprHint')}
                              </span>
                            </span>
                          </label>

                          {!selectedW.composite_dims_expr ? (
                            <>
                              <PropLabel label={t('editor.dimensionsHint')}>
                                <input
                                  className={`${inputCls} font-mono`}
                                  value={dimsDraft}
                                  onChange={(e) => {
                                    const v = e.target.value
                                    setDimsDraft(v)
                                    const arr = parseDimsComma(v)
                                    updateSelected({
                                      dimensions: widgetAllowsMultiDims(selectedW.type) ? arr : arr.slice(0, 1),
                                    })
                                  }}
                                />
                              </PropLabel>
                              {dimInfos.length > 0 && (
                                <div className="space-y-1">
                                  <div className="text-[10px] text-slate-500">{t('editor.dimQuick')}</div>
                                  <div className="flex flex-wrap gap-1">
                                    {dimInfos.map((d) => {
                                      const cur = selectedW.dimensions ?? []
                                      const isOn = cur.includes(d.name) || cur.includes(d.id)
                                      return (
                                        <button
                                          key={d.id}
                                          type="button"
                                          onClick={() => {
                                            let nextDims: string[]
                                            if (widgetAllowsMultiDims(selectedW.type)) {
                                              nextDims = isOn
                                                ? cur.filter((x) => x !== d.name && x !== d.id)
                                                : [...cur, d.name]
                                              if (nextDims.length === 0) nextDims = [d.name]
                                            } else {
                                              nextDims = [d.name]
                                            }
                                            setDimsDraft(nextDims.join(', '))
                                            updateSelected({ dimensions: nextDims })
                                          }}
                                          className={`px-1.5 py-0.5 rounded text-[10px] font-mono border transition-colors ${
                                            isOn
                                              ? 'bg-sky-500/25 text-sky-200 border-sky-400/60'
                                              : 'bg-slate-900 text-slate-400 border-slate-700 hover:text-slate-200'
                                          }`}
                                          title={d.id !== d.name ? `id: ${d.id}` : d.name}
                                        >
                                          {d.name}
                                        </button>
                                      )
                                    })}
                                  </div>
                                </div>
                              )}
                            </>
                          ) : (
                            <PropLabel label={t('editor.valueExprLabel')}>
                              <textarea
                                rows={widgetAllowsMultiExpr(selectedW.type) ? 4 : 2}
                                className={`${textareaCls} font-mono leading-snug`}
                                placeholder={t('editor.valueExprPlaceholder')}
                                value={selectedW.value_expr ?? ''}
                                onChange={(e) =>
                                  updateSelected({ value_expr: e.target.value || undefined })
                                }
                              />
                              {dimInfos.length > 0 && (
                                <div className="flex flex-wrap gap-1 mt-1.5">
                                  {dimInfos.map((d) => (
                                    <button
                                      key={d.id}
                                      type="button"
                                      onClick={() =>
                                        updateSelected({
                                          value_expr: `${selectedW.value_expr ?? ''}${selectedW.value_expr ? ' + ' : ''}${d.name}`,
                                        })
                                      }
                                      className="px-1.5 py-0.5 rounded text-[10px] font-mono bg-slate-900 text-slate-400 border border-slate-800 hover:text-sky-300"
                                    >
                                      +{d.name}
                                    </button>
                                  ))}
                                </div>
                              )}
                            </PropLabel>
                          )}

                          <label className="flex items-center gap-2 text-[11px] text-slate-400 cursor-pointer">
                            <input
                              type="checkbox"
                              className="accent-sky-500"
                              checked={!!selectedW.abs_values}
                              onChange={(e) => updateSelected({ abs_values: e.target.checked || undefined })}
                            />
                            {t('editor.absValues')}
                          </label>
                        </>
                      )}
                    </PropGroup>
                  )}

                  {/* Geometry & Widget-specific options */}
                  <PropGroup title={t('editor.groupLayout')}>
                    <PropLabel label={t('editor.xywh')}>
                      <div className="grid grid-cols-4 gap-1.5">
                        {(['x', 'y', 'w', 'h'] as const).map((k) => (
                          <div key={k} className="flex flex-col gap-0.5">
                            <span className="text-[10px] font-medium uppercase tracking-wider text-slate-500 pl-0.5">
                              {k}
                            </span>
                            <input
                              type="number"
                              className="w-full h-7 bg-slate-900 border border-slate-700/80 rounded-md px-1.5 text-xs font-telemetry text-slate-100 focus:outline-none focus:border-sky-500"
                              value={Math.round(selectedW[k])}
                              onChange={(e) => {
                                const v = parseFloat(e.target.value)
                                updateSelected({ [k]: Number.isFinite(v) ? v : 0 } as Partial<Widget>)
                              }}
                            />
                          </div>
                        ))}
                      </div>
                    </PropLabel>

                    {selectedW.type === 'gauge' && (
                      <PropLabel label={t('editor.gaugeArc')}>
                        <select
                          className={selectCls}
                          value={selectedW.gauge_arc_degrees ?? 270}
                          onChange={(e) =>
                            updateSelected({ gauge_arc_degrees: parseInt(e.target.value, 10) })
                          }
                        >
                          <option value={180}>180° (Semi)</option>
                          <option value={270}>270° (Classic)</option>
                          <option value={360}>360° (Ring)</option>
                        </select>
                      </PropLabel>
                    )}

                    {selectedW.type === 'progress' && (
                      <label className="flex items-center gap-2 text-[11px] text-slate-400 cursor-pointer">
                        <input
                          type="checkbox"
                          className="accent-sky-500"
                          checked={!!selectedW.vertical}
                          onChange={(e) => updateSelected({ vertical: e.target.checked || undefined })}
                        />
                        {t('editor.vertical')}
                      </label>
                    )}

                    {selectedW.type === 'line' && (
                      <>
                        <div className="grid grid-cols-2 gap-1.5">
                          <PropLabel label={t('editor.linePoints')}>
                            <input
                              type="number"
                              min={10}
                              max={512}
                              className={inputCls}
                              value={selectedW.line_points ?? 90}
                              onChange={(e) =>
                                updateSelected({
                                  line_points: Math.min(512, Math.max(10, parseInt(e.target.value, 10) || 90)),
                                })
                              }
                            />
                          </PropLabel>
                          <PropLabel label={t('editor.timeWindow')}>
                            <input
                              type="number"
                              min={15}
                              max={86400}
                              className={inputCls}
                              value={selectedW.time_window_secs ?? 180}
                              onChange={(e) =>
                                updateSelected({
                                  time_window_secs: Math.max(15, parseInt(e.target.value, 10) || 180),
                                })
                              }
                            />
                          </PropLabel>
                        </div>
                        <div className="grid grid-cols-2 gap-1.5 pt-0.5">
                          <label className="flex items-center gap-1.5 text-[11px] text-slate-400 cursor-pointer">
                            <input
                              type="checkbox"
                              className="accent-sky-500"
                              checked={!!selectedW.show_y_axis}
                              onChange={(e) => updateSelected({ show_y_axis: e.target.checked || undefined })}
                            />
                            {t('editor.showYAxis')}
                          </label>
                          <label className="flex items-center gap-1.5 text-[11px] text-slate-400 cursor-pointer">
                            <input
                              type="checkbox"
                              className="accent-sky-500"
                              checked={selectedW.show_legend !== false}
                              onChange={(e) => updateSelected({ show_legend: e.target.checked })}
                            />
                            {t('editor.showLegend')}
                          </label>
                          <label className="flex items-center gap-1.5 text-[11px] text-slate-400 cursor-pointer">
                            <input
                              type="checkbox"
                              className="accent-sky-500"
                              checked={selectedW.show_grid !== false}
                              onChange={(e) => updateSelected({ show_grid: e.target.checked })}
                            />
                            {t('editor.showGrid')}
                          </label>
                          <label className="flex items-center gap-1.5 text-[11px] text-slate-400 cursor-pointer">
                            <input
                              type="checkbox"
                              className="accent-sky-500"
                              checked={selectedW.smooth !== false}
                              onChange={(e) => updateSelected({ smooth: e.target.checked })}
                            />
                            {t('editor.smoothCurve')}
                          </label>
                        </div>
                      </>
                    )}
                  </PropGroup>

                  {/* Appearance & Range */}
                  <PropGroup title={t('editor.groupAppearance')}>
                    <div className="grid grid-cols-2 gap-1.5">
                      <PropLabel label={t('editor.label')}>
                        <input
                          className={inputCls}
                          value={selectedW.label ?? ''}
                          onChange={(e) => updateSelected({ label: e.target.value })}
                        />
                      </PropLabel>
                      <PropLabel label={t('editor.subtitle')}>
                        <input
                          className={inputCls}
                          value={selectedW.subtitle ?? ''}
                          onChange={(e) => updateSelected({ subtitle: e.target.value || undefined })}
                        />
                      </PropLabel>
                    </div>

                    <div className="grid grid-cols-2 gap-1.5">
                      <PropLabel label={t('editor.cardStyle')}>
                        <select
                          className={selectCls}
                          value={selectedW.card_style ?? 'glass'}
                          onChange={(e) => updateSelected({ card_style: e.target.value as CardStyle })}
                        >
                          <option value="glass">Glass</option>
                          <option value="solid">Solid</option>
                          <option value="minimal">Minimal</option>
                          <option value="transparent">Transparent</option>
                        </select>
                      </PropLabel>
                      <PropLabel label={t('editor.fontSize')}>
                        <input
                          type="number"
                          className={inputCls}
                          placeholder="auto"
                          value={selectedW.font_size ?? ''}
                          onChange={(e) => {
                            const v = parseFloat(e.target.value)
                            updateSelected({ font_size: e.target.value !== '' && Number.isFinite(v) ? v : undefined })
                          }}
                        />
                      </PropLabel>
                    </div>

                    <PropLabel label={t('editor.colorLabel')}>
                      <div className="flex items-center gap-1.5">
                        <input
                          className={`${inputCls} font-mono`}
                          value={selectedW.color ?? ''}
                          placeholder="#38bdf8"
                          onChange={(e) => updateSelected({ color: e.target.value || undefined })}
                        />
                        <div className="flex items-center gap-1 shrink-0">
                          {COLOR_SWATCHES.slice(0, 6).map((sw) => (
                            <button
                              key={sw}
                              type="button"
                              onClick={() => updateSelected({ color: sw })}
                              className="w-4 h-4 rounded-full border border-white/25 hover:scale-110 transition-transform"
                              style={{ backgroundColor: sw }}
                              title={sw}
                            />
                          ))}
                        </div>
                      </div>
                    </PropLabel>

                    <div className="flex items-center gap-4 pt-0.5">
                      <label className="flex items-center gap-1.5 text-[11px] text-slate-400 cursor-pointer">
                        <input
                          type="checkbox"
                          className="accent-sky-500"
                          checked={!!selectedW.show_border}
                          onChange={(e) => updateSelected({ show_border: e.target.checked })}
                        />
                        {t('editor.showBorder')}
                      </label>
                      <label className="flex items-center gap-1.5 text-[11px] text-slate-400 cursor-pointer">
                        <input
                          type="checkbox"
                          className="accent-sky-500"
                          checked={!!selectedW.hide_label}
                          onChange={(e) => updateSelected({ hide_label: e.target.checked || undefined })}
                        />
                        {t('editor.hideLabelBanner')}
                      </label>
                    </div>
                  </PropGroup>

                  {/* Units, Min/Max, Thresholds */}
                  {selectedW.type !== 'clock' && (
                    <PropGroup title={t('editor.groupThresholds')} defaultOpen={false}>
                      <div className="grid grid-cols-2 gap-1.5">
                        <PropLabel label={t('editor.unit')}>
                          <select
                            className={selectCls}
                            value={selectedW.unit ?? ''}
                            onChange={(e) => updateSelected({ unit: e.target.value })}
                          >
                            {UNIT_OPTIONS.map((o) => (
                              <option key={o.value} value={o.value}>
                                {o.label}
                              </option>
                            ))}
                          </select>
                        </PropLabel>
                        <PropLabel label={t('editor.decimals')}>
                          <input
                            type="number"
                            min={0}
                            max={4}
                            className={inputCls}
                            placeholder="auto"
                            value={selectedW.decimals ?? ''}
                            onChange={(e) => {
                              const v = parseInt(e.target.value, 10)
                              updateSelected({
                                decimals: e.target.value !== '' && Number.isFinite(v) ? v : undefined,
                              })
                            }}
                          />
                        </PropLabel>
                      </div>
                      <div className="grid grid-cols-2 gap-1.5">
                        <PropLabel label={t('editor.minVal')}>
                          <input
                            type="number"
                            className={inputCls}
                            placeholder="auto"
                            value={selectedW.min ?? ''}
                            onChange={(e) => {
                              const v = parseFloat(e.target.value)
                              updateSelected({
                                min: e.target.value !== '' && Number.isFinite(v) ? v : undefined,
                              })
                            }}
                          />
                        </PropLabel>
                        <PropLabel label={t('editor.maxVal')}>
                          <input
                            type="number"
                            className={inputCls}
                            placeholder="auto"
                            value={selectedW.max ?? ''}
                            onChange={(e) => {
                              const v = parseFloat(e.target.value)
                              updateSelected({
                                max: e.target.value !== '' && Number.isFinite(v) ? v : undefined,
                              })
                            }}
                          />
                        </PropLabel>
                      </div>
                      <div className="grid grid-cols-2 gap-1.5">
                        <PropLabel label={t('editor.warnThreshold')}>
                          <input
                            type="number"
                            className={inputCls}
                            value={selectedW.warn_threshold ?? ''}
                            onChange={(e) => {
                              const v = parseFloat(e.target.value)
                              updateSelected({
                                warn_threshold: e.target.value !== '' && Number.isFinite(v) ? v : undefined,
                              })
                            }}
                          />
                        </PropLabel>
                        <PropLabel label={t('editor.criticalThreshold')}>
                          <input
                            type="number"
                            className={inputCls}
                            value={selectedW.critical_threshold ?? ''}
                            onChange={(e) => {
                              const v = parseFloat(e.target.value)
                              updateSelected({
                                critical_threshold: e.target.value !== '' && Number.isFinite(v) ? v : undefined,
                              })
                            }}
                          />
                        </PropLabel>
                      </div>
                    </PropGroup>
                  )}

                  {/* Actions */}
                  <div className="grid grid-cols-2 gap-2 pt-1">
                    <button
                      type="button"
                      onClick={() => {
                        if (!sel) return
                        const next = structuredClone(layout)
                        const copy = structuredClone(next.scenes[sel.si].widgets[sel.wi])
                        copy.id = newWidgetId()
                        copy.x += 16
                        copy.y += 16
                        next.scenes[sel.si].widgets.push(copy)
                        setLayout(next, true)
                        setSel({ si: sel.si, wi: next.scenes[sel.si].widgets.length - 1 })
                      }}
                      className="py-1.5 rounded-lg bg-slate-900 hover:bg-slate-800 text-xs text-slate-300 border border-slate-700 flex items-center justify-center gap-1"
                    >
                      <IconCopy size={13} />
                      {t('editor.duplicateWidget')}
                    </button>
                    <button
                      type="button"
                      onClick={() => {
                        if (!sel) return
                        const next = structuredClone(layout)
                        next.scenes[sel.si].widgets.splice(sel.wi, 1)
                        setLayout(next, true)
                        setSel(null)
                      }}
                      className="py-1.5 rounded-lg bg-rose-950/60 hover:bg-rose-900/70 text-xs text-rose-300 border border-rose-800/60 flex items-center justify-center gap-1"
                    >
                      <IconTrash size={13} />
                      {t('editor.deleteWidget')}
                    </button>
                  </div>
                </>
              )}
            </div>
          </aside>
        </div>
      </div>
    </DndContext>
  )
}
