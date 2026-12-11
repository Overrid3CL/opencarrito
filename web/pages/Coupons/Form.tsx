import type { FormEvent, ReactNode } from 'react'
import { Head, Link, useForm } from '@inertiajs/react'
import AppLayout from '@/layouts/AppLayout'
import { PageHeader } from '@/components/page-header'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import type { CouponDTO } from '@/lib/coupons'
import type { PageProps } from '@/types'

type Props = PageProps<{ coupon: CouponDTO | null }>

function FieldError({ id, message }: { id: string; message?: string }) {
  if (!message) return null
  return (
    <p id={id} role="alert" className="text-sm text-destructive">
      {message}
    </p>
  )
}

function Form({ coupon }: Props) {
  const editing = coupon != null
  const form = useForm({
    code: coupon?.code ?? '',
    kind: coupon?.kind ?? 'percent',
    value: coupon ? String(coupon.value) : '',
    min_subtotal: coupon && coupon.minSubtotal > 0 ? String(coupon.minSubtotal) : '',
    max_uses: coupon?.maxUses != null ? String(coupon.maxUses) : '',
    starts_at: coupon?.startsAtInput ?? '',
    ends_at: coupon?.endsAtInput ?? '',
  })
  const errors = form.errors as Record<string, string | undefined>

  function submit(e: FormEvent) {
    e.preventDefault()
    form.post(editing ? `/coupons/${coupon.id}` : '/coupons', { preserveScroll: true })
  }

  const percent = form.data.kind === 'percent'

  return (
    <>
      <Head title={editing ? `Cupón ${coupon.code}` : 'Nuevo cupón'} />
      <PageHeader
        title={editing ? `Editar cupón ${coupon.code}` : 'Nuevo cupón'}
        description="Los cambios no alteran los pedidos que ya se crearon."
      />
      <form onSubmit={submit} className="max-w-xl space-y-5" noValidate>
        <div className="space-y-1.5">
          <Label htmlFor="coupon-code">Código</Label>
          <Input
            id="coupon-code"
            className="font-mono uppercase"
            value={form.data.code}
            onChange={(e) => form.setData('code', e.target.value)}
            disabled={editing}
            aria-invalid={errors.code ? true : undefined}
            aria-describedby={errors.code ? 'coupon-code-error' : undefined}
          />
          <p className="text-xs text-muted-foreground">
            De 3 a 40 caracteres: letras, números, guion y guion bajo. No distingue mayúsculas.
          </p>
          <FieldError id="coupon-code-error" message={errors.code} />
        </div>

        <fieldset className="space-y-1.5">
          <legend className="text-sm font-medium">Tipo de descuento</legend>
          <div className="flex gap-4 text-sm">
            <label className="flex items-center gap-2">
              <input
                type="radio"
                name="kind"
                value="percent"
                checked={percent}
                onChange={() => form.setData('kind', 'percent')}
              />
              Porcentaje
            </label>
            <label className="flex items-center gap-2">
              <input
                type="radio"
                name="kind"
                value="fixed"
                checked={!percent}
                onChange={() => form.setData('kind', 'fixed')}
              />
              Monto fijo
            </label>
          </div>
          <FieldError id="coupon-kind-error" message={errors.kind} />
        </fieldset>

        <div className="space-y-1.5">
          <Label htmlFor="coupon-value">{percent ? 'Porcentaje (1 a 100)' : 'Monto en pesos'}</Label>
          <Input
            id="coupon-value"
            type="number"
            inputMode="numeric"
            min={1}
            className="font-mono"
            value={form.data.value}
            onChange={(e) => form.setData('value', e.target.value)}
            aria-invalid={errors.value ? true : undefined}
            aria-describedby={errors.value ? 'coupon-value-error' : undefined}
          />
          <FieldError id="coupon-value-error" message={errors.value} />
        </div>

        <div className="space-y-1.5">
          <Label htmlFor="coupon-min">Compra mínima (pesos, opcional)</Label>
          <Input
            id="coupon-min"
            type="number"
            inputMode="numeric"
            min={0}
            className="font-mono"
            value={form.data.min_subtotal}
            onChange={(e) => form.setData('min_subtotal', e.target.value)}
            aria-invalid={errors.min_subtotal ? true : undefined}
            aria-describedby={errors.min_subtotal ? 'coupon-min-error' : undefined}
          />
          <FieldError id="coupon-min-error" message={errors.min_subtotal} />
        </div>

        <div className="space-y-1.5">
          <Label htmlFor="coupon-max">Usos máximos (opcional)</Label>
          <Input
            id="coupon-max"
            type="number"
            inputMode="numeric"
            min={1}
            className="font-mono"
            value={form.data.max_uses}
            onChange={(e) => form.setData('max_uses', e.target.value)}
            aria-invalid={errors.max_uses ? true : undefined}
            aria-describedby={errors.max_uses ? 'coupon-max-error' : undefined}
          />
          <p className="text-xs text-muted-foreground">Sin valor, el cupón no tiene tope de usos.</p>
          <FieldError id="coupon-max-error" message={errors.max_uses} />
        </div>

        <div className="grid gap-4 sm:grid-cols-2">
          <div className="space-y-1.5">
            <Label htmlFor="coupon-starts">Vigente desde (opcional)</Label>
            <Input
              id="coupon-starts"
              type="datetime-local"
              value={form.data.starts_at}
              onChange={(e) => form.setData('starts_at', e.target.value)}
              aria-invalid={errors.starts_at ? true : undefined}
              aria-describedby={errors.starts_at ? 'coupon-starts-error' : undefined}
            />
            <FieldError id="coupon-starts-error" message={errors.starts_at} />
          </div>
          <div className="space-y-1.5">
            <Label htmlFor="coupon-ends">Vigente hasta (opcional)</Label>
            <Input
              id="coupon-ends"
              type="datetime-local"
              value={form.data.ends_at}
              onChange={(e) => form.setData('ends_at', e.target.value)}
              aria-invalid={errors.ends_at ? true : undefined}
              aria-describedby={errors.ends_at ? 'coupon-ends-error' : undefined}
            />
            <FieldError id="coupon-ends-error" message={errors.ends_at} />
          </div>
        </div>
        <p className="text-xs text-muted-foreground">Las fechas se interpretan en la hora de Chile.</p>

        <div className="flex gap-2">
          <Button type="submit" disabled={form.processing}>
            {form.processing ? 'Guardando...' : editing ? 'Guardar cambios' : 'Crear cupón'}
          </Button>
          <Button asChild variant="ghost">
            <Link href="/coupons">Cancelar</Link>
          </Button>
        </div>
      </form>
    </>
  )
}

Form.layout = (page: ReactNode) => <AppLayout>{page}</AppLayout>
export default Form
