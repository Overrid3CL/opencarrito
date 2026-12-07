import { Head, Link, router } from '@inertiajs/react'
import { ArrowLeft, Info, Trash2 } from 'lucide-react'
import { useMemo, useState } from 'react'
import SettingsLayout from '@/layouts/SettingsLayout'
import { PageHeader } from '@/components/page-header'
import { TeamTabs } from '@/components/settings/team-tabs'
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
  AlertDialogTrigger,
} from '@/components/ui/alert-dialog'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import { FormItem } from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Textarea } from '@/components/ui/textarea'
import {
  baseRoleLabel,
  groupState,
  reassignTargets,
  sameKeys,
  selectableKeys,
  toggleGroup,
  toggleKey,
} from '@/lib/roles'
import type { PageProps, PermissionGroupDTO, RoleDTO } from '@/types'

type Props = PageProps<{
  role: RoleDTO
  roles: RoleDTO[]
  catalog: PermissionGroupDTO[]
  granted: string[]
  grantable: string[]
  readOnly: boolean
}>

function DetailsForm({ role, errors }: { role: RoleDTO; errors: Record<string, string> }) {
  const [name, setName] = useState(role.name)
  const [description, setDescription] = useState(role.description)
  const [saving, setSaving] = useState(false)
  const dirty = name.trim() !== role.name || description.trim() !== role.description

  return (
    <form
      className="space-y-4"
      onSubmit={(e) => {
        e.preventDefault()
        router.post(
          `/settings/roles/${role.id}`,
          { name, description },
          {
            preserveScroll: true,
            onStart: () => setSaving(true),
            onFinish: () => setSaving(false),
          },
        )
      }}
    >
      <FormItem>
        <Label htmlFor="role_name">
          Nombre <span className="text-destructive">*</span>
        </Label>
        <Input
          id="role_name"
          value={name}
          onChange={(e) => setName(e.target.value)}
          maxLength={60}
          required
          disabled={saving}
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
          maxLength={200}
          rows={2}
          disabled={saving}
        />
      </FormItem>
      <Button type="submit" disabled={saving || !dirty || name.trim() === ''}>
        {saving ? 'Guardando...' : 'Guardar datos'}
      </Button>
    </form>
  )
}

function PermissionMatrix({
  catalog,
  selected,
  grantable,
  readOnly,
  onChange,
}: {
  catalog: PermissionGroupDTO[]
  selected: string[]
  grantable: string[]
  readOnly: boolean
  onChange: (next: string[]) => void
}) {
  return (
    <div className="space-y-4">
      {catalog.map((group) => {
        const state = groupState(group, selected, grantable)
        const selectable = selectableKeys(group, grantable)
        return (
          <section key={group.key} className="rounded-lg border">
            <div className="flex items-center gap-3 border-b bg-muted/40 px-4 py-2.5">
              {!readOnly && selectable.length > 0 ? (
                <Checkbox
                  id={`group-${group.key}`}
                  checked={state === 'all' ? true : state === 'some' ? 'indeterminate' : false}
                  onCheckedChange={(v) => onChange(toggleGroup(selected, group, grantable, v === true))}
                  aria-label={`Marcar todo: ${group.label}`}
                />
              ) : null}
              <h3 className="text-sm font-medium">{group.label}</h3>
            </div>
            <ul className="divide-y">
              {group.permissions.map((p) => {
                const checked = selected.includes(p.key)
                const disabled = readOnly || p.ownerOnly || !grantable.includes(p.key)
                return (
                  <li key={p.key} className="flex items-center gap-3 px-4 py-2.5">
                    <Checkbox
                      id={`perm-${p.key}`}
                      checked={checked}
                      disabled={disabled}
                      onCheckedChange={(v) => onChange(toggleKey(selected, p.key, v === true))}
                    />
                    <Label
                      htmlFor={`perm-${p.key}`}
                      className="flex-1 cursor-pointer text-sm font-normal"
                    >
                      {p.label}
                    </Label>
                    {p.ownerOnly ? (
                      <Badge variant="outline">Solo propietario</Badge>
                    ) : !readOnly && !grantable.includes(p.key) ? (
                      <span className="text-xs text-muted-foreground">No puedes concederlo</span>
                    ) : null}
                    <code className="hidden text-xs text-muted-foreground sm:inline">{p.key}</code>
                  </li>
                )
              })}
            </ul>
          </section>
        )
      })}
    </div>
  )
}

function DeleteRoleDialog({ role, roles }: { role: RoleDTO; roles: RoleDTO[] }) {
  const targets = useMemo(() => reassignTargets(roles, role.id), [roles, role.id])
  const [target, setTarget] = useState('')
  const needsTarget = role.memberCount > 0
  return (
    <AlertDialog>
      <AlertDialogTrigger asChild>
        <Button type="button" variant="outline" className="text-destructive">
          <Trash2 className="size-4" />
          Eliminar rol
        </Button>
      </AlertDialogTrigger>
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>Eliminar el rol {role.name}</AlertDialogTitle>
          <AlertDialogDescription>
            {needsTarget
              ? `${role.memberCount} ${role.memberCount === 1 ? 'persona tiene' : 'personas tienen'} este rol. Elige el rol que tendrán desde ahora; esta acción no se puede deshacer.`
              : 'Nadie tiene este rol. Esta acción no se puede deshacer.'}
          </AlertDialogDescription>
        </AlertDialogHeader>
        {needsTarget ? (
          <FormItem>
            <Label>Reasignar miembros a</Label>
            <Select value={target} onValueChange={setTarget}>
              <SelectTrigger>
                <SelectValue placeholder="Elige un rol" />
              </SelectTrigger>
              <SelectContent>
                {targets.map((r) => (
                  <SelectItem key={r.id} value={r.id}>
                    {r.name}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </FormItem>
        ) : null}
        <AlertDialogFooter>
          <AlertDialogCancel>Cancelar</AlertDialogCancel>
          <AlertDialogAction
            disabled={needsTarget && target === ''}
            onClick={() =>
              router.post(`/settings/roles/${role.id}/delete`, { reassign_to_role_id: target })
            }
            className="bg-destructive text-destructive-foreground hover:bg-destructive/90"
          >
            Eliminar
          </AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  )
}

function Role({ role, roles, catalog, granted, grantable, readOnly, errors }: Props) {
  const [selected, setSelected] = useState<string[]>(granted ?? [])
  const [saving, setSaving] = useState(false)
  const dirty = !sameKeys(selected, granted ?? [])
  const editable = role.editable && !readOnly

  const reason = role.baseRole === 'owner'
    ? 'El propietario tiene todos los permisos y no se puede modificar.'
    : role.isSystem
      ? 'Los roles del sistema no se editan; crea un rol personalizado para ajustar permisos.'
      : 'No puedes editar este rol: es el tuyo o incluye permisos que tú no tienes.'

  return (
    <>
      <Head title={`Configuración — Rol ${role.name}`} />
      <PageHeader
        title={role.name}
        description={role.description || 'Permisos de este rol'}
        actions={
          <Button variant="outline" asChild>
            <Link href="/settings/roles">
              <ArrowLeft className="size-4" />
              Todos los roles
            </Link>
          </Button>
        }
      />
      <TeamTabs />

      <div className="max-w-3xl space-y-8">
        <div className="flex flex-wrap gap-1.5">
          <Badge variant={role.isSystem ? 'secondary' : 'outline'}>
            {role.isSystem ? 'Sistema' : 'Personalizado'}
          </Badge>
          <Badge variant="outline">Base: {baseRoleLabel(role.baseRole)}</Badge>
          <Badge variant="outline">
            {role.memberCount} {role.memberCount === 1 ? 'miembro' : 'miembros'}
          </Badge>
        </div>

        {!editable ? (
          <Alert>
            <Info className="size-4" />
            <AlertTitle>Solo lectura</AlertTitle>
            <AlertDescription>{reason}</AlertDescription>
          </Alert>
        ) : (
          <section className="space-y-3">
            <h2 className="text-sm font-medium">Datos del rol</h2>
            <DetailsForm role={role} errors={errors ?? {}} />
          </section>
        )}

        <section className="space-y-3">
          <div className="flex flex-wrap items-center justify-between gap-3">
            <h2 className="text-sm font-medium">Permisos</h2>
            {editable ? (
              <Button
                type="button"
                disabled={saving || !dirty}
                onClick={() =>
                  router.post(
                    `/settings/roles/${role.id}/permissions`,
                    { permissions: selected },
                    {
                      preserveScroll: true,
                      onStart: () => setSaving(true),
                      onFinish: () => setSaving(false),
                    },
                  )
                }
              >
                {saving ? 'Guardando...' : 'Guardar permisos'}
              </Button>
            ) : null}
          </div>
          <PermissionMatrix
            catalog={catalog ?? []}
            selected={selected}
            grantable={grantable ?? []}
            readOnly={!editable}
            onChange={setSelected}
          />
        </section>

        {editable ? (
          <section className="space-y-3 border-t pt-6">
            <h2 className="text-sm font-medium text-destructive">Zona de peligro</h2>
            <DeleteRoleDialog role={role} roles={roles ?? []} />
          </section>
        ) : null}
      </div>
    </>
  )
}

Role.layout = (page: React.ReactNode) => <SettingsLayout>{page}</SettingsLayout>
export default Role
