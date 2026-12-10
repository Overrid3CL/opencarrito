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
import { fulfillmentActionLabel } from '@/lib/orders'

type Tracking = {
  carrier: string
  number: string
  url: string
}

type Props = {
  open: boolean
  onOpenChange: (open: boolean) => void
  orderId: string
  shippingMethod: string
  mode: 'fulfill' | 'tracking'
  initial?: Tracking | null
}

export function FulfillDialog({
  open,
  onOpenChange,
  orderId,
  shippingMethod,
  mode,
  initial,
}: Props) {
  const isPickup = shippingMethod === 'pickup'
  const form = useForm({
    carrier: initial?.carrier ?? '',
    tracking_number: initial?.number ?? '',
    tracking_url: initial?.url ?? '',
    notify_buyer: true,
  })

  const title =
    mode === 'tracking' ? 'Editar seguimiento' : fulfillmentActionLabel(shippingMethod)
  const path = mode === 'tracking' ? `/orders/${orderId}/tracking` : `/orders/${orderId}/fulfill`

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>{title}</DialogTitle>
          <DialogDescription>
            {isPickup && mode === 'fulfill'
              ? 'Confirma que el comprador retiró el pedido.'
              : 'Los datos de seguimiento son opcionales.'}
          </DialogDescription>
        </DialogHeader>
        <form
          className="space-y-4"
          onSubmit={(event) => {
            event.preventDefault()
            form.post(path, {
              preserveScroll: true,
              onSuccess: () => onOpenChange(false),
            })
          }}
        >
          {!isPickup || mode === 'tracking' ? (
            <>
              <div className="space-y-1">
                <Label htmlFor="carrier">Transportista</Label>
                <Input
                  id="carrier"
                  value={form.data.carrier}
                  maxLength={80}
                  disabled={form.processing}
                  aria-invalid={Boolean(form.errors.carrier)}
                  onChange={(event) => form.setData('carrier', event.target.value)}
                />
                {form.errors.carrier ? (
                  <p className="text-sm text-destructive">{form.errors.carrier}</p>
                ) : null}
              </div>
              <div className="space-y-1">
                <Label htmlFor="tracking_number">Número de seguimiento</Label>
                <Input
                  id="tracking_number"
                  value={form.data.tracking_number}
                  maxLength={80}
                  disabled={form.processing}
                  aria-invalid={Boolean(form.errors.tracking_number)}
                  onChange={(event) => form.setData('tracking_number', event.target.value)}
                />
                {form.errors.tracking_number ? (
                  <p className="text-sm text-destructive">{form.errors.tracking_number}</p>
                ) : null}
              </div>
              <div className="space-y-1">
                <Label htmlFor="tracking_url">Enlace de seguimiento</Label>
                <Input
                  id="tracking_url"
                  value={form.data.tracking_url}
                  maxLength={500}
                  disabled={form.processing}
                  aria-invalid={Boolean(form.errors.tracking_url)}
                  onChange={(event) => form.setData('tracking_url', event.target.value)}
                />
                {form.errors.tracking_url ? (
                  <p className="text-sm text-destructive">{form.errors.tracking_url}</p>
                ) : null}
              </div>
            </>
          ) : null}
          {mode === 'fulfill' && !isPickup ? (
            <label className="flex items-center gap-2 text-sm">
              <input
                type="checkbox"
                checked={form.data.notify_buyer}
                disabled={form.processing}
                onChange={(event) => form.setData('notify_buyer', event.target.checked)}
              />
              Avisar al comprador por correo
            </label>
          ) : null}
          <DialogFooter>
            <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
              Volver
            </Button>
            <Button type="submit" disabled={form.processing}>
              {mode === 'tracking' ? 'Guardar' : title}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  )
}
