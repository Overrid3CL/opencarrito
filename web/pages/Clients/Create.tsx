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

function Create({ client, leadSources, errors }: Props) {
  const labels = useClientLabels()
  const title = `Nuevo ${labels.client}`
  return (
    <>
      <Head title={title} />
      <PageHeader title={title} breadcrumbContext={{ terminalLabel: title }} />
      <ClientForm
        action="post"
        url="/clients"
        hideCountryIso
        initial={detailToBundle(client)}
        leadSources={leadSources}
        serverErrors={errors}
      />
    </>
  )
}

Create.layout = (p: React.ReactNode) => <AppLayout>{p}</AppLayout>
export default Create
