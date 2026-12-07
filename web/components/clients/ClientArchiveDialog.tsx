'use client'

import { router } from '@inertiajs/react'
import { useState } from 'react'
import type { BlockingWork } from '@/components/clients/client-show-types'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { useTerminology } from '@/hooks/use-terminology'

type Props = {
  clientId: string
  open: boolean
  onOpenChange: (open: boolean) => void
  blockingWork?: BlockingWork[]
}

export function ClientArchiveDialog({ clientId, open, onOpenChange, blockingWork }: Props) {
  const [submitting, setSubmitting] = useState(false)
  const { lower } = useTerminology()

  const confirm = () => {
    setSubmitting(true)
    router.post(
      `/clients/${clientId}/archive`,
      {},
      {
        preserveScroll: true,
        onFinish: () => {
          setSubmitting(false)
          onOpenChange(false)
        },
      },
    )
  }

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>¿Archivar este {lower('client')}?</DialogTitle>
          <DialogDescription>
            El {lower('client')} quedará en solo lectura. No podrás crear nuevas órdenes ni cotizaciones hasta
            restaurarlo.
          </DialogDescription>
        </DialogHeader>
        {blockingWork && blockingWork.length > 0 ? (
          <div className="rounded-md border border-destructive/30 bg-destructive/10 p-3 text-sm">
            <p className="font-medium text-destructive">Hay órdenes abiertas que lo impiden:</p>
            <ul className="mt-2 list-inside list-disc text-muted-foreground">
              {blockingWork.map((w) => (
                <li key={w.id}>
                  {w.code} — {w.title} ({w.state})
                </li>
              ))}
            </ul>
          </div>
        ) : null}
        <DialogFooter>
          <Button variant="outline" onClick={() => onOpenChange(false)} disabled={submitting}>
            Cancelar
          </Button>
          <Button
            variant="destructive"
            onClick={confirm}
            disabled={submitting || (blockingWork != null && blockingWork.length > 0)}
          >
            Archivar
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
