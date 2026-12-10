import { useForm } from '@inertiajs/react'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'

type Props = {
  open: boolean
  onOpenChange: (open: boolean) => void
  orderId: string
  status: string
}

export function CancelDialog({ open, onOpenChange, orderId, status }: Props) {
  const form = useForm({
    expected_status: status,
    reason: '',
    notify_buyer: true,
  })

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>Cancelar pedido</DialogTitle>
          <DialogDescription>
            {status === 'paid'
              ? 'Este pedido ya está pagado. Cancelarlo aquí no devuelve el dinero: el reembolso se hace desde tu pasarela de pago.'
              : 'El comprador ya no podrá pagar este pedido.'}
          </DialogDescription>
        </DialogHeader>
        <form
          className="space-y-4"
          onSubmit={(event) => {
            event.preventDefault()
            form.transform((data) => ({ ...data, expected_status: status }))
            form.post(`/orders/${orderId}/cancel`, {
              preserveScroll: true,
              onSuccess: () => onOpenChange(false),
            })
          }}
        >
          <div className="space-y-1">
            <Label htmlFor="cancel-reason">Motivo (opcional)</Label>
            <Input
              id="cancel-reason"
              value={form.data.reason}
              maxLength={500}
              disabled={form.processing}
              aria-invalid={Boolean(form.errors.reason)}
              onChange={(event) => form.setData('reason', event.target.value)}
            />
            <p className="text-xs text-muted-foreground">El comprador lo verá en el correo</p>
            {form.errors.reason ? (
              <p className="text-sm text-destructive">{form.errors.reason}</p>
            ) : null}
          </div>
          <label className="flex items-center gap-2 text-sm">
            <input
              type="checkbox"
              checked={form.data.notify_buyer}
              disabled={form.processing}
              onChange={(event) => form.setData('notify_buyer', event.target.checked)}
            />
            Avisar al comprador por correo
          </label>
          <DialogFooter>
            <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
              Volver
            </Button>
            <Button type="submit" variant="destructive" disabled={form.processing}>
              Cancelar pedido
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  )
}
