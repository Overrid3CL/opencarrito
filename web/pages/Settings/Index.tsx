import { Head, Link, usePage } from '@inertiajs/react'
import { ChevronRight } from 'lucide-react'
import SettingsLayout from '@/layouts/SettingsLayout'
import { PageHeader } from '@/components/page-header'
import { resolveSettingsSections } from '@/lib/settings-nav'
import type { PageProps } from '@/types'

function SettingsIndex() {
  const { nav } = usePage<PageProps>().props
  const sections = resolveSettingsSections(nav)
  const main = sections.filter((section) => section.code !== 'danger')
  const danger = sections.find((section) => section.code === 'danger')

  return (
    <>
      <Head title="Configuración" />
      <PageHeader title="Configuración" description="Administra tu espacio de trabajo" />

      <div className="grid gap-3 sm:grid-cols-2">
        {main.map((section) => {
          const Icon = section.icon
          return (
            <Link
              key={section.url}
              href={section.url}
              prefetch
              className="flex items-center gap-4 rounded-lg border bg-muted/10 p-4 transition-colors hover:bg-muted/40"
            >
              <div className="flex size-10 shrink-0 items-center justify-center rounded-md border bg-background">
                <Icon className="size-5 text-muted-foreground" />
              </div>
              <div className="min-w-0 flex-1">
                <p className="text-sm font-medium">{section.title}</p>
                <p className="text-sm text-muted-foreground">{section.description}</p>
              </div>
              <ChevronRight className="size-4 shrink-0 text-muted-foreground" />
            </Link>
          )
        })}
      </div>

      {danger ? (
        <div className="mt-10 border-t pt-6">
          <Link
            href={danger.url}
            prefetch
            className="flex items-center gap-4 rounded-lg border border-destructive/30 p-4 transition-colors hover:bg-destructive/5"
          >
            <div className="flex size-10 shrink-0 items-center justify-center rounded-md border border-destructive/30 bg-background">
              <danger.icon className="size-5 text-destructive" />
            </div>
            <div className="min-w-0 flex-1">
              <p className="text-sm font-medium text-destructive">{danger.title}</p>
              <p className="text-sm text-muted-foreground">{danger.description}</p>
            </div>
            <ChevronRight className="size-4 shrink-0 text-muted-foreground" />
          </Link>
        </div>
      ) : null}
    </>
  )
}

SettingsIndex.layout = (page: React.ReactNode) => <SettingsLayout>{page}</SettingsLayout>
export default SettingsIndex
