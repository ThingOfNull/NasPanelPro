import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { api } from '../api'
import { useAppStore } from '../store/appStore'
import type { NetdataNode, ProbeResult } from '../types'

function StatusBadge({
  r,
  tOnline,
  tOffline,
}: {
  r?: ProbeResult
  tOnline: string
  tOffline: string
}) {
  if (!r) return <span className="text-slate-600 text-xs">—</span>
  if (r.ok) {
    const detail = [r.hostname, r.version, `${r.chart_count} charts`].filter(Boolean).join(' · ')
    return (
      <div className="text-xs leading-tight">
        <span className="inline-flex items-center gap-1.5 text-emerald-400 font-medium">
          <span className="w-1.5 h-1.5 rounded-full bg-emerald-400 shrink-0" />
          {tOnline}
        </span>
        <div className="text-[10.5px] text-slate-400 font-telemetry mt-0.5 whitespace-nowrap" title={detail}>
          {detail}
        </div>
      </div>
    )
  }
  return (
    <div className="text-xs leading-tight">
      <span className="inline-flex items-center gap-1.5 text-rose-400 font-medium">
        <span className="w-1.5 h-1.5 rounded-full bg-rose-400 shrink-0" />
        {tOffline}
      </span>
      {r.error && (
        <div className="text-[10.5px] text-rose-400/80 truncate max-w-[200px] mt-0.5" title={r.error}>
          {r.error}
        </div>
      )}
    </div>
  )
}

export default function DataSourcesSection() {
  const { t } = useTranslation()
  const { nodes, setNodes, renameNodeId } = useAppStore()
  const [probe, setProbe] = useState<Record<string, ProbeResult>>({})
  const [busy, setBusy] = useState<string | null>(null)

  const update = (i: number, patch: Partial<NetdataNode>) => {
    if ('id' in patch && patch.id !== nodes[i].id) {
      renameNodeId(nodes[i].id, patch.id ?? '')
    }
    setNodes(nodes.map((n, j) => (j === i ? { ...n, ...patch } : n)))
  }

  const add = () => {
    setNodes([
      ...nodes,
      {
        id: `node-${Date.now().toString(36)}`,
        name: t('dataSources.newNodeName'),
        host: '127.0.0.1',
        port: 19999,
        secure: false,
      },
    ])
  }

  const remove = (i: number) => setNodes(nodes.filter((_, j) => j !== i))

  const testOne = async (n: NetdataNode) => {
    setBusy(n.id)
    try {
      const r = await api.testNode(n.id, {
        host: n.host,
        port: n.port,
        api_key: n.api_key,
        secure: n.secure,
      })
      setProbe((p) => ({ ...p, [n.id]: r }))
    } catch (e) {
      setProbe((p) => ({
        ...p,
        [n.id]: { ok: false, version: '', chart_count: 0, error: String(e) },
      }))
    } finally {
      setBusy(null)
    }
  }

  const inputCls =
    'w-full h-8 bg-slate-900 border border-slate-700/80 rounded-md px-2.5 text-xs text-slate-100 focus:outline-none focus:border-sky-500'

  return (
    <section className="space-y-4 border border-slate-800/90 rounded-2xl p-5 bg-slate-950/70">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h2 className="text-base font-semibold text-slate-100">{t('dataSources.title')}</h2>
          <p className="text-xs text-slate-500 mt-0.5">{t('dataSources.intro')}</p>
        </div>
        <button
          type="button"
          onClick={add}
          className="px-3 py-1.5 rounded-lg bg-sky-600 hover:bg-sky-500 text-xs font-medium text-white"
        >
          + {t('dataSources.addNode')}
        </button>
      </div>

      <div className="overflow-x-auto border border-slate-800/80 rounded-xl">
        <table className="w-full text-xs border-collapse">
          <thead className="bg-slate-900/80 text-slate-400">
            <tr>
              <th className="text-left p-2.5 whitespace-nowrap min-w-[92px]">{t('dataSources.colId')}</th>
              <th className="text-left p-2.5 whitespace-nowrap min-w-[132px]">{t('dataSources.colName')}</th>
              <th className="text-left p-2.5 whitespace-nowrap min-w-[144px]">{t('dataSources.colHost')}</th>
              <th className="text-left p-2.5 whitespace-nowrap min-w-[90px]">{t('dataSources.colPort')}</th>
              <th className="text-center p-2.5 whitespace-nowrap w-[56px]">{t('dataSources.colTls')}</th>
              <th className="text-left p-2.5 whitespace-nowrap min-w-[128px]">{t('dataSources.colApiKey')}</th>
              <th className="text-left p-2.5 whitespace-nowrap min-w-[196px]">{t('dataSources.colStatus')}</th>
              <th className="text-right p-2.5 whitespace-nowrap min-w-[136px]">{t('dataSources.colActions')}</th>
            </tr>
          </thead>
          <tbody>
            {nodes.map((n, i) => (
              <tr key={n.id || i} className="border-t border-slate-800/80">
                <td className="p-2">
                  <input
                    className={`${inputCls} font-mono`}
                    value={n.id}
                    onChange={(e) => update(i, { id: e.target.value })}
                  />
                </td>
                <td className="p-2">
                  <input
                    className={inputCls}
                    value={n.name}
                    onChange={(e) => update(i, { name: e.target.value })}
                  />
                </td>
                <td className="p-2">
                  <input
                    className={`${inputCls} font-mono`}
                    value={n.host}
                    onChange={(e) => update(i, { host: e.target.value })}
                  />
                </td>
                <td className="p-2">
                  <input
                    type="number"
                    min={1}
                    max={65535}
                    className={`${inputCls} min-w-[74px] font-telemetry`}
                    value={n.port || 0}
                    onChange={(e) => update(i, { port: parseInt(e.target.value, 10) || 0 })}
                  />
                </td>
                <td className="p-2 text-center">
                  <input
                    type="checkbox"
                    checked={!!n.secure}
                    onChange={(e) => update(i, { secure: e.target.checked })}
                  />
                </td>
                <td className="p-2">
                  <input
                    type="password"
                    autoComplete="off"
                    className={inputCls}
                    value={n.api_key ?? ''}
                    placeholder={t('dataSources.apiKeyPlaceholder')}
                    onChange={(e) => update(i, { api_key: e.target.value })}
                  />
                </td>
                <td className="p-2">
                  <StatusBadge
                    r={probe[n.id]}
                    tOnline={t('dataSources.online')}
                    tOffline={t('dataSources.offline')}
                  />
                </td>
                <td className="p-2 text-right whitespace-nowrap space-x-1.5">
                  <button
                    type="button"
                    disabled={busy === n.id}
                    onClick={() => testOne(n)}
                    className="h-8 px-2.5 rounded-md bg-sky-900/70 hover:bg-sky-800 text-sky-200 disabled:opacity-50"
                  >
                    {t('dataSources.test')}
                  </button>
                  <button
                    type="button"
                    onClick={() => remove(i)}
                    className="h-8 px-2.5 rounded-md bg-rose-950/70 hover:bg-rose-900/80 text-rose-300"
                  >
                    {t('dataSources.delete')}
                  </button>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </section>
  )
}
