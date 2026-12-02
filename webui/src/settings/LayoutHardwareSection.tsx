import { useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { api } from '../api'
import { PANEL_THEMES } from '../panel/themes'
import { useAppStore } from '../store/appStore'
import type { PanelThemeId } from '../types'

export default function LayoutHardwareSection() {
  const { t, i18n } = useTranslation()
  const { layout, setLayout } = useAppStore()
  const [lines, setLines] = useState<string[]>([])

  const refreshLogs = async () => {
    try {
      const r = await api.getLogs(400)
      setLines(r.lines)
    } catch {
      setLines([t('logs.readFailed')])
    }
  }

  useEffect(() => {
    let cancelled = false
    const load = () => {
      api
        .getLogs(400)
        .then((r) => {
          if (!cancelled) setLines(r.lines)
        })
        .catch(() => {
          if (!cancelled) setLines([t('logs.readFailed')])
        })
    }
    load()
    const id = window.setInterval(load, 5000)
    return () => {
      cancelled = true
      window.clearInterval(id)
    }
  }, [t])

  if (!layout) {
    return <div className="p-6 text-slate-500 text-sm">{t('layoutHw.loading')}</div>
  }

  const nm = layout.night_mode ?? { enabled: false, start_hour: 23, end_hour: 7, brightness: 30 }
  const inputCls =
    'w-full h-8 bg-slate-900 border border-slate-700/80 rounded-md px-2.5 text-xs text-slate-100 focus:outline-none focus:border-sky-500'
  const selectCls = `${inputCls} ui-select`
  const lblCls = 'flex flex-col gap-1.5 text-xs text-slate-400'

  return (
    <div className="space-y-5">
      {/* Canvas & Display */}
      <section className="space-y-4 border border-slate-800/90 rounded-2xl p-5 bg-slate-950/70">
        <h2 className="text-base font-semibold text-slate-100">{t('layoutHw.canvasTitle')}</h2>
        <div className="grid grid-cols-2 md:grid-cols-4 gap-4 items-end">
          <label className={lblCls}>
            <span>{t('layoutHw.width')}</span>
            <input
              type="number"
              className={`${inputCls} font-telemetry`}
              value={layout.screen_width}
              onChange={(e) =>
                setLayout({ ...layout, screen_width: parseInt(e.target.value, 10) || 1280 }, false)
              }
            />
          </label>
          <label className={lblCls}>
            <span>{t('layoutHw.height')}</span>
            <input
              type="number"
              className={`${inputCls} font-telemetry`}
              value={layout.screen_height}
              onChange={(e) =>
                setLayout({ ...layout, screen_height: parseInt(e.target.value, 10) || 480 }, false)
              }
            />
          </label>
          <label className={lblCls}>
            <span>{t('layoutHw.rotation')}</span>
            <select
              className={selectCls}
              value={layout.layout_rotation ?? 0}
              onChange={(e) =>
                setLayout(
                  {
                    ...layout,
                    layout_rotation: parseInt(e.target.value, 10) || 0,
                    auto_rotate: false,
                  },
                  false,
                )
              }
            >
              <option value={0}>0°</option>
              <option value={90}>90° (CW)</option>
              <option value={180}>180°</option>
              <option value={270}>270° (CCW)</option>
            </select>
          </label>
          <label className={lblCls}>
            <span>{t('layoutHw.switchInterval')}</span>
            <input
              type="number"
              step="1"
              min={2}
              className={`${inputCls} font-telemetry`}
              value={layout.switch_interval_secs}
              onChange={(e) =>
                setLayout({ ...layout, switch_interval_secs: parseFloat(e.target.value) || 12 }, false)
              }
            />
          </label>
          <label className={lblCls}>
            <span>{t('layoutHw.refreshMs')}</span>
            <input
              type="number"
              step="100"
              min={250}
              max={10000}
              className={`${inputCls} font-telemetry`}
              value={layout.refresh_ms ?? 1000}
              onChange={(e) =>
                setLayout({ ...layout, refresh_ms: parseInt(e.target.value, 10) || 1000 }, false)
              }
            />
          </label>
          <label className={lblCls}>
            <span>{t('layoutHw.transition')}</span>
            <select
              className={selectCls}
              value={layout.transition ?? 'fade'}
              onChange={(e) => setLayout({ ...layout, transition: e.target.value }, false)}
            >
              <option value="fade">{t('layoutHw.transitionFade')}</option>
              <option value="none">{t('layoutHw.transitionNone')}</option>
            </select>
          </label>
          <label className={lblCls}>
            <span>{t('layoutHw.theme')}</span>
            <select
              className={selectCls}
              value={layout.theme ?? 'obsidian'}
              onChange={(e) => setLayout({ ...layout, theme: e.target.value as PanelThemeId }, false)}
            >
              {(Object.keys(PANEL_THEMES) as PanelThemeId[]).map((tid) => (
                <option key={tid} value={tid}>
                  {i18n.language === 'zh' ? PANEL_THEMES[tid].nameZh : PANEL_THEMES[tid].name}
                </option>
              ))}
            </select>
          </label>
          <label className={lblCls}>
            <span className="flex items-center justify-between">
              <span>{t('layoutHw.brightness')}</span>
              <span className="font-telemetry text-sky-400">{layout.brightness ?? 100}%</span>
            </span>
            <div className="h-8 flex items-center">
              <input
                type="range"
                min={10}
                max={100}
                step={5}
                className="w-full accent-sky-400 cursor-pointer"
                value={layout.brightness ?? 100}
                onChange={(e) =>
                  setLayout({ ...layout, brightness: parseInt(e.target.value, 10) }, false)
                }
              />
            </div>
          </label>
        </div>

        <label className="inline-flex items-center gap-2 text-xs text-slate-300 cursor-pointer pt-1">
          <input
            type="checkbox"
            checked={layout.auto_rotate !== false}
            onChange={(e) => setLayout({ ...layout, auto_rotate: e.target.checked }, false)}
          />
          {t('layoutHw.autoRotate')}
        </label>
      </section>

      {/* Night Mode */}
      <section className="space-y-3 border border-slate-800/90 rounded-2xl p-5 bg-slate-950/70">
        <div className="flex items-center justify-between">
          <h2 className="text-base font-semibold text-slate-100">{t('layoutHw.nightModeTitle')}</h2>
          <label className="inline-flex items-center gap-2 text-xs text-slate-300 cursor-pointer">
            <input
              type="checkbox"
              checked={nm.enabled}
              onChange={(e) =>
                setLayout({ ...layout, night_mode: { ...nm, enabled: e.target.checked } }, false)
              }
            />
            {t('layoutHw.nightModeEnable')}
          </label>
        </div>
        <div className="grid grid-cols-3 gap-4">
          <label className={lblCls}>
            <span>{t('layoutHw.nightStart')}</span>
            <input
              type="number"
              min={0}
              max={23}
              className={`${inputCls} font-telemetry`}
              value={nm.start_hour}
              onChange={(e) =>
                setLayout(
                  { ...layout, night_mode: { ...nm, start_hour: parseInt(e.target.value, 10) || 0 } },
                  false,
                )
              }
            />
          </label>
          <label className={lblCls}>
            <span>{t('layoutHw.nightEnd')}</span>
            <input
              type="number"
              min={0}
              max={23}
              className={`${inputCls} font-telemetry`}
              value={nm.end_hour}
              onChange={(e) =>
                setLayout(
                  { ...layout, night_mode: { ...nm, end_hour: parseInt(e.target.value, 10) || 0 } },
                  false,
                )
              }
            />
          </label>
          <label className={lblCls}>
            <span>{t('layoutHw.nightBrightness')}</span>
            <input
              type="number"
              min={10}
              max={100}
              className={`${inputCls} font-telemetry`}
              value={nm.brightness}
              onChange={(e) =>
                setLayout(
                  { ...layout, night_mode: { ...nm, brightness: parseInt(e.target.value, 10) || 30 } },
                  false,
                )
              }
            />
          </label>
        </div>
      </section>

      {/* Scene Durations */}
      <section className="space-y-3 border border-slate-800/90 rounded-2xl p-5 bg-slate-950/70">
        <div>
          <h2 className="text-base font-semibold text-slate-100">{t('layoutHw.sceneDurationTitle')}</h2>
          <p className="text-xs text-slate-500 mt-0.5">{t('layoutHw.sceneDurationHint')}</p>
        </div>
        <div className="space-y-2">
          {layout.scenes.map((sc, i) => (
            <div key={sc.id} className="flex items-center gap-3 text-xs">
              <span className="text-slate-300 w-44 truncate">{sc.name || sc.id}</span>
              <input
                type="number"
                min={0}
                step="1"
                className="w-28 h-8 bg-slate-900 border border-slate-700/80 rounded-md px-2.5 font-telemetry text-slate-100 focus:outline-none focus:border-sky-500"
                value={sc.duration ?? ''}
                placeholder={t('layoutHw.durationPlaceholder')}
                onChange={(e) => {
                  const v = e.target.value
                  const next = structuredClone(layout)
                  const n = parseFloat(v)
                  if (v === '' || !Number.isFinite(n) || n <= 0) delete next.scenes[i].duration
                  else next.scenes[i].duration = n
                  setLayout(next, false)
                }}
              />
            </div>
          ))}
        </div>
      </section>

      {/* Runtime Logs */}
      <section className="space-y-2.5 border border-slate-800/90 rounded-2xl p-5 bg-slate-950/70">
        <div className="flex justify-between items-center">
          <h2 className="text-base font-semibold text-slate-100">{t('layoutHw.logsTitle')}</h2>
          <button
            type="button"
            onClick={refreshLogs}
            className="text-xs px-2.5 py-1 rounded-md bg-slate-800 hover:bg-slate-700 text-slate-200 border border-slate-700"
          >
            {t('layoutHw.logsRefresh')}
          </button>
        </div>
        <pre className="text-[11px] bg-black/70 border border-slate-800 rounded-xl p-3 h-64 overflow-auto font-telemetry text-slate-400 leading-relaxed">
          {lines.join('\n')}
        </pre>
      </section>
    </div>
  )
}
