import { Head, Link, router } from '@inertiajs/react'
import { Plus, ShieldCheck } from 'lucide-react'
import { useState } from 'react'
import SettingsLayout from '@/layouts/SettingsLayout'
import { PageHeader } from '@/components/page-header'
import { TeamTabs } from '@/components/settings/team-tabs'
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
import { FormItem } from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { PanelEmptyState } from '@/components/ui/panel-empty-state'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Textarea } from '@/components/ui/textarea'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { usePermissions } from '@/hooks/use-permissions'
import { PERM } from '@/lib/permissions'
import { baseRoleLabel } from '@/lib/roles'
import type { PageProps, RoleDTO, ViewerRoleDTO } from '@/types'

type Props = PageProps<{
  roles: RoleDTO[]
  maxCustomRoles: number
  canManage: boolean
  viewer: ViewerRoleDTO
}>

const NONE = 'none'

function CreateRoleDialog({
  open,
  onOpenChange,
  roles,
  canGrantAdmin,
  errors,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
  roles: RoleDTO[]
  canGrantAdmin: boolean
  errors: Record<string, string>
}) {
  const [name, setName] = useState('')
  const [description, setDescription] = useState('')
  const [baseRole, setBaseRole] = useState('member')
  const [copyFrom, setCopyFrom] = useState(NONE)
  const [processing, setProcessing] = useState(false)
  const copyable = roles.filter((r) => r.assignable)

  const submit = (e: React.FormEvent) => {
    e.preventDefault()
    router.post(
      '/settings/roles',
      {
        name,
        description,
        base_role: baseRole,
        copy_from_role_id: copyFrom === NONE ? '' : copyFrom,
      },
      {
        preserveScroll: true,
        onStart: () => setProcessing(true),
        onFinish: () => setProcessing(false),
      },
    )
  }

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-lg">
        <form onSubmit={submit} className="space-y-5">
          <DialogHeader>
            <DialogTitle>Nuevo rol</DialogTitle>
            <DialogDescription>
              Después de crearlo eliges qué puede hacer cada persona con este rol.
            </DialogDescription>
          </DialogHeader>

          <FormItem>
            <Label htmlFor="role_name">
              Nombre <span className="text-destructive">*</span>
            </Label>
            <Input
              id="role_name"
              value={name}
              onChange={(e) => setName(e.target.value)}
              placeholder="Ej. Ejecutivo de ventas"
              maxLength={60}
              required
              disabled={processing}
              aria-invalid={Boolean(errors.name)}
            />
            {errors.name ? <p className="text-sm text-destructive">{errors.name}</p> : null}
          </FormItem>

          <FormItem>
            <Label htmlFor="role_description">
              Descripción <span className="text-muted-foreground">(opcional)</span>
            </Label>
            <Textarea
              id="role_description"
              value={description}
              onChange={(e) => setDescription(e.target.value)}
              placeholder="Qué hace esta persona en el equipo"
              maxLength={200}
              rows={2}
              disabled={processing}
            />
          </FormItem>

          <div className="grid gap-4 sm:grid-cols-2">
            <FormItem>
              <Label>Rol base</Label>
              <Select value={baseRole} onValueChange={setBaseRole} disabled={processing}>
                <SelectTrigger>
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="member">Miembro</SelectItem>
                  {canGrantAdmin ? <SelectItem value="admin">Administrador</SelectItem> : null}
                </SelectContent>
              </Select>
              <p className="text-xs text-muted-foreground">
                Define la jerarquía: solo un rol base administrador puede gestionar a otros
                administradores.
              </p>
            </FormItem>
            <FormItem>
              <Label>Copiar permisos de</Label>
              <Select value={copyFrom} onValueChange={setCopyFrom} disabled={processing}>
                <SelectTrigger>
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value={NONE}>Empezar sin permisos</SelectItem>
                  {copyable.map((r) => (
                    <SelectItem key={r.id} value={r.id}>
                      {r.name}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </FormItem>
          </div>

          <DialogFooter>
            <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
              Cancelar
            </Button>
            <Button type="submit" disabled={processing || name.trim() === ''}>
              {processing ? 'Creando...' : 'Crear rol'}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  )
}

function Roles({ roles, maxCustomRoles, errors, viewer }: Props) {
  const { can } = usePermissions()
  const canManage = can(PERM.teamManage)
  const [creating, setCreating] = useState(false)
  const list = roles ?? []
  const customCount = list.filter((r) => !r.isSystem).length
  const atLimit = customCount >= maxCustomRoles
  const canGrantAdmin = viewer?.role === 'owner' || viewer?.role === 'admin'

  return (
    <>
      <Head title="Configuración — Roles" />
      <PageHeader
        title="Configuración"
        description="Miembros, invitaciones y roles del espacio de trabajo"
      />
      <TeamTabs />

      <div className="max-w-3xl space-y-4">
        <div className="flex flex-wrap items-center justify-between gap-3">
          <div>
            <h2 className="text-sm font-medium">Roles de la organización</h2>
            <p className="text-sm text-muted-foreground">
              Los roles del sistema vienen listos; crea roles personalizados para dar a cada
              persona solo los permisos que necesita ({customCount}/{maxCustomRoles}).
            </p>
          </div>
          {canManage ? (
            <Button type="button" onClick={() => setCreating(true)} disabled={atLimit}>
              <Plus className="size-4" />
              Nuevo rol
            </Button>
          ) : null}
        </div>

        {list.length === 0 ? (
          <PanelEmptyState
            icon={ShieldCheck}
            title="Sin roles"
            description="No se encontraron roles en la organización."
          />
        ) : (
          <div className="rounded-lg border">
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>Rol</TableHead>
                  <TableHead>Tipo</TableHead>
                  <TableHead className="text-right">Miembros</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {list.map((r) => (
                  <TableRow key={r.id}>
                    <TableCell>
                      <Link
                        href={`/settings/roles/${r.id}`}
                        className="font-medium hover:underline"
                      >
                        {r.name}
                      </Link>
                      {r.description ? (
                        <p className="text-xs text-muted-foreground">{r.description}</p>
                      ) : null}
                    </TableCell>
                    <TableCell>
                      <div className="flex flex-wrap gap-1.5">
                        <Badge variant={r.isSystem ? 'secondary' : 'outline'}>
                          {r.isSystem ? 'Sistema' : 'Personalizado'}
                        </Badge>
                        <Badge variant="outline">Base: {baseRoleLabel(r.baseRole)}</Badge>
                      </div>
                    </TableCell>
                    <TableCell className="text-right tabular-nums">{r.memberCount}</TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          </div>
        )}
      </div>

      {canManage ? (
        <CreateRoleDialog
          open={creating}
          onOpenChange={setCreating}
          roles={list}
          canGrantAdmin={canGrantAdmin}
          errors={errors ?? {}}
        />
      ) : null}
    </>
  )
}

Roles.layout = (page: React.ReactNode) => <SettingsLayout>{page}</SettingsLayout>
export default Roles
