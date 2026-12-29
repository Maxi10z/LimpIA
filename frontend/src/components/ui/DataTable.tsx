import { useState } from 'react'
import {
  useReactTable,
  getCoreRowModel,
  getSortedRowModel,
  getFilteredRowModel,
  flexRender,
  type ColumnDef,
  type SortingState,
} from '@tanstack/react-table'
import { ArrowUpDown, Search } from 'lucide-react'

interface DataTableProps<T> {
  data: T[]
  columns: ColumnDef<T, unknown>[]
  searchPlaceholder?: string
  selectable?: boolean
  getRowId?: (row: T) => string
  selectedIds?: Set<string>
  onToggleRow?: (id: string) => void
  onToggleAll?: (ids: string[], checked: boolean) => void
}

export function DataTable<T>({
  data,
  columns,
  searchPlaceholder = 'Buscar...',
  selectable = false,
  getRowId,
  selectedIds,
  onToggleRow,
  onToggleAll,
}: DataTableProps<T>) {
  const [sorting, setSorting] = useState<SortingState>([])
  const [globalFilter, setGlobalFilter] = useState('')

  const table = useReactTable({
    data,
    columns,
    state: { sorting, globalFilter },
    onSortingChange: setSorting,
    onGlobalFilterChange: setGlobalFilter,
    getCoreRowModel: getCoreRowModel(),
    getSortedRowModel: getSortedRowModel(),
    getFilteredRowModel: getFilteredRowModel(),
  })

  const visibleRows = table.getRowModel().rows
  const visibleIds =
    selectable && getRowId ? visibleRows.map((r) => getRowId(r.original)) : []
  const allVisibleSelected =
    visibleIds.length > 0 && !!selectedIds && visibleIds.every((id) => selectedIds.has(id))

  return (
    <div className="space-y-3">
      <div className="relative max-w-sm">
        <Search className="pointer-events-none absolute top-1/2 left-3 h-4 w-4 -translate-y-1/2 text-[var(--text-muted)]" />
        <input
          value={globalFilter}
          onChange={(e) => setGlobalFilter(e.target.value)}
          placeholder={searchPlaceholder}
          className="w-full rounded-lg border border-[var(--border-color)] bg-[var(--bg-secondary)] py-2 pr-3 pl-9 text-sm text-[var(--text-primary)] placeholder:text-[var(--text-muted)] focus:border-blue-500 focus:outline-none"
        />
      </div>

      <div className="overflow-x-auto rounded-xl border border-[var(--border-color)] bg-[var(--bg-secondary)]">
        <table className="w-full text-left text-sm">
          <thead className="border-b border-[var(--border-color)] bg-[var(--bg-tertiary)] text-xs uppercase text-[var(--text-secondary)]">
            {table.getHeaderGroups().map((hg) => (
              <tr key={hg.id}>
                {selectable && (
                  <th className="w-10 px-4 py-3">
                    <input
                      type="checkbox"
                      aria-label="Seleccionar todos"
                      checked={allVisibleSelected}
                      onChange={(e) => onToggleAll?.(visibleIds, e.target.checked)}
                      className="h-4 w-4 cursor-pointer accent-blue-600"
                    />
                  </th>
                )}
                {hg.headers.map((header) => (
                  <th
                    key={header.id}
                    onClick={header.column.getToggleSortingHandler()}
                    className="cursor-pointer select-none px-4 py-3 font-medium"
                  >
                    <div className="flex items-center gap-1">
                      {flexRender(header.column.columnDef.header, header.getContext())}
                      <ArrowUpDown className="h-3 w-3 opacity-50" />
                    </div>
                  </th>
                ))}
              </tr>
            ))}
          </thead>
          <tbody className="divide-y divide-[var(--border-color)]">
            {visibleRows.length === 0 ? (
              <tr>
                <td
                  colSpan={columns.length + (selectable ? 1 : 0)}
                  className="px-4 py-8 text-center text-[var(--text-muted)]"
                >
                  No hay resultados para mostrar.
                </td>
              </tr>
            ) : (
              visibleRows.map((row) => {
                const id = selectable && getRowId ? getRowId(row.original) : ''
                const checked = !!(selectable && selectedIds?.has(id))
                return (
                  <tr
                    key={row.id}
                    className={checked ? 'bg-blue-500/10' : 'hover:bg-[var(--bg-tertiary)]/50'}
                  >
                    {selectable && (
                      <td className="px-4 py-3">
                        <input
                          type="checkbox"
                          aria-label={`Seleccionar ${id}`}
                          checked={checked}
                          onChange={() => onToggleRow?.(id)}
                          className="h-4 w-4 cursor-pointer accent-blue-600"
                        />
                      </td>
                    )}
                    {row.getVisibleCells().map((cell) => (
                      <td key={cell.id} className="px-4 py-3">
                        {flexRender(cell.column.columnDef.cell, cell.getContext())}
                      </td>
                    ))}
                  </tr>
                )
              })
            )}
          </tbody>
        </table>
      </div>
    </div>
  )
}
