import { useCallback, useEffect, useState } from 'react'

/**
 * Borrador local de filtros secundarios (popover). La búsqueda va aparte con debounce.
 */
export function useFilterDraft<T extends Record<string, string>>(applied: T) {
  const [draft, setDraft] = useState<T>(applied)
  const [open, setOpen] = useState(false)

  // biome-ignore lint/correctness/useExhaustiveDependencies: se compara por contenido (JSON) para evitar resetear con cada render
  useEffect(() => {
    setDraft(applied)
  }, [JSON.stringify(applied)])

  // biome-ignore lint/correctness/useExhaustiveDependencies: se compara por contenido (JSON), igual que arriba
  const resetDraft = useCallback(() => {
    setDraft(applied)
  }, [JSON.stringify(applied)])

  useEffect(() => {
    if (open) resetDraft()
  }, [open, resetDraft])

  return { draft, setDraft, open, setOpen, resetDraft }
}
