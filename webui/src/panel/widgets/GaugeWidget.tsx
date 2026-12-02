import { useId } from 'react'
import type { Widget, WidgetLiveData } from '../../types'
import { resolveThresholdColor, type PanelTheme } from '../themes'
import { WidgetCard } from './WidgetCard'

function polarToXY(cx: number, cy: number, r: number, angleDeg: number) {
  const rad = (angleDeg * Math.PI) / 180
  return { x: cx + r * Math.cos(rad), y: cy + r * Math.sin(rad) }
}

function describeArc(cx: number, cy: number, r: number, startDeg: number, endDeg: number): string {
  const sweep = endDeg - startDeg
  if (sweep <= 0.1) return ''
  // Full 360 circle must be split into two 180 arcs in SVG
  if (sweep >= 359.5) {
    const p1 = polarToXY(cx, cy, r, startDeg)
    const p2 = polarToXY(cx, cy, r, startDeg + 180)
    return `M ${p1.x.toFixed(2)} ${p1.y.toFixed(2)} A ${r} ${r} 0 1 1 ${p2.x.toFixed(2)} ${p2.y.toFixed(2)} A ${r} ${r} 0 1 1 ${p1.x.toFixed(2)} ${p1.y.toFixed(2)}`
  }
  const start = polarToXY(cx, cy, r, startDeg)
  const end = polarToXY(cx, cy, r, endDeg)
  const largeArc = sweep > 180 ? 1 : 0
  return `M ${start.x.toFixed(2)} ${start.y.toFixed(2)} A ${r} ${r} 0 ${largeArc} 1 ${end.x.toFixed(2)} ${end.y.toFixed(2)}`
}

export function GaugeWidget({
  widget,
  data,
  theme,
}: {
  widget: Widget
  data?: WidgetLiveData
  theme: PanelTheme
}) {
  const uid = useId().replace(/:/g, '')
  const baseColor = widget.color?.trim() || theme.accent
  const rawVal = data?.ok ? data.value : undefined
  const minV = widget.min ?? 0
  const maxV = widget.max ?? 100
  const span = maxV - minV > 0 ? maxV - minV : 100
  const ratio = rawVal !== undefined && Number.isFinite(rawVal) ? Math.max(0, Math.min(1, (rawVal - minV) / span)) : 0

  const { color, level } = resolveThresholdColor(
    rawVal,
    baseColor,
    widget.warn_threshold,
    widget.critical_threshold,
    theme,
  )

  const arcDeg = widget.gauge_arc_degrees === 180 ? 180 : widget.gauge_arc_degrees === 360 ? 360 : 270

  // SVG coordinate system: 0° = 3 o'clock, clockwise
  const cx = 100
  let cy = 98
  let startDeg = 135
  let vbH = 202
  if (arcDeg === 180) {
    startDeg = 180
    cy = 128
    vbH = 156
  } else if (arcDeg === 360) {
    startDeg = -90
    cy = 100
    vbH = 200
  }

  const endDeg = startDeg + arcDeg
  const fillEndDeg = startDeg + arcDeg * ratio
  const r = 74
  const strokeW = 13

  const trackPath = describeArc(cx, cy, r, startDeg, endDeg)
  const fillPath = ratio > 0.004 ? describeArc(cx, cy, r, startDeg, fillEndDeg) : ''
  const tipPos = ratio > 0.004 ? polarToXY(cx, cy, r, fillEndDeg) : null

  // Precision outer tick marks
  const tickCount = arcDeg === 180 ? 11 : arcDeg === 270 ? 15 : 20
  const ticks = Array.from({ length: tickCount }, (_, i) => {
    const frac = arcDeg === 360 ? i / tickCount : i / (tickCount - 1)
    const ang = startDeg + frac * arcDeg
    const active = frac <= ratio + 0.001 && rawVal !== undefined
    const p1 = polarToXY(cx, cy, r + 11, ang)
    const p2 = polarToXY(cx, cy, r + (i % 5 === 0 ? 16 : 14), ang)
    return { p1, p2, active, major: i % 5 === 0 }
  })

  const displayText = data?.ok ? data.formatted : '—'
  const textLen = displayText.length
  const valFontSize = textLen > 9 ? 20 : textLen > 6 ? 24 : 30

  return (
    <WidgetCard widget={widget} theme={theme} accentColor={color} alertLevel={level} showHeader={true}>
      <div className="w-full h-full flex items-center justify-center p-1.5">
        <svg
          className="w-full h-full max-w-full max-h-full overflow-visible"
          viewBox={`0 0 200 ${vbH}`}
          preserveAspectRatio="xMidYMid meet"
        >
          <defs>
            <linearGradient id={`g-${uid}`} x1="0%" y1="100%" x2="100%" y2="0%">
              <stop offset="0%" stopColor={color} stopOpacity="0.65" />
              <stop offset="100%" stopColor={color} stopOpacity="1" />
            </linearGradient>
            <filter id={`glow-${uid}`} x="-25%" y="-25%" width="150%" height="150%">
              <feGaussianBlur stdDeviation="4" result="blur" />
              <feMerge>
                <feMergeNode in="blur" />
                <feMergeNode in="SourceGraphic" />
              </feMerge>
            </filter>
          </defs>

          {/* Subtle concentric inner instrument hairline matching exact arc sweep */}
          <path
            d={describeArc(cx, cy, r - strokeW * 0.95, startDeg, endDeg)}
            fill="none"
            stroke={theme.gridLine}
            strokeWidth="0.9"
            strokeDasharray="2 4"
            opacity="0.75"
          />

          {/* Outer scale ticks */}
          {ticks.map((tk, i) => (
            <line
              key={i}
              x1={tk.p1.x}
              y1={tk.p1.y}
              x2={tk.p2.x}
              y2={tk.p2.y}
              stroke={tk.active ? color : theme.gridLine}
              strokeWidth={tk.major ? 1.8 : 1.1}
              strokeOpacity={tk.active ? 0.85 : 0.7}
              strokeLinecap="round"
            />
          ))}

          {/* Track arc */}
          <path
            d={trackPath}
            fill="none"
            stroke={theme.trackBg}
            strokeWidth={strokeW}
            strokeLinecap="round"
          />

          {/* Active arc with luminous glow */}
          {fillPath && (
            <path
              d={fillPath}
              fill="none"
              stroke={`url(#g-${uid})`}
              strokeWidth={strokeW}
              strokeLinecap="round"
              filter={`url(#glow-${uid})`}
            />
          )}

          {/* Crisp bright tip indicator */}
          {tipPos && arcDeg !== 360 && (
            <circle cx={tipPos.x} cy={tipPos.y} r={3.5} fill="#ffffff" fillOpacity="0.92" />
          )}

          {/* Center telemetry value */}
          <text
            x={cx}
            y={arcDeg === 180 ? cy - 16 : cy + 4}
            textAnchor="middle"
            dominantBaseline="middle"
            fill={level === 'normal' ? theme.textPrimary : color}
            fontSize={valFontSize}
            fontWeight="700"
            className="font-telemetry"
          >
            {displayText}
          </text>

          {/* Optional subtitle or min/max range */}
          {widget.subtitle && (
            <text
              x={cx}
              y={arcDeg === 180 ? cy + 8 : cy + 29}
              textAnchor="middle"
              fill={theme.textMuted}
              fontSize="11.5"
              fontWeight="500"
            >
              {widget.subtitle}
            </text>
          )}

          {/* Range min/max labels for 180° / 270° */}
          {arcDeg !== 360 && (
            <>
              <text
                x={arcDeg === 180 ? cx - r : cx - r * 0.44}
                y={arcDeg === 180 ? cy + 20 : cy + r * 1.06}
                textAnchor="middle"
                fill={theme.textMuted}
                fontSize="10.5"
                className="font-telemetry"
              >
                {minV}
              </text>
              <text
                x={arcDeg === 180 ? cx + r : cx + r * 0.44}
                y={arcDeg === 180 ? cy + 20 : cy + r * 1.06}
                textAnchor="middle"
                fill={theme.textMuted}
                fontSize="10.5"
                className="font-telemetry"
              >
                {maxV}
              </text>
            </>
          )}
        </svg>
      </div>
    </WidgetCard>
  )
}
