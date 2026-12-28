import { useState } from 'react'
import { FolderSearch } from 'lucide-react'
import type { ColumnDef } from '@tanstack/react-table'
import { DataTable } from '../components/ui/DataTable'
import { useAppStore } from '../stores/useAppStore'
import { isWailsRuntime, smartCleanerApi } from '../services/api'
import { formatDate } from '../utils/format'

interface EmptyFolderRow {
  path: string
  modifiedAt: string
}

const columns: ColumnDef<EmptyFolderRow, unknown>[] = [
  { accessorKey: 'path', header: 'Ruta' },
  {
    accessorKey: 'modifiedAt',
    header: 'Última modificación',
    cell: ({ getValue }) => formatDate(String(getValue())),
  },
]

export function EmptyFoldersPage() {
  const { systemInfo } = useAppStore()
  const [folders, setFolders] = useState<EmptyFolderRow[]>([])
  const [loading, setLoading] = useState(false)
  const wailsAvailable = isWailsRuntime()

  const handleScan = async () => {
    setLoading(true)
    try {
      const roots = systemInfo.drives.map((d) => d.mountpoint)
      const result = await smartCleanerApi.findEmptyFolders(roots)
      setFolders(result ?? [])
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <div>
          <h2 className="text-2xl font-semibold tracking-tight">Carpetas vacías</h2>
          <p className="text-sm text-[var(--text-secondary)]">
            Directorios sin contenido detectados de forma segura (sin modificar archivos).
          </p>
        </div>
        <button
          onClick={() => void handleScan()}
          disabled={!wailsAvailable || loading}
          className="flex items-center gap-2 rounded-lg bg-blue-600 px-4 py-2 text-sm font-medium text-white disabled:opacity-60 disabled:cursor-not-allowed hover:bg-blue-500"
        >
          <FolderSearch className="h-4 w-4" />
          {loading ? 'Buscando...' : 'Buscar carpetas vacías'}
        </button>
      </div>

      <DataTable
        data={folders}
        columns={columns}
        searchPlaceholder="Filtrar carpetas vacías por ruta..."
      />
    </div>
  )
}
