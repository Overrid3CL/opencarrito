import { Head } from '@inertiajs/react'
import AppLayout from '@/layouts/AppLayout'
import { PageHeader } from '@/components/page-header'
import { ClientForm } from '@/components/clients/ClientForm'
import type { PageProps } from '@/types'
import { detailToBundle, type ClientDetailDTO } from '@/pages/Clients/client-mappers'
import { useClientLabels } from '@/pages/Clients/labels'

type Props = PageProps<{
  client: ClientDetailDTO
  leadSources: { id: string; label: string }[]
}>

function Edit({ client, leadSources, errors }: Props) {
  const labels = useClientLabels()
  const title = `Editar ${labels.client}`
  return (
    <>
      <Head title={title} />
      <PageHeader
        title={title}
        breadcrumbContext={{ client: { id: client.id!, name: client.name } }}
      />
      <ClientForm
        action="put"
        url={`/clients/${client.id}`}
        initial={detailToBundle(client)}
        leadSources={leadSources}
        serverErrors={errors}
      />
    </>
  )
}

Edit.layout = (p: React.ReactNode) => <AppLayout>{p}</AppLayout>
export default Edit
