'use client'

import { router } from '@inertiajs/react'
import { Lock } from 'lucide-react'
import { useCallback, useEffect, useRef, useState } from 'react'
import { Textarea } from '@/components/ui/textarea'
import { useTerminology } from '@/hooks/use-terminology'
import {
  ListPanel,
  ListPanelDescription,
  ListPanelHeader,
  ListPanelHeaderRow,
  ListPanelTitle,
} from '@/components/ui/list-panel'

type Props = {
  clientId: string
  notes: string
  readOnly?: boolean
}

export function ClientInternalNotesCard({ clientId, notes, readOnly }: Props) {
  const { lower } = useTerminology()
  const [value, setValue] = useState(notes)
  const timer = useRef<ReturnType<typeof setTimeout> | null>(null)

  useEffect(() => {
    setValue(notes)
  }, [notes])

  const save = useCallback(
    (next: string) => {
      router.patch(
        `/clients/${clientId}/internal-notes`,
        { internal_notes: next },
        { preserveScroll: true, preserveState: true },
      )
    },
    [clientId],
  )

  const onChange = (next: string) => {
    setValue(next)
    if (readOnly) return
    if (timer.current) clearTimeout(timer.current)
    timer.current = setTimeout(() => save(next), 800)
  }

  useEffect(() => {
    return () => {
      if (timer.current) clearTimeout(timer.current)
    }
  }, [])

  if (readOnly && !notes.trim()) {
    return null
  }

  return (
    <ListPanel>
      <ListPanelHeader>
        <ListPanelHeaderRow>
          <ListPanelTitle className="flex items-center gap-2">
            <Lock className="size-4 text-muted-foreground" aria-hidden />
            Notas internas
          </ListPanelTitle>
        </ListPanelHeaderRow>
        <ListPanelDescription>
          Solo visible para tu equipo. No se muestran al {lower('client')} ni en exportaciones.
        </ListPanelDescription>
      </ListPanelHeader>
      <div className="px-4 pb-4">
        {readOnly ? (
          <Textarea
            value={value}
            readOnly
            rows={4}
            className="resize-none bg-muted/30"
          />
        ) : (
          <Textarea
            value={value}
            onChange={(e) => onChange(e.target.value)}
            rows={4}
            className="resize-none"
          />
        )}
      </div>
    </ListPanel>
  )
}
