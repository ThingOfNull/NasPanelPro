import type { Widget, WidgetLiveData } from '../../types'
import { resolveThresholdColor, type PanelTheme } from '../themes'
import { WidgetCard } from './WidgetCard'

export function TextWidget({
  widget,
  data,
  theme,
}: {
  widget: Widget
  data?: WidgetLiveData
  theme: PanelTheme
}) {
  const baseColor = widget.color?.trim() || theme.accent
  const hasChart = Boolean(widget.chart_id?.trim())
  const { color, level } = resolveThresholdColor(
    data?.value,
    baseColor,
    widget.warn_threshold,
    widget.critical_threshold,
    theme,
  )

  // Static title / brand banner mode
  if (!hasChart) {
    const titleSize = widget.font_size && widget.font_size > 0 ? widget.font_size : Math.min(28, Math.max(14, Math.round(widget.h * 0.42)))
    return (
      <WidgetCard widget={widget} theme={theme} accentColor={baseColor} showHeader={false}>
        <div className="w-full h-full flex items-center gap-3 px-2.5">
          <div
            className="w-1 rounded-full shrink-0 self-stretch my-1.5"
            style={{
              background: `linear-gradient(180deg, ${baseColor}, ${baseColor}44)`,
              boxShadow: `0 0 12px ${baseColor}88`,
            }}
          />
          <div className="min-w-0 flex flex-col justify-center">
            <div
              className="font-bold tracking-wider leading-tight truncate"
              style={{ fontSize: titleSize, color: theme.textPrimary }}
            >
              {widget.label || 'NAS PANEL PRO'}
            </div>
            {widget.subtitle && (
              <div
                className="text-[10px] font-medium tracking-[0.16em] uppercase truncate mt-0.5"
                style={{ color: baseColor }}
              >
                {widget.subtitle}
              </div>
            )}
          </div>
        </div>
      </WidgetCard>
    )
  }

  const formatted = data?.ok ? data.formatted : '—'
  const isCompact = widget.h <= 66

  // Compact horizontal stat strip (ideal for top status bars & slim KPI cards)
  if (isCompact) {
    const valSize = widget.font_size && widget.font_size > 0 ? widget.font_size : Math.min(24, Math.max(14, Math.round(widget.h * 0.42)))
    return (
      <WidgetCard widget={widget} theme={theme} accentColor={color} alertLevel={level} showHeader={false}>
        <div className="w-full h-full flex items-center justify-between gap-2 px-3">
          <div className="flex items-center gap-2 min-w-0">
            <span
              className="w-2 h-2 rounded-full shrink-0"
              style={{ backgroundColor: color, boxShadow: `0 0 8px ${color}` }}
            />
            <div className="min-w-0">
              {!widget.hide_label && (
                <div className="text-[11px] font-medium truncate" style={{ color: theme.textSecondary }}>
                  {widget.label || widget.chart_id}
                </div>
              )}
              {widget.subtitle && (
                <div className="text-[9px] truncate" style={{ color: theme.textMuted }}>
                  {widget.subtitle}
                </div>
              )}
            </div>
          </div>
          <div
            className="font-telemetry font-bold tracking-tight shrink-0 leading-none"
            style={{ fontSize: valSize, color: level === 'normal' ? theme.textPrimary : color }}
          >
            {formatted}
          </div>
        </div>
      </WidgetCard>
    )
  }

  // Standard full KPI card
  const autoSize = Math.min(44, Math.max(20, Math.round(Math.min(widget.w * 0.16, (widget.h - 32) * 0.48))))
  const valSize = widget.font_size && widget.font_size > 0 ? widget.font_size : autoSize

  return (
    <WidgetCard widget={widget} theme={theme} accentColor={color} alertLevel={level} showHeader={true}>
      <div className="w-full h-full flex flex-col items-start justify-center px-3.5 py-2">
        <div
          className="font-telemetry font-bold tracking-tight leading-none truncate max-w-full"
          style={{
            fontSize: valSize,
            color: level === 'normal' ? theme.textPrimary : color,
            textShadow: level !== 'normal' ? `0 0 18px ${color}66` : undefined,
          }}
        >
          {formatted}
        </div>
        {widget.subtitle && (
          <div className="text-[11px] mt-1.5 truncate max-w-full" style={{ color: theme.textMuted }}>
            {widget.subtitle}
          </div>
        )}
      </div>
    </WidgetCard>
  )
}
