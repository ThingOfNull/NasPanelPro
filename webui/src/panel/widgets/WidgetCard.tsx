import React from 'react'
import type { Widget } from '../../types'
import type { PanelTheme } from '../themes'

export function WidgetCard({
  widget,
  theme,
  accentColor,
  alertLevel = 'normal',
  headerRight,
  showHeader = true,
  children,
}: {
  widget: Widget
  theme: PanelTheme
  accentColor: string
  alertLevel?: 'normal' | 'warn' | 'critical'
  headerRight?: React.ReactNode
  showHeader?: boolean
  children: React.ReactNode
}) {
  const styleMode = widget.card_style || 'glass'
  const isTransparent = styleMode === 'transparent'
  const title = widget.label?.trim() || widget.chart_id || ''
  const renderHeader = showHeader && !widget.hide_label && title !== ''

  let background = theme.cardBg
  if (styleMode === 'solid') background = theme.cardSolidBg
  else if (styleMode === 'minimal') background = theme.cardMinimalBg
  else if (isTransparent) background = 'transparent'

  let borderColor = widget.show_border || !isTransparent ? theme.cardBorder : 'transparent'
  if (alertLevel === 'critical') borderColor = `${theme.critical}77`
  else if (alertLevel === 'warn') borderColor = `${theme.warn}66`

  const boxShadow = isTransparent
    ? 'none'
    : alertLevel === 'critical'
      ? `0 0 18px -4px ${theme.critical}44, inset 0 1px 0 ${theme.cardHighlight}`
      : alertLevel === 'warn'
        ? `0 0 14px -4px ${theme.warn}33, inset 0 1px 0 ${theme.cardHighlight}`
        : `inset 0 1px 0 ${theme.cardHighlight}, 0 6px 20px -12px rgba(0,0,0,0.75)`

  return (
    <div
      className="w-full h-full flex flex-col overflow-hidden select-none"
      style={{
        borderRadius: isTransparent ? 0 : 12,
        background,
        border: borderColor !== 'transparent' ? `1px solid ${borderColor}` : 'none',
        boxShadow,
        transform: widget.rotation ? `rotate(${widget.rotation}deg)` : undefined,
      }}
    >
      {renderHeader && (
        <div
          className="flex items-center justify-between gap-2 px-3 shrink-0"
          style={{
            height: 28,
            borderBottom: isTransparent ? 'none' : `1px solid ${theme.gridLine}`,
          }}
        >
          <div className="flex items-center gap-1.5 min-w-0">
            <span
              className="w-1.5 h-1.5 rounded-full shrink-0"
              style={{
                backgroundColor: accentColor,
                boxShadow: `0 0 8px ${accentColor}`,
              }}
            />
            <span
              className="text-[11px] font-semibold tracking-wide truncate"
              style={{ color: theme.textSecondary }}
            >
              {title}
            </span>
          </div>
          {headerRight && (
            <div className="shrink min-w-0 max-w-[72%] flex items-center gap-2 overflow-hidden">
              {headerRight}
            </div>
          )}
        </div>
      )}
      <div className="flex-1 min-h-0 min-w-0 relative flex flex-col">{children}</div>
    </div>
  )
}
