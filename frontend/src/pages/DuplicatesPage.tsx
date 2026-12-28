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
  const { duplicates, isDemoData } = useAppStore()
  return (
    <div className="space-y-6">
      <div>
        <h2 className="text-2xl font-semibold tracking-tight">Archivos duplicados</h2>
        <p className="text-sm text-[var(--text-secondary)]">
          Comparación inicial por tamaño seguida de verificación criptográfica SHA-256.
          {isDemoData ? ' Datos de demostración.' : ''}
        </p>
      </div>
      <DataTable data={duplicates} columns={columns} searchPlaceholder="Buscar por hash o ruta..." />
    </div>
  )
}
