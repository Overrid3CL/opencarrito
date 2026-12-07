import { tableRowHoverClassName } from '@/lib/semantic-styles'
import { cn } from '@/lib/utils'

/**
 * Superficie elevada (misma apariencia que contenedores de tabla).
 * Tokens `--border` y `--surface-shadow` en app.css.
 */
export const surfaceElevatedClassName =
  'rounded-lg border border-border bg-card shadow-[var(--surface-shadow)]'

/** Alias para uso explícito en JSX. */
export const surfaceElevationClassName = surfaceElevatedClassName

/** Contenedor de tablas en listados (superficie blanca sobre el canvas). */
export const tableContainerClassName = cn(
  surfaceElevatedClassName,
  'overflow-x-auto',
)

/** Paneles con borde (filtros, KPIs, secciones de formulario). */
export const surfacePanelClassName = surfaceElevatedClassName

/** Filas de datos en tablas de listado (hover igual en toda la app). */
export const tableDataRowClassName = tableRowHoverClassName

/** Fila de encabezado en tablas HTML nativas de listado. */
export const tableHeaderRowClassName = 'border-b bg-muted/50 text-left'

/** Celda `<th>` en listados: solo padding, sin `font-medium`. */
export const tableHeadCellClassName = 'px-4 py-2.5 lg:py-3'

/** Celda `<th>` alineada a la derecha (métricas). */
export const tableHeadCellRightClassName = 'px-4 py-2.5 lg:py-3 text-right'

/** Link primario dentro de celdas de tabla (nombre, código). */
export const tableLinkClassName = 'table-link'

/** Link secundario en tabla (referencia, cliente). Sin font-medium. */
export const tableSecondaryLinkClassName = 'table-link-secondary'
