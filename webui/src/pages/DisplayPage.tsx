import { useEffect, useRef, useState } from 'react'
import { api, subscribeStream } from '../api'
import { PanelCanvas } from '../panel/PanelCanvas'
import type { LayoutConfig, LiveSnapshot } from '../types'

declare global {
  interface Window {
    __NASPANEL_READY?: boolean
    __naspanelWaitPaint?: (sceneIndex: number) => Promise<boolean>
  }
}

/**
 * DisplayPage (/display) is rendered full-bleed at exact screen_width x screen_height
 * by the embedded headless Chromium bridge (and also usable standalone in any browser).
 */
export default function DisplayPage() {
  const [layout, setLayout] = useState<LayoutConfig | null>(null)
  const [live, setLive] = useState<LiveSnapshot>({ timestamp: 0, widgets: {} })
  const [sceneIdx, setSceneIdx] = useState(0)
  const sceneRef = useRef(0)

  useEffect(() => {
    sceneRef.current = sceneIdx
  }, [sceneIdx])

  useEffect(() => {
    let active = true
    let retryTimer: ReturnType<typeof setTimeout> | null = null

    const hydrate = () => {
      Promise.all([api.getLayout(), api.getLive(), api.getDisplayStatus()])
        .then(([lc, snap, st]) => {
          if (!active) return
          setLayout(lc)
          setLive(snap)
          setSceneIdx(st.scene_index ?? 0)
        })
        .catch(() => {
          if (!active) return
          retryTimer = setTimeout(hydrate, 1000)
        })
    }
    hydrate()

    const unsub = subscribeStream({
      onOpen: () => {
        if (active) hydrate()
      },
      onLayout: (lc) => setLayout(lc),
      onLive: (snap) => setLive(snap),
      onDisplay: (st) => setSceneIdx(st.scene_index ?? 0),
    })

    // Expose deterministic paint-sync hook for Headless Chromium CDP capture
    window.__naspanelWaitPaint = (targetIdx: number) =>
      new Promise<boolean>((resolve) => {
        setSceneIdx(targetIdx)
        requestAnimationFrame(() => {
          requestAnimationFrame(() => resolve(true))
        })
      })

    return () => {
      active = false
      if (retryTimer) clearTimeout(retryTimer)
      unsub()
      delete window.__naspanelWaitPaint
      window.__NASPANEL_READY = false
    }
  }, [])

  useEffect(() => {
    if (!layout) return
    let cancelled = false
    const markReady = () => {
      requestAnimationFrame(() => {
        requestAnimationFrame(() => {
          if (!cancelled) window.__NASPANEL_READY = true
        })
      })
    }
    if (document.fonts?.ready) {
      document.fonts.ready.then(markReady).catch(markReady)
    } else {
      markReady()
    }
    return () => {
      cancelled = true
    }
  }, [layout])

  if (!layout) {
    return (
      <div className="w-screen h-screen bg-[#060911] flex items-center justify-center text-slate-400 text-sm font-telemetry">
        NASPANEL PRO · INITIALIZING TELEMETRY…
      </div>
    )
  }

  return (
    <div
      style={{
        width: layout.screen_width || 1280,
        height: layout.screen_height || 480,
        margin: 0,
        padding: 0,
        overflow: 'hidden',
        background: '#000',
      }}
    >
      <PanelCanvas layout={layout} sceneIndex={sceneIdx} live={live} showSceneDots={true} />
    </div>
  )
}
