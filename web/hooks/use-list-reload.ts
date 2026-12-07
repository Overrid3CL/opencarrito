import { useCallback, useState } from 'react'
import { router } from '@inertiajs/react'

/**
 * Navegación de un listado: búsqueda, filtros y paginación.
 *
 * Dos cosas que `router.get` suelto no daba:
 *
 * 1. **Recarga parcial.** Cambiar un filtro volvía a pedir *todas* las props de
 *    la página —catálogos, permisos, opciones de los selectores— cuando lo
 *    único que cambia es la página de resultados. `only` deja viajar solo eso;
 *    el resto lo conserva el cliente del page object anterior.
 * 2. **Estado de carga.** Inertia mantiene las filas viejas en pantalla
 *    mientras llega la respuesta, así que sin esto la única señal era la barra
 *    de progreso del navbar y la tabla saltaba de golpe. `reloading` permite
 *    mostrar el esqueleto en el sitio donde está pasando algo.
 *
 * `only` debe ser una referencia estable (una constante de módulo): entra en
 * las dependencias del callback.
 *
 * `only` debe ser una referencia estable (una constante de módulo): entra en
 * las dependencias del callback.
 */
export function useListReload(url: string, only: string[]) {
  const [reloading, setReloading] = useState(false)

  const reload = useCallback(
    (params: Record<string, string | number>) => {
      router.get(url, params, {
        only,
        preserveState: true,
        preserveScroll: true,
        onStart: () => setReloading(true),
        onFinish: () => setReloading(false),
      })
    },
    [url, only],
  )

  return { reload, reloading }
}
