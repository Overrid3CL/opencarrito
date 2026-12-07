import { Head, router } from '@inertiajs/react'
import { useState } from 'react'
import SettingsLayout from '@/layouts/SettingsLayout'
import { PageHeader } from '@/components/page-header'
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
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { FormItem } from '@/components/ui/form'
import { usePermissions } from '@/hooks/use-permissions'
import { PERM } from '@/lib/permissions'
import { Label } from '@/components/ui/label'
import type { OrgSettingsDTO, PageProps, ViewerRoleDTO } from '@/types'

type Props = PageProps<{
  org: OrgSettingsDTO
  viewer: ViewerRoleDTO
}>

function Danger({ org }: Props) {
  const [confirmName, setConfirmName] = useState('')
  const [deleting, setDeleting] = useState(false)
  const { can } = usePermissions()
  const canDeleteOrg = can(PERM.settingsDeleteOrg)
  const canDelete = confirmName.trim() === org.name.trim() && !deleting

  return (
    <>
      <Head title="Configuración — Peligro" />
      <PageHeader
        title="Zona de peligro"
        description="Acciones irreversibles sobre este espacio de trabajo"
      />
      <section className="max-w-lg rounded-lg border border-destructive/30 bg-destructive/5 p-6">
        <h2 className="font-semibold text-destructive">Eliminar espacio de trabajo</h2>
        <p className="mt-2 text-sm text-muted-foreground">
          Se borrarán todos los datos asociados a <strong>{org.name}</strong>. Esta acción no se
          puede deshacer.
        </p>
        {canDeleteOrg ? (
          <AlertDialog>
            <AlertDialogTrigger asChild>
              <Button variant="destructive" className="mt-4">
                Eliminar espacio de trabajo
              </Button>
            </AlertDialogTrigger>
            <AlertDialogContent>
              <AlertDialogHeader>
                <AlertDialogTitle>¿Eliminar {org.name}?</AlertDialogTitle>
                <AlertDialogDescription>
                  Escribe el nombre del espacio para confirmar. Todos los miembros perderán acceso.
                </AlertDialogDescription>
              </AlertDialogHeader>
              <FormItem>
                <Label htmlFor="confirm-org-name">Nombre del espacio</Label>
                <Input
                  id="confirm-org-name"
                  value={confirmName}
                  onChange={(e) => setConfirmName(e.target.value)}
                  placeholder={org.name}
                  autoComplete="off"
                />
              </FormItem>
              <AlertDialogFooter>
                <AlertDialogCancel onClick={() => setConfirmName('')}>Cancelar</AlertDialogCancel>
                <AlertDialogAction
                  disabled={!canDelete}
                  className="bg-destructive text-white hover:bg-destructive/90"
                  onClick={(e) => {
                    e.preventDefault()
                    if (!canDelete) return
                    setDeleting(true)
                    router.post('/settings/danger/delete', undefined, {
                      onError: () => setDeleting(false),
                    })
                  }}
                >
                  {deleting ? 'Eliminando...' : 'Eliminar definitivamente'}
                </AlertDialogAction>
              </AlertDialogFooter>
            </AlertDialogContent>
          </AlertDialog>
        ) : (
          <p className="mt-4 text-sm text-muted-foreground">
            Solo el propietario del espacio puede eliminarlo.
          </p>
        )}
      </section>
    </>
  )
}

Danger.layout = (page: React.ReactNode) => <SettingsLayout>{page}</SettingsLayout>
export default Danger
