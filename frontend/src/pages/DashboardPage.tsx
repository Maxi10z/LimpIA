import { HardDrive, Copy, FileSearch, Sparkles, Clock } from 'lucide-react'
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

export function DashboardPage() {
  const { systemInfo, scanHistory, isDemoData } = useAppStore()
  const latestScan = scanHistory.length > 0 ? scanHistory[0] : null
  const usedPercent =
    systemInfo.totalBytes > 0
      ? ((systemInfo.usedBytes / systemInfo.totalBytes) * 100).toFixed(1)
      : '0'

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
      <div>
        <h2 className="text-2xl font-semibold tracking-tight">Dashboard</h2>
        <p className="text-sm text-[var(--text-secondary)]">
          Resumen general del almacenamiento de {systemInfo.hostname} ({systemInfo.platform}).
        </p>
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
          <h3 className="mb-4 text-sm font-semibold">Distribución por categoría (GB · Demo)</h3>
          <div className="h-64">
            <ResponsiveContainer width="100%" height="100%">
              <BarChart data={DEMO_STORAGE_CATEGORIES}>
                <XAxis dataKey="name" tick={{ fill: '#94a3b8', fontSize: 11 }} />
                <YAxis tick={{ fill: '#94a3b8', fontSize: 11 }} />
                <Tooltip
                  contentStyle={{
                    backgroundColor: '#11141c',
                    borderColor: '#232836',
                    borderRadius: 8,
                  }}
                />
                <Bar dataKey="sizeGB" radius={[6, 6, 0, 0]}>
                  {DEMO_STORAGE_CATEGORIES.map((entry) => (
                    <Cell key={entry.name} fill={entry.color} />
                  ))}
                </Bar>
              </BarChart>
            </ResponsiveContainer>
          </div>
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
