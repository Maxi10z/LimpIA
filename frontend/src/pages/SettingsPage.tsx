import { useAppStore } from '../stores/useAppStore'

export function SettingsPage() {
  const { theme, settings, updateSettings } = useAppStore()

  const minMB = Math.round(settings.minLargeFileBytes / (1024 * 1024))

  return (
    <div className="space-y-6 max-w-2xl">
      <div>
        <h2 className="text-2xl font-semibold tracking-tight">Configuración</h2>
        <p className="text-sm text-[var(--text-secondary)]">
          Preferencias de análisis, tema y directorios protegidos.
        </p>
      </div>

      <div className="rounded-xl border border-[var(--border-color)] bg-[var(--bg-secondary)] p-5 space-y-5">
        <div className="flex items-center justify-between">
          <div>
            <h3 className="text-sm font-medium">Apariencia</h3>
            <p className="text-xs text-[var(--text-muted)]">Alterna entre tema oscuro y claro.</p>
          </div>
          <button
            onClick={() => void updateSettings({ theme: theme === 'dark' ? 'light' : 'dark' })}
            className="rounded-lg border border-[var(--border-color)] bg-[var(--bg-tertiary)] px-3 py-1.5 text-sm font-medium"
          >
            {theme === 'dark' ? 'Oscuro' : 'Claro'}
          </button>
        </div>

        <div className="border-t border-[var(--border-color)] pt-4 space-y-3">
          <h3 className="text-sm font-medium">Umbrales de análisis</h3>
          <div className="grid gap-4 sm:grid-cols-2">
            <label className="space-y-1 text-xs text-[var(--text-secondary)]">
              <span>Archivos grandes (MB)</span>
              <input
                type="number"
                min={1}
                value={minMB}
                onChange={(e) =>
                  void updateSettings({
                    minLargeFileBytes: Math.max(1, Number(e.target.value)) * 1024 * 1024,
                  })
                }
                className="w-full rounded-lg border border-[var(--border-color)] bg-[var(--bg-tertiary)] px-3 py-1.5 text-sm text-[var(--text-primary)]"
              />
            </label>
            <label className="space-y-1 text-xs text-[var(--text-secondary)]">
              <span>Archivos antiguos (días)</span>
              <input
                type="number"
                min={1}
                value={settings.oldFileThresholdDays}
                onChange={(e) =>
                  void updateSettings({
                    oldFileThresholdDays: Math.max(1, Number(e.target.value)),
                  })
                }
                className="w-full rounded-lg border border-[var(--border-color)] bg-[var(--bg-tertiary)] px-3 py-1.5 text-sm text-[var(--text-primary)]"
              />
            </label>
          </div>
        </div>
      </div>
    </div>
  )
}
