import { Head, Link, router, usePage } from '@inertiajs/react'
import { UserMinus, UserPlus, X } from 'lucide-react'
import { useState } from 'react'
import SettingsLayout from '@/layouts/SettingsLayout'
import { PageHeader } from '@/components/page-header'
import { usePermissions } from '@/hooks/use-permissions'
import { formatQuotationDateTime } from '@/lib/format-datetime'
import { PERM } from '@/lib/permissions'
import { assignableRoles } from '@/lib/roles'
import { TeamTabs } from '@/components/settings/team-tabs'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { FormItem } from '@/components/ui/form'
import { Label } from '@/components/ui/label'
import { Badge } from '@/components/ui/badge'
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
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import type { InvitationDTO, MemberDTO, PageProps, RoleDTO, ViewerRoleDTO } from '@/types'

type Props = PageProps<{
  members: MemberDTO[]
  invitations: InvitationDTO[]
  roles: RoleDTO[]
  viewer: ViewerRoleDTO
}>

const ROLE_LABELS: Record<string, string> = {
  owner: 'Propietario',
  admin: 'Administrador',
  member: 'Miembro',
}

function Members({ members, invitations, roles }: Props) {
  const { auth } = usePage<PageProps>().props
  const { can } = usePermissions()
  // Solo refleja team.manage: el servidor rechaza igual invitar, cambiar rol y quitar.
  const canManage = can(PERM.teamManage)
  const list = members ?? []
  const pendingInvites = invitations ?? []
  // Roles que el usuario puede asignar (el servidor revalida: anti-escalada).
  const roleOptions = assignableRoles(roles ?? [])
  const defaultInviteRole =
    roleOptions.find((r) => r.slug === 'member' && r.isSystem)?.id ?? roleOptions[0]?.id ?? ''
  const [inviteEmail, setInviteEmail] = useState('')
  const [inviteRole, setInviteRole] = useState('')
  const [inviting, setInviting] = useState(false)
  const [savingRoleId, setSavingRoleId] = useState<string | null>(null)

  // Los errores de invitación/rol llegan vía flash (mostrados por el Toaster);
  // el manejo de error aquí se limita a re-habilitar los controles (onFinish).
  const changeRole = (memberId: string, userId: string, roleId: string) => {
    setSavingRoleId(memberId)
    router.post(
      '/settings/members/role',
      { user_id: userId, role_id: roleId },
      {
        preserveScroll: true,
        onFinish: () => setSavingRoleId(null),
      },
    )
  }

  return (
    <>
      <Head title="Configuración — Equipo" />
      <PageHeader
        title="Configuración"
        description="Miembros, invitaciones y roles del espacio de trabajo"
      />
      <TeamTabs />

      <div className="max-w-2xl space-y-8">
        <p className="text-sm text-muted-foreground">
          Cada persona tiene un rol que define qué puede hacer.{' '}
          <Link href="/settings/roles" className="underline underline-offset-2">
            Ver y crear roles
          </Link>
          .
        </p>
        <section className="space-y-3">
          <h2 className="text-sm font-medium">Miembros actuales</h2>
          {list.length === 0 ? (
            <p className="rounded-lg border border-dashed p-6 text-center text-sm text-muted-foreground">
              No hay miembros en la organización.
            </p>
          ) : (
            <div className="divide-y rounded-lg border">
              {list.map((m) => {
                const isSelf = m.userId === auth.user?.id
                return (
                  <div key={m.id} className="flex items-center gap-3 px-4 py-3">
                    <div className="min-w-0 flex-1">
                      <p className="text-sm font-medium">
                        {m.displayName}
                        {isSelf ? (
                          <span className="ml-2 text-xs text-muted-foreground">(tú)</span>
                        ) : null}
                      </p>
                      <p className="text-xs text-muted-foreground">{m.email}</p>
                    </div>
                    {!canManage || isSelf || m.role === 'owner' || roleOptions.length === 0 ? (
                      <Badge variant="outline">{m.roleName || (ROLE_LABELS[m.role] ?? m.role)}</Badge>
                    ) : (
                      <Select
                        value={m.roleId}
                        disabled={savingRoleId === m.id}
                        onValueChange={(val) => changeRole(m.id, m.userId, val)}
                      >
                        <SelectTrigger className="h-8 w-44 text-xs" aria-label={`Rol de ${m.displayName}`}>
                          <SelectValue placeholder={m.roleName} />
                        </SelectTrigger>
                        <SelectContent>
                          {roleOptions.map((r) => (
                            <SelectItem key={r.id} value={r.id}>
                              {r.name}
                            </SelectItem>
                          ))}
                        </SelectContent>
                      </Select>
                    )}
                    {canManage && !isSelf && m.role !== 'owner' ? (
                      <AlertDialog>
                        <AlertDialogTrigger asChild>
                          <Button
                            type="button"
                            variant="ghost"
                            size="icon"
                            className="size-8 shrink-0"
                          >
                            <UserMinus className="size-4" />
                          </Button>
                        </AlertDialogTrigger>
                        <AlertDialogContent>
                          <AlertDialogHeader>
                            <AlertDialogTitle>Eliminar miembro</AlertDialogTitle>
                            <AlertDialogDescription>
                              ¿Eliminar a {m.displayName} de la organización? Perderá acceso
                              inmediatamente.
                            </AlertDialogDescription>
                          </AlertDialogHeader>
                          <AlertDialogFooter>
                            <AlertDialogCancel>Cancelar</AlertDialogCancel>
                            <AlertDialogAction
                              onClick={() =>
                                router.post('/settings/members/remove', { user_id: m.userId })
                              }
                              className="bg-destructive text-destructive-foreground hover:bg-destructive/90"
                            >
                              Eliminar
                            </AlertDialogAction>
                          </AlertDialogFooter>
                        </AlertDialogContent>
                      </AlertDialog>
                    ) : (
                      <div className="size-8 shrink-0" />
                    )}
                  </div>
                )
              })}
            </div>
          )}
        </section>

        {pendingInvites.length > 0 ? (
          <section className="space-y-3">
            <h2 className="text-sm font-medium">Invitaciones pendientes</h2>
            <div className="divide-y rounded-lg border">
              {pendingInvites.map((inv) => (
                <div key={inv.id} className="flex items-center gap-3 px-4 py-3">
                  <div className="min-w-0 flex-1">
                    <p className="text-sm">{inv.email}</p>
                    <p className="text-xs text-muted-foreground">
                      {inv.roleName || (ROLE_LABELS[inv.role] ?? inv.role)} · Expira {formatQuotationDateTime(inv.expiresAt)}
                    </p>
                  </div>
                  {canManage ? (
                    <AlertDialog>
                      <AlertDialogTrigger asChild>
                        <Button
                          type="button"
                          variant="ghost"
                          size="icon"
                          className="size-8 shrink-0"
                        >
                          <X className="size-4" />
                        </Button>
                      </AlertDialogTrigger>
                      <AlertDialogContent>
                        <AlertDialogHeader>
                          <AlertDialogTitle>Revocar invitación</AlertDialogTitle>
                          <AlertDialogDescription>
                            ¿Revocar la invitación enviada a {inv.email}?
                          </AlertDialogDescription>
                        </AlertDialogHeader>
                        <AlertDialogFooter>
                          <AlertDialogCancel>Cancelar</AlertDialogCancel>
                          <AlertDialogAction
                            onClick={() =>
                              router.post('/settings/members/revoke', { id: inv.id })
                            }
                          >
                            Revocar
                          </AlertDialogAction>
                        </AlertDialogFooter>
                      </AlertDialogContent>
                    </AlertDialog>
                  ) : null}
                </div>
              ))}
            </div>
          </section>
        ) : null}

        {canManage ? (
          <section className="space-y-3">
            <h2 className="text-sm font-medium">Invitar miembro</h2>
            <form
              className="flex flex-wrap items-end gap-3 rounded-lg border border-dashed p-4"
              onSubmit={(e) => {
                e.preventDefault()
                router.post(
                  '/settings/members/invite',
                  { email: inviteEmail, role_id: inviteRole || defaultInviteRole },
                  {
                    preserveScroll: true,
                    onStart: () => setInviting(true),
                    onFinish: () => setInviting(false),
                    onSuccess: () => {
                      setInviteEmail('')
                      setInviteRole('')
                    },
                  },
                )
              }}
            >
              <FormItem className="flex-1">
                <Label htmlFor="invite_email">
                  Correo electrónico <span className="text-destructive">*</span>
                </Label>
                <Input
                  id="invite_email"
                  type="email"
                  className="font-mono"
                  placeholder="nombre@correo.cl"
                  value={inviteEmail}
                  onChange={(e) => setInviteEmail(e.target.value)}
                  disabled={inviting}
                  required
                />
              </FormItem>
              <FormItem>
                <Label>Rol</Label>
                <Select
                  value={inviteRole || defaultInviteRole}
                  onValueChange={setInviteRole}
                  disabled={inviting || roleOptions.length === 0}
                >
                  <SelectTrigger className="w-48">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    {roleOptions.map((r) => (
                      <SelectItem key={r.id} value={r.id}>
                        {r.name}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </FormItem>
              <Button type="submit" disabled={inviting}>
                <UserPlus className="size-4" />
                {inviting ? 'Invitando...' : 'Invitar'}
              </Button>
            </form>
          </section>
        ) : null}
      </div>
    </>
  )
}

Members.layout = (page: React.ReactNode) => <SettingsLayout>{page}</SettingsLayout>
export default Members
