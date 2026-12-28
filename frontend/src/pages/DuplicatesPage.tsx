import { useNavigate } from 'react-router-dom'
import { Trash2 } from 'lucide-react'
import type { ColumnDef } from '@tanstack/react-table'
import { DataTable } from '../components/ui/DataTable'
import { useAppStore } from '../stores/useAppStore'
import type { DuplicateGroup } from '../types/models'
import { formatBytes } from '../utils/format'

const columns: ColumnDef<DuplicateGroup, unknown>[] = [
  {
    accessorKey: 'sha256',
    header: 'SHA-256',
    cell: ({ getValue }) => (
      <span className="font-mono text-xs text-[var(--text-secondary)]">
        {String(getValue()).slice(0, 16)}…
      </span>
    ),
  },
  { accessorKey: 'fileCount', header: 'Copias' },
  {
    accessorKey: 'sizeBytes',
    header: 'Tamaño unitario',
    cell: ({ getValue }) => formatBytes(Number(getValue())),
  },
  {
    accessorKey: 'recoverableBytes',
    header: 'Recuperable',
    cell: ({ getValue }) => (
      <span className="font-medium text-emerald-400">{formatBytes(Number(getValue()))}</span>
    ),
  },
  {
    accessorKey: 'filePaths',
    header: 'Ubicaciones',
    cell: ({ getValue }) => (
      <span className="text-xs text-[var(--text-secondary)]">
        {(getValue() as string[]).join(' · ')}
      </span>
    ),
  },
]

export function DuplicatesPage() {
  const { duplicates, isDemoData, addPathsToCleanup } = useAppStore()
  const navigate = useNavigate()
  const totalBytes = duplicates.reduce((acc, g) => acc + g.recoverableBytes, 0)

  const handleSendToCleanup = () => {
    // Keep the first copy of each group safe; only queue extra copies.
    const extraCopies = duplicates.flatMap((g) => g.filePaths.slice(1))
    addPathsToCleanup(extraCopies)
    navigate('/cleanup')
  }

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <div>
          <h2 className="text-2xl font-semibold tracking-tight">Archivos duplicados</h2>
          <p className="text-sm text-[var(--text-secondary)]">
            Comparación inicial por tamaño seguida de verificación criptográfica SHA-256.
            {isDemoData ? ' Datos de demostración.' : ''}
          </p>
        </div>
        <div className="flex items-center gap-3">
          <div className="rounded-lg border border-[var(--border-color)] bg-[var(--bg-secondary)] px-3 py-1.5 text-xs">
            Espacio recuperable:{' '}
            <strong className="text-emerald-400">{formatBytes(totalBytes)}</strong>
          </div>
          <button
            onClick={handleSendToCleanup}
            disabled={duplicates.length === 0}
            className="flex items-center gap-2 rounded-lg bg-blue-600 px-3 py-2 text-xs font-medium text-white disabled:opacity-60 hover:bg-blue-500"
          >
            <Trash2 className="h-3.5 w-3.5" /> Enviar copias a Limpieza
          </button>
        </div>
      </div>
      <DataTable data={duplicates} columns={columns} searchPlaceholder="Buscar por hash o ruta..." />
    </div>
  )
}
