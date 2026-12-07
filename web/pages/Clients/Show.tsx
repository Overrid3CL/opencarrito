import { Head } from '@inertiajs/react'
import AppLayout from '@/layouts/AppLayout'
import { AssistantDraftPanel } from '@/components/assistant/AssistantDraftPanel'
import { ClientDetailTabs } from '@/components/clients/ClientDetailTabs'
import { ClientShowHeader } from '@/components/clients/ClientShowHeader'
import type { ClientShowProps } from '@/components/clients/client-show-types'
import { useTerminology } from '@/hooks/use-terminology'
import { useClientLabels } from '@/pages/Clients/labels'
import type { PageProps } from '@/types'

// Las etiquetas ya no viajan por página: salen del vocabulario compartido.
type Props = PageProps<Omit<ClientShowProps, 'labels'>>

function Show(props: Props) {
  const labels = useClientLabels()
  const { lower } = useTerminology()

  return (
    <>
      <Head title={props.client.name} />
      <ClientShowHeader
        client={props.client}
        permissions={props.permissions}
        archiveError={props.archiveError}
        blockingWork={props.blockingWork}
        clientLocationLabel={labels.clientLocation}
      />
      {props.assistant?.enabled && props.client.id && (
        <AssistantDraftPanel
          useCase="client_summary"
          referenceId={props.client.id}
          title={`Resumen del ${lower('client')}`}
          description="Genera un resumen de esta ficha con IA. Revísalo antes de usarlo."
          className="mb-6"
        />
      )}
      <ClientDetailTabs {...props} labels={labels} />
    </>
  )
}

Show.layout = (p: React.ReactNode) => <AppLayout>{p}</AppLayout>
export default Show
