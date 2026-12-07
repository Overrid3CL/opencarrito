import { usePage } from '@inertiajs/react'
import { Check, Copy, LoaderCircle, RefreshCw, Sparkles, TriangleAlert } from 'lucide-react'
import { useEffect, useRef, useState } from 'react'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Textarea } from '@/components/ui/textarea'
import {
  type AssistantDraft,
  type AssistantUseCase,
  assistantErrorMessage,
  generateDraft,
  isRetryableAssistantError,
} from '@/lib/assistant-api'
import type { PageProps } from '@/types'

type Props = {
  useCase: AssistantUseCase
  /** Identificador del recurso sobre el que se genera (p. ej. el id del cliente). */
  referenceId: string
  title?: string
  description?: string
  generateLabel?: string
  className?: string
}

type State =
  | { status: 'idle' }
  | { status: 'loading' }
  | { status: 'ready'; draft: AssistantDraft }
  | { status: 'error'; message: string; retryable: boolean }

/**
 * Panel reutilizable de borrador generado por IA: genera, muestra el texto
 * editable claramente marcado como generado por IA, y permite copiar o
 * regenerar. No aplica nada por sí solo: la persona revisa y decide qué hacer
 * con el texto. El padre decide si montarlo (prop `assistant.enabled` de la
 * página); el servidor vuelve a validar permiso, tope y organización.
 */
export function AssistantDraftPanel({
  useCase,
  referenceId,
  title = 'Asistente de IA',
  description = 'Genera un borrador a partir de los datos de esta ficha.',
  generateLabel = 'Generar resumen',
  className,
}: Props) {
  const { csrfToken } = usePage<PageProps>().props
  const [state, setState] = useState<State>({ status: 'idle' })
  const [text, setText] = useState('')
  const [copied, setCopied] = useState(false)
  const abortRef = useRef<AbortController | null>(null)
  const copiedTimer = useRef<ReturnType<typeof setTimeout> | null>(null)

  // Cancela la petición en vuelo y el temporizador del "Copiado" al desmontar.
  useEffect(
    () => () => {
      abortRef.current?.abort()
      if (copiedTimer.current) clearTimeout(copiedTimer.current)
    },
    [],
  )

  async function run() {
    abortRef.current?.abort()
    const controller = new AbortController()
    abortRef.current = controller
    setState({ status: 'loading' })
    setCopied(false)
    try {
      const draft = await generateDraft({
        useCase,
        referenceId,
        csrfToken,
        signal: controller.signal,
      })
      setText(draft.text)
      setState({ status: 'ready', draft })
    } catch (err) {
      if (err instanceof DOMException && err.name === 'AbortError') return
      setState({
        status: 'error',
        message: assistantErrorMessage(err),
        retryable: isRetryableAssistantError(err),
      })
    }
  }

  async function copy() {
    try {
      await navigator.clipboard.writeText(text)
      setCopied(true)
      if (copiedTimer.current) clearTimeout(copiedTimer.current)
      copiedTimer.current = setTimeout(() => setCopied(false), 2000)
    } catch {
      setState({
        status: 'error',
        message: 'No se pudo copiar el texto. Selecciónalo y cópialo manualmente.',
        retryable: false,
      })
    }
  }

  const loading = state.status === 'loading'

  return (
    <section
      aria-label={title}
      aria-busy={loading}
      className={`rounded-lg border bg-card p-4 text-card-foreground ${className ?? ''}`}
    >
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div className="space-y-1">
          <h2 className="flex items-center gap-2 text-sm font-medium">
            <Sparkles className="size-4 text-muted-foreground" aria-hidden="true" />
            {title}
          </h2>
          <p className="text-sm text-muted-foreground">{description}</p>
        </div>
        {state.status !== 'ready' && (
          <Button type="button" variant="outline" size="sm" onClick={run} disabled={loading}>
            {loading ? (
              <LoaderCircle className="animate-spin" aria-hidden="true" />
            ) : (
              <Sparkles aria-hidden="true" />
            )}
            {loading ? 'Generando…' : generateLabel}
          </Button>
        )}
      </div>

      {state.status === 'error' && (
        <Alert variant="destructive" className="mt-3">
          <TriangleAlert aria-hidden="true" />
          <AlertDescription>
            {state.message}
            {state.retryable && (
              <>
                {' '}
                <button type="button" className="underline underline-offset-3" onClick={run}>
                  Reintentar
                </button>
              </>
            )}
          </AlertDescription>
        </Alert>
      )}

      {state.status === 'ready' && (
        <div className="mt-3 space-y-3">
          <div className="flex items-center gap-2">
            <Badge variant="secondary">
              <Sparkles aria-hidden="true" />
              Generado por IA
            </Badge>
            {state.draft.disclaimer && (
              <span className="text-xs text-muted-foreground">{state.draft.disclaimer}</span>
            )}
          </div>
          <Textarea
            aria-label="Borrador generado por IA"
            value={text}
            onChange={(e) => setText(e.target.value)}
            rows={6}
            disabled={loading}
          />
          <div className="flex flex-wrap gap-2">
            <Button type="button" size="sm" onClick={copy} disabled={loading}>
              {copied ? <Check aria-hidden="true" /> : <Copy aria-hidden="true" />}
              {copied ? 'Copiado' : 'Copiar'}
            </Button>
            <Button type="button" variant="outline" size="sm" onClick={run} disabled={loading}>
              {loading ? (
                <LoaderCircle className="animate-spin" aria-hidden="true" />
              ) : (
                <RefreshCw aria-hidden="true" />
              )}
              {loading ? 'Generando…' : 'Regenerar'}
            </Button>
          </div>
        </div>
      )}
    </section>
  )
}
