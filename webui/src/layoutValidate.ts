import type { LayoutConfig, Widget } from './types'
import { widgetAllowsMultiDims, widgetAllowsMultiExpr } from './widgetCaps'

export function nonEmptyExprLines(s?: string): string[] {
  if (!s) return []
  return s
    .split('\n')
    .map((x) => x.trim())
    .filter((x) => x.length > 0)
}

function cleanDims(w: Widget): string[] {
  return (w.dimensions ?? []).map((d) => d.trim()).filter(Boolean)
}

export function validateLayoutConfig(layout: LayoutConfig): string | null {
  if (!layout.scenes || layout.scenes.length === 0) {
    return '布局至少需要 1 个场景 / Layout must contain at least one scene'
  }
  for (let si = 0; si < layout.scenes.length; si++) {
    const sc = layout.scenes[si]
    if (!sc.id?.trim()) {
      return `场景 #${si + 1} 缺少 ID`
    }
    for (let wi = 0; wi < sc.widgets.length; wi++) {
      const w = sc.widgets[wi]
      const loc = `${sc.name || sc.id} · 组件 #${wi + 1} (${w.label || w.type})`
      if (w.w <= 0 || w.h <= 0) {
        return `${loc}: 宽高必须大于 0`
      }
      if (w.type === 'clock') continue

      const chartId = (w.chart_id ?? '').trim()
      const composite = !!w.composite_dims_expr
      const dims = cleanDims(w)
      const lines = nonEmptyExprLines(w.value_expr)

      if (composite && dims.length > 0) {
        return `${loc}: 复合表达式模式下 dimensions 必须为空`
      }
      if (!composite && lines.length > 0) {
        return `${loc}: 非复合模式下 value_expr 必须为空`
      }
      if (!composite && dims.length > 1 && !widgetAllowsMultiDims(w.type)) {
        return `${loc}: ${w.type} 仅支持单维度，如需组合请开启复合表达式`
      }
      if (composite && lines.length > 1 && !widgetAllowsMultiExpr(w.type)) {
        return `${loc}: ${w.type} 仅支持单行表达式`
      }
      const needsChart = w.type !== 'text' || chartId !== ''
      if (needsChart) {
        if (!chartId) {
          return `${loc}: 需要绑定 chart_id`
        }
        if (composite && lines.length === 0) {
          return `${loc}: 复合表达式模式下需要填写表达式`
        }
        if (!composite && dims.length === 0) {
          return `${loc}: 需要至少选择一个 dimension`
        }
      }
    }
  }
  return null
}
