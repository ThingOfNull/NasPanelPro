import type { PanelThemeId } from '../types'

export interface PanelTheme {
  id: PanelThemeId
  name: string
  nameZh: string
  bg: string
  bgGradient: string
  cardBg: string
  cardSolidBg: string
  cardMinimalBg: string
  cardBorder: string
  cardHighlight: string
  textPrimary: string
  textSecondary: string
  textMuted: string
  trackBg: string
  gridLine: string
  accent: string
  palette: string[]
  warn: string
  critical: string
}

export const PANEL_THEMES: Record<PanelThemeId, PanelTheme> = {
  obsidian: {
    id: 'obsidian',
    name: 'Obsidian Cyber',
    nameZh: '曜石极光',
    bg: '#060911',
    bgGradient:
      'radial-gradient(ellipse 80% 60% at 15% 0%, rgba(56, 189, 248, 0.12), transparent 65%), radial-gradient(ellipse 60% 55% at 88% 100%, rgba(139, 92, 246, 0.11), transparent 65%)',
    cardBg: 'linear-gradient(160deg, rgba(17, 25, 40, 0.84) 0%, rgba(10, 15, 28, 0.92) 100%)',
    cardSolidBg: '#0d1424',
    cardMinimalBg: 'rgba(15, 23, 42, 0.52)',
    cardBorder: 'rgba(148, 163, 184, 0.14)',
    cardHighlight: 'rgba(255, 255, 255, 0.06)',
    textPrimary: '#f1f5f9',
    textSecondary: '#cbd5e1',
    textMuted: '#64748b',
    trackBg: 'rgba(51, 65, 85, 0.55)',
    gridLine: 'rgba(148, 163, 184, 0.11)',
    accent: '#38bdf8',
    palette: ['#38bdf8', '#34d399', '#a78bfa', '#fb923c', '#f472b6', '#facc15', '#2dd4bf', '#60a5fa'],
    warn: '#f59e0b',
    critical: '#f43f5e',
  },
  midnight: {
    id: 'midnight',
    name: 'Midnight Cobalt',
    nameZh: '深海午夜',
    bg: '#050a18',
    bgGradient:
      'radial-gradient(ellipse 85% 60% at 50% -10%, rgba(59, 130, 246, 0.18), transparent 70%), radial-gradient(ellipse 50% 50% at 95% 95%, rgba(14, 165, 233, 0.1), transparent 65%)',
    cardBg: 'linear-gradient(160deg, rgba(15, 27, 54, 0.85) 0%, rgba(9, 16, 36, 0.92) 100%)',
    cardSolidBg: '#0c1631',
    cardMinimalBg: 'rgba(15, 29, 58, 0.5)',
    cardBorder: 'rgba(96, 165, 250, 0.18)',
    cardHighlight: 'rgba(147, 197, 253, 0.08)',
    textPrimary: '#f0f7ff',
    textSecondary: '#bfdbfe',
    textMuted: '#64748b',
    trackBg: 'rgba(30, 58, 138, 0.45)',
    gridLine: 'rgba(96, 165, 250, 0.12)',
    accent: '#60a5fa',
    palette: ['#60a5fa', '#22d3ee', '#818cf8', '#34d399', '#fbbf24', '#f472b6'],
    warn: '#f59e0b',
    critical: '#fb7185',
  },
  emerald: {
    id: 'emerald',
    name: 'Emerald Matrix',
    nameZh: '翡翠矩阵',
    bg: '#040c09',
    bgGradient:
      'radial-gradient(ellipse 75% 55% at 18% 0%, rgba(16, 185, 129, 0.14), transparent 65%), radial-gradient(ellipse 55% 55% at 88% 100%, rgba(45, 212, 191, 0.1), transparent 65%)',
    cardBg: 'linear-gradient(160deg, rgba(10, 28, 22, 0.84) 0%, rgba(6, 18, 14, 0.92) 100%)',
    cardSolidBg: '#081b15',
    cardMinimalBg: 'rgba(10, 31, 24, 0.5)',
    cardBorder: 'rgba(52, 211, 153, 0.16)',
    cardHighlight: 'rgba(110, 231, 183, 0.07)',
    textPrimary: '#ecfdf5',
    textSecondary: '#a7f3d0',
    textMuted: '#6b7280',
    trackBg: 'rgba(6, 78, 59, 0.55)',
    gridLine: 'rgba(52, 211, 153, 0.11)',
    accent: '#10b981',
    palette: ['#10b981', '#2dd4bf', '#38bdf8', '#a3e635', '#fbbf24', '#f472b6'],
    warn: '#f59e0b',
    critical: '#f43f5e',
  },
  amber: {
    id: 'amber',
    name: 'Amber Instrument',
    nameZh: '琥珀仪表',
    bg: '#0c0906',
    bgGradient:
      'radial-gradient(ellipse 75% 55% at 20% 0%, rgba(245, 158, 11, 0.13), transparent 65%), radial-gradient(ellipse 60% 50% at 85% 100%, rgba(234, 88, 12, 0.1), transparent 65%)',
    cardBg: 'linear-gradient(160deg, rgba(28, 22, 16, 0.86) 0%, rgba(18, 14, 10, 0.94) 100%)',
    cardSolidBg: '#19130d',
    cardMinimalBg: 'rgba(28, 21, 15, 0.55)',
    cardBorder: 'rgba(251, 191, 36, 0.16)',
    cardHighlight: 'rgba(253, 230, 138, 0.06)',
    textPrimary: '#fefce8',
    textSecondary: '#fde68a',
    textMuted: '#78716c',
    trackBg: 'rgba(68, 64, 60, 0.55)',
    gridLine: 'rgba(251, 191, 36, 0.1)',
    accent: '#f59e0b',
    palette: ['#f59e0b', '#fb923c', '#38bdf8', '#34d399', '#f43f5e', '#c084fc'],
    warn: '#fb923c',
    critical: '#ef4444',
  },
  oled: {
    id: 'oled',
    name: 'OLED Pure Black',
    nameZh: '纯粹黑域',
    bg: '#000000',
    bgGradient: 'none',
    cardBg: 'rgba(12, 14, 18, 0.94)',
    cardSolidBg: '#090b0f',
    cardMinimalBg: 'rgba(12, 14, 18, 0.7)',
    cardBorder: 'rgba(255, 255, 255, 0.11)',
    cardHighlight: 'rgba(255, 255, 255, 0.04)',
    textPrimary: '#ffffff',
    textSecondary: '#d4d4d8',
    textMuted: '#71717a',
    trackBg: 'rgba(39, 39, 42, 0.8)',
    gridLine: 'rgba(255, 255, 255, 0.08)',
    accent: '#38bdf8',
    palette: ['#38bdf8', '#4ade80', '#c084fc', '#fb923c', '#f472b6', '#facc15'],
    warn: '#f59e0b',
    critical: '#f43f5e',
  },
}

export function getPanelTheme(id?: string): PanelTheme {
  if (id && id in PANEL_THEMES) {
    return PANEL_THEMES[id as PanelThemeId]
  }
  return PANEL_THEMES.obsidian
}

export function resolveThresholdColor(
  value: number | undefined,
  baseColor: string,
  warnThreshold: number | undefined,
  criticalThreshold: number | undefined,
  theme: PanelTheme,
): { color: string; level: 'normal' | 'warn' | 'critical' } {
  if (value !== undefined && Number.isFinite(value)) {
    if (
      criticalThreshold !== undefined &&
      Number.isFinite(criticalThreshold) &&
      criticalThreshold !== 0 &&
      value >= criticalThreshold
    ) {
      return { color: theme.critical, level: 'critical' }
    }
    if (
      warnThreshold !== undefined &&
      Number.isFinite(warnThreshold) &&
      warnThreshold !== 0 &&
      value >= warnThreshold
    ) {
      return { color: theme.warn, level: 'warn' }
    }
  }
  return { color: baseColor, level: 'normal' }
}
