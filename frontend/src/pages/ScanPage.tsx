import { useEffect, useState } from 'react'
import { Play, Square, ShieldAlert, FolderPlus, X, Sparkles } from 'lucide-react'
import { useAppStore } from '../stores/useAppStore'
import { isWailsRuntime, smartCleanerApi } from '../services/api'
import { formatBytes } from '../utils/format'

export function ScanPage() {
  const { systemInfo, scanProgress, settings, refreshSystemInfo } = useAppStore()
  const [selectedDrives, setSelectedDrives] = useState<string[]>([])
  const [customFolders, setCustomFolders] = useState<string[]>([])
  const [error, setError] = useState<string | null>(null)
  const wailsAvailable = isWailsRuntime()
  const isRunning = scanProgress?.status === 'running'

  useEffect(() => {
    void refreshSystemInfo()
    const onFocus = () => {
      void refreshSystemInfo()
    }
    window.addEventListener('focus', onFocus)
    return () => window.removeEventListener('focus', onFocus)
  }, [refreshSystemInfo])

  const toggleDrive = (mountpoint: string) => {
    setSelectedDrives((prev) =>
      prev.includes(mountpoint) ? prev.filter((p) => p !== mountpoint) : [...prev, mountpoint],
    )
  }

  const handlePickFolder = async () => {
    setError(null)
    try {
      const folder = await smartCleanerApi.selectFolder()
      if (folder && !customFolders.includes(folder)) {
        setCustomFolders((prev) => [...prev, folder])
      }
    } catch (err) {
      setError(err instanceof Error ? err.message : 'No se pudo abrir el selector de carpetas.')
    }
  }

  const handleAddTempLocations = async () => {
    setError(null)
    try {
      const tempDirs = await smartCleanerApi.getTempLocations()
      if (tempDirs && tempDirs.length > 0) {
        setCustomFolders((prev) => {
          const next = [...prev]
          for (const dir of tempDirs) {
            if (!next.includes(dir)) {
              next.push(dir)
            }
          }
          return next
        })
      }
    } catch (err) {
      setError(
        err instanceof Error
          ? err.message
          : 'No se pudieron obtener las carpetas temporales de Windows.',
      )
    }
  }

  const removeFolder = (folder: string) => {
    setCustomFolders((prev) => prev.filter((f) => f !== folder))
  }

  const handleStart = async () => {
    setError(null)
    const combined = [...selectedDrives, ...customFolders]
    const roots = combined.length > 0 ? combined : systemInfo.drives.map((d) => d.mountpoint)
    try {
      await smartCleanerApi.startScan(
        roots,
        [],
        settings.minLargeFileBytes,
        settings.oldFileThresholdDays,
      )
    } catch (err) {
      setError(err instanceof Error ? err.message : 'No se pudo iniciar el escaneo.')
    }
  }

  const handleCancel = async () => {
    setError(null)
    try {
      await smartCleanerApi.cancelScan()
    } catch (err) {
      setError(err instanceof Error ? err.message : 'No se pudo cancelar el escaneo.')
    }
  }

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
            <h3 className="text-sm font-semibold">Unidades y carpetas</h3>
            <p className="text-xs text-[var(--text-muted)]">
              Nunca se eliminarán archivos durante un análisis.
            </p>
          </div>
          <div className="flex flex-wrap gap-2">
            <button
              onClick={() => void handleAddTempLocations()}
              disabled={!wailsAvailable || isRunning}
              className="flex items-center gap-2 rounded-lg border border-amber-500/40 bg-amber-500/10 px-3 py-2 text-sm font-medium text-amber-300 disabled:opacity-60 disabled:cursor-not-allowed hover:bg-amber-500/20"
            >
              <Sparkles className="h-4 w-4" /> Temporales (%TEMP%, Prefetch)
            </button>
            <button
              onClick={() => void handlePickFolder()}
              disabled={!wailsAvailable || isRunning}
              className="flex items-center gap-2 rounded-lg border border-[var(--border-color)] bg-[var(--bg-tertiary)] px-3 py-2 text-sm font-medium text-[var(--text-primary)] disabled:opacity-60 disabled:cursor-not-allowed hover:bg-[var(--bg-primary)]"
            >
              <FolderPlus className="h-4 w-4" /> Seleccionar carpeta
            </button>
            <button
              onClick={() => void handleStart()}
              disabled={!wailsAvailable || isRunning}
              className="flex items-center gap-2 rounded-lg bg-blue-600 px-4 py-2 text-sm font-medium text-white disabled:opacity-60 disabled:cursor-not-allowed hover:bg-blue-500"
            >
              <Play className="h-4 w-4" /> Iniciar escaneo
            </button>
            <button
              onClick={() => void handleCancel()}
              disabled={!wailsAvailable || !isRunning}
              className="flex items-center gap-2 rounded-lg border border-[var(--border-color)] px-4 py-2 text-sm font-medium text-[var(--text-secondary)] disabled:opacity-60 disabled:cursor-not-allowed hover:bg-[var(--bg-tertiary)]"
            >
              <Square className="h-4 w-4" /> Cancelar
            </button>
          </div>
        </div>

        <div className="grid gap-3 md:grid-cols-2">
          {systemInfo.drives.map((d) => {
            const checked = selectedDrives.includes(d.mountpoint)
            return (
              <label
                key={d.device}
                className={`cursor-pointer rounded-lg border p-4 transition-colors ${
                  checked
                    ? 'border-blue-500 bg-blue-500/10'
                    : 'border-[var(--border-color)] bg-[var(--bg-tertiary)]'
                }`}
              >
                <div className="flex items-center justify-between">
                  <div className="flex items-center gap-2">
                    <input
                      type="checkbox"
                      checked={checked}
                      onChange={() => toggleDrive(d.mountpoint)}
                      className="accent-blue-600"
                    />
                    <span className="font-semibold">{d.device}</span>
                  </div>
                  <span className="text-xs text-[var(--text-muted)]">{d.fstype}</span>
                </div>
                <div className="mt-2 h-2 w-full overflow-hidden rounded-full bg-slate-700/50">
                  <div
                    className="h-full rounded-full bg-blue-500"
                    style={{ width: `${Math.min(100, d.usedPercent)}%` }}
                  />
                </div>
                <p className="mt-1.5 text-xs text-[var(--text-secondary)]">
                  {d.usedPercent.toFixed(1)}% utilizado · {formatBytes(d.freeBytes)} libres
                </p>
              </label>
            )
          })}
        </div>

        {customFolders.length > 0 && (
          <div className="space-y-2">
            <p className="text-xs font-medium text-[var(--text-secondary)]">
              Carpetas seleccionadas ({customFolders.length})
            </p>
            <div className="flex flex-wrap gap-2">
              {customFolders.map((folder) => (
                <span
                  key={folder}
                  className="inline-flex items-center gap-1.5 rounded-full border border-blue-500/40 bg-blue-500/10 px-3 py-1 text-xs text-blue-300"
                >
                  <span className="font-mono">{folder}</span>
                  <button
                    onClick={() => removeFolder(folder)}
                    aria-label={`Quitar ${folder}`}
                    className="hover:text-white"
                  >
                    <X className="h-3.5 w-3.5" />
                  </button>
                </span>
              ))}
            </div>
          </div>
        )}

        {error && (
          <div className="rounded-lg border border-red-500/30 bg-red-500/10 p-3 text-xs text-red-400">
            {error}
          </div>
        )}

        <div className="flex items-start gap-3 rounded-lg border border-blue-500/30 bg-blue-500/10 p-3 text-xs text-blue-300">
          <ShieldAlert className="mt-0.5 h-4 w-4 shrink-0" />
          <div className="space-y-1">
            <p>
              Estado actual: <strong>{scanProgress ? scanProgress.status : 'En espera'}</strong>
              {!wailsAvailable && ' (ejecuta la app desde Wails v3 para habilitar el escaneo real).'}
            </p>
            {scanProgress && (
              <p className="text-[var(--text-secondary)]">
                Archivos: {scanProgress.filesScanned.toLocaleString('es-ES')} · Carpetas:{' '}
                {scanProgress.dirsScanned.toLocaleString('es-ES')} · Volumen:{' '}
                {formatBytes(scanProgress.bytesScanned)}
                {scanProgress.currentPath ? ` · ${scanProgress.currentPath}` : ''}
              </p>
            )}
          </div>
        </div>
      </div>
    </div>
  )
}
