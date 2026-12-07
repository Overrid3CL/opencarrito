export interface User {
  id: string
  email: string
  displayName: string
  avatarPath?: string
  role?: string
}

export interface OrgNavItem {
  id: string
  name: string
  slug: string
}

export interface NavProps {
  currentPath: string
  viewerRole?: string
  /**
   * Claves de permiso del usuario en la organización activa, ordenadas. Solo
   * para decidir qué se muestra (ver `@/lib/permissions`); el servidor autoriza
   * cada petición con el mismo conjunto. Ausente = ningún permiso.
   */
  permissions?: string[]
  activeOrgId?: string
  orgs?: OrgNavItem[]
  multitenant: boolean
  /**
   * Vocabulario del rubro de la organización activa, ya resuelto por el
   * servidor (`internal/platform/terminology`). Se lee con `useTerminology()`
   * (`@/hooks/use-terminology`), que cae al texto por defecto si falta una clave.
   */
  terms?: Record<string, string>
  enabledModules?: string[]
  /** Muestra la entrada "Administración" (operadores de la plataforma). */
  platformAdmin?: boolean
}

/** Sesión de soporte ("Entrar como este usuario"); null en sesiones normales. */
export interface ImpersonationProps {
  userId: string
  userEmail: string
  displayName: string
  /** Fin duro de la sesión de soporte (RFC3339). */
  expiresAt: string
}

export interface FlashMessage {
  message: string
  description?: string
}

export interface FlashProps {
  success?: FlashMessage
  danger?: FlashMessage
  warning?: FlashMessage
  info?: FlashMessage
}

export type SharedProps = {
  appName: string
  csrfToken: string
  auth: { user: User | null }
  flash: FlashProps
  nav: NavProps
  impersonation: ImpersonationProps | null
  errors?: Record<string, string>
}

export interface AccountDTO {
  tab: string
  errCode?: string
  email: string
  displayName: string
  role: string
  memberSince: string
  emailVerified: boolean
  twoFaEnabled: boolean
  magicLinkEnabled: boolean
  oauthEnabled: boolean
  linkedOAuth: { provider: string; label: string; connectedAt: string }[]
  sessions: { id: string; deviceLabel: string; current: boolean }[]
  notifyProduct: boolean
  /** Últimos eventos de seguridad de la cuenta (auth_events). */
  activity?: AccountActivityItemDTO[] | null
}

export interface AccountActivityItemDTO {
  id: string
  type: string
  label: string
  ipAddress: string
  /** `dd/mm/aaaa hh:mm` ya formateado por el servidor. */
  when: string
  /** Acción de un administrador de soporte sobre la cuenta. */
  bySupport: boolean
  /** Intento fallido o bloqueo. */
  failed: boolean
}

/** Opción del selector de rubro, tal como la sirve `organization.IndustryOptions()`. */
export interface IndustryOption {
  code: string
  label: string
  description: string
}

export interface OrgSettingsDTO {
  id: string
  name: string
  legalName: string
  slug: string
  currency: string
  /** Rubro registrado (`internal/platform/industry`); define el vocabulario. */
  industryCode: string
  defaultTaxRate?: TaxRateDTO
  tradeName: string
  addressLine1: string
  city: string
  province: string
  email: string
  phone: string
}

export interface MemberDTO {
  id: string
  userId: string
  email: string
  displayName: string
  /** Rol base (texto): owner | admin | member. */
  role: string
  /** Id del rol de la organización ('' si aún no está enlazado). */
  roleId: string
  roleName: string
}

export interface InvitationDTO {
  id: string
  email: string
  role: string
  roleId: string
  roleName: string
  expiresAt: string
  createdAt: string
}

/** Rol de la organización (de sistema o personalizado). */
export interface RoleDTO {
  id: string
  slug: string
  name: string
  description: string
  baseRole: 'owner' | 'admin' | 'member'
  isSystem: boolean
  memberCount: number
  /** El usuario actual puede editar/borrar este rol. */
  editable: boolean
  /** El usuario actual puede asignar este rol o invitar con él. */
  assignable: boolean
}

export interface PermissionDefDTO {
  key: string
  label: string
  ownerOnly: boolean
}

export interface PermissionGroupDTO {
  key: string
  label: string
  permissions: PermissionDefDTO[]
}

export interface TaxRateDTO {
  id: string
  name: string
  percent: number
  isDefault: boolean
}

export interface ModuleFlagDTO {
  key: string
  name: string
  description: string
  enabled: boolean
}

export interface ModuleDTO {
  code: string
  name: string
  description: string
  category: string
  status: string
  enabled: boolean
  core: boolean
  flags: ModuleFlagDTO[]
}

export interface ViewerRoleDTO {
  orgId: string
  userId: string
  role: string
}

export interface HomeDashboardDTO {
  orgName: string
  todayDate: string
  clientCount: number
  showOnboarding: boolean
}

export type HomeProps = {
  dashboard: HomeDashboardDTO
}

export interface AdminOrgListDTO {
  id: string
  name: string
  slug: string
  memberCount: number
  createdAt: string
}

export interface AdminUserListDTO {
  id: string
  email: string
  displayName: string
  isPlatformAdmin: boolean
  emailVerified: boolean
  locked: boolean
  lockedUntil: string
  organizationCount: number
  lastActivityAt: string
  createdAt: string
  canImpersonate: boolean
}

export interface AdminOverviewDTO {
  organizations: number
  users: number
  lockedUsers: number
  newOrganizations: number
  newUsers: number
  recentDays: number
  recentOrganizations: AdminOrgListDTO[]
  recentUsers: AdminUserListDTO[]
}

/** Fila de /admin/outbox: sin cuerpo y con el destinatario enmascarado. */
export interface AdminOutboxMessageDTO {
  id: string
  orgId: string
  orgName: string
  channel: string
  recipient: string
  subject: string
  status: string
  attempts: number
  nextAttemptAt: string
  lastError: string
  createdAt: string
  sentAt: string
  canRetry: boolean
}

export interface AdminOutboxListDTO {
  items: AdminOutboxMessageDTO[]
  total: number
  page: number
  pageSize: number
  query: string
  status: string
  sort?: { by: string; dir: string }
  counts: { status: string; count: number }[]
  maxAttempts: number
}

export interface AdminListPageDTO<T> {
  items: T[]
  total: number
  page: number
  pageSize: number
  query: string
  /** Orden aplicado por el servidor ({by:'', dir:''} = por defecto). */
  sort?: { by: string; dir: string }
}

export interface AdminOrgMemberDTO {
  userId: string
  email: string
  displayName: string
  role: string
  joinedAt: string
  canImpersonate: boolean
}

export interface AdminPlatformActionDTO {
  action: string
  actorEmail: string
  reason: string
  occurredAt: string
}

export interface AdminOrgDetailDTO {
  org: AdminOrgListDTO
  legalName: string
  createdByEmail: string
  members: AdminOrgMemberDTO[]
  enabledModules: string[]
  platformActions: AdminPlatformActionDTO[]
}

export type ApiKeyScope = 'read' | 'read_write'
export type ApiKeyStatus = 'active' | 'expired' | 'revoked'

export interface ApiKeyDTO {
  id: string
  name: string
  /** Prefijo visible (nunca la clave completa). */
  prefix: string
  scope: ApiKeyScope
  status: ApiKeyStatus
  createdBy: string
  createdAt: string
  lastUsedAt: string
  expiresAt: string
  revokedAt: string
}

/** Clave recién creada: `key` es el secreto completo, solo viaja en esa respuesta. */
export interface CreatedApiKeyDTO extends ApiKeyDTO {
  key: string
}

export type PageProps<T = Record<string, unknown>> = SharedProps & T

declare module '@inertiajs/core' {
  interface PageProps extends SharedProps {}
}
