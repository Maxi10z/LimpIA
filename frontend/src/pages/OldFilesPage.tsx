import type { ColumnDef } from '@tanstack/react-table'
import { DataTable } from '../components/ui/DataTable'
import { useAppStore } from '../stores/useAppStore'
import type { FileEntry } from '../types/models'
import { formatBytes, formatDate } from '../utils/format'

const columns: ColumnDef<FileEntry, unknown>[] = [
  { accessorKey: 'name', header: 'Nombre' },
  { accessorKey: 'path', header: 'Ruta' },
  {
    accessorKey: 'sizeBytes',
    header: 'Tamaño',
    cell: ({ getValue }) => formatBytes(Number(getValue())),
  },
  {
    accessorKey: 'modifiedAt',
    header: 'Última modificación',
    cell: ({ getValue }) => formatDate(String(getValue())),
  },
]

export function OldFilesPage() {
  const { oldFiles, settings, isDemoData } = useAppStore()
  return (
    <div className="space-y-6">
      <div>
        <h2 className="text-2xl font-semibold tracking-tight">Archivos antiguos</h2>
        <p className="text-sm text-[var(--text-secondary)]">
          Archivos sin modificaciones en los últimos {settings.oldFileThresholdDays} días.
          {isDemoData ? ' Datos de demostración.' : ''}
        </p>
      </div>
      <DataTable data={oldFiles} columns={columns} searchPlaceholder="Buscar archivos antiguos..." />
    </div>
  )
}
