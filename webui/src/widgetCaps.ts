export function widgetAllowsMultiDims(type: string): boolean {
  return type === 'histogram' || type === 'line'
}

export function widgetAllowsMultiExpr(type: string): boolean {
  return type === 'histogram' || type === 'line'
}
