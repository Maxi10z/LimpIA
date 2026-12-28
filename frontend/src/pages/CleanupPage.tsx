import { ShieldCheck } from 'lucide-react'

export function CleanupPage() {
  return (
    <div className="space-y-6">
      <div>
        <h2 className="text-2xl font-semibold tracking-tight">Limpieza segura</h2>
        <p className="text-sm text-[var(--text-secondary)]">
          Vista previa, cuarentena y autorización explícita obligatoria antes de cualquier operación.
        </p>
      </div>

      <div className="rounded-xl border border-emerald-500/30 bg-emerald-500/10 p-5 flex items-start gap-3">
        <ShieldCheck className="h-5 w-5 text-emerald-400 shrink-0 mt-0.5" />
        <div className="space-y-1 text-sm">
          <p className="font-medium text-emerald-300">Protección activa en esta versión inicial</p>
          <p className="text-[var(--text-secondary)]">
            La eliminación física de archivos está deshabilitada intencionalmente en esta base arquitectónica. Todas las futuras operaciones requerirán confirmación explícita del usuario y utilizarán cuarentena o papelera de reciclaje.
          </p>
        </div>
      </div>
    </div>
  )
}
