'use client'

import { usePage } from '@inertiajs/react'
import { Check, Copy, Link2, Loader2, Share2, Trash2 } from 'lucide-react'
import { useCallback, useEffect, useState } from 'react'
import { toast } from 'sonner'
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from '@/components/ui/alert-dialog'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { NativeSelect, NativeSelectOption } from '@/components/ui/native-select'
import { formatQuotationDateTime } from '@/lib/format-datetime'
import {
  createPublicLink,
  describeExpiry,
  describeUsage,
  listPublicLinks,
  publicLinkErrorMessage,
  revokePublicLink,
  type DurationOption,
  type PublicLinkDTO,
} from '@/lib/public-links'
import type { PageProps } from '@/types'

type Props = {
  /** Tipo de recurso registrado en el backend (`publiclink.Resolver.Type()`). */
  resourceType: string
  resourceId: string
  /** Nombre del recurso, solo para los textos del diálogo. */
  resourceLabel?: string
  /** Texto del recurso en plural-genérico para el aviso ("la ficha del cliente"). */
  description?: string
}

/**
 * Botón "Compartir" + diálogo para crear, ver y revocar enlaces públicos de
 * solo lectura a un recurso. Úsalo solo con `can(PERM.publicLinkManage)`: el
 * servidor rechaza igualmente a quien no tenga el permiso. La URL con el token
 * en claro se muestra UNA vez al crear (el servidor no la guarda ni la lista).
 */
export function ShareDialog({ resourceType, resourceId, resourceLabel, description }: Props) {
  const { csrfToken } = usePage<PageProps>().props
  const [open, setOpen] = useState(false)
  const [loading, setLoading] = useState(false)
  const [loadError, setLoadError] = useState('')
  const [links, setLinks] = useState<PublicLinkDTO[]>([])
  const [durations, setDurations] = useState<DurationOption[]>([])
  const [duration, setDuration] = useState('')
  const [creating, setCreating] = useState(false)
  const [createError, setCreateError] = useState('')
  const [createdUrl, setCreatedUrl] = useState('')
  const [copied, setCopied] = useState(false)
  const [revokeTarget, setRevokeTarget] = useState<PublicLinkDTO | null>(null)
  const [revoking, setRevoking] = useState(false)

  const reload = useCallback(
    async (signal?: AbortSignal) => {
      setLoading(true)
      setLoadError('')
      try {
        const data = await listPublicLinks(resourceType, resourceId, { signal })
        setLinks(data.links)
        setDurations(data.durations)
        setDuration((current) => current || data.defaultDuration)
      } catch (err) {
        if (err instanceof DOMException && err.name === 'AbortError') return
        setLoadError(publicLinkErrorMessage(err))
      } finally {
        setLoading(false)
      }
    },
    [resourceType, resourceId],
  )

  useEffect(() => {
    if (!open) return
    const controller = new AbortController()
    void reload(controller.signal)
    return () => controller.abort()
  }, [open, reload])

  const handleOpenChange = (next: boolean) => {
    setOpen(next)
    if (!next) {
      // El enlace en claro no sobrevive al cierre del diálogo.
      setCreatedUrl('')
      setCopied(false)
      setCreateError('')
    }
  }

  const create = async () => {
    setCreating(true)
    setCreateError('')
    setCopied(false)
    try {
      const created = await createPublicLink({ resourceType, resourceId, duration, csrfToken })
      setCreatedUrl(created.url)
      toast.success('Enlace creado')
      await reload()
    } catch (err) {
      setCreateError(publicLinkErrorMessage(err))
    } finally {
      setCreating(false)
    }
  }

  const copy = async () => {
    try {
      await navigator.clipboard.writeText(createdUrl)
      setCopied(true)
      toast.success('Enlace copiado')
    } catch {
      toast.error('No se pudo copiar. Selecciona el enlace y cópialo manualmente.')
    }
  }

  const revoke = async () => {
    if (!revokeTarget) return
    setRevoking(true)
    try {
      await revokePublicLink(revokeTarget.id, csrfToken)
      toast.success('Enlace revocado')
      setRevokeTarget(null)
      await reload()
    } catch (err) {
      toast.error(publicLinkErrorMessage(err))
    } finally {
      setRevoking(false)
    }
  }

  return (
    <>
      <Button variant="outline" onClick={() => setOpen(true)}>
        <Share2 className="size-4" aria-hidden />
        Compartir
      </Button>

      <Dialog open={open} onOpenChange={handleOpenChange}>
        <DialogContent className="sm:max-w-lg">
          <DialogHeader>
            <DialogTitle>Compartir {resourceLabel ? `«${resourceLabel}»` : 'este recurso'}</DialogTitle>
            <DialogDescription>
              {description ??
                'Crea un enlace público de solo lectura. Quien lo tenga puede ver el resumen sin iniciar sesión, hasta que venza o lo revoques.'}
            </DialogDescription>
          </DialogHeader>

          <div className="flex flex-col gap-3">
            <div className="flex flex-col gap-1.5">
              <Label htmlFor="public-link-duration">Vigencia del enlace</Label>
              <div className="flex gap-2">
                <NativeSelect
                  id="public-link-duration"
                  value={duration}
                  onChange={(e) => setDuration(e.target.value)}
                  disabled={creating || durations.length === 0}
                  className="flex-1"
                >
                  {durations.map((d) => (
                    <NativeSelectOption key={d.value} value={d.value}>
                      {d.label}
                    </NativeSelectOption>
                  ))}
                </NativeSelect>
                <Button onClick={create} disabled={creating || !duration}>
                  {creating ? <Loader2 className="size-4 animate-spin" aria-hidden /> : <Link2 className="size-4" aria-hidden />}
                  Crear enlace
                </Button>
              </div>
              {createError ? (
                <p role="alert" className="text-sm text-destructive">
                  {createError}
                </p>
              ) : null}
            </div>

            {createdUrl ? (
              <div className="flex flex-col gap-2 rounded-lg border border-primary/30 bg-primary/5 p-3">
                <Label htmlFor="public-link-url">Tu nuevo enlace</Label>
                <div className="flex gap-2">
                  <Input id="public-link-url" readOnly value={createdUrl} onFocus={(e) => e.currentTarget.select()} className="font-mono text-xs" />
                  <Button variant="outline" size="icon" onClick={copy} aria-label="Copiar enlace">
                    {copied ? <Check className="size-4" aria-hidden /> : <Copy className="size-4" aria-hidden />}
                  </Button>
                </div>
                <p className="text-xs text-muted-foreground">
                  Cópialo ahora: por seguridad no volverá a mostrarse. Si lo pierdes, revoca este enlace y crea uno nuevo.
                </p>
              </div>
            ) : null}

            <div className="flex flex-col gap-2">
              <h3 className="text-sm font-medium">Enlaces activos</h3>
              {loading ? (
                <p className="flex items-center gap-2 text-sm text-muted-foreground">
                  <Loader2 className="size-4 animate-spin" aria-hidden /> Cargando…
                </p>
              ) : loadError ? (
                <p role="alert" className="text-sm text-destructive">
                  {loadError}
                </p>
              ) : links.length === 0 ? (
                <p className="text-sm text-muted-foreground">No hay enlaces activos.</p>
              ) : (
                <ul className="flex flex-col divide-y rounded-lg border" aria-label="Enlaces activos">
                  {links.map((l) => (
                    <li key={l.id} className="flex items-center justify-between gap-3 px-3 py-2.5">
                      <div className="min-w-0 text-sm">
                        <p className="font-medium">{describeExpiry(l.expiresAt)}</p>
                        <p className="text-xs text-muted-foreground">
                          {describeUsage(l)}
                          {l.lastUsedAt ? ` · última ${formatQuotationDateTime(l.lastUsedAt)}` : ''}
                          {l.createdByName ? ` · creado por ${l.createdByName}` : ''}
                        </p>
                      </div>
                      <Button
                        variant="ghost"
                        size="sm"
                        className="text-destructive hover:text-destructive"
                        onClick={() => setRevokeTarget(l)}
                      >
                        <Trash2 className="size-4" aria-hidden />
                        Revocar
                      </Button>
                    </li>
                  ))}
                </ul>
              )}
            </div>
          </div>
        </DialogContent>
      </Dialog>

      <AlertDialog open={revokeTarget !== null} onOpenChange={(o) => !o && !revoking && setRevokeTarget(null)}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>¿Revocar este enlace?</AlertDialogTitle>
            <AlertDialogDescription>
              Quien lo tenga dejará de poder abrirlo de inmediato. Esta acción no se puede deshacer; podrás crear un enlace nuevo cuando quieras.
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel disabled={revoking}>Cancelar</AlertDialogCancel>
            <AlertDialogAction
              disabled={revoking}
              onClick={(e) => {
                e.preventDefault()
                void revoke()
              }}
            >
              {revoking ? 'Revocando…' : 'Revocar enlace'}
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </>
  )
}
