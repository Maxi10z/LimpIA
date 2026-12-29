import { useEffect, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { Sparkles, RefreshCw, Trash2 } from 'lucide-react'
import type { ColumnDef } from '@tanstack/react-table'
import { DataTable } from '../components/ui/DataTable'
import { useAppStore } from '../stores/useAppStore'
import { isWailsRuntime, smartCleanerApi } from '../services/api'
import type { RecommendationItem } from '../types/models'
import { formatBytes } from '../utils/format'

const riskStyles: Record<RecommendationItem['risk'], string> = {
  low: 'bg-emerald-500/15 text-emerald-400',
  medium: 'bg-amber-500/15 text-amber-400',
  high: 'bg-red-500/15 text-red-400',
}

const riskLabels: Record<RecommendationItem['risk'], string> = {
  low: 'Riesgo bajo',
  medium: 'Revisar',
  high: 'Desinstalar manualmente',
}

const columns: ColumnDef<RecommendationItem, unknown>[] = [
  { accessorKey: 'title', header: 'Elemento' },
  { accessorKey: 'category', header: 'Categoría' },
  {
    accessorKey: 'risk',
    header: 'Nivel',
    cell: ({ getValue }) => {
      const risk = getValue() as RecommendationItem['risk']
      return (
        <span className={`rounded-full px-2.5 py-0.5 text-xs font-medium ${riskStyles[risk]}`}>
          {riskLabels[risk]}
        </span>
      )
    },
  },
  {
    accessorKey: 'sizeBytes',
    header: 'Espacio estimado',
    cell: ({ getValue }) => formatBytes(Number(getValue())),
  },
  { accessorKey: 'reason', header: 'Por qué se recomienda' },
]

export function RecommendationsPage() {
  const { scanHistory, addPathsToCleanup } = useAppStore()
  const navigate = useNavigate()
  const [items, setItems] = useState<RecommendationItem[]>([])
  const [categoryFilter, setCategoryFilter] = useState<string>('Todas')
  const [selected, setSelected] = useState<Set<string>>(new Set())
  const [loading, setLoading] = useState(false)
  const wailsAvailable = isWailsRuntime()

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

  const loadRecommendations = async () => {
    setLoading(true)
    try {
      const latestScanId = scanHistory.length > 0 ? scanHistory[0].id : 0
      const res = await smartCleanerApi.getRecommendations(latestScanId)
      setItems(res ?? [])
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    if (wailsAvailable) {
      void loadRecommendations()
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [wailsAvailable, scanHistory])

  const categories = ['Todas', ...Array.from(new Set(items.map((i) => i.category)))]
  const filtered =
    categoryFilter === 'Todas' ? items : items.filter((i) => i.category === categoryFilter)
  const totalBytes = filtered.reduce((acc, i) => acc + i.sizeBytes, 0)

  const targetItems =
    selected.size > 0 ? filtered.filter((i) => selected.has(i.id)) : filtered
  const cleanablePaths = targetItems
    .filter((i) => i.kind !== 'unused_app' && i.path)
    .map((i) => i.path)

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <div>
          <h2 className="text-2xl font-semibold tracking-tight flex items-center gap-2">
            <Sparkles className="h-6 w-6 text-blue-500" /> Recomendaciones inteligentes
          </h2>
          <p className="text-sm text-[var(--text-secondary)]">
            Sugerencias de solo lectura: instaladores, temporales, videos pesados, duplicados y apps/juegos de gran tamaño.
          </p>
        </div>
        <div className="flex items-center gap-2">
          <button
            onClick={() => {
              addPathsToCleanup(cleanablePaths)
              navigate('/cleanup')
            }}
            disabled={cleanablePaths.length === 0}
            className="flex items-center gap-2 rounded-lg border border-[var(--border-color)] bg-[var(--bg-secondary)] px-4 py-2 text-sm font-medium disabled:opacity-60 hover:bg-[var(--bg-tertiary)]"
          >
            <Trash2 className="h-4 w-4" />
            {selected.size > 0
              ? `Enviar seleccionados (${cleanablePaths.length})`
              : 'Enviar todos a Limpieza'}
          </button>
          <button
            onClick={() => void loadRecommendations()}
            disabled={!wailsAvailable || loading}
            className="flex items-center gap-2 rounded-lg bg-blue-600 px-4 py-2 text-sm font-medium text-white disabled:opacity-60 disabled:cursor-not-allowed hover:bg-blue-500"
          >
            <RefreshCw className={`h-4 w-4 ${loading ? 'animate-spin' : ''}`} />
            {loading ? 'Analizando...' : 'Actualizar'}
          </button>
        </div>
      </div>

      <div className="grid gap-4 sm:grid-cols-3">
        <div className="rounded-xl border border-[var(--border-color)] bg-[var(--bg-secondary)] p-4">
          <p className="text-xs text-[var(--text-secondary)]">Elementos sugeridos</p>
          <p className="mt-1 text-2xl font-semibold">{filtered.length}</p>
        </div>
        <div className="rounded-xl border border-[var(--border-color)] bg-[var(--bg-secondary)] p-4">
          <p className="text-xs text-[var(--text-secondary)]">Espacio potencial</p>
          <p className="mt-1 text-2xl font-semibold text-emerald-400">{formatBytes(totalBytes)}</p>
        </div>
        <div className="rounded-xl border border-[var(--border-color)] bg-[var(--bg-secondary)] p-4">
          <p className="text-xs text-[var(--text-secondary)]">Seguridad</p>
          <p className="mt-1 text-xs text-[var(--text-muted)]">
            Nunca se borra nada automáticamente. Las apps/juegos deben desinstalarse desde Configuración de Windows.
          </p>
        </div>
      </div>

      <div className="flex flex-wrap gap-2">
        {categories.map((cat) => (
          <button
            key={cat}
            onClick={() => setCategoryFilter(cat)}
            className={`rounded-full px-3 py-1 text-xs font-medium transition-colors ${
              categoryFilter === cat
                ? 'bg-blue-600 text-white'
                : 'border border-[var(--border-color)] bg-[var(--bg-secondary)] text-[var(--text-secondary)] hover:bg-[var(--bg-tertiary)]'
            }`}
          >
            {cat}
          </button>
        ))}
      </div>

      <DataTable
        data={filtered}
        columns={columns}
        searchPlaceholder="Buscar por nombre, categoría o motivo..."
        selectable
        getRowId={(r) => r.id}
        selectedIds={selected}
        onToggleRow={toggleRow}
        onToggleAll={toggleAll}
      />
    </div>
  )
}
