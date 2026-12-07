import { router, usePage } from '@inertiajs/react'
import type { LucideIcon } from 'lucide-react'
import { AuthBrand } from '@/components/auth/auth-brand'
import { ModeToggle } from '@/components/mode-toggle'
import { Button } from '@/components/ui/button'
import { cn } from '@/lib/utils'
import type { PageProps } from '@/types'

function resolveHomeHref(isAuthenticated: boolean) {
  return isAuthenticated ? '/' : '/login'
}

function resolveActionHref(href: string, isAuthenticated: boolean) {
  return href === '/' ? resolveHomeHref(isAuthenticated) : href
}

export type ErrorAction = {
  label: string
  href?: string
  variant?: 'default' | 'outline' | 'ghost'
  icon?: LucideIcon
  onClick?: () => void
}

export type ErrorPageProps = {
  code: string | number
  title: string
  description: string
  icon?: LucideIcon
  iconClassName?: string
  actions?: ErrorAction[]
  children?: React.ReactNode
}

export function ErrorPage({
  code,
  title,
  description,
  icon: Icon,
  iconClassName,
  actions = [],
  children,
}: ErrorPageProps) {
  const { auth } = usePage<PageProps>().props
  const isAuthenticated = !!auth.user
  const homeHref = resolveHomeHref(isAuthenticated)

  return (
    <div className="flex min-h-svh flex-col items-center justify-center gap-6 bg-background p-6 md:p-10">
      <div className="absolute right-4 top-4">
        <ModeToggle />
      </div>

      <AuthBrand homeHref={homeHref} nativeLink />

      <section className="mx-auto flex w-full max-w-lg min-h-[420px] flex-col items-center justify-center px-4 py-12 text-center animate-in fade-in slide-in-from-bottom-4 duration-500">
        {Icon && (
          <div
            className={cn(
              'mb-6 flex size-14 items-center justify-center rounded-full bg-muted',
              iconClassName,
            )}
          >
            <Icon className="size-7" />
          </div>
        )}

        <p className="mb-4 font-semibold tabular-nums text-6xl tracking-tight">{code}</p>
        <h1 className="mb-2 text-lg font-medium">{title}</h1>
        <p className="mb-8 max-w-sm text-sm text-balance text-muted-foreground">{description}</p>

        {children}

        {actions.length > 0 && (
          <div className="flex flex-col gap-2 sm:flex-row sm:flex-wrap sm:justify-center">
            {actions.map((action) => {
              const ActionIcon = action.icon
              const content = (
                <>
                  {ActionIcon && <ActionIcon className="size-3.5" />}
                  {action.label}
                </>
              )

              if (action.onClick) {
                return (
                  <Button
                    key={action.label}
                    type="button"
                    variant={action.variant ?? 'default'}
                    className="gap-2"
                    onClick={action.onClick}
                  >
                    {content}
                  </Button>
                )
              }

              if (action.href) {
                const href = resolveActionHref(action.href, isAuthenticated)

                return (
                  <Button
                    key={action.label}
                    variant={action.variant ?? 'default'}
                    className="gap-2"
                    asChild
                  >
                    <a href={href}>{content}</a>
                  </Button>
                )
              }

              return null
            })}
          </div>
        )}
      </section>
    </div>
  )
}

export function reloadPage() {
  router.reload()
}
