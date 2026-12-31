import { useEffect, useState } from 'react'
import { ShieldCheck, Eye, Trash2 } from 'lucide-react'
import { isWailsRuntime, smartCleanerApi } from '../services/api'
import { useAppStore } from '../stores/useAppStore'
import type { CleanupPreview } from '../types/models'
import { formatBytes } from '../utils/format'

export function CleanupPage() {
  const { pendingCleanupPaths, clearPendingCleanupPaths, refreshSystemInfo } = useAppStore()
  const [pathsText, setPathsText] = useState('')
  const [preview, setPreview] = useState<CleanupPreview | null>(null)
  const [confirmed, setConfirmed] = useState(false)
  const [message, setMessage] = useState<string | null>(null)
  const wailsAvailable = isWailsRuntime()

  useEffect(() => {
    if (pendingCleanupPaths.length > 0) {
      setPathsText(pendingCleanupPaths.join('\n'))
      clearPendingCleanupPaths()
    }
  }, [pendingCleanupPaths, clearPendingCleanupPaths])

  const parsedPaths = () =>
    pathsText
      .split('\n')
      .map((l) => l.trim())
      .filter(Boolean)

  const handlePreview = async () => {
    setMessage(null)
    setConfirmed(false)
    const paths = parsedPaths()
    if (paths.length === 0) {
      setPreview(null)
      return
    }
    const result = await smartCleanerApi.previewCleanup(paths)
    setPreview(result)
  }

  const handleExecute = async () => {
    if (!confirmed || !preview) return
    const allowedPaths = preview.items.filter((i) => i.allowed).map((i) => i.path)
    if (allowedPaths.length === 0) return

    const res = await smartCleanerApi.requestCleanup(allowedPaths, true)
    if (res) {
      setMessage(
        `Operación completada: ${res.fileCount} archivo(s) enviados a la Papelera de reciclaje (${formatBytes(res.bytesAffected)}).`,
      )
      setPreview(null)
      setConfirmed(false)
      setPathsText('')
      void refreshSystemInfo()
    }
  }

  return (
    <div className="space-y-6">
      <div>
        <h2 className="text-2xl font-semibold tracking-tight">Limpieza segura</h2>
        <p className="text-sm text-[var(--text-secondary)]">
          Vista previa y envío a la Papelera de reciclaje con autorización explícita obligatoria.
        </p>
      </div>

      <div className="rounded-xl border border-emerald-500/30 bg-emerald-500/10 p-4 flex items-start gap-3">
        <ShieldCheck className="h-5 w-5 text-emerald-400 shrink-0 mt-0.5" />
        <p className="text-xs text-[var(--text-secondary)]">
          La eliminación permanente está deshabilitada por seguridad. Todos los archivos permitidos se
          envían únicamente a la <strong>Papelera de reciclaje</strong> de Windows.
        </p>
      </div>

      <div className="rounded-xl border border-[var(--border-color)] bg-[var(--bg-secondary)] p-5 space-y-4">
        <div className="flex flex-wrap items-center justify-between gap-3">
          <h3 className="text-sm font-semibold">Preparar vista previa</h3>
          <span className="rounded-lg border border-[var(--border-color)] bg-[var(--bg-tertiary)] px-3 py-1.5 text-xs text-[var(--text-secondary)]">
            Destino: Papelera de reciclaje (Windows)
          </span>
        </div>

        <textarea
          rows={4}
          value={pathsText}
          onChange={(e) => setPathsText(e.target.value)}
          placeholder="Ingresa una ruta de archivo por línea..."
          className="w-full rounded-lg border border-[var(--border-color)] bg-[var(--bg-tertiary)] p-3 text-sm font-mono text-[var(--text-primary)] placeholder:text-[var(--text-muted)]"
        />

        <div className="flex gap-2">
          <button
            onClick={() => void handlePreview()}
            disabled={!wailsAvailable || parsedPaths().length === 0}
            className="flex items-center gap-2 rounded-lg bg-blue-600 px-4 py-2 text-sm font-medium text-white disabled:opacity-60 disabled:cursor-not-allowed hover:bg-blue-500"
          >
            <Eye className="h-4 w-4" /> Vista previa
          </button>
        </div>

        {preview && (
          <div className="rounded-lg border border-[var(--border-color)] bg-[var(--bg-tertiary)] p-4 space-y-3">
            <div className="text-xs text-[var(--text-secondary)]">
              Evaluados: <strong>{preview.items.length}</strong> · Bloqueados:{' '}
              <strong>{preview.blockedCount}</strong> · Total permitido:{' '}
              <strong>{formatBytes(preview.totalBytes)}</strong>
            </div>

            <ul className="max-h-40 space-y-1 overflow-y-auto text-xs">
              {preview.items.map((item) => (
                <li key={item.path} className="flex items-center justify-between gap-2">
                  <span className="truncate font-mono">{item.path}</span>
                  <span className={item.allowed ? 'text-emerald-400' : 'text-red-400'}>
                    {item.allowed ? formatBytes(item.sizeBytes) : item.reason ?? 'Bloqueado'}
                  </span>
                </li>
              ))}
            </ul>

            <label className="flex items-center gap-2 text-xs text-[var(--text-primary)]">
              <input
                type="checkbox"
                checked={confirmed}
                onChange={(e) => setConfirmed(e.target.checked)}
                className="accent-blue-600"
              />
              Confirmo explícitamente enviar los archivos permitidos a la Papelera de reciclaje.
            </label>

            <button
              onClick={() => void handleExecute()}
              disabled={!confirmed}
              className="flex items-center gap-2 rounded-lg bg-red-600 px-4 py-2 text-sm font-medium text-white disabled:opacity-60 disabled:cursor-not-allowed hover:bg-red-500"
            >
              <Trash2 className="h-4 w-4" /> Enviar a la Papelera
            </button>
          </div>
        )}

        {message && (
          <div className="rounded-lg border border-blue-500/30 bg-blue-500/10 p-3 text-xs text-blue-300">
            {message}
          </div>
        )}
      </div>
    </div>
  )
}
