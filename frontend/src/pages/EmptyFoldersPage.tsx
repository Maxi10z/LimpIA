export function EmptyFoldersPage() {
  return (
    <div className="space-y-6">
      <div>
        <h2 className="text-2xl font-semibold tracking-tight">Carpetas vacías</h2>
        <p className="text-sm text-[var(--text-secondary)]">
          Directorios sin contenido detectados durante el análisis.
        </p>
      </div>
      <div className="rounded-xl border border-[var(--border-color)] bg-[var(--bg-secondary)] p-8 text-center text-sm text-[var(--text-muted)]">
        Ejecuta un análisis del sistema para listar carpetas vacías de forma segura.
      </div>
    </div>
  )
}
