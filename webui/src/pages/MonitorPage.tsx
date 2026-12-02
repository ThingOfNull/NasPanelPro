import { useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { api } from '../api'
import {
  IconChevronLeft,
  IconChevronRight,
  IconPause,
  IconPlay,
  IconRefresh,
  IconRotate,
  IconSun,
} from '../components/Icons'
import { PanelCanvas } from '../panel/PanelCanvas'
import { PANEL_THEMES } from '../panel/themes'
import { useAppStore } from '../store/appStore'
import type { PanelThemeId } from '../types'

export default function MonitorPage() {
  const { t, i18n } = useTranslation()
  const { layout, setLayout, saveLayout, live, display, setDisplay, setStatus } = useAppStore()
  const [shotTick, setShotTick] = useState(0)
  const [shotOk, setShotOk] = useState(true)
  const [viewMode, setViewMode] = useState<'live' | 'framebuffer'>('live')
  const [busy, setBusy] = useState(false)

  useEffect(() => {
    const id = window.setInterval(() => setShotTick((x) => x + 1), 1500)
    return () => window.clearInterval(id)
  }, [])

  const sceneAction = async (
    action: 'next' | 'prev' | 'set' | 'toggle_pause',
    index?: number,
  ) => {
    setBusy(true)
    try {
      const st = await api.controlScene(action, index)
      setDisplay(st)
      setTimeout(() => setShotTick((x) => x + 1), 350)
    } catch (e) {
      setStatus(String(e), 'error')
    } finally {
      setBusy(false)
    }
  }

  const rotateNow = async (deg: number, autoRotate = false) => {
    setBusy(true)
    try {
      const st = await api.setRotation(deg, autoRotate, true)
      setDisplay(st)
      if (layout) {
        setLayout({ ...layout, layout_rotation: deg, auto_rotate: autoRotate }, false)
      }
      setStatus(
        autoRotate
          ? t('monitor.rotatedAuto')
          : t('monitor.rotatedTo', { deg }),
        'ok',
      )
    } catch (e) {
      setStatus(String(e), 'error')
    } finally {
      setBusy(false)
    }
  }

  const applyBrightness = async (val: number) => {
    try {
      const st = await api.setBrightness(val, true)
      setDisplay(st)
      if (layout) setLayout({ ...layout, brightness: val }, false)
    } catch (e) {
      setStatus(String(e), 'error')
    }
  }

  const applyTheme = async (themeId: PanelThemeId) => {
    if (!layout) return
    const next = { ...layout, theme: themeId }
    setLayout(next, false)
    try {
      await saveLayout()
      setTimeout(() => setShotTick((x) => x + 1), 350)
    } catch (e) {
      setStatus(String(e), 'error')
    }
  }

  const stageW = layout?.screen_width || 1280
  const stageH = layout?.screen_height || 480
  const activeIdx = display?.scene_index ?? 0
  const drm = display?.drm

  return (
    <div className="max-w-7xl mx-auto p-5 space-y-5">
      {/* Top Preview Card */}
      <section className="rounded-2xl border border-slate-800/90 bg-slate-950/80 overflow-hidden shadow-2xl">
        <div className="flex flex-wrap items-center justify-between gap-3 px-4 py-3 border-b border-slate-800/80 bg-slate-900/60">
          <div className="flex items-center gap-3">
            <span className="text-sm font-semibold text-slate-100">{t('monitor.title')}</span>
            <span className="inline-flex items-center gap-1.5 px-2.5 py-0.5 rounded-full text-[11px] font-medium bg-emerald-500/10 text-emerald-300 border border-emerald-500/20">
              <span className="w-1.5 h-1.5 rounded-full bg-emerald-400 animate-pulse" />
              {drm?.backend === 'drm'
                ? `DRM · ${drm.connector} (${drm.native_width}×${drm.native_height})`
                : drm?.backend === 'fbdev'
                  ? `FBDEV · ${drm.device}`
                  : t('monitor.virtualMode')}
            </span>
            {display && (
              <span className="text-xs text-slate-400 font-telemetry">
                {t('monitor.sceneBadge', {
                  cur: activeIdx + 1,
                  total: display.scene_count || 1,
                  name: display.scene_name || display.scene_id || 'Default',
                })}
              </span>
            )}
          </div>

          <div className="flex items-center gap-2">
            <div className="inline-flex rounded-lg bg-slate-900 border border-slate-800 p-0.5 text-xs">
              <button
                type="button"
                className={`px-2.5 py-1 rounded-md transition-colors ${viewMode === 'live' ? 'bg-sky-600 text-white' : 'text-slate-400 hover:text-slate-200'}`}
                onClick={() => setViewMode('live')}
              >
                {t('monitor.viewLive')}
              </button>
              <button
                type="button"
                className={`px-2.5 py-1 rounded-md transition-colors ${viewMode === 'framebuffer' ? 'bg-sky-600 text-white' : 'text-slate-400 hover:text-slate-200'}`}
                onClick={() => {
                  setViewMode('framebuffer')
                  setShotTick((x) => x + 1)
                }}
              >
                {t('monitor.viewMirror')}
              </button>
            </div>
            <a
              href="/display"
              target="_blank"
              rel="noreferrer"
              className="px-2.5 py-1.5 rounded-lg bg-slate-800 hover:bg-slate-700 text-xs text-slate-200 border border-slate-700 transition-colors"
            >
              {t('monitor.openFullscreen')}
            </a>
          </div>
        </div>

        {/* Display Surface Frame */}
        <div className="p-5 flex justify-center items-center bg-[#03050a]">
          <div
            className="relative rounded-xl overflow-hidden border border-slate-700/70 shadow-[0_0_60px_-20px_rgba(56,189,248,0.25)] max-w-full"
            style={{ aspectRatio: `${stageW} / ${stageH}`, width: '100%', maxWidth: 1120 }}
          >
            {viewMode === 'live' && layout ? (
              <div
                className="w-full h-full flex items-center justify-center overflow-hidden"
                style={{ containerType: 'inline-size' }}
              >
                <div
                  style={{
                    width: stageW,
                    height: stageH,
                    transform: `scale(calc(100cqw / ${stageW}))`,
                    transformOrigin: 'center center',
                  }}
                >
                  <PanelCanvas layout={layout} sceneIndex={activeIdx} live={live} showSceneDots={true} />
                </div>
              </div>
            ) : (
              <div className="w-full h-full bg-black flex items-center justify-center relative">
                {shotOk ? (
                  <img
                    src={`/api/display/screenshot?t=${shotTick}`}
                    alt="Physical screen output"
                    className="w-full h-full object-contain"
                    onError={() => setShotOk(false)}
                    onLoad={() => setShotOk(true)}
                  />
                ) : (
                  <div className="text-center space-y-2 p-6">
                    <div className="text-sm text-slate-400">{t('monitor.mirrorUnavailable')}</div>
                    <button
                      type="button"
                      className="px-3 py-1 rounded bg-slate-800 text-xs text-slate-200 hover:bg-slate-700"
                      onClick={() => {
                        setShotOk(true)
                        setShotTick((x) => x + 1)
                      }}
                    >
                      <IconRefresh size={13} className="inline mr-1" />
                      {t('monitor.retry')}
                    </button>
                  </div>
                )}
              </div>
            )}
          </div>
        </div>

        {/* Playback Controls Strip */}
        <div className="flex flex-wrap items-center justify-between gap-3 px-4 py-3 border-t border-slate-800/80 bg-slate-900/40">
          <div className="flex items-center gap-1.5">
            <button
              type="button"
              disabled={busy}
              className="p-2 rounded-lg bg-slate-800 hover:bg-slate-700 text-slate-200 border border-slate-700 disabled:opacity-50"
              onClick={() => sceneAction('prev')}
              title={t('monitor.prevScene')}
            >
              <IconChevronLeft size={16} />
            </button>
            <button
              type="button"
              disabled={busy}
              className="px-3 py-1.5 rounded-lg bg-slate-800 hover:bg-slate-700 text-xs font-medium text-slate-200 border border-slate-700 flex items-center gap-1.5 disabled:opacity-50"
              onClick={() => sceneAction('toggle_pause')}
            >
              {display?.paused ? <IconPlay size={14} /> : <IconPause size={14} />}
              {display?.paused ? t('monitor.resume') : t('monitor.pause')}
            </button>
            <button
              type="button"
              disabled={busy}
              className="p-2 rounded-lg bg-slate-800 hover:bg-slate-700 text-slate-200 border border-slate-700 disabled:opacity-50"
              onClick={() => sceneAction('next')}
              title={t('monitor.nextScene')}
            >
              <IconChevronRight size={16} />
            </button>
          </div>

          {/* Direct Scene Pills */}
          <div className="flex flex-wrap items-center gap-1.5">
            {layout?.scenes.map((sc, i) => (
              <button
                key={sc.id}
                type="button"
                onClick={() => sceneAction('set', i)}
                className={`px-3 py-1 rounded-full text-xs font-medium transition-all ${
                  i === activeIdx
                    ? 'bg-sky-500/20 text-sky-300 border border-sky-400/50 shadow-[0_0_12px_-2px_rgba(56,189,248,0.5)]'
                    : 'bg-slate-900 text-slate-400 hover:text-slate-200 border border-slate-800'
                }`}
              >
                {sc.name || sc.id}
              </button>
            ))}
          </div>
        </div>
      </section>

      {/* Quick Hardware Control Grid */}
      <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
        {/* Instant Physical Rotation */}
        <section className="rounded-xl border border-slate-800/90 bg-slate-950/80 p-4 space-y-3">
          <div className="flex items-center gap-2 text-sm font-semibold text-slate-200">
            <IconRotate size={16} className="text-sky-400" />
            {t('monitor.instantRotate')}
          </div>
          <p className="text-xs text-slate-500">{t('monitor.instantRotateHint')}</p>
          <div className="grid grid-cols-5 gap-1.5">
            <button
              type="button"
              disabled={busy}
              onClick={() => rotateNow(0, true)}
              className={`py-1.5 rounded-lg text-xs font-medium border transition-colors ${
                display?.auto_rotate
                  ? 'bg-sky-500/20 text-sky-300 border-sky-500/50'
                  : 'bg-slate-900 text-slate-400 border-slate-800 hover:text-slate-200'
              }`}
            >
              Auto
            </button>
            {[0, 90, 180, 270].map((deg) => {
              const active = !display?.auto_rotate && display?.rotation === deg
              return (
                <button
                  key={deg}
                  type="button"
                  disabled={busy}
                  onClick={() => rotateNow(deg, false)}
                  className={`py-1.5 rounded-lg text-xs font-telemetry font-medium border transition-colors ${
                    active
                      ? 'bg-sky-500/20 text-sky-300 border-sky-500/50'
                      : 'bg-slate-900 text-slate-400 border-slate-800 hover:text-slate-200'
                  }`}
                >
                  {deg}°
                </button>
              )
            })}
          </div>
        </section>

        {/* Brightness & Theme */}
        <section className="rounded-xl border border-slate-800/90 bg-slate-950/80 p-4 space-y-3">
          <div className="flex items-center justify-between">
            <div className="flex items-center gap-2 text-sm font-semibold text-slate-200">
              <IconSun size={16} className="text-amber-400" />
              {t('monitor.brightnessAndTheme')}
            </div>
            <span className="font-telemetry text-xs text-sky-300">
              {display?.effective_brightness ?? layout?.brightness ?? 100}%
              {display?.night_mode_active ? ' · Night' : ''}
            </span>
          </div>
          <input
            type="range"
            min={10}
            max={100}
            step={5}
            value={layout?.brightness ?? 100}
            onChange={(e) => applyBrightness(parseInt(e.target.value, 10))}
            className="w-full accent-sky-400"
          />
          <div className="flex flex-wrap gap-1.5 pt-1">
            {(Object.keys(PANEL_THEMES) as PanelThemeId[]).map((tid) => {
              const th = PANEL_THEMES[tid]
              const active = (layout?.theme || 'obsidian') === tid
              return (
                <button
                  key={tid}
                  type="button"
                  onClick={() => applyTheme(tid)}
                  className={`inline-flex items-center gap-1.5 px-2.5 py-1 rounded-lg text-xs border transition-all ${
                    active
                      ? 'bg-slate-800 text-white border-sky-500/60'
                      : 'bg-slate-900/70 text-slate-400 border-slate-800 hover:text-slate-200'
                  }`}
                >
                  <span
                    className="w-2.5 h-2.5 rounded-full border border-white/20"
                    style={{ backgroundColor: th.accent }}
                  />
                  {i18n.language === 'zh' ? th.nameZh : th.name}
                </button>
              )
            })}
          </div>
        </section>

        {/* Hardware DRM Diagnostics */}
        <section className="rounded-xl border border-slate-800/90 bg-slate-950/80 p-4 space-y-2">
          <div className="text-sm font-semibold text-slate-200">{t('monitor.hwDiag')}</div>
          <dl className="grid grid-cols-2 gap-y-1.5 text-xs">
            <dt className="text-slate-500">{t('monitor.backend')}</dt>
            <dd className="font-telemetry text-slate-200 text-right">{drm?.backend || '—'}</dd>
            <dt className="text-slate-500">{t('monitor.connector')}</dt>
            <dd className="font-telemetry text-slate-200 text-right">
              {drm?.connector || '—'} ({drm?.native_width ?? 0}×{drm?.native_height ?? 0})
            </dd>
            <dt className="text-slate-500">{t('monitor.activeRotation')}</dt>
            <dd className="font-telemetry text-sky-300 text-right">{display?.rotation ?? 0}°</dd>
            <dt className="text-slate-500">{t('monitor.renderer')}</dt>
            <dd className="font-telemetry text-emerald-400 text-right">{display?.renderer_status || '—'}</dd>
            <dt className="text-slate-500">{t('monitor.frames')}</dt>
            <dd className="font-telemetry text-slate-200 text-right">{drm?.frames_presented ?? 0}</dd>
          </dl>
          {(drm?.error || display?.renderer_error) && (
            <div className="text-[11px] text-amber-400 bg-amber-950/40 border border-amber-800/50 rounded p-2 break-all">
              {drm?.error || display?.renderer_error}
            </div>
          )}
        </section>
      </div>
    </div>
  )
}
