import { Badge } from '@/components/ui/badge'
import { semanticBadge } from '@/lib/semantic-styles'
import { cn } from '@/lib/utils'

type Props = {
  status: string
}

export function ClientStatusBadge({ status }: Props) {
  if (status !== 'archived') {
    return null
  }
  return (
    <Badge className={cn('font-normal', semanticBadge.warning)}>Archivado</Badge>
  )
}
