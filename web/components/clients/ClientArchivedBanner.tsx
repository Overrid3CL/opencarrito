import { useTerminology } from '@/hooks/use-terminology'
import { semanticAlertWarning } from '@/lib/semantic-styles'
import { cn } from '@/lib/utils'

export function ClientArchivedBanner() {
  const { lower } = useTerminology()
  return (
    <div className={cn('mb-4 rounded-lg border px-4 py-3 text-sm', semanticAlertWarning)}>
      Este {lower('client')} está archivado.
    </div>
  )
}
