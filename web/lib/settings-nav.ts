import {
  Blocks,
  Building2,
  KeyRound,
  Receipt,
  CreditCard,
  Store,
  Truck,
  ScrollText,
  ShieldCheck,
  TriangleAlert,
  Users,
  Webhook,
  type LucideIcon,
} from 'lucide-react'
import { PERM, hasPerm, type PermissionKey } from '@/lib/permissions'
import type { NavProps } from '@/types'

type SettingsNavSource = Pick<NavProps, 'enabledModules' | 'permissions'>

/**
 * Fuente única de verdad para las secciones de Configuración.
 *
 * De aquí se derivan el panel de Configuración del sidebar (`app-sidebar.tsx`),
 * el hub (`Settings/Index.tsx`) y las etiquetas de breadcrumb
 * (`page-breadcrumbs.ts`), evitando que una sección quede registrada en un
 * lugar y olvidada en otro.
 */
export type SettingsSection = {
  /** Slug usado en la URL (`/settings/<code>`) y como clave de breadcrumb. */
  code: string
  title: string
  description: string
  url: string
  icon: LucideIcon
  destructive?: boolean
  /** Agrupa el ítem en el panel de Configuración del sidebar. */
  menuGroup: 'workspace' | 'advanced'
  /**
   * Rutas adicionales que pertenecen a la sección (sub-pestañas con URL propia,
   * p. ej. Impuestos dentro de General). Además de `url` y sus subrutas.
   */
  extraUrls?: string[]
  /** Módulo que debe estar en `nav.enabledModules` para mostrar la sección. */
  requiredModule?: string
  /**
   * Permisos que el usuario debe tener TODOS (`nav.permissions`). Refleja lo que
   * exige el backend ruta por ruta: General, Módulos y Peligro piden
   * `settings.manage`; Equipo solo `team.view`; Auditoría y API keys tienen
   * su propio middleware.
   */
  permissions: readonly PermissionKey[]
}

export const SETTINGS_SECTIONS: SettingsSection[] = [
  {
    code: 'general',
    title: 'General',
    description: 'Datos generales e impuestos del espacio de trabajo.',
    url: '/settings/general',
    icon: Building2,
    menuGroup: 'workspace',
    extraUrls: ['/settings/taxes'],
    permissions: [PERM.settingsManage],
  },
  {
    code: 'team',
    title: 'Equipo',
    description: 'Miembros, invitaciones y roles del espacio de trabajo.',
    url: '/settings/members',
    icon: Users,
    menuGroup: 'workspace',
    extraUrls: ['/settings/roles'],
    permissions: [PERM.teamView],
  },
  {
    code: 'modules',
    title: 'Módulos',
    description: 'Activa o desactiva funciones para la organización.',
    url: '/settings/modules',
    icon: Blocks,
    menuGroup: 'workspace',
    permissions: [PERM.settingsManage],
  },
  {
    code: 'store',
    title: 'Tienda',
    description: 'Nombre público, entrega, dominios y claves del widget.',
    url: '/settings/store',
    icon: Store,
    menuGroup: 'workspace',
    permissions: [PERM.storeManage],
  },
  {
    code: 'shipping',
    title: 'Despacho',
    description: 'Costo fijo o tarifas por zona y peso.',
    url: '/settings/shipping',
    icon: Truck,
    menuGroup: 'workspace',
    permissions: [PERM.storeManage],
  },
  {
    code: 'payments',
    title: 'Pagos',
    description: 'Claves de cada pasarela, en modo de prueba y modo real.',
    url: '/settings/payments',
    icon: CreditCard,
    menuGroup: 'workspace',
    permissions: [PERM.paymentManage],
  },
  {
    code: 'webhooks',
    title: 'Webhooks',
    description: 'Avisos firmados a tu sistema cuando un pedido se paga.',
    url: '/settings/webhooks',
    icon: Webhook,
    menuGroup: 'workspace',
    permissions: [PERM.webhookManage],
  },
  {
    code: 'audit',
    title: 'Auditoría',
    description: 'Historial de acciones administrativas de la organización.',
    url: '/settings/audit',
    icon: ScrollText,
    menuGroup: 'advanced',
    permissions: [PERM.auditView],
  },
  {
    code: 'api-keys',
    title: 'API keys',
    description: 'Claves para integrar la API pública con otros sistemas.',
    url: '/settings/api-keys',
    icon: KeyRound,
    menuGroup: 'advanced',
    permissions: [PERM.apikeyManage],
  },
  {
    code: 'danger',
    title: 'Peligro',
    description: 'Eliminar el espacio de trabajo.',
    url: '/settings/danger',
    icon: TriangleAlert,
    destructive: true,
    menuGroup: 'advanced',
    permissions: [PERM.settingsManage],
  },
]

export const SETTINGS_WORKSPACE_GROUP_LABEL = 'CONFIGURACIÓN'
export const SETTINGS_ADVANCED_GROUP_LABEL = 'AVANZADO'

/** Secciones visibles según permisos y módulos habilitados. */
export function resolveSettingsSections(nav: SettingsNavSource): SettingsSection[] {
  const modules = nav.enabledModules ?? []
  return SETTINGS_SECTIONS.filter((section) => {
    if (!section.permissions.every((key) => hasPerm(nav, key))) {
      return false
    }
    if (section.requiredModule && !modules.includes(section.requiredModule)) {
      return false
    }
    return true
  })
}

export function resolveSettingsSectionsByGroup(nav: SettingsNavSource): {
  workspace: SettingsSection[]
  advanced: SettingsSection[]
} {
  const sections = resolveSettingsSections(nav)
  return {
    workspace: sections.filter((section) => section.menuGroup === 'workspace'),
    advanced: sections.filter((section) => section.menuGroup === 'advanced'),
  }
}

/** ¿El usuario ve al menos una sección? Decide si se muestra el acceso a Configuración. */
export function canAccessSettings(nav: SettingsNavSource): boolean {
  return resolveSettingsSections(nav).length > 0
}

/**
 * Destino del acceso «Configuración»: la primera sección visible (el hub
 * `/settings` exige `settings.manage`, así que no sirve de entrada general).
 */
export function settingsEntryUrl(nav: SettingsNavSource): string {
  return resolveSettingsSections(nav)[0]?.url ?? '/settings'
}

/**
 * Etiquetas por slug para breadcrumbs.
 */
export const SETTINGS_SECTION_LABELS: Record<string, string> = {
  ...Object.fromEntries(SETTINGS_SECTIONS.map((section) => [section.code, section.title])),
  // Miembros, Roles e Impuestos son sub-pestañas de Equipo y General, pero sus
  // páginas siguen necesitando una etiqueta de breadcrumb.
  members: 'Miembros',
  roles: 'Roles',
  taxes: 'Impuestos',
}

export type GeneralTab = {
  /** Slug usado en la URL (`/settings/<code>`). */
  code: string
  title: string
  url: string
  icon: LucideIcon
  /** Módulo que debe estar en `nav.enabledModules` para mostrar la pestaña. */
  requiredModule?: string
  /** Permiso que debe tener el usuario (`nav.permissions`) para ver la pestaña. */
  permission: PermissionKey
}

/** Sub-pestañas de la sección General (navegación por ruta). */
export const GENERAL_TABS: GeneralTab[] = [
  {
    code: 'general',
    title: 'General',
    url: '/settings/general',
    icon: Building2,
    permission: PERM.settingsManage,
  },
  {
    code: 'taxes',
    title: 'Impuestos',
    url: '/settings/taxes',
    icon: Receipt,
    permission: PERM.settingsManage,
  },
]

/** Pestañas de General visibles según permisos y módulos habilitados. */
export function resolveGeneralTabs(
  nav: Pick<NavProps, 'enabledModules' | 'permissions'>,
): GeneralTab[] {
  const modules = nav.enabledModules ?? []
  return GENERAL_TABS.filter(
    (tab) =>
      hasPerm(nav, tab.permission) && (!tab.requiredModule || modules.includes(tab.requiredModule)),
  )
}

export type TeamTab = {
  code: string
  title: string
  url: string
  icon: LucideIcon
  permission: PermissionKey
}

/** Sub-pestañas de la sección Equipo (navegación por ruta). */
export const TEAM_TABS: TeamTab[] = [
  {
    code: 'members',
    title: 'Miembros',
    url: '/settings/members',
    icon: Users,
    permission: PERM.teamView,
  },
  {
    code: 'roles',
    title: 'Roles',
    url: '/settings/roles',
    icon: ShieldCheck,
    permission: PERM.teamView,
  },
]

/** Pestañas de Equipo visibles según permisos. */
export function resolveTeamTabs(nav: Pick<NavProps, 'permissions'>): TeamTab[] {
  return TEAM_TABS.filter((tab) => hasPerm(nav, tab.permission))
}

function normalizePath(path: string): string {
  const withoutQuery = path.split(/[?#]/)[0] ?? ''
  return withoutQuery.replace(/\/+$/, '') || '/'
}

function matchesUrl(path: string, url: string): boolean {
  return path === url || path.startsWith(`${url}/`)
}

/** Sección de Configuración que corresponde a una ruta (incluye subrutas y `extraUrls`). */
export function findSettingsSection(path: string): SettingsSection | undefined {
  const normalized = normalizePath(path)
  let best: SettingsSection | undefined
  let bestLength = -1
  for (const section of SETTINGS_SECTIONS) {
    for (const url of [section.url, ...(section.extraUrls ?? [])]) {
      if (matchesUrl(normalized, url) && url.length > bestLength) {
        best = section
        bestLength = url.length
      }
    }
  }
  return best
}

/** ¿La ruta pertenece a Configuración? (el sidebar cambia de panel). */
export function isSettingsPath(path: string): boolean {
  const normalized = normalizePath(path)
  return normalized === '/settings' || normalized.startsWith('/settings/')
}

/** Clave de sessionStorage con la última página de la app fuera de Configuración. */
export const LAST_APP_PATH_KEY = 'app:last-app-path'

type PathStorage = Pick<Storage, 'getItem' | 'setItem'>

function isInternalAppPath(path: string): boolean {
  return path.startsWith('/') && !path.startsWith('//') && !isSettingsPath(path)
}

/**
 * Destino de «Volver» del panel de Configuración. Se persiste en
 * sessionStorage para que una recarga completa estando en Configuración siga
 * volviendo a la página de la app de antes y no a "/". Solo acepta rutas
 * internas ("/x", nunca "//host") que no sean de Configuración.
 */
export function readLastAppPath(storage: PathStorage | null | undefined): string {
  try {
    const value = storage?.getItem(LAST_APP_PATH_KEY) ?? ''
    if (isInternalAppPath(value)) return value
  } catch {
    // Almacenamiento bloqueado (modo privado, política del navegador).
  }
  return '/'
}

export function rememberLastAppPath(storage: PathStorage | null | undefined, path: string): void {
  if (!isInternalAppPath(path)) return
  try {
    storage?.setItem(LAST_APP_PATH_KEY, path)
  } catch {
    // Sin almacenamiento solo se pierde el recuerdo tras recargar.
  }
}
