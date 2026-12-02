import { useEffect, useState } from 'react'
import type { Widget } from '../../types'
import type { PanelTheme } from '../themes'
import { WidgetCard } from './WidgetCard'

const WEEKDAYS_ZH = ['周日', '周一', '周二', '周三', '周四', '周五', '周六']

function pad2(n: number) {
  return n < 10 ? `0${n}` : `${n}`
}

export function ClockWidget({ widget, theme }: { widget: Widget; theme: PanelTheme }) {
  const [now, setNow] = useState(() => new Date())

  useEffect(() => {
    const id = window.setInterval(() => setNow(new Date()), 500)
    return () => window.clearInterval(id)
  }, [])

  const accent = widget.color?.trim() || theme.accent
  const hh = pad2(now.getHours())
  const mm = pad2(now.getMinutes())
  const ss = pad2(now.getSeconds())
  const datePart = `${now.getFullYear()}-${pad2(now.getMonth() + 1)}-${pad2(now.getDate())}`
  const weekday = WEEKDAYS_ZH[now.getDay()]
  const isCompact = widget.h <= 66

  if (isCompact) {
    const timeSize = widget.font_size && widget.font_size > 0 ? widget.font_size : 23
    return (
      <WidgetCard widget={widget} theme={theme} accentColor={accent} showHeader={false}>
        <div className="w-full h-full flex items-center justify-between gap-3 px-3.5">
          <div className="flex items-center gap-2 min-w-0">
            <span
              className="w-2 h-2 rounded-full shrink-0"
              style={{ backgroundColor: accent, boxShadow: `0 0 8px ${accent}` }}
            />
            <span className="font-telemetry text-[12px] font-medium truncate" style={{ color: theme.textSecondary }}>
              {datePart}
            </span>
            <span
              className="text-[10.5px] font-semibold px-1.5 py-0.5 rounded shrink-0"
              style={{
                backgroundColor: `${accent}18`,
                color: accent,
                border: `1px solid ${accent}33`,
              }}
            >
              {weekday}
            </span>
          </div>
          <div
            className="flex items-baseline font-telemetry font-bold tracking-tight shrink-0 leading-none"
            style={{ fontSize: timeSize, color: theme.textPrimary }}
          >
            <span>{hh}</span>
            <span style={{ color: accent }} className="mx-0.5">:</span>
            <span>{mm}</span>
            <span style={{ color: theme.textMuted, fontSize: Math.round(timeSize * 0.66) }} className="ml-0.5">
              :{ss}
            </span>
          </div>
        </div>
      </WidgetCard>
    )
  }

  const timeSize =
    widget.font_size && widget.font_size > 0
      ? widget.font_size
      : Math.min(54, Math.max(24, Math.round(widget.h * 0.34)))
  return (
    <WidgetCard widget={widget} theme={theme} accentColor={accent} showHeader={!widget.hide_label}>
      <div className="w-full h-full flex flex-col items-center justify-center px-3">
        <div
          className="flex items-baseline font-telemetry font-bold tracking-tight leading-none"
          style={{ fontSize: timeSize, color: theme.textPrimary }}
        >
          <span>{hh}</span>
          <span style={{ color: accent }} className="mx-0.5">:</span>
          <span>{mm}</span>
          <span style={{ color: theme.textMuted, fontSize: Math.round(timeSize * 0.56) }} className="ml-1">
            {ss}
          </span>
        </div>
        <div className="flex items-center gap-2 mt-2.5">
          <span className="font-telemetry text-xs tracking-wider" style={{ color: theme.textSecondary }}>
            {datePart}
          </span>
          <span
            className="text-[11px] font-semibold px-2 py-0.5 rounded"
            style={{
              backgroundColor: `${accent}18`,
              color: accent,
              border: `1px solid ${accent}33`,
            }}
          >
            {weekday}
          </span>
        </div>
      </div>
    </WidgetCard>
  )
}
