import { useEffect } from 'react'
import { useTranslation } from 'react-i18next'
import { NavLink, Route, Routes } from 'react-router-dom'
import { subscribeStream } from './api'
import { IconLayout, IconMonitor, IconSettings } from './components/Icons'
import DisplayPage from './pages/DisplayPage'
import EditorPage from './pages/EditorPage'
import MonitorPage from './pages/MonitorPage'
import SettingsPage from './pages/SettingsPage'
import { useAppStore } from './store/appStore'

function StudioShell() {
  const { t, i18n } = useTranslation()
  const {
    loadLayout,
    loadNodes,
    setLive,
    setDisplay,
    setStreamConnected,
    streamConnected,
    status,
    statusKind,
    setStatus,
  } = useAppStore()

  useEffect(() => {
    loadLayout().catch((e) => setStatus(String(e), 'error'))
    loadNodes().catch(() => {})

    const unsub = subscribeStream({
      onOpen: () => setStreamConnected(true),
      onError: () => setStreamConnected(false),
      onLive: (snap) => setLive(snap),
      onDisplay: (st) => setDisplay(st),
    })
    return () => unsub()
  }, [loadLayout, loadNodes, setLive, setDisplay, setStreamConnected, setStatus])

  // Auto-dismiss transient info/ok status badges after 4.5s
  useEffect(() => {
    if (!status || statusKind === 'error') return
    const timer = window.setTimeout(() => setStatus(''), 4500)
    return () => window.clearTimeout(timer)
  }, [status, statusKind, setStatus])

  const linkCls = ({ isActive }: { isActive: boolean }) =>
    `inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg text-xs font-medium transition-colors ${
      isActive
        ? 'bg-sky-500/15 text-sky-300 border border-sky-500/30'
        : 'text-slate-400 hover:text-slate-100 hover:bg-slate-800/60 border border-transparent'
    }`

  const toggleLang = () => {
    const next = i18n.language === 'zh' ? 'en' : 'zh'
    i18n.changeLanguage(next)
    localStorage.setItem('naspanel_lang', next)
  }

  return (
    <div className="min-h-screen flex flex-col bg-[#060911] text-slate-100">
      <header className="h-[52px] px-4 border-b border-slate-800/90 bg-slate-950/90 backdrop-blur flex items-center justify-between gap-4 shrink-0">
        <div className="flex items-center gap-4">
          <div className="flex items-center gap-2">
            <span className="w-2.5 h-2.5 rounded-full bg-sky-400 shadow-[0_0_10px_#38bdf8]" />
            <span className="font-bold tracking-wide text-sm text-slate-100">
              NasPanel <span className="text-sky-400">Pro</span>
            </span>
          </div>
          <nav className="flex items-center gap-1">
            <NavLink to="/" end className={linkCls}>
              <IconLayout size={14} />
              {t('nav.editor')}
            </NavLink>
            <NavLink to="/monitor" className={linkCls}>
              <IconMonitor size={14} />
              {t('nav.monitor')}
            </NavLink>
            <NavLink to="/settings" className={linkCls}>
              <IconSettings size={14} />
              {t('nav.settings')}
            </NavLink>
          </nav>
        </div>

        <div className="flex items-center gap-3 min-w-0">
          {status && (
            <span
              className={`text-xs px-2.5 py-1 rounded-md truncate max-w-md border cursor-pointer ${
                statusKind === 'error'
                  ? 'bg-rose-950/70 text-rose-300 border-rose-800/60'
                  : statusKind === 'ok'
                    ? 'bg-emerald-950/70 text-emerald-300 border-emerald-800/60'
                    : 'bg-slate-900 text-slate-300 border-slate-700'
              }`}
              onClick={() => setStatus('')}
              title={status}
            >
              {status}
            </span>
          )}

          <span
            className={`inline-flex items-center gap-1.5 text-[11px] px-2 py-0.5 rounded-full border ${
              streamConnected
                ? 'bg-emerald-500/10 text-emerald-400 border-emerald-500/20'
                : 'bg-amber-500/10 text-amber-400 border-amber-500/20'
            }`}
          >
            <span
              className={`w-1.5 h-1.5 rounded-full ${
                streamConnected ? 'bg-emerald-400 animate-pulse' : 'bg-amber-400'
              }`}
            />
            {streamConnected ? t('nav.liveConnected') : t('nav.liveOffline')}
          </span>

          <button
            type="button"
            onClick={toggleLang}
            className="px-2 py-1 rounded-md bg-slate-900 hover:bg-slate-800 border border-slate-700 text-[11px] text-slate-300 font-medium"
          >
            {i18n.language === 'zh' ? 'EN' : '中文'}
          </button>
        </div>
      </header>

      <main className="flex-1 min-h-0">
        <Routes>
          <Route path="/" element={<EditorPage />} />
          <Route path="/monitor" element={<MonitorPage />} />
          <Route path="/settings" element={<SettingsPage />} />
        </Routes>
      </main>
    </div>
  )
}

export default function App() {
  return (
    <Routes>
      <Route path="/display" element={<DisplayPage />} />
      <Route path="/*" element={<StudioShell />} />
    </Routes>
  )
}
