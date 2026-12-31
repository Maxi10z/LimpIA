import type { ColumnDef } from '@tanstack/react-table'
import type { FileEntry } from '../types/models'
import { formatBytes, formatDate } from './format'

export const fileTableColumns: ColumnDef<FileEntry, unknown>[] = [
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
