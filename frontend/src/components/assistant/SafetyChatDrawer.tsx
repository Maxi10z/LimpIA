import { useState } from 'react'
import { MessageCircleQuestion, Send, ShieldCheck, ShieldAlert, ShieldBan, X } from 'lucide-react'
import { smartCleanerApi, type AssistantReply } from '../../services/api'

interface ChatMessage {
  id: string
  role: 'user' | 'assistant'
  text: string
  path?: string
  risk?: AssistantReply['risk']
  summary?: string
  safePaths?: string[]
  reviewPaths?: string[]
}

const QUICK_PROMPTS = [
  { label: '¿Es seguro borrar %TEMP%?', q: '¿Es seguro borrar %TEMP%?' },
  { label: '¿Qué es Prefetch?', q: '¿Qué es Prefetch?' },
  { label: '¿Qué pasa si borro un .dll?', q: '¿Qué pasa si borro un .dll?' },
  { label: '¿Cómo funciona la Papelera?', q: '¿Es seguro enviar archivos a la papelera?' },
]

function riskBadge(risk?: AssistantReply['risk']) {
  if (!risk) return null
  switch (risk) {
    case 'low':
      return (
        <span className="inline-flex items-center gap-1 rounded-full bg-emerald-500/15 px-2 py-0.5 text-[10px] font-medium text-emerald-300">
          <ShieldCheck className="h-3 w-3" /> Riesgo bajo
        </span>
      )
    case 'medium':
      return (
        <span className="inline-flex items-center gap-1 rounded-full bg-amber-500/15 px-2 py-0.5 text-[10px] font-medium text-amber-300">
          <ShieldAlert className="h-3 w-3" /> Riesgo medio
        </span>
      )
    case 'high':
      return (
        <span className="inline-flex items-center gap-1 rounded-full bg-orange-500/15 px-2 py-0.5 text-[10px] font-medium text-orange-300">
          <ShieldAlert className="h-3 w-3" /> Riesgo alto
        </span>
      )
    case 'blocked':
      return (
        <span className="inline-flex items-center gap-1 rounded-full bg-red-500/15 px-2 py-0.5 text-[10px] font-medium text-red-300">
          <ShieldBan className="h-3 w-3" /> Protegido
        </span>
      )
  }
}

export function SafetyChatDrawer() {
  const [open, setOpen] = useState(false)
  const [targetPath, setTargetPath] = useState('')
  const [question, setQuestion] = useState('')
  const [loading, setLoading] = useState(false)
  const [messages, setMessages] = useState<ChatMessage[]>([
    {
      id: 'welcome',
      role: 'assistant',
      text: 'Pega la ruta de un archivo o haz una pregunta para saber qué tan seguro es borrarlo. Todo se evalúa de forma local.',
      summary: 'Asistente de seguridad local',
    },
  ])

  const sendQuestion = async (overrideQuestion?: string) => {
    const q = (overrideQuestion ?? question).trim()
    const p = targetPath.trim()
    if (!q && !p) return

    const userText = q || `¿Es seguro borrar ${p}?`
    const userMsg: ChatMessage = {
      id: `u-${Date.now()}`,
      role: 'user',
      text: userText,
      path: p || undefined,
    }
    setMessages((prev) => [...prev, userMsg])
    if (!overrideQuestion) setQuestion('')
    setLoading(true)

    try {
      const reply = await smartCleanerApi.askAboutFile(userText, p)
      if (reply) {
        setMessages((prev) => [
          ...prev,
          {
            id: `a-${Date.now()}`,
            role: 'assistant',
            text: reply.answer,
            risk: reply.risk,
            summary: reply.summary,
            path: reply.path,
            safePaths: reply.safePaths,
            reviewPaths: reply.reviewPaths,
          },
        ])
      } else {
        setMessages((prev) => [
          ...prev,
          {
            id: `a-${Date.now()}`,
            role: 'assistant',
            text: 'Ejecuta LimpIA desde Wails para consultar el evaluador de seguridad del backend.',
            risk: 'medium',
            summary: 'Modo vista previa',
          },
        ])
      }
    } finally {
      setLoading(false)
    }
  }

  return (
    <>
      <button
        onClick={() => setOpen(true)}
        aria-label="Abrir asistente de seguridad"
        className="fixed bottom-5 right-5 z-40 flex items-center gap-2 rounded-full bg-blue-600 px-4 py-2.5 text-sm font-medium text-white shadow-lg shadow-blue-900/40 hover:bg-blue-500"
      >
        <MessageCircleQuestion className="h-4 w-4" />
        ¿Es seguro borrar?
      </button>

      {open && (
        <div className="fixed inset-y-0 right-0 z-50 flex w-full max-w-md flex-col border-l border-[var(--border-color)] bg-[var(--bg-secondary)] shadow-2xl">
          <div className="flex items-center justify-between border-b border-[var(--border-color)] px-4 py-3">
            <div>
              <h3 className="text-sm font-semibold">Asistente de seguridad</h3>
              <p className="text-[11px] text-[var(--text-muted)]">
                Evaluación local por reglas · solo lectura
              </p>
            </div>
            <button
              onClick={() => setOpen(false)}
              aria-label="Cerrar asistente"
              className="rounded-lg p-1.5 text-[var(--text-secondary)] hover:bg-[var(--bg-tertiary)]"
            >
              <X className="h-4 w-4" />
            </button>
          </div>

          <div className="flex-1 space-y-3 overflow-y-auto p-4">
            {messages.map((m) => (
              <div
                key={m.id}
                className={`rounded-xl border p-3 text-xs leading-relaxed ${
                  m.role === 'user'
                    ? 'ml-8 border-blue-500/30 bg-blue-500/10 text-[var(--text-primary)]'
                    : 'mr-4 border-[var(--border-color)] bg-[var(--bg-tertiary)] text-[var(--text-secondary)]'
                }`}
              >
                {m.role === 'assistant' && (m.summary || m.risk) && (
                  <div className="mb-1.5 flex items-center justify-between gap-2">
                    <span className="font-semibold text-[var(--text-primary)]">{m.summary}</span>
                    {riskBadge(m.risk)}
                  </div>
                )}
                {m.path && (
                  <p className="mb-1 truncate font-mono text-[10px] text-[var(--text-muted)]">
                    {m.path}
                  </p>
                )}
                <p className="whitespace-pre-wrap">{m.text}</p>
                {m.reviewPaths && m.reviewPaths.length > 0 && (
                  <details
                    open
                    className="mt-2 rounded-lg border border-amber-500/30 bg-amber-500/10 p-2"
                  >
                    <summary className="flex cursor-pointer items-center justify-between text-[11px] font-semibold text-amber-300">
                      <span>Revisar / No borrar ({m.reviewPaths.length})</span>
                      <button
                        type="button"
                        onClick={(e) => {
                          e.preventDefault()
                          void navigator.clipboard.writeText(m.reviewPaths!.join('\n'))
                        }}
                        className="rounded border border-amber-500/40 px-1.5 py-0.5 text-[10px] hover:bg-amber-500/20"
                      >
                        Copiar
                      </button>
                    </summary>
                    <ul className="mt-1.5 max-h-56 space-y-1 overflow-y-auto font-mono text-[10px] text-amber-100/90">
                      {m.reviewPaths.map((p, idx) => (
                        <li key={idx} className="break-all border-b border-amber-500/10 pb-0.5">
                          {p}
                        </li>
                      ))}
                    </ul>
                  </details>
                )}
                {m.safePaths && m.safePaths.length > 0 && (
                  <details className="mt-2 rounded-lg border border-emerald-500/30 bg-emerald-500/10 p-2">
                    <summary className="flex cursor-pointer items-center justify-between text-[11px] font-semibold text-emerald-300">
                      <span>Seguros para borrar ({m.safePaths.length})</span>
                      <button
                        type="button"
                        onClick={(e) => {
                          e.preventDefault()
                          void navigator.clipboard.writeText(m.safePaths!.join('\n'))
                        }}
                        className="rounded border border-emerald-500/40 px-1.5 py-0.5 text-[10px] hover:bg-emerald-500/20"
                      >
                        Copiar
                      </button>
                    </summary>
                    <ul className="mt-1.5 max-h-56 space-y-1 overflow-y-auto font-mono text-[10px] text-emerald-100/90">
                      {m.safePaths.map((p, idx) => (
                        <li key={idx} className="break-all border-b border-emerald-500/10 pb-0.5">
                          {p}
                        </li>
                      ))}
                    </ul>
                  </details>
                )}
              </div>
            ))}
          </div>

          <div className="space-y-2 border-t border-[var(--border-color)] p-3">
            <div className="flex flex-wrap gap-1.5">
              {QUICK_PROMPTS.map((item) => (
                <button
                  key={item.label}
                  onClick={() => void sendQuestion(item.q)}
                  disabled={loading}
                  className="rounded-full border border-[var(--border-color)] bg-[var(--bg-tertiary)] px-2.5 py-1 text-[10px] text-[var(--text-secondary)] hover:bg-[var(--bg-primary)] hover:text-[var(--text-primary)] disabled:opacity-60"
                >
                  {item.label}
                </button>
              ))}
            </div>

            <div className="space-y-1">
              <textarea
                rows={3}
                value={targetPath}
                onChange={(e) => setTargetPath(e.target.value)}
                placeholder={'Pega una o varias rutas (una por línea)\nEj: C:\\Windows\\Temp\\a.tmp'}
                className="w-full resize-y rounded-lg border border-[var(--border-color)] bg-[var(--bg-primary)] px-3 py-1.5 font-mono text-xs text-[var(--text-primary)] placeholder:text-[var(--text-muted)] focus:border-blue-500 focus:outline-none"
              />
              {targetPath.trim() && (
                <p className="text-[10px] text-[var(--text-muted)]">
                  {targetPath
                    .split(/\r?\n/)
                    .map((l) => l.trim())
                    .filter(Boolean).length}{' '}
                  ruta(s) lista(s) para analizar
                </p>
              )}
            </div>

            <div className="flex gap-2">
              <input
                type="text"
                value={question}
                onChange={(e) => setQuestion(e.target.value)}
                onKeyDown={(e) => {
                  if (e.key === 'Enter') void sendQuestion()
                }}
                placeholder="Pregunta si es seguro borrarlo..."
                className="flex-1 rounded-lg border border-[var(--border-color)] bg-[var(--bg-primary)] px-3 py-2 text-xs text-[var(--text-primary)] placeholder:text-[var(--text-muted)] focus:border-blue-500 focus:outline-none"
              />
              <button
                onClick={() => void sendQuestion()}
                disabled={loading || (!question.trim() && !targetPath.trim())}
                className="flex items-center justify-center rounded-lg bg-blue-600 px-3 py-2 text-white disabled:opacity-60 hover:bg-blue-500"
              >
                <Send className="h-4 w-4" />
              </button>
            </div>
          </div>
        </div>
      )}
    </>
  )
}
