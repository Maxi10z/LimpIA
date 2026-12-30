import { NavLink, Outlet } from 'react-router-dom'
import {
  LayoutDashboard,
  HardDrive,
  Clock,
  Copy,
  FileArchive,
  FolderOpen,
  Trash2,
  History,
  Settings,
  Sun,
  Moon,
  Sparkles,
  Eraser,
} from 'lucide-react'
import { useAppStore } from '../../stores/useAppStore'
import logo from '../../assets/logo.png'

const navItems = [
  { to: '/', label: 'Dashboard', icon: LayoutDashboard },
  { to: '/recommendations', label: 'Recomendaciones', icon: Sparkles },
  { to: '/temp-files', label: 'Temporales', icon: Eraser },
  { to: '/scan', label: 'Análisis del sistema', icon: HardDrive },
  { to: '/old-files', label: 'Archivos antiguos', icon: Clock },
  { to: '/duplicates', label: 'Archivos duplicados', icon: Copy },
  { to: '/large-files', label: 'Archivos grandes', icon: FileArchive },
  { to: '/empty-folders', label: 'Carpetas vacías', icon: FolderOpen },
  { to: '/cleanup', label: 'Limpieza', icon: Trash2 },
  { to: '/history', label: 'Historial', icon: History },
  { to: '/settings', label: 'Configuración', icon: Settings },
]

export function Layout() {
  const { theme, toggleTheme, isDemoData } = useAppStore()

  return (
    <div className="flex h-screen w-screen overflow-hidden bg-[var(--bg-primary)] text-[var(--text-primary)]">
      {/* Sidebar */}
      <aside className="flex w-64 shrink-0 flex-col border-r border-[var(--border-color)] bg-[var(--bg-secondary)]">
        <div className="flex h-16 items-center gap-3 border-b border-[var(--border-color)] px-5">
          <img src={logo} alt="LimpIA logo" className="h-9 w-9 rounded-lg object-contain" />
          <div>
            <h1 className="text-sm font-semibold tracking-tight">LimpIA</h1>
            <p className="text-[11px] text-[var(--text-muted)]">v0.1.0 · Modo seguro</p>
          </div>
        </div>

        <nav className="flex-1 space-y-1 overflow-y-auto p-3">
          {navItems.map(({ to, label, icon: Icon }) => (
            <NavLink
              key={to}
              to={to}
              end={to === '/'}
              className={({ isActive }) =>
                `flex items-center gap-3 rounded-lg px-3 py-2 text-sm font-medium transition-colors ${
                  isActive
                    ? 'bg-blue-600/15 text-blue-500'
                    : 'text-[var(--text-secondary)] hover:bg-[var(--bg-tertiary)] hover:text-[var(--text-primary)]'
                }`
              }
            >
              <Icon className="h-4 w-4 shrink-0" />
              <span>{label}</span>
            </NavLink>
          ))}
        </nav>

        <div className="border-t border-[var(--border-color)] p-3">
          <button
            onClick={toggleTheme}
            className="flex w-full items-center justify-between rounded-lg px-3 py-2 text-sm text-[var(--text-secondary)] transition-colors hover:bg-[var(--bg-tertiary)] hover:text-[var(--text-primary)]"
          >
            <span>{theme === 'dark' ? 'Modo oscuro' : 'Modo claro'}</span>
            {theme === 'dark' ? <Moon className="h-4 w-4" /> : <Sun className="h-4 w-4" />}
          </button>
        </div>
      </aside>

      {/* Main Content */}
      <div className="flex flex-1 flex-col overflow-hidden">
        {isDemoData && (
          <div className="flex items-center justify-between border-b border-amber-500/30 bg-amber-500/10 px-6 py-1.5 text-xs text-amber-400">
            <span>
              <strong>Datos de demostración:</strong> Los valores mostrados son ficticios hasta ejecutar un análisis real mediante el backend Wails v3.
            </span>
          </div>
        )}
        <main className="flex-1 overflow-y-auto p-6">
          <Outlet />
        </main>
      </div>
    </div>
  )
}
