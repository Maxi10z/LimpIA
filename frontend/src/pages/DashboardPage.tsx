import { useEffect, useMemo, useState } from 'react'
import { HardDrive, Copy, FileSearch, Sparkles, Clock, RefreshCw } from 'lucide-react'
import {
  ResponsiveContainer,
  BarChart,
  Bar,
  XAxis,
  YAxis,
  Tooltip,
  PieChart,
  Pie,
  Cell,
} from 'recharts'
import { useAppStore } from '../stores/useAppStore'
import { DEMO_STORAGE_CATEGORIES } from '../services/demoData'
import { formatBytes, formatDate } from '../utils/format'

const CATEGORY_META: Record<string, { label: string; color: string }> = {
  video: { label: 'Videos', color: '#3b82f6' },
  document: { label: 'Documentos', color: '#10b981' },
  image: { label: 'Imágenes', color: '#f59e0b' },
  installer: { label: 'Instaladores', color: '#ef4444' },
  temporary: { label: 'Temporales', color: '#8b5cf6' },
  cache: { label: 'Caché', color: '#a855f7' },
  archive: { label: 'Comprimidos', color: '#06b6d4' },
  audio: { label: 'Audio', color: '#ec4899' },
  code: { label: 'Código', color: '#14b8a6' },
  executable: { label: 'Sistema / Apps', color: '#f97316' },
  other: { label: 'Otros', color: '#64748b' },
}

export function DashboardPage() {
  const { systemInfo, scanHistory, categoryStats, isDemoData, refreshSystemInfo } = useAppStore()
  const [refreshing, setRefreshing] = useState(false)

  const handleRefresh = async () => {
    setRefreshing(true)
    try {
      await refreshSystemInfo()
    } finally {
      setRefreshing(false)
    }
  }

  useEffect(() => {
    void refreshSystemInfo()
    const onFocus = () => {
      void refreshSystemInfo()
    }
    window.addEventListener('focus', onFocus)
    return () => window.removeEventListener('focus', onFocus)
  }, [refreshSystemInfo])

  const latestScan = scanHistory.length > 0 ? scanHistory[0] : null
  const usedPercent =
    systemInfo.totalBytes > 0
      ? ((systemInfo.usedBytes / systemInfo.totalBytes) * 100).toFixed(1)
      : '0'

  const categoryChartData = useMemo(() => {
    if (isDemoData) {
      return DEMO_STORAGE_CATEGORIES
    }
    return categoryStats
      .filter((c) => c.totalBytes > 0)
      .slice(0, 7)
      .map((c) => {
        const meta = CATEGORY_META[c.category] ?? { label: c.category, color: '#64748b' }
        return {
          name: meta.label,
          sizeGB: Number((c.totalBytes / (1024 * 1024 * 1024)).toFixed(2)),
          color: meta.color,
        }
      })
  }, [isDemoData, categoryStats])

  const stats = [
    {
      label: 'Capacidad total',
      value: formatBytes(systemInfo.totalBytes),
      sub: `${systemInfo.drives.length} unidad(es) detectada(s)`,
      icon: HardDrive,
    },
    {
      label: 'Espacio utilizado',
      value: formatBytes(systemInfo.usedBytes),
      sub: `${usedPercent}% en uso`,
      icon: HardDrive,
    },
    {
      label: 'Espacio libre',
      value: formatBytes(systemInfo.freeBytes),
      sub: 'Disponible actualmente',
      icon: HardDrive,
    },
    {
      label: 'Último análisis',
      value: latestScan ? formatDate(latestScan.completedAt ?? latestScan.startedAt) : 'Sin análisis',
      sub: latestScan ? `Estado: ${latestScan.status}` : isDemoData ? 'Datos de demostración' : 'Ejecuta tu primer escaneo',
      icon: Clock,
    },
    {
      label: 'Archivos encontrados',
      value: latestScan ? latestScan.filesFound.toLocaleString('es-ES') : '0',
      sub: isDemoData ? 'En el último escaneo (demo)' : 'En el último escaneo',
      icon: FileSearch,
    },
    {
      label: 'Duplicados identificados',
      value: latestScan ? latestScan.duplicatesFound.toLocaleString('es-ES') : '0',
      sub: isDemoData ? 'Agrupados por SHA-256 (demo)' : 'Agrupados por SHA-256',
      icon: Copy,
    },
    {
      label: 'Espacio recuperable',
      value: latestScan ? formatBytes(latestScan.recoverableBytes) : '0 B',
      sub: isDemoData ? 'Estimación segura (demo)' : 'Estimación segura',
      icon: Sparkles,
    },
  ]

  const pieData = [
    { name: 'Utilizado', value: systemInfo.usedBytes, color: '#3b82f6' },
    { name: 'Libre', value: systemInfo.freeBytes, color: '#1e293b' },
  ]

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <div>
          <h2 className="text-2xl font-semibold tracking-tight">Dashboard</h2>
          <p className="text-sm text-[var(--text-secondary)]">
            Resumen general del almacenamiento de {systemInfo.hostname} ({systemInfo.platform}).
          </p>
        </div>
        <button
          onClick={() => void handleRefresh()}
          disabled={refreshing}
          className="flex items-center gap-2 rounded-lg border border-[var(--border-color)] bg-[var(--bg-secondary)] px-3 py-1.5 text-xs font-medium text-[var(--text-secondary)] hover:bg-[var(--bg-tertiary)] hover:text-[var(--text-primary)] disabled:opacity-60"
        >
          <RefreshCw className={`h-3.5 w-3.5 ${refreshing ? 'animate-spin' : ''}`} />
          Actualizar
        </button>
      </div>

      <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
        {stats.map(({ label, value, sub, icon: Icon }) => (
          <div
            key={label}
            className="rounded-xl border border-[var(--border-color)] bg-[var(--bg-secondary)] p-4"
          >
            <div className="flex items-center justify-between text-[var(--text-secondary)]">
              <span className="text-xs font-medium">{label}</span>
              <Icon className="h-4 w-4 text-blue-500" />
            </div>
            <p className="mt-2 text-2xl font-semibold">{value}</p>
            <p className="mt-1 text-xs text-[var(--text-muted)]">{sub}</p>
          </div>
        ))}
      </div>

      <div className="grid gap-6 lg:grid-cols-2">
        <div className="rounded-xl border border-[var(--border-color)] bg-[var(--bg-secondary)] p-5">
          <h3 className="mb-4 text-sm font-semibold">
            {isDemoData ? 'Distribución por categoría (GB · Demo)' : 'Distribución del último análisis (GB)'}
          </h3>
          {categoryChartData.length === 0 ? (
            <div className="flex h-64 items-center justify-center text-xs text-[var(--text-muted)]">
              Ejecuta un análisis del sistema para ver la distribución real por categoría.
            </div>
          ) : (
            <div className="h-64">
              <ResponsiveContainer width="100%" height="100%">
                <BarChart data={categoryChartData}>
                  <XAxis dataKey="name" tick={{ fill: '#94a3b8', fontSize: 11 }} />
                  <YAxis tick={{ fill: '#94a3b8', fontSize: 11 }} />
                  <Tooltip
                    formatter={(val) => `${val} GB`}
                    contentStyle={{
                      backgroundColor: '#11141c',
                      borderColor: '#232836',
                      borderRadius: 8,
                    }}
                  />
                  <Bar dataKey="sizeGB" radius={[6, 6, 0, 0]}>
                    {categoryChartData.map((entry) => (
                      <Cell key={entry.name} fill={entry.color} />
                    ))}
                  </Bar>
                </BarChart>
              </ResponsiveContainer>
            </div>
          )}
        </div>

        <div className="rounded-xl border border-[var(--border-color)] bg-[var(--bg-secondary)] p-5">
          <h3 className="mb-4 text-sm font-semibold">Capacidad global del sistema</h3>
          <div className="h-64">
            <ResponsiveContainer width="100%" height="100%">
              <PieChart>
                <Pie
                  data={pieData}
                  dataKey="value"
                  nameKey="name"
                  innerRadius={65}
                  outerRadius={95}
                  paddingAngle={3}
                >
                  {pieData.map((entry) => (
                    <Cell key={entry.name} fill={entry.color} />
                  ))}
                </Pie>
                <Tooltip formatter={(val) => formatBytes(Number(val))} />
              </PieChart>
            </ResponsiveContainer>
          </div>
        </div>
      </div>
    </div>
  )
}
