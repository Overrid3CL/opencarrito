import { Head, router } from '@inertiajs/react'
import { zodResolver } from '@hookform/resolvers/zod'
import { Check, Copy, KeyRound, Plus, TriangleAlert } from 'lucide-react'
import { useEffect, useState } from 'react'
import { useForm } from 'react-hook-form'
import SettingsLayout from '@/layouts/SettingsLayout'
import { PageHeader } from '@/components/page-header'
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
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
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import {
  Form,
  FormControl,
  FormDescription,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import { PanelEmptyState } from '@/components/ui/panel-empty-state'
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import {
  API_KEY_SCOPES,
  apiKeyScopeLabel,
  apiKeyStatus,
  canRevokeApiKey,
  curlExample,
  expirationToISO,
  todayISODate,
} from '@/lib/api-keys'
import { formatQuotationDateTime } from '@/lib/format-datetime'
import { createApiKeySchema, type CreateApiKeyValues } from '@/lib/schemas/api-key'
import type { ApiKeyDTO, CreatedApiKeyDTO, PageProps } from '@/types'

type Props = PageProps<{
  apiKeys: ApiKeyDTO[]
  createdKey?: CreatedApiKeyDTO
  specUrl: string
}>

const SETTINGS_URL = '/settings/api-keys'

function dateOrDash(value: string) {
  return value ? formatQuotationDateTime(value) : '—'
}

function CopyButton({ value, label }: { value: string; label: string }) {
  const [copied, setCopied] = useState(false)
  const copy = async () => {
    try {
      await navigator.clipboard.writeText(value)
      setCopied(true)
      window.setTimeout(() => setCopied(false), 2000)
    } catch {
      // Sin acceso al portapapeles (contexto no seguro): el usuario puede
      // seleccionar el texto a mano, que está visible en el diálogo.
      setCopied(false)
    }
  }
  return (
    <Button type="button" variant="outline" size="sm" onClick={copy} aria-label={label}>
      {copied ? <Check className="size-4" /> : <Copy className="size-4" />}
      {copied ? 'Copiado' : 'Copiar'}
    </Button>
  )
}

function CreateKeyDialog({
  open,
  onOpenChange,
  serverErrors,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
  serverErrors: Record<string, string>
}) {
  const [processing, setProcessing] = useState(false)
  const form = useForm<CreateApiKeyValues>({
    resolver: zodResolver(createApiKeySchema),
    defaultValues: { name: '', scope: 'read', expires_on: '' },
  })

  useEffect(() => {
    if (serverErrors.name) form.setError('name', { type: 'server', message: serverErrors.name })
    if (serverErrors.scope) form.setError('scope', { type: 'server', message: serverErrors.scope })
    if (serverErrors.expires_at) {
      form.setError('expires_on', { type: 'server', message: serverErrors.expires_at })
    }
  }, [serverErrors, form])

  const onSubmit = form.handleSubmit((values) => {
    router.post(
      SETTINGS_URL,
      { name: values.name, scope: values.scope, expires_at: expirationToISO(values.expires_on) },
      {
        preserveScroll: true,
        onStart: () => setProcessing(true),
        onFinish: () => setProcessing(false),
        onSuccess: () => {
          form.reset()
          onOpenChange(false)
        },
      },
    )
  })

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-lg">
        <Form {...form}>
          <form onSubmit={onSubmit} className="space-y-5">
            <DialogHeader>
              <DialogTitle>Nueva API key</DialogTitle>
              <DialogDescription>
                La clave completa se mostrará una sola vez, al crearla.
              </DialogDescription>
            </DialogHeader>

            <FormField
              control={form.control}
              name="name"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>
                    Nombre <span className="text-destructive">*</span>
                  </FormLabel>
                  <FormControl>
                    <Input placeholder="Integración ERP" disabled={processing} {...field} />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />

            <FormField
              control={form.control}
              name="scope"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>
                    Alcance <span className="text-destructive">*</span>
                  </FormLabel>
                  <FormControl>
                    <RadioGroup
                      value={field.value}
                      onValueChange={field.onChange}
                      className="gap-2"
                      disabled={processing}
                    >
                      {API_KEY_SCOPES.map((s) => (
                        <label
                          key={s.value}
                          htmlFor={`scope-${s.value}`}
                          className="flex cursor-pointer items-start gap-3 rounded-lg border p-3 has-[[data-state=checked]]:border-primary"
                        >
                          <RadioGroupItem id={`scope-${s.value}`} value={s.value} className="mt-0.5" />
                          <span className="space-y-0.5">
                            <span className="block text-sm font-medium">{s.label}</span>
                            <span className="block text-sm text-muted-foreground">{s.description}</span>
                          </span>
                        </label>
                      ))}
                    </RadioGroup>
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />

            <FormField
              control={form.control}
              name="expires_on"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>
                    Expiración <span className="text-xs font-normal text-muted-foreground">(opcional)</span>
                  </FormLabel>
                  <FormControl>
                    <Input
                      type="date"
                      className="w-48 font-mono"
                      min={todayISODate(new Date(Date.now() + 24 * 60 * 60 * 1000))}
                      disabled={processing}
                      {...field}
                    />
                  </FormControl>
                  <FormDescription>Sin fecha, la clave no expira. Vence al final del día elegido.</FormDescription>
                  <FormMessage />
                </FormItem>
              )}
            />

            <DialogFooter>
              <Button type="button" variant="outline" onClick={() => onOpenChange(false)} disabled={processing}>
                Cancelar
              </Button>
              <Button type="submit" disabled={processing}>
                {processing ? 'Creando...' : 'Crear clave'}
              </Button>
            </DialogFooter>
          </form>
        </Form>
      </DialogContent>
    </Dialog>
  )
}

function ShowKeyDialog({ created, onClose }: { created: CreatedApiKeyDTO | null; onClose: () => void }) {
  const origin = typeof window === 'undefined' ? '' : window.location.origin
  return (
    <Dialog open={created != null} onOpenChange={(open) => (!open ? onClose() : undefined)}>
      <DialogContent className="sm:max-w-xl" onInteractOutside={(e) => e.preventDefault()}>
        <DialogHeader>
          <DialogTitle>API key creada</DialogTitle>
          <DialogDescription>
            «{created?.name}» · {created ? apiKeyScopeLabel(created.scope) : ''}
          </DialogDescription>
        </DialogHeader>
        <Alert>
          <TriangleAlert className="size-4" />
          <AlertTitle>Copia la clave ahora</AlertTitle>
          <AlertDescription>
            No volverás a ver la clave completa. Si la pierdes, revócala y crea una nueva. Trátala como una
            contraseña: no la subas a repositorios ni la compartas por chat.
          </AlertDescription>
        </Alert>
        <div className="space-y-2">
          <div className="flex items-center gap-2">
            <code
              className="min-w-0 flex-1 select-all break-all rounded-md border bg-muted px-3 py-2 font-mono text-sm"
              data-testid="created-api-key"
            >
              {created?.key}
            </code>
            {created ? <CopyButton value={created.key} label="Copiar la clave" /> : null}
          </div>
          {created ? (
            <p className="text-xs text-muted-foreground">
              Prueba:{' '}
              <code className="break-all font-mono">{curlExample(created.key, origin)}</code>
            </p>
          ) : null}
        </div>
        <DialogFooter>
          <Button type="button" onClick={onClose}>
            Ya la copié
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}

function ApiKeys({ apiKeys, createdKey, specUrl, errors }: Props) {
  const [createOpen, setCreateOpen] = useState(false)
  const [shown, setShown] = useState<CreatedApiKeyDTO | null>(createdKey ?? null)
  const [revoking, setRevoking] = useState<ApiKeyDTO | null>(null)
  const serverErrors = (errors ?? {}) as Record<string, string>

  // La clave llega solo en la respuesta de creación: mostrarla al aparecer.
  useEffect(() => {
    if (createdKey) {
      setShown(createdKey)
      setCreateOpen(false)
    }
  }, [createdKey])

  // Con errores de validación del servidor, reabrir el formulario.
  useEffect(() => {
    if (Object.keys(serverErrors).length > 0) setCreateOpen(true)
  }, [serverErrors])

  const closeShown = () => {
    setShown(null)
    // Reemplaza la entrada del historial por la página sin la clave.
    router.get(SETTINGS_URL, {}, { replace: true, preserveScroll: true, preserveState: true })
  }

  const list = apiKeys ?? []

  return (
    <>
      <Head title="Configuración — API keys" />
      <PageHeader
        title="API keys"
        icon={<KeyRound className="size-5" aria-hidden />}
        description="Claves para que otros sistemas usen la API pública de tu organización."
      />

      <div className="max-w-5xl space-y-6">
        <div className="flex flex-wrap items-center justify-between gap-3">
          <p className="text-sm text-muted-foreground">
            Cada clave pertenece a esta organización.{' '}
            <a className="underline underline-offset-2" href={specUrl}>
              Especificación OpenAPI
            </a>
          </p>
          <Button type="button" onClick={() => setCreateOpen(true)}>
            <Plus className="size-4" />
            Nueva API key
          </Button>
        </div>

        {list.length === 0 ? (
          <PanelEmptyState
            icon={KeyRound}
            title="Sin API keys"
            description="Crea una clave para conectar tu ERP, tu tienda u otros sistemas con la API."
          >
            <Button type="button" onClick={() => setCreateOpen(true)}>
              Crear la primera
            </Button>
          </PanelEmptyState>
        ) : (
          <div className="overflow-x-auto rounded-lg border">
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>Nombre</TableHead>
                  <TableHead>Clave</TableHead>
                  <TableHead>Alcance</TableHead>
                  <TableHead>Creada</TableHead>
                  <TableHead>Último uso</TableHead>
                  <TableHead>Expira</TableHead>
                  <TableHead>Estado</TableHead>
                  <TableHead className="w-24 text-right">
                    <span className="sr-only">Acciones</span>
                  </TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {list.map((k) => {
                  const status = apiKeyStatus(k.status)
                  return (
                    <TableRow key={k.id}>
                      <TableCell className="font-medium">
                        {k.name}
                        {k.createdBy ? (
                          <span className="block text-xs font-normal text-muted-foreground">
                            por {k.createdBy}
                          </span>
                        ) : null}
                      </TableCell>
                      <TableCell className="font-mono text-xs">{k.prefix}…</TableCell>
                      <TableCell>{apiKeyScopeLabel(k.scope)}</TableCell>
                      <TableCell className="whitespace-nowrap">{dateOrDash(k.createdAt)}</TableCell>
                      <TableCell className="whitespace-nowrap">
                        {k.lastUsedAt ? formatQuotationDateTime(k.lastUsedAt) : 'Nunca'}
                      </TableCell>
                      <TableCell className="whitespace-nowrap">
                        {k.expiresAt ? formatQuotationDateTime(k.expiresAt) : 'No expira'}
                      </TableCell>
                      <TableCell>
                        <Badge variant={status.variant}>{status.label}</Badge>
                      </TableCell>
                      <TableCell className="text-right">
                        {canRevokeApiKey(k.status) ? (
                          <Button
                            type="button"
                            variant="ghost"
                            size="sm"
                            className="text-destructive hover:text-destructive"
                            onClick={() => setRevoking(k)}
                          >
                            Revocar
                          </Button>
                        ) : null}
                      </TableCell>
                    </TableRow>
                  )
                })}
              </TableBody>
            </Table>
          </div>
        )}
      </div>

      <CreateKeyDialog open={createOpen} onOpenChange={setCreateOpen} serverErrors={serverErrors} />
      <ShowKeyDialog created={shown} onClose={closeShown} />

      <AlertDialog open={revoking != null} onOpenChange={(open) => (!open ? setRevoking(null) : undefined)}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Revocar API key</AlertDialogTitle>
            <AlertDialogDescription>
              ¿Revocar «{revoking?.name}» ({revoking?.prefix}…)? Los sistemas que la usen dejarán de funcionar de
              inmediato y la acción no se puede deshacer.
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>Cancelar</AlertDialogCancel>
            <AlertDialogAction
              className="bg-destructive text-destructive-foreground hover:bg-destructive/90"
              onClick={() => {
                if (revoking) {
                  router.post(`${SETTINGS_URL}/${revoking.id}/revoke`, {}, { preserveScroll: true })
                }
                setRevoking(null)
              }}
            >
              Revocar
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </>
  )
}

ApiKeys.layout = (page: React.ReactNode) => <SettingsLayout>{page}</SettingsLayout>
export default ApiKeys
