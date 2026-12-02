export interface NetdataNode {
  id: string
  name: string
  host: string
  port: number
  api_key?: string
  secure?: boolean
}

export interface NodesFile {
  nodes: NetdataNode[]
}

export interface NightModeConfig {
  enabled: boolean
  start_hour: number
  end_hour: number
  brightness: number
}

export interface LayoutSettings {
  width: number
  height: number
  rotation: number
}

export type WidgetType = 'text' | 'clock' | 'gauge' | 'line' | 'progress' | 'histogram'
export type CardStyle = 'glass' | 'solid' | 'minimal' | 'transparent'
export type PanelThemeId = 'obsidian' | 'midnight' | 'emerald' | 'amber' | 'oled'

export interface Widget {
  id?: string
  type: WidgetType
  x: number
  y: number
  w: number
  h: number
  chart_id?: string
  dimensions?: string[]
  composite_dims_expr?: boolean
  value_expr?: string
  node_id?: string
  label?: string
  subtitle?: string
  format?: string
  unit?: string
  decimals?: number
  min?: number
  max?: number
  abs_values?: boolean
  color?: string
  card_style?: CardStyle
  font_size?: number
  rotation?: number
  warn_threshold?: number
  critical_threshold?: number
  gauge_arc_degrees?: number
  vertical?: boolean
  line_points?: number
  time_window_secs?: number
  show_border?: boolean
  show_y_axis?: boolean
  show_legend?: boolean
  show_grid?: boolean
  smooth?: boolean
  hide_label?: boolean
}

export interface Scene {
  id: string
  name?: string
  duration?: number
  widgets: Widget[]
}

export interface LayoutConfig {
  version: number
  screen_width: number
  screen_height: number
  switch_interval_secs: number
  layout_rotation: number
  auto_rotate?: boolean
  theme?: PanelThemeId | string
  brightness?: number
  night_mode?: NightModeConfig
  refresh_ms?: number
  transition?: 'fade' | 'none' | string
  settings?: LayoutSettings
  scenes: Scene[]
}

export interface ChartDiscoveryRow {
  id: string
  title: string
  family: string
  context: string
  units: string
}

export interface DimensionInfo {
  id: string
  name: string
}

export interface ChartMetaResponse {
  id: string
  title: string
  name: string
  units: string
  family: string
  context: string
  dimensions: string[]
  dimension_infos?: DimensionInfo[]
}

export interface ProbeResult {
  version: string
  hostname?: string
  os_name?: string
  cores_total?: string
  ram_total?: string
  chart_count: number
  ok: boolean
  error?: string
}

export interface NamedValue {
  name: string
  value: number
  formatted: string
}

export interface NamedSeries {
  name: string
  points: Array<number | null>
  latest?: number
  formatted: string
}

export interface WidgetLiveData {
  widget_id: string
  ok: boolean
  error?: string
  value?: number
  formatted: string
  unit?: string
  chart_units?: string
  series?: NamedSeries[]
  bars?: NamedValue[]
  updated_at: number
}

export interface LiveSnapshot {
  timestamp: number
  widgets: Record<string, WidgetLiveData>
}

export interface DRMInfo {
  backend: string
  device: string
  connector: string
  native_width: number
  native_height: number
  refresh_hz: number
  pitch: number
  rotation: number
  auto_rotate: boolean
  brightness: number
  frames_presented: number
  last_frame_at: number
  error?: string
}

export interface DisplayState {
  scene_index: number
  scene_id: string
  scene_name: string
  scene_count: number
  paused: boolean
  rotation: number
  auto_rotate: boolean
  brightness: number
  effective_brightness: number
  night_mode_active: boolean
  drm: DRMInfo
  renderer_status: string
  renderer_error?: string
}

export function widgetKey(sceneIndex: number, widgetIndex: number, w?: Widget): string {
  const id = w?.id?.trim()
  if (id) return id
  return `s${sceneIndex}:w${widgetIndex}`
}
