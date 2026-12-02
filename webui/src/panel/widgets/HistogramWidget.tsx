import type { Widget, WidgetLiveData } from '../../types'
import type { PanelTheme } from '../themes'
import { WidgetCard } from './WidgetCard'

export function HistogramWidget({
  widget,
  data,
  theme,
}: {
  widget: Widget
  data?: WidgetLiveData
  theme: PanelTheme
}) {
  const baseColor = widget.color?.trim() || theme.accent
  const bars = data?.ok ? data.bars ?? [] : []

  if (!data?.ok || bars.length === 0) {
    return (
      <WidgetCard widget={widget} theme={theme} accentColor={baseColor} showHeader={true}>
        <div className="w-full h-full flex items-center justify-center text-xs" style={{ color: theme.textMuted }}>
          {data?.error || 'Waiting for telemetry…'}
        </div>
      </WidgetCard>
    )
  }

  const maxV =
    widget.max !== undefined && widget.max > 0
      ? widget.max
      : Math.max(1e-6, ...bars.map((b) => Math.abs(b.value))) * 1.08

  return (
    <WidgetCard widget={widget} theme={theme} accentColor={baseColor} showHeader={true}>
      <div className="w-full h-full relative flex items-end justify-around gap-2.5 px-3.5 pt-3 pb-2.5">
        {/* Subtle dashed horizontal reference lines */}
        <div
          className="absolute left-3.5 right-3.5 pointer-events-none"
          style={{ top: '34%', borderTop: `1px dashed ${theme.gridLine}` }}
        />
        <div
          className="absolute left-3.5 right-3.5 pointer-events-none"
          style={{ top: '62%', borderTop: `1px dashed ${theme.gridLine}` }}
        />

        {bars.map((b, i) => {
          const pct = b.value !== 0 ? Math.max(5, Math.min(100, (Math.abs(b.value) / maxV) * 100)) : 0
          const isCrit =
            widget.critical_threshold !== undefined &&
            widget.critical_threshold !== 0 &&
            b.value >= widget.critical_threshold
          const isWarn =
            !isCrit &&
            widget.warn_threshold !== undefined &&
            widget.warn_threshold !== 0 &&
            b.value >= widget.warn_threshold
          const col = isCrit
            ? theme.critical
            : isWarn
              ? theme.warn
              : theme.palette[i % theme.palette.length]

          return (
            <div key={`${b.name}-${i}`} className="flex-1 h-full flex flex-col items-center justify-end min-w-0 gap-1.5 z-10">
              <span
                className="font-telemetry text-[11px] font-bold truncate max-w-full leading-none"
                style={{ color: isCrit || isWarn ? col : theme.textPrimary }}
              >
                {b.formatted}
              </span>
              <div
                className="w-full flex-1 flex items-end justify-center rounded-md overflow-hidden"
                style={{ backgroundColor: `${theme.trackBg}40` }}
              >
                <div
                  className="w-full rounded-t-md relative"
                  style={{
                    height: `${pct}%`,
                    background: `linear-gradient(180deg, ${col}ee 0%, ${col}44 100%)`,
                    borderTop: `2px solid ${col}`,
                    boxShadow: `0 0 14px -2px ${col}55`,
                  }}
                />
              </div>
              <span
                className="text-[10.5px] font-medium truncate max-w-full leading-tight"
                style={{ color: theme.textSecondary }}
              >
                {b.name}
              </span>
            </div>
          )
        })}
      </div>
    </WidgetCard>
  )
}
