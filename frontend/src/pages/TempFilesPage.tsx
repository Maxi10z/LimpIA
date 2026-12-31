import { useCallback, useEffect, useMemo, useState } from 'react'
import { Copy, Eraser, Loader2, RefreshCw, ShieldCheck, Trash2, Search } from 'lucide-react'
import { isWailsRuntime, smartCleanerApi } from '../services/api'
import { useAppStore } from '../stores/useAppStore'
import type { FileEntry } from '../types/models'
import { formatBytes } from '../utils/format'

export function TempFilesPage() {
  const refreshSystemInfo = useAppStore((s) => s.refreshSystemInfo)
  const [files, setFiles] = useState<FileEntry[]>([])
  const [locations, setLocations] = useState<string[]>([])
  const [selected, setSelected] = useState<Set<string>>(new Set())
  const [filter, setFilter] = useState('')
  const [loading, setLoading] = useState(false)
  const [cleaning, setCleaning] = useState(false)
  const [cleaningLabel, setCleaningLabel] = useState('')
  const [message, setMessage] = useState<{ type: 'ok' | 'err'; text: string } | null>(null)
  const wailsAvailable = isWailsRuntime()

  const loadTemps = useCallback(async () => {
    setLoading(true)
    setMessage(null)
    try {
      const [locs, entries] = await Promise.all([
        smartCleanerApi.getTempLocations(),
        smartCleanerApi.scanTempFiles(0),
      ])
      setLocations(locs ?? [])
      setFiles(entries ?? [])
      setSelected(new Set())
    } catch (err) {
      setMessage({
        type: 'err',
        text: err instanceof Error ? err.message : 'No se pudieron cargar los archivos temporales.',
      })
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => {
    if (wailsAvailable) {
      void loadTemps()
    }
  }, [wailsAvailable, loadTemps])

  const filtered = useMemo(() => {
    const q = filter.trim().toLowerCase()
    if (!q) return files
    return files.filter(
      (f) => f.name.toLowerCase().includes(q) || f.path.toLowerCase().includes(q),
    )
  }, [files, filter])

  const totalBytes = useMemo(() => files.reduce((acc, f) => acc + f.sizeBytes, 0), [files])
  const selectedBytes = useMemo(
    () => files.filter((f) => selected.has(f.path)).reduce((acc, f) => acc + f.sizeBytes, 0),
    [files, selected],
  )

  const toggleOne = (path: string) => {
    setSelected((prev) => {
      const next = new Set(prev)
      if (next.has(path)) {
        next.delete(path)
      } else {
        next.add(path)
      }
      return next
    })
  }

  const toggleAll = () => {
    if (selected.size === filtered.length && filtered.length > 0) {
      setSelected(new Set())
    } else {
      setSelected(new Set(filtered.map((f) => f.path)))
    }
  }

  const handleCleanup = async (action: 'quarantine' | 'recycle_bin') => {
    if (selected.size === 0) return
    const dest = action === 'quarantine' ? 'cuarentena' : 'la Papelera de reciclaje'
    setCleaning(true)
    setCleaningLabel(`Enviando ${selected.size.toLocaleString('es-ES')} archivo(s) a ${dest}...`)
    setMessage(null)
    try {
      const history = await smartCleanerApi.requestCleanup(Array.from(selected), action, true)
      const count = history?.fileCount ?? 0
      const bytes = history?.bytesAffected ?? 0
      setMessage({
        type: 'ok',
        text: `Se movieron ${count} archivo(s) (${formatBytes(bytes)}) a ${dest}.`,
      })
      await loadTemps()
      void refreshSystemInfo()
    } catch (err) {
      setMessage({
        type: 'err',
        text: err instanceof Error ? err.message : 'No se pudo completar la limpieza.',
      })
    } finally {
      setCleaning(false)
      setCleaningLabel('')
    }
  }

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <div>
          <h2 className="text-2xl font-semibold tracking-tight">Archivos temporales</h2>
          <p className="text-sm text-[var(--text-secondary)]">
            Carga directa de `%TEMP%`, `Windows\Temp`, `Prefetch`, caché de Windows Update y
            `CrashDumps`.
          </p>
        </div>
        <div className="flex flex-wrap gap-2">
          <button
            onClick={() => {
              const target =
                selected.size > 0
                  ? Array.from(selected)
                  : filtered.map((f) => f.path)
              if (target.length === 0) return
              void navigator.clipboard.writeText(target.join('\n')).then(() => {
                setMessage({
                  type: 'ok',
                  text: `Se copiaron ${target.length.toLocaleString('es-ES')} ruta(s) al portapapeles. Pégalas en el chat "¿Es seguro borrar?".`,
                })
              })
            }}
            disabled={!wailsAvailable || filtered.length === 0}
            className="flex items-center gap-2 rounded-lg border border-[var(--border-color)] bg-[var(--bg-secondary)] px-3 py-2 text-sm font-medium hover:bg-[var(--bg-tertiary)] disabled:opacity-60"
          >
            <Copy className="h-4 w-4" />
            {selected.size > 0 ? `Copiar ${selected.size} rutas` : 'Copiar todas las rutas'}
          </button>
          <button
            onClick={() => void loadTemps()}
            disabled={!wailsAvailable || loading || cleaning}
            className="flex items-center gap-2 rounded-lg border border-[var(--border-color)] bg-[var(--bg-secondary)] px-3 py-2 text-sm font-medium hover:bg-[var(--bg-tertiary)] disabled:opacity-60"
          >
            <RefreshCw className={`h-4 w-4 ${loading ? 'animate-spin' : ''}`} />
            Recargar
          </button>
        </div>
      </div>

      <div className="grid gap-3 md:grid-cols-3">
        <div className="rounded-xl border border-[var(--border-color)] bg-[var(--bg-secondary)] p-4">
          <p className="text-xs text-[var(--text-muted)]">Archivos encontrados</p>
          <p className="mt-1 text-2xl font-semibold">{files.length.toLocaleString('es-ES')}</p>
        </div>
        <div className="rounded-xl border border-[var(--border-color)] bg-[var(--bg-secondary)] p-4">
          <p className="text-xs text-[var(--text-muted)]">Espacio total recuperable</p>
          <p className="mt-1 text-2xl font-semibold text-amber-400">{formatBytes(totalBytes)}</p>
        </div>
        <div className="rounded-xl border border-[var(--border-color)] bg-[var(--bg-secondary)] p-4">
          <p className="text-xs text-[var(--text-muted)]">Seleccionados</p>
          <p className="mt-1 text-2xl font-semibold text-blue-400">
            {selected.size} · {formatBytes(selectedBytes)}
          </p>
        </div>
      </div>

      {locations.length > 0 && (
        <div className="flex flex-wrap gap-2">
          {locations.map((loc) => (
            <span
              key={loc}
              className="rounded-full border border-[var(--border-color)] bg-[var(--bg-secondary)] px-3 py-1 font-mono text-[11px] text-[var(--text-secondary)]"
            >
              {loc}
            </span>
          ))}
        </div>
      )}

      {cleaning && (
        <div className="flex items-center gap-3 rounded-lg border border-blue-500/30 bg-blue-500/10 p-3 text-xs text-blue-300">
          <Loader2 className="h-4 w-4 shrink-0 animate-spin" />
          <span>{cleaningLabel || 'Procesando archivos...'}</span>
        </div>
      )}

      {message && (
        <div
          className={`rounded-lg border p-3 text-xs ${
            message.type === 'ok'
              ? 'border-emerald-500/30 bg-emerald-500/10 text-emerald-300'
              : 'border-red-500/30 bg-red-500/10 text-red-400'
          }`}
        >
          {message.text}
        </div>
      )}

      <div className="rounded-xl border border-[var(--border-color)] bg-[var(--bg-secondary)]">
        <div className="flex flex-wrap items-center justify-between gap-3 border-b border-[var(--border-color)] p-4">
          <div className="relative flex-1 min-w-[220px]">
            <Search className="absolute left-3 top-2.5 h-4 w-4 text-[var(--text-muted)]" />
            <input
              type="text"
              value={filter}
              onChange={(e) => setFilter(e.target.value)}
              placeholder="Filtrar por nombre o ruta..."
              className="w-full rounded-lg border border-[var(--border-color)] bg-[var(--bg-primary)] py-1.5 pl-9 pr-3 text-sm text-[var(--text-primary)] placeholder:text-[var(--text-muted)] focus:border-blue-500 focus:outline-none"
            />
          </div>
          <div className="flex flex-wrap gap-2">
            <button
              onClick={() => void handleCleanup('quarantine')}
              disabled={!wailsAvailable || selected.size === 0 || cleaning}
              className="flex items-center gap-2 rounded-lg border border-blue-500/40 bg-blue-500/10 px-3 py-1.5 text-xs font-medium text-blue-300 hover:bg-blue-500/20 disabled:opacity-50"
            >
              <ShieldCheck className="h-4 w-4" /> Cuarentena
            </button>
            <button
              onClick={() => void handleCleanup('recycle_bin')}
              disabled={!wailsAvailable || selected.size === 0 || cleaning}
              className="flex items-center gap-2 rounded-lg bg-red-600 px-3 py-1.5 text-xs font-medium text-white hover:bg-red-500 disabled:opacity-50"
            >
              <Trash2 className="h-4 w-4" /> Borrar (Papelera)
            </button>
          </div>
        </div>

        <div className="overflow-x-auto">
          <table className="w-full text-left text-xs">
            <thead className="border-b border-[var(--border-color)] bg-[var(--bg-tertiary)] text-[var(--text-secondary)]">
              <tr>
                <th className="w-10 px-4 py-2.5">
                  <input
                    type="checkbox"
                    checked={filtered.length > 0 && selected.size === filtered.length}
                    onChange={toggleAll}
                    className="accent-blue-600"
                  />
                </th>
                <th className="px-4 py-2.5">Archivo</th>
                <th className="px-4 py-2.5">Categoría</th>
                <th className="px-4 py-2.5 text-right">Tamaño</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-[var(--border-color)]">
              {!wailsAvailable ? (
                <tr>
                  <td colSpan={4} className="px-4 py-8 text-center text-[var(--text-muted)]">
                    Ejecuta LimpIA desde Wails para listar y limpiar los archivos temporales reales.
                  </td>
                </tr>
              ) : filtered.length === 0 ? (
                <tr>
                  <td colSpan={4} className="px-4 py-8 text-center text-[var(--text-muted)]">
                    {loading ? 'Buscando archivos temporales...' : 'No se encontraron archivos temporales.'}
                  </td>
                </tr>
              ) : (
                filtered.map((f) => (
                  <tr
                    key={f.path}
                    className="hover:bg-[var(--bg-tertiary)]/60"
                    onClick={() => toggleOne(f.path)}
                  >
                    <td className="px-4 py-2.5">
                      <input
                        type="checkbox"
                        checked={selected.has(f.path)}
                        onChange={() => toggleOne(f.path)}
                        onClick={(e) => e.stopPropagation()}
                        className="accent-blue-600"
                      />
                    </td>
                    <td className="px-4 py-2.5">
                      <div className="font-medium text-[var(--text-primary)]">{f.name}</div>
                      <div className="max-w-xl truncate font-mono text-[10px] text-[var(--text-muted)]">
                        {f.path}
                      </div>
                    </td>
                    <td className="px-4 py-2.5">
                      <span className="inline-flex items-center gap-1 rounded-full bg-amber-500/15 px-2 py-0.5 text-[10px] text-amber-300">
                        <Eraser className="h-3 w-3" />
                        {f.category === 'cache' ? 'Caché' : 'Temporal'}
                      </span>
                    </td>
                    <td className="px-4 py-2.5 text-right font-mono">{formatBytes(f.sizeBytes)}</td>
                  </tr>
                ))
              )}
            </tbody>
          </table>
        </div>
      </div>
    </div>
  )
}
