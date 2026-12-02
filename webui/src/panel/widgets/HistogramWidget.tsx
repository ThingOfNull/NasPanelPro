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
      : Math.max(1e-6, ...bars.map((b) => Math.abs(b.value)))

  return (
    <WidgetCard widget={widget} theme={theme} accentColor={baseColor} showHeader={true}>
      <div className="w-full h-full flex items-end justify-around gap-2 px-3 pt-4 pb-2">
        {bars.map((b, i) => {
          const pct = Math.max(4, Math.min(100, (Math.abs(b.value) / maxV) * 100))
          const col =
            widget.critical_threshold && b.value >= widget.critical_threshold
              ? theme.critical
              : widget.warn_threshold && b.value >= widget.warn_threshold
                ? theme.warn
                : theme.palette[i % theme.palette.length]

          return (
            <div key={`${b.name}-${i}`} className="flex-1 h-full flex flex-col items-center justify-end min-w-0 gap-1">
              <span
                className="font-telemetry text-[10px] font-semibold truncate max-w-full leading-none"
                style={{ color: theme.textPrimary }}
              >
                {b.formatted}
              </span>
              <div
                className="w-full flex-1 flex items-end justify-center rounded-md overflow-hidden"
                style={{ backgroundColor: `${theme.trackBg}55` }}
              >
                <div
                  className="w-full rounded-t-md"
                  style={{
                    height: `${pct}%`,
                    background: `linear-gradient(180deg, ${col} 0%, ${col}66 100%)`,
                    boxShadow: `0 0 12px ${col}44`,
                  }}
                />
              </div>
              <span
                className="text-[10px] font-medium truncate max-w-full leading-tight"
                style={{ color: theme.textMuted }}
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
