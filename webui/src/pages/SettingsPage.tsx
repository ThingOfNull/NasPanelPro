import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { IconSave } from '../components/Icons'
import { validateLayoutConfig } from '../layoutValidate'
import DataSourcesSection from '../settings/DataSourcesSection'
import LayoutHardwareSection from '../settings/LayoutHardwareSection'
import { useAppStore } from '../store/appStore'

export default function SettingsPage() {
  const { t } = useTranslation()
  const { saveNodes, saveLayout, setStatus } = useAppStore()
  const [saving, setSaving] = useState(false)

  const saveAll = async () => {
    const l = useAppStore.getState().layout
    if (l) {
      const err = validateLayoutConfig(l)
      if (err) {
        setStatus(err, 'error')
        return
      }
    }
    setSaving(true)
    try {
      await saveNodes()
      await saveLayout()
      setStatus(t('settings.savedAll'), 'ok')
    } catch (e) {
      setStatus(t('settings.saveFailed', { msg: String(e) }), 'error')
    } finally {
      setSaving(false)
    }
  }

  return (
    <div className="max-w-5xl mx-auto p-5 space-y-6">
      <div className="flex items-center justify-between gap-4">
        <h1 className="text-xl font-bold text-slate-100">{t('settings.title')}</h1>
        <button
          type="button"
          disabled={saving}
          onClick={saveAll}
          className="px-4 py-2 rounded-lg bg-emerald-600 hover:bg-emerald-500 text-xs font-semibold text-white flex items-center gap-1.5 disabled:opacity-50 shadow-lg"
        >
          <IconSave size={14} />
          {t('settings.saveAll')}
        </button>
      </div>
      <DataSourcesSection />
      <LayoutHardwareSection />
    </div>
  )
}
