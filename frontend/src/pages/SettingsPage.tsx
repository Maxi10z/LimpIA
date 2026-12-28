import { useAppStore } from '../stores/useAppStore'

export function SettingsPage() {
  const { theme, toggleTheme } = useAppStore()

  return (
    <div className="space-y-6 max-w-2xl">
      <div>
        <h2 className="text-2xl font-semibold tracking-tight">Configuración</h2>
        <p className="text-sm text-[var(--text-secondary)]">
          Preferencias de análisis, tema y directorios protegidos.
        </p>
      </div>

      <div className="rounded-xl border border-[var(--border-color)] bg-[var(--bg-secondary)] p-5 space-y-4">
        <div className="flex items-center justify-between">
          <div>
            <h3 className="text-sm font-medium">Apariencia</h3>
            <p className="text-xs text-[var(--text-muted)]">Alterna entre tema oscuro y claro.</p>
          </div>
          <button
            onClick={toggleTheme}
            className="rounded-lg border border-[var(--border-color)] bg-[var(--bg-tertiary)] px-3 py-1.5 text-sm font-medium"
          >
            {theme === 'dark' ? 'Oscuro' : 'Claro'}
          </button>
        </div>

        <div className="border-t border-[var(--border-color)] pt-4 space-y-2">
          <h3 className="text-sm font-medium">Umbrales predeterminados</h3>
          <p className="text-xs text-[var(--text-muted)]">
            Archivos grandes: &gt;= 100 MB · Archivos antiguos: &gt; 180 días · Acción por defecto: Cuarentena.
          </p>
        </div>
      </div>
    </div>
  )
}
