import { useState } from 'react'
import {
  Send,
  Settings2,
  ShieldAlert,
  ShieldBan,
  ShieldCheck,
  Sparkles,
  Trash2,
  X,
} from 'lucide-react'
import { smartCleanerApi, type AssistantChatMessage, type AssistantReply } from '../../services/api'

interface ChatMessage {
  id: string
  role: 'user' | 'assistant'
  text: string
  path?: string
  risk?: AssistantReply['risk']
  summary?: string
  source?: AssistantReply['source']
  safePaths?: string[]
  reviewPaths?: string[]
}

const API_KEY_STORAGE = 'limpia.gemini.apiKey'
const MODEL_STORAGE = 'limpia.gemini.model'
const DEFAULT_MODEL = 'gemini-2.5-flash'

const GEMINI_MODELS = [
  { id: 'gemini-2.5-flash', label: 'Gemini 2.5 Flash (recomendado)' },
  { id: 'gemini-2.5-pro', label: 'Gemini 2.5 Pro' },
  { id: 'gemini-2.0-flash', label: 'Gemini 2.0 Flash' },
]

const QUICK_PROMPTS = [
  { label: '¿Es seguro borrar %TEMP%?', q: '¿Es seguro borrar %TEMP%?' },
  { label: '¿Qué es Prefetch?', q: '¿Qué es Prefetch?' },
  { label: '¿Qué pasa si borro un .dll?', q: '¿Qué pasa si borro un .dll?' },
  { label: '¿Cuarentena o papelera?', q: '¿Conviene cuarentena o papelera?' },
]

const WELCOME_MESSAGE: ChatMessage = {
  id: 'welcome',
  role: 'assistant',
  text: 'Conecta tu API key de Google Gemini para consultar si cualquier archivo o carpeta es segura de borrar. Gemini te responderá directamente y además combinaremos las reglas locales de seguridad de LimpIA.',
  summary: 'Asistente IA · Gemini',
  source: 'gemini',
}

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
  const [apiKey, setApiKey] = useState(() => localStorage.getItem(API_KEY_STORAGE) ?? '')
  const [draftApiKey, setDraftApiKey] = useState(() => localStorage.getItem(API_KEY_STORAGE) ?? '')
  const [model, setModel] = useState(() => localStorage.getItem(MODEL_STORAGE) ?? DEFAULT_MODEL)
  const [showConfig, setShowConfig] = useState(() => !(localStorage.getItem(API_KEY_STORAGE) ?? ''))
  const [targetPath, setTargetPath] = useState('')
  const [question, setQuestion] = useState('')
  const [loading, setLoading] = useState(false)
  const [messages, setMessages] = useState<ChatMessage[]>([WELCOME_MESSAGE])

  const saveConfig = () => {
    const cleanedKey = draftApiKey.trim()
    setApiKey(cleanedKey)
    if (cleanedKey) {
      localStorage.setItem(API_KEY_STORAGE, cleanedKey)
    } else {
      localStorage.removeItem(API_KEY_STORAGE)
    }
    localStorage.setItem(MODEL_STORAGE, model)
    if (cleanedKey) {
      setShowConfig(false)
    }
  }

  const clearChat = () => {
    setMessages([WELCOME_MESSAGE])
  }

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

    const history: AssistantChatMessage[] = messages
      .filter((m) => m.id !== 'welcome')
      .map((m) => ({
        role: m.role === 'user' ? 'user' : 'model',
        text: m.path ? `${m.text}\n${m.path}` : m.text,
      }))

    setMessages((prev) => [...prev, userMsg])
    if (!overrideQuestion) setQuestion('')
    setLoading(true)

    try {
      const reply = await smartCleanerApi.askGemini(apiKey, model, userText, p, history)
      if (reply) {
        setMessages((prev) => [
          ...prev,
          {
            id: `a-${Date.now()}`,
            role: 'assistant',
            text: reply.answer,
            risk: reply.risk,
            summary: reply.summary,
            source: reply.source ?? 'gemini',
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
            text: 'Ejecuta LimpIA desde la app de escritorio (Wails) para conectarte a Gemini a través del backend.',
            risk: 'medium',
            summary: 'Modo vista previa',
          },
        ])
      }
    } catch (err) {
      const message = err instanceof Error ? err.message : String(err)
      setMessages((prev) => [
        ...prev,
        {
          id: `a-${Date.now()}`,
          role: 'assistant',
          text: `No se pudo obtener respuesta de Gemini: ${message}`,
          risk: 'medium',
          summary: 'Error de conexión con Gemini',
        },
      ])
      if (message.toLowerCase().includes('api key')) {
        setShowConfig(true)
      }
    } finally {
      setLoading(false)
    }
  }

  return (
    <>
      <button
        onClick={() => setOpen(true)}
        aria-label="Abrir chat con Gemini"
        className="fixed bottom-5 right-5 z-40 flex items-center gap-2 rounded-full bg-blue-600 px-4 py-2.5 text-sm font-medium text-white shadow-lg shadow-blue-900/40 hover:bg-blue-500"
      >
        <Sparkles className="h-4 w-4" />
        Chat Gemini
      </button>

      {open && (
        <div className="fixed inset-y-0 right-0 z-50 flex w-full max-w-md flex-col border-l border-[var(--border-color)] bg-[var(--bg-secondary)] shadow-2xl">
          <div className="flex items-center justify-between border-b border-[var(--border-color)] px-4 py-3">
            <div>
              <div className="flex items-center gap-2">
                <h3 className="text-sm font-semibold">Chat IA · Gemini</h3>
                <span
                  className={`rounded-full px-2 py-0.5 text-[10px] font-medium ${
                    apiKey
                      ? 'bg-emerald-500/15 text-emerald-300'
                      : 'bg-amber-500/15 text-amber-300'
                  }`}
                >
                  {apiKey ? 'Conectado' : 'Sin API key'}
                </span>
              </div>
              <p className="text-[11px] text-[var(--text-muted)]">
                {model} · evaluación de seguridad de archivos
              </p>
            </div>
            <div className="flex items-center gap-1">
              <button
                onClick={clearChat}
                aria-label="Limpiar conversación"
                title="Limpiar chat"
                className="rounded-lg p-1.5 text-[var(--text-secondary)] hover:bg-[var(--bg-tertiary)]"
              >
                <Trash2 className="h-4 w-4" />
              </button>
              <button
                onClick={() => setShowConfig((prev) => !prev)}
                aria-label="Configurar Gemini"
                title="Configurar API key de Gemini"
                className={`rounded-lg p-1.5 hover:bg-[var(--bg-tertiary)] ${
                  showConfig ? 'text-blue-400' : 'text-[var(--text-secondary)]'
                }`}
              >
                <Settings2 className="h-4 w-4" />
              </button>
              <button
                onClick={() => setOpen(false)}
                aria-label="Cerrar asistente"
                className="rounded-lg p-1.5 text-[var(--text-secondary)] hover:bg-[var(--bg-tertiary)]"
              >
                <X className="h-4 w-4" />
              </button>
            </div>
          </div>

          {showConfig && (
            <div className="space-y-2 border-b border-[var(--border-color)] bg-[var(--bg-tertiary)] p-3 text-xs">
              <p className="font-medium text-[var(--text-primary)]">Conexión con Google Gemini</p>
              <input
                type="password"
                value={draftApiKey}
                onChange={(e) => setDraftApiKey(e.target.value)}
                placeholder="Pega tu Gemini API key (AIza...)"
                className="w-full rounded-lg border border-[var(--border-color)] bg-[var(--bg-primary)] px-3 py-1.5 text-xs text-[var(--text-primary)] placeholder:text-[var(--text-muted)] focus:border-blue-500 focus:outline-none"
              />
              <div className="flex gap-2">
                <select
                  value={model}
                  onChange={(e) => setModel(e.target.value)}
                  className="flex-1 rounded-lg border border-[var(--border-color)] bg-[var(--bg-primary)] px-2.5 py-1.5 text-xs text-[var(--text-primary)] focus:border-blue-500 focus:outline-none"
                >
                  {GEMINI_MODELS.map((m) => (
                    <option key={m.id} value={m.id}>
                      {m.label}
                    </option>
                  ))}
                </select>
                <button
                  onClick={saveConfig}
                  className="rounded-lg bg-blue-600 px-3 py-1.5 text-xs font-medium text-white hover:bg-blue-500"
                >
                  Guardar
                </button>
              </div>
              <p className="text-[10px] text-[var(--text-muted)]">
                La clave se guarda localmente en tu equipo y se usa solo para consultar a Gemini.
              </p>
            </div>
          )}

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
                    <span className="inline-flex items-center gap-1 font-semibold text-[var(--text-primary)]">
                      {m.source === 'gemini' && <Sparkles className="h-3 w-3 text-blue-400" />}
                      {m.summary}
                    </span>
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
            {loading && (
              <div className="mr-4 rounded-xl border border-[var(--border-color)] bg-[var(--bg-tertiary)] p-3 text-xs text-[var(--text-muted)]">
                Consultando a Gemini...
              </div>
            )}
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
                placeholder="Pregúntale a Gemini si es seguro borrarlo..."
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
