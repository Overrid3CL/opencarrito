/** Badges y pills con la paleta semántica de Opencarrito (tokens en app.css). */
export const semanticBadge = {
  success: 'border-success/25 bg-success-muted text-success dark:text-success',
  warning: 'border-warning/25 bg-warning-muted text-warning dark:text-warning',
  danger: 'border-destructive/25 bg-destructive-muted text-destructive dark:text-destructive',
  info: 'border-info/20 bg-info-muted text-info-foreground',
  neutral: 'border-neutral/20 bg-neutral-muted text-neutral-foreground',
} as const

export type SemanticBadgeVariant = keyof typeof semanticBadge

/** Alertas y banners de advertencia. */
export const semanticAlertWarning =
  'border-warning/40 bg-warning-muted text-warning dark:text-warning [&_svg]:text-warning'

/** Alertas y banners de error o peligro. */
export const semanticAlertDanger =
  'border-destructive/40 bg-destructive-muted text-destructive dark:text-destructive [&_svg]:text-destructive'

/** Banner informativo (aviso suave en listados). */
export const semanticBannerWarning =
  'rounded-md border border-warning/40 bg-warning-muted px-3 py-2 text-sm text-warning dark:text-warning'

/** Filas de datos en tablas de listado (hover con tinte primario). */
export const tableRowHoverClassName =
  'border-b transition-colors hover:bg-row-hover has-aria-expanded:bg-row-hover data-[state=selected]:bg-row-hover'

/** Iconos y marca ✦ del Asistente IA (token `--ai-accent`, equivalente a violet-500). */
export const semanticAiIcon = 'text-ai-accent'
