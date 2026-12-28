import type { ColumnDef } from '@tanstack/react-table'
import { DataTable } from '../components/ui/DataTable'
import { useAppStore } from '../stores/useAppStore'
import type { ScanHistory } from '../types/models'
import { formatBytes, formatDate } from '../utils/format'

const columns: ColumnDef<ScanHistory, unknown>[] = [
  {
    accessorKey: 'startedAt',
    header: 'Inicio',
    cell: ({ getValue }) => formatDate(String(getValue())),
  },
  { accessorKey: 'status', header: 'Estado' },
  { accessorKey: 'filesFound', header: 'Archivos' },
  { accessorKey: 'duplicatesFound', header: 'Duplicados' },
  {
    accessorKey: 'recoverableBytes',
    header: 'Recuperable',
    cell: ({ getValue }) => formatBytes(Number(getValue())),
  },
]

export function HistoryPage() {
  const { scanHistory, isDemoData } = useAppStore()
  return (
    <div className="space-y-6">
      <div>
        <h2 className="text-2xl font-semibold tracking-tight">Historial</h2>
        <p className="text-sm text-[var(--text-secondary)]">
          Registro de análisis y operaciones de limpieza almacenado en SQLite.
          {isDemoData ? ' Datos de demostración.' : ''}
        </p>
      </div>
      <DataTable data={scanHistory} columns={columns} searchPlaceholder="Filtrar historial..." />
    </div>
  )
}
