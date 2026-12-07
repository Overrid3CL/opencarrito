import type { ReactNode } from 'react'

type Props = {
  label: string
  children: ReactNode
}

export function ListFilterField({ label, children }: Props) {
  return (
    <div className="space-y-1.5">
      <p className="text-sm font-medium">{label}</p>
      {children}
    </div>
  )
}
