import type { ReactNode } from 'react'
import { AccountNav } from '@/components/account/account-nav'

export default function AccountLayout({
  children,
  activeTab,
}: {
  children: ReactNode
  activeTab?: string
}) {
  return (
    <div className="flex flex-col gap-8 lg:flex-row">
      <aside className="w-full shrink-0 lg:w-56">
        <AccountNav activeTab={activeTab} />
      </aside>
      <div className="min-w-0 flex-1">{children}</div>
    </div>
  )
}
