import type { Widget, WidgetLiveData } from '../../types'
import { resolveThresholdColor, type PanelTheme } from '../themes'
import { WidgetCard } from './WidgetCard'

export function ProgressWidget({
  widget,
  data,
  theme,
}: {
  widget: Widget
  data?: WidgetLiveData
  theme: PanelTheme
}) {
  const baseColor = widget.color?.trim() || theme.accent
  const rawVal = data?.ok ? data.value : undefined
  const minV = widget.min ?? 0
  const maxV = widget.max ?? 100
  const span = maxV - minV > 0 ? maxV - minV : 100
  const ratio = rawVal !== undefined && Number.isFinite(rawVal) ? Math.max(0, Math.min(1, (rawVal - minV) / span)) : 0
  const pct = Math.round(ratio * 100)

  const { color, level } = resolveThresholdColor(
    rawVal,
    baseColor,
    widget.warn_threshold,
    widget.critical_threshold,
    theme,
  )

  const formatted = data?.ok ? data.formatted : '—'

  if (widget.vertical) {
    return (
      <WidgetCard widget={widget} theme={theme} accentColor={color} alertLevel={level} showHeader={!widget.hide_label}>
        <div className="w-full h-full flex flex-col items-center justify-between py-2.5 px-2 gap-1.5">
          <span
            className="font-telemetry text-xs font-bold truncate max-w-full"
            style={{ color: level === 'normal' ? theme.textPrimary : color }}
          >
            {formatted}
          </span>
          <div
            className="flex-1 w-6 rounded-full overflow-hidden flex flex-col justify-end p-0.5"
            style={{ backgroundColor: theme.trackBg }}
          >
            <div
              className="w-full rounded-full"
              style={{
                height: `${ratio > 0 ? Math.max(4, pct) : 0}%`,
                background: `linear-gradient(0deg, ${color}99 0%, ${color} 100%)`,
                boxShadow: ratio > 0 ? `0 0 12px ${color}88` : 'none',
              }}
            />
          </div>
          <span className="font-telemetry text-[10px]" style={{ color: theme.textMuted }}>
            {pct}%
          </span>
        </div>
      </WidgetCard>
    )
  }

  const compact = widget.h <= 56
  return (
    <WidgetCard widget={widget} theme={theme} accentColor={color} alertLevel={level} showHeader={false}>
      <div className={`w-full h-full flex flex-col justify-center px-3.5 ${compact ? 'py-1.5 gap-1.5' : 'py-2 gap-2'}`}>
        <div className="flex items-baseline justify-between gap-2">
          <div className="flex items-center gap-1.5 min-w-0">
            <span
              className="w-1.5 h-1.5 rounded-full shrink-0"
              style={{ backgroundColor: color, boxShadow: `0 0 8px ${color}` }}
            />
            {!widget.hide_label && (
              <span className="text-[11.5px] font-semibold truncate" style={{ color: theme.textSecondary }}>
                {widget.label || widget.chart_id}
              </span>
            )}
            {widget.subtitle && (
              <span className="text-[10px] truncate" style={{ color: theme.textMuted }}>
                {widget.subtitle}
              </span>
            )}
          </div>
          <div className="flex items-baseline gap-1.5 shrink-0 font-telemetry">
            <span className="text-sm font-bold" style={{ color: level === 'normal' ? theme.textPrimary : color }}>
              {formatted}
            </span>
          </div>
        </div>

        <div
          className="w-full h-2.5 rounded-full overflow-hidden p-[1px]"
          style={{ backgroundColor: theme.trackBg }}
        >
          <div
            className="h-full rounded-full relative"
            style={{
              width: `${Math.max(ratio > 0 ? 2 : 0, ratio * 100)}%`,
              background: `linear-gradient(90deg, ${color}aa 0%, ${color} 100%)`,
              boxShadow: `0 0 12px ${color}99`,
            }}
          />
        </div>
      </div>
    </WidgetCard>
  )
}
