import type { ReactNode } from 'react'
import AppLayout from '@/layouts/AppLayout'

export default function SettingsLayout({ children }: { children: ReactNode }) {
  return (
    <AppLayout>
      <div className="min-w-0">{children}</div>
    </AppLayout>
  )
}

export function settingsLayout(page: React.ReactNode) {
  return <SettingsLayout>{page}</SettingsLayout>
}
