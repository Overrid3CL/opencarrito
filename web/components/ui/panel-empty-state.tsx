import type { LucideIcon } from 'lucide-react'
import {
  Empty,
  EmptyContent,
  EmptyDescription,
  EmptyHeader,
  EmptyMedia,
  EmptyTitle,
} from '@/components/ui/empty'

type Props = {
  icon: LucideIcon
  title: string
  description: string
  children?: React.ReactNode
}

export function PanelEmptyState({ icon: Icon, title, description, children }: Props) {
  return (
    <Empty className="border">
      <EmptyHeader>
        <EmptyMedia variant="icon">
          <Icon />
        </EmptyMedia>
        <EmptyTitle>{title}</EmptyTitle>
        <EmptyDescription>{description}</EmptyDescription>
      </EmptyHeader>
      {children ? (
        <EmptyContent className="flex-row flex-wrap justify-center gap-2">{children}</EmptyContent>
      ) : null}
    </Empty>
  )
}
