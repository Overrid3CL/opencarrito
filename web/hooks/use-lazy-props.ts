import { useCallback, useEffect, useRef, useState } from 'react'
import { router } from '@inertiajs/react'

/**
 * Trae props declaradas como `gonertia.Optional` con una recarga parcial, la
 * primera vez que hacen falta.
 *
 * El caso son los catálogos que solo alimentan un control puntual —el listado
 * de clientes de un filtro, el de vehículos de un modal—: mandarlos en cada
 * render del listado los haría viajar en cada página, búsqueda y cambio de
 * fecha, cuando la mayoría de las visitas nunca abre ese control.
 *
 * `only` debe ser una referencia estable (una constante de módulo): entra en
 * las dependencias del hook y un literal en línea recrearía `load` en cada render.
 *
 * `only` debe ser una referencia estable (una constante de módulo): entra en
 * las dependencias del hook y un literal en línea recrearía `load` en cada render.
 *
 * `load()` es idempotente: la primera llamada dispara la recarga y las
 * siguientes no hacen nada, aunque el usuario abra y cierre el control.
 */
export function useLazyProps(only: string[]) {
  const requested = useRef(false)
  const [loading, setLoading] = useState(false)

  const load = useCallback(() => {
    if (requested.current) return
    requested.current = true
    setLoading(true)
    router.reload({
      only,
      onFinish: () => setLoading(false),
    })
  }, [only])

  return { load, loading }
}

/**
 * Variante para props opcionales que alimentan una pestaña o un diálogo: pide
 * la recarga cuando el bloque se vuelve visible (`enabled`) y la prop todavía
 * no llegó (`present`).
 *
 * A diferencia de `useLazyProps`, vuelve a pedirla si desaparece: un re-render
 * completo de la página —el que devuelve errores de validación tras un POST—
 * no incluye las props opcionales, y sin reintento la pestaña se quedaría en
 * el esqueleto. Dispara como mucho una vez por cada episodio de ausencia, así
 * que una prop que el servidor nunca manda (por permisos) no entra en bucle.
 */
export function useLazyPropsWhenMissing(only: string[], enabled: boolean, present: boolean) {
  const attempted = useRef(false)

  useEffect(() => {
    if (present) {
      attempted.current = false
      return
    }
    if (!enabled || attempted.current) return
    attempted.current = true
    router.reload({ only })
  }, [enabled, present, only])

  return enabled && !present
}
