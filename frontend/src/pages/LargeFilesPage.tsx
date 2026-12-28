import type { ColumnDef } from '@tanstack/react-table'
import { DataTable } from '../components/ui/DataTable'
import { DEMO_LARGE_FILES } from '../services/demoData'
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

export function LargeFilesPage() {
  return (
    <div className="space-y-6">
      <div>
        <h2 className="text-2xl font-semibold tracking-tight">Archivos grandes</h2>
        <p className="text-sm text-[var(--text-secondary)]">
          Archivos que superan el umbral configurado (100 MB por defecto). Datos de demostración.
        </p>
      </div>
      <DataTable data={DEMO_LARGE_FILES} columns={columns} searchPlaceholder="Filtrar por nombre o ruta..." />
    </div>
  )
}
