import { Play, Square, ShieldAlert } from 'lucide-react'
import { useAppStore } from '../stores/useAppStore'

export function ScanPage() {
  const { systemInfo, scanProgress } = useAppStore()

  return (
    <div className="space-y-6">
      <div>
        <h2 className="text-2xl font-semibold tracking-tight">Análisis del sistema</h2>
        <p className="text-sm text-[var(--text-secondary)]">
          Escaneo de solo lectura con protección de directorios críticos y soporte de cancelación.
        </p>
      </div>

      <div className="rounded-xl border border-[var(--border-color)] bg-[var(--bg-secondary)] p-5 space-y-4">
        <div className="flex flex-wrap items-center justify-between gap-4">
          <div>
            <h3 className="text-sm font-semibold">Unidades disponibles</h3>
            <p className="text-xs text-[var(--text-muted)]">
              Nunca se eliminarán archivos durante un análisis.
            </p>
          </div>
          <div className="flex gap-2">
            <button
              disabled
              className="flex items-center gap-2 rounded-lg bg-blue-600 px-4 py-2 text-sm font-medium text-white opacity-60 cursor-not-allowed"
            >
              <Play className="h-4 w-4" /> Iniciar escaneo
            </button>
            <button
              disabled
              className="flex items-center gap-2 rounded-lg border border-[var(--border-color)] px-4 py-2 text-sm font-medium text-[var(--text-secondary)] opacity-60 cursor-not-allowed"
            >
              <Square className="h-4 w-4" /> Cancelar
            </button>
          </div>
        </div>

        <div className="grid gap-3 md:grid-cols-2">
          {systemInfo.drives.map((d) => (
            <div
              key={d.device}
              className="rounded-lg border border-[var(--border-color)] bg-[var(--bg-tertiary)] p-4"
            >
              <div className="flex items-center justify-between">
                <span className="font-semibold">{d.device}</span>
                <span className="text-xs text-[var(--text-muted)]">{d.fstype}</span>
              </div>
              <div className="mt-2 h-2 w-full overflow-hidden rounded-full bg-slate-700/50">
                <div
                  className="h-full rounded-full bg-blue-500"
                  style={{ width: `${Math.min(100, d.usedPercent)}%` }}
                />
              </div>
              <p className="mt-1.5 text-xs text-[var(--text-secondary)]">
                {d.usedPercent.toFixed(1)}% utilizado
              </p>
            </div>
          ))}
        </div>

        <div className="flex items-start gap-3 rounded-lg border border-blue-500/30 bg-blue-500/10 p-3 text-xs text-blue-300">
          <ShieldAlert className="mt-0.5 h-4 w-4 shrink-0" />
          <span>
            Estado actual: {scanProgress ? scanProgress.status : 'En espera'}. La ejecución en tiempo real se activa al enlazar con el binario Wails v3.
          </span>
        </div>
      </div>
    </div>
  )
}
