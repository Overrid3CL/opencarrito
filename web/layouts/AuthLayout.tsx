import type { ReactNode } from 'react'
import { FlashMessages } from '@/components/flash-messages'
import { ModeToggle } from '@/components/mode-toggle'
import { AppLogo } from '@/components/app-logo'
import { cn } from '@/lib/utils'
import { Toaster } from '@/components/ui/sonner'

type AuthLayoutProps = {
  children: ReactNode
  containerClassName?: string
  /** Renders children full-screen without centering wrapper (for split-screen auth pages). */
  fullscreen?: boolean
}

export default function AuthLayout({ children, containerClassName, fullscreen = false }: AuthLayoutProps) {
  if (fullscreen) {
    return (
      <div className="relative min-h-[100dvh] overflow-hidden bg-background text-foreground">
        <div className="absolute right-4 top-4 z-10">
          <ModeToggle />
        </div>
        {children}
        <FlashMessages />
        <Toaster position="top-center" />
      </div>
    )
  }

  return (
    <div className="relative flex min-h-svh flex-col bg-background">
      <header className="relative z-10 flex items-center justify-between px-6 py-4">
        <a href="https://opencarrito.cl" className="flex items-center gap-2 font-semibold text-foreground hover:opacity-80 transition-opacity">
          <AppLogo compact />
          <span>Opencarrito</span>
        </a>
        <ModeToggle />
      </header>

      <main className="relative z-10 flex flex-1 items-center justify-center p-6 md:p-10">
        <div className={cn('w-full max-w-sm', containerClassName)}>{children}</div>
      </main>

      <footer className="relative z-10 border-t border-border/40 py-4 text-center text-xs text-muted-foreground">
        <p>
          © {new Date().getFullYear()} Opencarrito.{' '}
          <a href="/terms" className="hover:underline">Términos</a>
          {' · '}
          <a href="/privacy" className="hover:underline">Privacidad</a>
        </p>
      </footer>

      <FlashMessages />
      <Toaster position="top-center" />
    </div>
  )
}
