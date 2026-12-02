import { useId } from 'react'
import type { Widget, WidgetLiveData } from '../../types'
import type { PanelTheme } from '../themes'
import { WidgetCard } from './WidgetCard'

function niceCeil(raw: number): number {
  if (!Number.isFinite(raw) || raw <= 0) return 1
  const exp = Math.floor(Math.log10(raw))
  const mag = 10 ** exp
  const frac = raw / mag
  let nice = 1
  if (frac <= 1) nice = 1
  else if (frac <= 1.2) nice = 1.2
  else if (frac <= 1.5) nice = 1.5
  else if (frac <= 2) nice = 2
  else if (frac <= 2.5) nice = 2.5
  else if (frac <= 3) nice = 3
  else if (frac <= 4) nice = 4
  else if (frac <= 5) nice = 5
  else if (frac <= 6) nice = 6
  else if (frac <= 8) nice = 8
  else nice = 10
  return nice * mag
}

function niceBinaryCeil(raw: number): number {
  if (!Number.isFinite(raw) || raw <= 0) return 1024
  if (raw < 1024) return niceCeil(raw)
  const scale = raw >= 1024 * 1024 ? 1024 * 1024 : 1024
  return niceCeil(raw / scale) * scale
}

function formatAxisTick(v: number, unit?: string, chartUnits?: string): string {
  if (!Number.isFinite(v)) return ''
  if (Math.abs(v) < 1e-6) return '0'
  const u = (unit && unit !== 'auto' ? unit : chartUnits || '').toLowerCase()
  if (u.includes('percent') || u === '%') return `${Math.round(v)}%`
  if (u.includes('celsius') || u === '°c') return `${Math.round(v)}°`
  if (u === 'watts' || u === 'w') return `${Math.round(v)}W`
  if (u.includes('kilobits/s') || u === 'kbps') {
    if (v >= 1_000_000) return `${(v / 1_000_000).toFixed(1)}G`
    if (v >= 1_000) return `${Math.round(v / 1_000)}M`
    return `${Math.round(v)}K`
  }
  if (u.includes('kib/s') || u === 'kibps') {
    if (v >= 1024 * 1024) return `${(v / (1024 * 1024)).toFixed(1)}G`
    if (v >= 1024) return `${Math.round(v / 1024)}M`
    return `${Math.round(v)}K`
  }
  if (u === 'gib') {
    if (v >= 1024) return `${(v / 1024).toFixed(1)}T`
    return `${v >= 10 ? Math.round(v) : v.toFixed(1)}G`
  }
  if (u === 'mib') {
    if (v >= 1024) return `${(v / 1024).toFixed(1)}G`
    return `${Math.round(v)}M`
  }
  if (u === 'mibps' || u.includes('mib/s')) {
    if (v >= 1024) return `${(v / 1024).toFixed(1)}G`
    return `${v >= 10 ? Math.round(v) : v.toFixed(1)}M`
  }
  if (u === 'bytes') {
    if (v >= 1024 ** 3) return `${(v / 1024 ** 3).toFixed(1)}G`
    if (v >= 1024 ** 2) return `${Math.round(v / 1024 ** 2)}M`
    if (v >= 1024) return `${Math.round(v / 1024)}K`
    return `${Math.round(v)}B`
  }
  if (u === 'rpm') return `${Math.round(v)}`
  if (u === 'mhz') {
    if (v >= 1000) return `${(v / 1000).toFixed(1)}G`
    return `${Math.round(v)}M`
  }
  if (Math.abs(v) >= 10000) return `${(v / 1000).toFixed(0)}k`
  if (Math.abs(v) >= 100) return `${Math.round(v)}`
  return v.toFixed(1)
}

interface Pt {
  x: number
  y: number
}

function buildCurvePaths(
  pts: Array<number | null>,
  padL: number,
  padT: number,
  plotW: number,
  plotH: number,
  minV: number,
  maxV: number,
  smooth: boolean,
): { strokeD: string; areaD: string; lastPt: Pt | null } {
  const n = pts.length
  if (n < 2) return { strokeD: '', areaD: '', lastPt: null }
  const range = maxV - minV > 1e-9 ? maxV - minV : 1
  const bottomY = padT + plotH

  // Split into contiguous valid segments so null values create clean gaps
  const segments: Pt[][] = []
  let cur: Pt[] = []
  let lastPt: Pt | null = null

  for (let i = 0; i < n; i++) {
    const val = pts[i]
    if (val === null || !Number.isFinite(val)) {
      if (cur.length > 0) {
        segments.push(cur)
        cur = []
      }
      continue
    }
    const x = padL + (i / (n - 1)) * plotW
    const norm = Math.max(0, Math.min(1, (val - minV) / range))
    const y = padT + (1 - norm) * plotH
    const pt = { x, y }
    cur.push(pt)
    lastPt = pt
  }
  if (cur.length > 0) segments.push(cur)

  const strokeParts: string[] = []
  const areaParts: string[] = []

  for (const seg of segments) {
    if (seg.length < 2) continue
    let d = `M ${seg[0].x.toFixed(2)} ${seg[0].y.toFixed(2)}`
    if (smooth && seg.length >= 3) {
      for (let i = 0; i < seg.length - 1; i++) {
        const p0 = seg[Math.max(0, i - 1)]
        const p1 = seg[i]
        const p2 = seg[i + 1]
        const p3 = seg[Math.min(seg.length - 1, i + 2)]
        const cp1x = p1.x + (p2.x - p0.x) / 6
        const cp1y = Math.max(padT, Math.min(bottomY, p1.y + (p2.y - p0.y) / 6))
        const cp2x = p2.x - (p3.x - p1.x) / 6
        const cp2y = Math.max(padT, Math.min(bottomY, p2.y - (p3.y - p1.y) / 6))
        d += ` C ${cp1x.toFixed(2)} ${cp1y.toFixed(2)}, ${cp2x.toFixed(2)} ${cp2y.toFixed(2)}, ${p2.x.toFixed(2)} ${p2.y.toFixed(2)}`
      }
    } else {
      for (let i = 1; i < seg.length; i++) {
        d += ` L ${seg[i].x.toFixed(2)} ${seg[i].y.toFixed(2)}`
      }
    }
    strokeParts.push(d)
    const first = seg[0]
    const last = seg[seg.length - 1]
    areaParts.push(`${d} L ${last.x.toFixed(2)} ${bottomY.toFixed(2)} L ${first.x.toFixed(2)} ${bottomY.toFixed(2)} Z`)
  }

  return { strokeD: strokeParts.join(' '), areaD: areaParts.join(' '), lastPt }
}

export function LineWidget({
  widget,
  data,
  theme,
}: {
  widget: Widget
  data?: WidgetLiveData
  theme: PanelTheme
}) {
  const uid = useId().replace(/:/g, '')
  const series = data?.ok ? data.series ?? [] : []
  const primaryColor = widget.color?.trim() || theme.palette[0]
  const distinctPalette = [
    primaryColor,
    ...theme.palette.filter((c) => c.toLowerCase() !== primaryColor.toLowerCase()),
  ]
  const seriesColors = series.map((_, i) => distinctPalette[i % distinctPalette.length])

  // Header legend pills with live current values
  const headerRight =
    series.length > 0 ? (
      <div className="flex items-center gap-2.5 overflow-hidden">
        {series.slice(0, 4).map((s, i) => (
          <div key={s.name} className="flex items-center gap-1 text-[10.5px] whitespace-nowrap">
            <span
              className="w-2 h-2 rounded-full shrink-0"
              style={{ backgroundColor: seriesColors[i] }}
            />
            {widget.show_legend !== false && (
              <span style={{ color: theme.textMuted }}>{s.name}</span>
            )}
            <span className="font-telemetry font-semibold" style={{ color: theme.textPrimary }}>
              {s.formatted}
            </span>
          </div>
        ))}
      </div>
    ) : null

  if (!data?.ok || series.length === 0) {
    return (
      <WidgetCard widget={widget} theme={theme} accentColor={primaryColor} showHeader={true}>
        <div className="w-full h-full flex items-center justify-center text-xs" style={{ color: theme.textMuted }}>
          {data?.error || 'Waiting for telemetry…'}
        </div>
      </WidgetCard>
    )
  }

  // Compute global min/max across all series
  let autoMin = Infinity
  let autoMax = -Infinity
  for (const s of series) {
    for (const p of s.points) {
      if (p !== null && Number.isFinite(p)) {
        if (p < autoMin) autoMin = p
        if (p > autoMax) autoMax = p
      }
    }
  }
  if (!Number.isFinite(autoMin)) {
    autoMin = 0
    autoMax = 1
  }
  const minV = widget.min !== undefined ? widget.min : Math.min(0, autoMin)
  const effUnit = (widget.unit && widget.unit !== 'auto' ? widget.unit : data.chart_units || '').toLowerCase()
  const isBinary = effUnit.includes('kib') || effUnit.includes('mib') || effUnit.includes('gib') || effUnit === 'bytes'
  let maxV: number
  if (widget.max !== undefined) {
    maxV = widget.max
  } else if (autoMax <= 0) {
    maxV = 0
  } else {
    const padded = autoMax * 1.08
    maxV = isBinary ? niceBinaryCeil(padded) : niceCeil(padded)
  }
  if (maxV <= minV) maxV = minV + 1

  // Use widget's real pixel dimensions for crisp non-distorted SVG rendering!
  const headerH = widget.hide_label ? 0 : 28
  const vbW = Math.max(120, Math.round(widget.w - 4))
  const vbH = Math.max(56, Math.round(widget.h - headerH - 4))
  const showY = !!widget.show_y_axis
  const showGrid = widget.show_grid !== false
  const smooth = widget.smooth !== false

  const padL = showY ? 42 : 8
  const padR = 10
  const padT = 10
  const padB = 10
  const plotW = Math.max(20, vbW - padL - padR)
  const plotH = Math.max(20, vbH - padT - padB)

  const gridFracs = [0, 0.5, 1]

  return (
    <WidgetCard
      widget={widget}
      theme={theme}
      accentColor={primaryColor}
      headerRight={headerRight}
      showHeader={true}
    >
      <div className="w-full h-full p-0.5">
        <svg className="w-full h-full block" viewBox={`0 0 ${vbW} ${vbH}`} preserveAspectRatio="none">
          <defs>
            {seriesColors.map((col, i) => (
              <linearGradient key={i} id={`area-${uid}-${i}`} x1="0" y1="0" x2="0" y2="1">
                <stop offset="0%" stopColor={col} stopOpacity={series.length > 1 ? 0.28 : 0.36} />
                <stop offset="100%" stopColor={col} stopOpacity="0.01" />
              </linearGradient>
            ))}
          </defs>

          {/* Horizontal reference gridlines + Y-axis labels */}
          {gridFracs.map((f, idx) => {
            const y = padT + f * plotH
            const val = maxV - f * (maxV - minV)
            return (
              <g key={idx}>
                {showGrid && (
                  <line
                    x1={padL}
                    y1={y}
                    x2={vbW - padR}
                    y2={y}
                    stroke={theme.gridLine}
                    strokeWidth="1"
                    strokeDasharray={idx === 2 ? undefined : '3 4'}
                  />
                )}
                {showY && (
                  <text
                    x={padL - 5}
                    y={y + 3}
                    textAnchor="end"
                    fill={theme.textMuted}
                    fontSize="9.5"
                    className="font-telemetry"
                  >
                    {formatAxisTick(val, widget.unit, data.chart_units)}
                  </text>
                )}
              </g>
            )
          })}

          {/* Area fills + crisp stroke curves */}
          {series.map((s, i) => {
            const { strokeD, areaD, lastPt } = buildCurvePaths(
              s.points,
              padL,
              padT,
              plotW,
              plotH,
              minV,
              maxV,
              smooth,
            )
            const col = seriesColors[i]
            return (
              <g key={s.name}>
                {areaD && <path d={areaD} fill={`url(#area-${uid}-${i})`} />}
                {strokeD && (
                  <path
                    d={strokeD}
                    fill="none"
                    stroke={col}
                    strokeWidth="2"
                    strokeLinejoin="round"
                    strokeLinecap="round"
                  />
                )}
                {lastPt && (
                  <>
                    <circle cx={lastPt.x} cy={lastPt.y} r="4.5" fill={col} fillOpacity="0.28" />
                    <circle cx={lastPt.x} cy={lastPt.y} r="2.2" fill={col} stroke="#ffffff" strokeWidth="0.8" />
                  </>
                )}
              </g>
            )
          })}
        </svg>
      </div>
    </WidgetCard>
  )
}
