import type { ReactNode } from 'react'
import { FieldDescription } from '@/components/ui/field'

type AuthFormHeaderProps = {
  title: string
  description?: ReactNode
}

export function AuthFormHeader({ title, description }: AuthFormHeaderProps) {
  return (
    <div className="flex flex-col items-center gap-2 text-center">
      <h1 className="text-4xl font-semibold leading-tight">{title}</h1>
      {description && <FieldDescription>{description}</FieldDescription>}
    </div>
  )
}
