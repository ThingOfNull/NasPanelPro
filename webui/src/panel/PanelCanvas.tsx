import React from 'react'
import { widgetKey, type LayoutConfig, type LiveSnapshot, type Widget, type WidgetLiveData } from '../types'
import { getPanelTheme } from './themes'
import { ClockWidget } from './widgets/ClockWidget'
import { GaugeWidget } from './widgets/GaugeWidget'
import { HistogramWidget } from './widgets/HistogramWidget'
import { LineWidget } from './widgets/LineWidget'
import { ProgressWidget } from './widgets/ProgressWidget'
import { TextWidget } from './widgets/TextWidget'

function renderWidgetContent(
  widget: Widget,
  data: WidgetLiveData | undefined,
  themeId?: string,
) {
  const theme = getPanelTheme(themeId)
  switch (widget.type) {
    case 'clock':
      return <ClockWidget widget={widget} theme={theme} />
    case 'gauge':
      return <GaugeWidget widget={widget} data={data} theme={theme} />
    case 'line':
      return <LineWidget widget={widget} data={data} theme={theme} />
    case 'progress':
      return <ProgressWidget widget={widget} data={data} theme={theme} />
    case 'histogram':
      return <HistogramWidget widget={widget} data={data} theme={theme} />
    case 'text':
    default:
      return <TextWidget widget={widget} data={data} theme={theme} />
  }
}

export interface PanelCanvasProps {
  layout: LayoutConfig
  sceneIndex: number
  live: LiveSnapshot
  draftPreviews?: Record<string, WidgetLiveData>
  showSceneDots?: boolean
  renderWidgetWrapper?: (args: {
    widget: Widget
    index: number
    key: string
    data?: WidgetLiveData
    children: React.ReactNode
  }) => React.ReactNode
}

/**
 * PanelCanvas is the SINGLE SOURCE OF TRUTH renderer shared identically between:
 *  1) Physical DRM/KMS display (via /display -> Headless Chromium)
 *  2) Standalone Live Preview
 *  3) Visual WYSIWYG Layout Editor Canvas
 */
export function PanelCanvas({
  layout,
  sceneIndex,
  live,
  draftPreviews,
  showSceneDots = true,
  renderWidgetWrapper,
}: PanelCanvasProps) {
  const theme = getPanelTheme(layout.theme)
  const w = layout.screen_width || 1280
  const h = layout.screen_height || 480
  const safeIdx = layout.scenes.length > 0 ? Math.max(0, Math.min(sceneIndex, layout.scenes.length - 1)) : 0
  const scene = layout.scenes[safeIdx]

  return (
    <div
      className="relative overflow-hidden select-none"
      style={{
        width: w,
        height: h,
        backgroundColor: theme.bg,
        backgroundImage: theme.bgGradient,
        color: theme.textPrimary,
      }}
    >
      {/* Subtle architectural micro-dot texture */}
      {theme.id !== 'oled' && (
        <div
          className="absolute inset-0 pointer-events-none opacity-35"
          style={{
            backgroundImage: 'radial-gradient(rgba(148,163,184,0.16) 1px, transparent 0)',
            backgroundSize: '24px 24px',
          }}
        />
      )}

      {/* Widgets */}
      {scene?.widgets.map((widget, wi) => {
        const key = widgetKey(safeIdx, wi, widget)
        const data = draftPreviews?.[key] ?? live.widgets?.[key]
        const content = renderWidgetContent(widget, data, layout.theme)

        if (renderWidgetWrapper) {
          return renderWidgetWrapper({
            widget,
            index: wi,
            key,
            data,
            children: content,
          })
        }

        return (
          <div
            key={key}
            style={{
              position: 'absolute',
              left: widget.x,
              top: widget.y,
              width: widget.w,
              height: widget.h,
            }}
          >
            {content}
          </div>
        )
      })}

      {/* Subtle scene pagination dots when multiple scenes are configured */}
      {showSceneDots && layout.scenes.length > 1 && (
        <div className="absolute bottom-1.5 right-3 flex items-center gap-1.5 pointer-events-none z-20">
          {layout.scenes.map((sc, i) => {
            const active = i === safeIdx
            return (
              <span
                key={sc.id || i}
                style={{
                  width: active ? 16 : 5,
                  height: 4,
                  borderRadius: 999,
                  backgroundColor: active ? theme.accent : 'rgba(148, 163, 184, 0.3)',
                  boxShadow: active ? `0 0 8px ${theme.accent}` : 'none',
                }}
              />
            )
          })}
        </div>
      )}
    </div>
  )
}
