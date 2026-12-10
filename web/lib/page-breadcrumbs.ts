import { OPERATION_NAV_GROUP_HREF, OPERATION_NAV_GROUP_LABEL } from '@/lib/nav-groups'
import { SETTINGS_SECTION_LABELS } from '@/lib/settings-nav'
import { term, type TermMap } from '@/lib/terminology'
import type { NavProps } from '@/types'

export type BreadcrumbItem = { label: string; href?: string }

export type BreadcrumbContext = {
  client?: { id: string; name: string }
  accountTab?: string
  /** Número del pedido, para la miga «Pedido 12». */
  orderNumber?: number
  /** Override label for the current (last) crumb when auto-resolution is too generic */
  terminalLabel?: string
}

const UUID_RE =
  /^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/i

/** Crockford base32 ULID (26 chars) or UUID */
const ENTITY_ID_RE =
  /^(?:[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}|[0-9A-HJKMNP-TV-Z]{26})$/i

const ACCOUNT_TAB_LABELS: Record<string, string> = {
  summary: 'Resumen',
  profile: 'Perfil',
  access: 'Acceso',
  security: 'Seguridad',
  notifications: 'Notificaciones',
  privacy: 'Privacidad',
}

function isEntityId(segment: string) {
  return UUID_RE.test(segment) || ENTITY_ID_RE.test(segment)
}

function clientCrumb(terms: TermMap | undefined, ctx?: BreadcrumbContext, id?: string) {
  const label = ctx?.client?.name ?? term(terms, 'client')
  const href = id ? `/clients/${id}` : ctx?.client?.id ? `/clients/${ctx.client.id}` : undefined
  return { label, href }
}

function accountTabLabel(tab: string) {
  return ACCOUNT_TAB_LABELS[tab] ?? ACCOUNT_TAB_LABELS.summary
}

function resolveAccountBreadcrumbs(path: string, searchParams?: URLSearchParams, ctx?: BreadcrumbContext) {
  const accountRoot = { label: 'Mi cuenta', href: '/account' }
  const security = { label: 'Seguridad', href: '/account?tab=security' }

  if (path === '/account/2fa/setup') {
    return [homeCrumb(), accountRoot, security, { label: 'Autenticación en dos pasos' }]
  }

  if (
    path === '/account/2fa/enable' ||
    path.includes('/account/2fa/backup-codes') ||
    ctx?.terminalLabel === 'Códigos de respaldo'
  ) {
    return [homeCrumb(), accountRoot, security, { label: 'Códigos de respaldo' }]
  }

  const tab = ctx?.accountTab ?? searchParams?.get('tab') ?? 'summary'
  if (tab === 'summary') {
    return [homeCrumb(), { label: 'Mi cuenta' }]
  }
  return [homeCrumb(), accountRoot, { label: accountTabLabel(tab) }]
}

function resolveSettingsBreadcrumbs(path: string) {
  // Configuración es la raíz de esta área: no se antepone "Inicio".
  const root = { label: 'Configuración', href: '/settings' }
  if (path === '/settings' || path === '/settings/') {
    return [{ label: 'Configuración' }]
  }
  const section = path.replace(/^\/settings\/?/, '').split('/')[0]
  const sectionLabel = SETTINGS_SECTION_LABELS[section]
  if (!sectionLabel) {
    return [root]
  }
  if (section === 'members' || section === 'roles') {
    // Miembros y Roles son sub-pestañas de Equipo (ver TEAM_TABS).
    const teamRoot = { label: 'Equipo', href: '/settings/members' }
    if (section === 'roles' && path.replace(/\/+$/, '') !== '/settings/roles') {
      return [root, teamRoot, { label: sectionLabel, href: '/settings/roles' }, { label: 'Detalle del rol' }]
    }
    return [root, teamRoot, { label: sectionLabel }]
  }
  if (section === 'taxes') {
    // Impuestos es sub-pestaña de General (ver GENERAL_TABS).
    return [root, { label: 'General', href: '/settings/general' }, { label: sectionLabel }]
  }
  return [root, { label: sectionLabel }]
}

function homeCrumb(): BreadcrumbItem {
  return { label: 'Inicio', href: '/' }
}

function operationCrumb(): BreadcrumbItem {
  return { label: OPERATION_NAV_GROUP_LABEL, href: OPERATION_NAV_GROUP_HREF }
}

function resolveOrdersBreadcrumbs(segments: string[], ctx?: BreadcrumbContext): BreadcrumbItem[] {
  const root = { label: 'Pedidos', href: '/orders' }
  if (segments.length === 0) {
    return [operationCrumb(), { label: 'Pedidos' }]
  }
  const label = ctx?.orderNumber != null ? `Pedido ${ctx.orderNumber}` : 'Pedido'
  return [operationCrumb(), root, { label }]
}

function resolveClientsBreadcrumbs(segments: string[], terms: TermMap | undefined, ctx?: BreadcrumbContext) {
  const clientsLabel = term(terms, 'clientPlural')
  const root = { label: clientsLabel, href: '/clients' }

  if (segments.length === 0) {
    return [operationCrumb(), { label: clientsLabel }]
  }

  if (segments[0] === 'create') {
    return [operationCrumb(), root, { label: ctx?.terminalLabel ?? 'Nuevo' }]
  }

  const clientId = isEntityId(segments[0]) ? segments[0] : undefined
  if (!clientId) {
    return [{ label: clientsLabel }]
  }

  const client = clientCrumb(terms, ctx, clientId)

  if (segments.length === 1) {
    return [operationCrumb(), root, { label: client.label }]
  }

  if (segments[1] === 'edit') {
    return [operationCrumb(), root, { label: client.label, href: client.href }, { label: 'Editar' }]
  }

  return [operationCrumb(), root, { label: client.label }]
}

/** Build breadcrumb trail from pathname, shared nav labels, and optional entity context. */
export function resolvePageBreadcrumbs(
  path: string,
  nav: NavProps,
  ctx?: BreadcrumbContext,
  searchParams?: URLSearchParams,
): BreadcrumbItem[] {
  const normalized = path.replace(/\/+$/, '') || '/'
  const segments = normalized.split('/').filter(Boolean)

  if (segments.length === 0) {
    return [{ label: 'Inicio' }]
  }

  const [area, ...rest] = segments

  switch (area) {
    case 'clients':
      return resolveClientsBreadcrumbs(rest, nav?.terms, ctx)
    case 'orders':
      return resolveOrdersBreadcrumbs(rest, ctx)
    case 'settings':
      return resolveSettingsBreadcrumbs(normalized)
    case 'account':
      return resolveAccountBreadcrumbs(normalized, searchParams, ctx)
    default:
      return []
  }
}
