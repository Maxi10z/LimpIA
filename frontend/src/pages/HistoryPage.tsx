import type { ColumnDef } from '@tanstack/react-table'
import { DataTable } from '../components/ui/DataTable'
import { DEMO_HISTORY } from '../services/demoData'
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
  return (
    <div className="space-y-6">
      <div>
        <h2 className="text-2xl font-semibold tracking-tight">Historial</h2>
        <p className="text-sm text-[var(--text-secondary)]">
          Registro de análisis y operaciones de limpieza almacenado en SQLite. Datos de demostración.
        </p>
      </div>
      <DataTable data={DEMO_HISTORY} columns={columns} searchPlaceholder="Filtrar historial..." />
    </div>
  )
}
