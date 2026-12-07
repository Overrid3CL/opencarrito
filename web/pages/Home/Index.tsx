import { Head, Link, usePage } from '@inertiajs/react'
import { ArrowRight, Users } from 'lucide-react'
import AppLayout from '@/layouts/AppLayout'
import { Button } from '@/components/ui/button'
import { PanelEmptyState } from '@/components/ui/panel-empty-state'
import { useTerminology } from '@/hooks/use-terminology'
import { formatQuotationDate } from '@/lib/format-datetime'
import type { HomeProps, PageProps } from '@/types'

type Props = PageProps<HomeProps>

function greetingForHour(hour: number) {
  if (hour < 12) return 'Buenos días'
  if (hour < 19) return 'Buenas tardes'
  return 'Buenas noches'
}

function Index({ dashboard }: Props) {
  const { auth } = usePage<PageProps>().props
  const { t } = useTerminology()
  const userName = auth.user?.displayName?.split(' ')[0] ?? 'equipo'
  const greeting = greetingForHour(new Date().getHours())
  const dateLabel = formatQuotationDate(dashboard.todayDate)

  return (
    <>
      <Head title="Inicio" />
      <AppLayout>
        <div className="space-y-6">
          <section className="space-y-1">
            <p className="text-sm text-muted-foreground capitalize">{dateLabel}</p>
            <h1 className="text-2xl font-semibold tracking-tight">
              {greeting}, {userName}
            </h1>
            <p className="text-sm text-muted-foreground">{dashboard.orgName}</p>
          </section>

          {dashboard.showOnboarding ? (
            <PanelEmptyState
              icon={Users}
              title={t('action.add_first_client')}
              description={t('empty.clients')}
            >
              <Button asChild>
                <Link href="/clients/create">{t('action.add_first_client')}</Link>
              </Button>
            </PanelEmptyState>
          ) : (
            <Link
              href="/clients"
              className="flex items-center justify-between gap-4 rounded-lg border bg-card p-5 transition-colors hover:bg-row-hover"
            >
              <div className="flex items-center gap-4">
                <div className="flex size-11 shrink-0 items-center justify-center rounded-md border bg-background">
                  <Users className="size-5 text-muted-foreground" aria-hidden />
                </div>
                <div>
                  <p className="text-2xl font-semibold tabular-nums">{dashboard.clientCount}</p>
                  <p className="text-sm text-muted-foreground">
                    {dashboard.clientCount === 1 ? t('client') : t('clientPlural')}
                  </p>
                </div>
              </div>
              <ArrowRight className="size-4 shrink-0 text-muted-foreground" aria-hidden />
            </Link>
          )}
        </div>
      </AppLayout>
    </>
  )
}

export default Index
