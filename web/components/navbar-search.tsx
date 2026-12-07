import { router, usePage } from '@inertiajs/react'
import { Home, Search, Settings, TriangleAlert, Users } from 'lucide-react'
import { useEffect, useState } from 'react'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import {
  Command,
  CommandDialog,
  CommandEmpty,
  CommandGroup,
  CommandInput,
  CommandItem,
  CommandList,
  CommandSeparator,
} from '@/components/ui/command'
import { Skeleton } from '@/components/ui/skeleton'
import { useGlobalSearch } from '@/hooks/use-global-search'
import { useTerminology } from '@/hooks/use-terminology'
import {
  buildQuickLinks,
  filterByTerm,
  GLOBAL_SEARCH_MAX_LEN,
  hasHits,
  isSearchable,
  type QuickLinkIcon,
} from '@/lib/global-search'
import { semanticBadge } from '@/lib/semantic-styles'
import type { PageProps } from '@/types'

const QUICK_LINK_ICON: Record<QuickLinkIcon, typeof Home> = {
  home: Home,
  clients: Users,
  settings: Settings,
}

/** true en macOS, donde el atajo se anuncia como ⌘K en vez de Ctrl K. */
function useIsMac() {
  const [isMac, setIsMac] = useState(false)
  useEffect(() => {
    setIsMac(/Mac|iPhone|iPad/.test(navigator.platform || navigator.userAgent))
  }, [])
  return isMac
}

/**
 * Buscador de la cabecera. En escritorio es un campo que abre la paleta de
 * comandos (Ctrl/Cmd+K); en móvil se reduce a la lupa.
 *
 * Busca dos cosas a la vez: lo que hay en la organización —los grupos que
 * registran las features, contra `GET /search`— y accesos rápidos a las
 * pantallas, que respetan los mismos permisos que el sidebar. Los resultados
 * del servidor van arriba y los accesos quedan abajo.
 */
export function NavbarSearch() {
  const [open, setOpen] = useState(false)
  const [term, setTerm] = useState('')
  const { auth, nav } = usePage<PageProps>().props
  const { lower } = useTerminology()
  const isMac = useIsMac()
  const { results, loading, error } = useGlobalSearch(term, open)

  useEffect(() => {
    function onKeyDown(event: KeyboardEvent) {
      if (event.key.toLowerCase() !== 'k' || !(event.metaKey || event.ctrlKey)) return
      event.preventDefault()
      setOpen((prev) => !prev)
    }
    document.addEventListener('keydown', onKeyDown)
    return () => document.removeEventListener('keydown', onKeyDown)
  }, [])

  // Cada apertura empieza en blanco: reabrir la paleta con la búsqueda
  // anterior puesta confunde más de lo que ahorra.
  useEffect(() => {
    if (!open) setTerm('')
  }, [open])

  const quickLinks = filterByTerm(buildQuickLinks(nav, !!auth.user), term, (l) => l.title)
  const searching = isSearchable(term)
  const showHits = searching && hasHits(results)
  const partial = searching && !loading && !error && results.failed.length > 0
  const resultCount = results.groups.reduce((n, g) => n + g.hits.length, 0)

  function go(url: string) {
    setOpen(false)
    router.visit(url)
  }

  let status = ''
  if (searching && loading) status = 'Buscando…'
  else if (searching && error) status = 'No se pudo buscar.'
  else if (searching && !showHits) status = 'Sin resultados.'
  else if (showHits) status = `${resultCount} resultados.`

  return (
    <>
      {/* Escritorio: parece un input pero es un botón; el foco lo toma el
          CommandInput del diálogo. Ancho fijo y `shrink-0`: el texto va en un
          `span` con `truncate` para que ceda él y el atajo quede dentro. */}
      <Button
        variant="outline"
        onClick={() => setOpen(true)}
        aria-label="Buscar"
        aria-keyshortcuts="Control+K Meta+K"
        className="hidden h-9 w-72 shrink-0 justify-start gap-2 px-3 font-normal text-muted-foreground lg:inline-flex"
      >
        <Search className="size-4 shrink-0" aria-hidden />
        <span className="min-w-0 flex-1 truncate text-left">
          Buscar {lower('clientPlural')} o secciones
        </span>
        <kbd className="pointer-events-none hidden shrink-0 items-center gap-0.5 rounded border border-border px-1.5 font-mono text-xs font-medium select-none lg:inline-flex">
          {isMac ? '⌘' : 'Ctrl'} K
        </kbd>
      </Button>

      <Button
        variant="ghost"
        size="icon"
        onClick={() => setOpen(true)}
        aria-label="Buscar"
        className="lg:hidden"
      >
        <Search className="size-4" aria-hidden />
      </Button>

      <CommandDialog
        open={open}
        onOpenChange={setOpen}
        title="Buscar"
        description={`Busca un ${lower('client')} o salta a una sección. Usa las flechas y Enter.`}
      >
        {/* `shouldFilter={false}`: los resultados del servidor no tienen por qué
            coincidir literalmente con lo tecleado (p. ej. un RUT sin puntos) y
            el filtro de cmdk los descartaría. Los accesos rápidos se filtran a
            mano con `filterByTerm`. */}
        <Command shouldFilter={false}>
        <CommandInput
          value={term}
          onValueChange={setTerm}
          maxLength={GLOBAL_SEARCH_MAX_LEN}
          placeholder="Nombre, RUT, correo o sección…"
          aria-label="Buscar"
        />
        {/* Anuncia el estado a lectores de pantalla sin mover el foco. */}
        <p role="status" aria-live="polite" className="sr-only">
          {status}
        </p>
        <CommandList>
          {searching && loading && !showHits ? (
            <div className="space-y-2 p-3" aria-hidden>
              <Skeleton className="h-9 w-full" />
              <Skeleton className="h-9 w-full" />
            </div>
          ) : null}

          {searching && error ? (
            <div role="alert" className="flex items-center gap-2 px-3 py-4 text-sm text-destructive">
              <TriangleAlert className="size-4 shrink-0" aria-hidden />
              No se pudo completar la búsqueda. Intenta de nuevo en unos segundos.
            </div>
          ) : null}

          {!loading && !error && !showHits && quickLinks.length === 0 ? (
            <CommandEmpty>{searching ? 'Sin resultados.' : 'Escribe para buscar.'}</CommandEmpty>
          ) : null}

          {showHits
            ? results.groups.map((group) => (
                <CommandGroup key={group.key} heading={group.label}>
                  {group.hits.map((hit) => (
                    <CommandItem
                      key={`${group.key}-${hit.id}`}
                      value={`${group.key}-${hit.id}`}
                      onSelect={() => go(hit.href)}
                    >
                      <Users className="size-4" aria-hidden />
                      <span className="min-w-0 flex-1">
                        <span className="block truncate font-medium">{hit.title}</span>
                        {hit.subtitle ? (
                          <span className="block truncate text-xs text-muted-foreground">
                            {hit.subtitle}
                          </span>
                        ) : null}
                      </span>
                      {hit.badge ? (
                        <Badge
                          className={
                            semanticBadge[hit.badgeTone ?? 'neutral'] ?? semanticBadge.neutral
                          }
                        >
                          {hit.badge}
                        </Badge>
                      ) : null}
                    </CommandItem>
                  ))}
                </CommandGroup>
              ))
            : null}

          {partial ? (
            <p className="px-3 py-2 text-xs text-muted-foreground">
              Algunos resultados no están disponibles en este momento.
            </p>
          ) : null}

          {quickLinks.length > 0 ? (
            <>
              {showHits ? <CommandSeparator /> : null}
              <CommandGroup heading="Ir a">
                {quickLinks.map((link) => {
                  const Icon = QUICK_LINK_ICON[link.icon]
                  return (
                    <CommandItem key={link.url} value={link.url} onSelect={() => go(link.url)}>
                      <Icon className="size-4" aria-hidden />
                      <span>{link.title}</span>
                    </CommandItem>
                  )
                })}
              </CommandGroup>
            </>
          ) : null}
        </CommandList>
        </Command>
      </CommandDialog>
    </>
  )
}
