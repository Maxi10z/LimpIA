import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { Trash2 } from 'lucide-react'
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

export function LargeFilesPage() {
  const { largeFiles, settings, isDemoData, addPathsToCleanup } = useAppStore()
  const navigate = useNavigate()
  const [selected, setSelected] = useState<Set<string>>(new Set())
  const minMB = Math.round(settings.minLargeFileBytes / (1024 * 1024))

  const toggleRow = (id: string) => {
    setSelected((prev) => {
      const next = new Set(prev)
      if (next.has(id)) next.delete(id)
      else next.add(id)
      return next
    })
  }

  const toggleAll = (ids: string[], checked: boolean) => {
    setSelected((prev) => {
      const next = new Set(prev)
      for (const id of ids) {
        if (checked) next.add(id)
        else next.delete(id)
      }
      return next
    })
  }

  const targetFiles = selected.size > 0 ? largeFiles.filter((f) => selected.has(f.path)) : largeFiles
  const totalBytes = targetFiles.reduce((acc, f) => acc + f.sizeBytes, 0)

  const handleSendToCleanup = () => {
    addPathsToCleanup(targetFiles.map((f) => f.path))
    navigate('/cleanup')
  }

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <div>
          <h2 className="text-2xl font-semibold tracking-tight">Archivos grandes</h2>
          <p className="text-sm text-[var(--text-secondary)]">
            Archivos que superan el umbral configurado ({minMB} MB).
            {isDemoData ? ' Datos de demostración.' : ''}
          </p>
        </div>
        <div className="flex items-center gap-3">
          <div className="rounded-lg border border-[var(--border-color)] bg-[var(--bg-secondary)] px-3 py-1.5 text-xs">
            {selected.size > 0 ? `Seleccionado (${selected.size}): ` : 'Espacio potencial: '}
            <strong className="text-emerald-400">{formatBytes(totalBytes)}</strong>
          </div>
          <button
            onClick={handleSendToCleanup}
            disabled={targetFiles.length === 0}
            className="flex items-center gap-2 rounded-lg bg-blue-600 px-3 py-2 text-xs font-medium text-white disabled:opacity-60 hover:bg-blue-500"
          >
            <Trash2 className="h-3.5 w-3.5" />
            {selected.size > 0 ? `Enviar seleccionados (${selected.size})` : 'Enviar todos a Limpieza'}
          </button>
        </div>
      </div>
      <DataTable
        data={largeFiles}
        columns={columns}
        searchPlaceholder="Filtrar por nombre o ruta..."
        selectable
        getRowId={(r) => r.path}
        selectedIds={selected}
        onToggleRow={toggleRow}
        onToggleAll={toggleAll}
      />
    </div>
  )
}
