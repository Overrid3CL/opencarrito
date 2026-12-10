import { REGIONS, type Config, type Customer, type FieldErrors, type Shipping } from '@opencarrito/core'
import { es } from '../texts'
import { Field, inputA11y } from './Field'
import { Notice } from './Notice'

type Props = {
  config: Config
  customer: Customer
  shipping: Shipping
  fieldErrors: FieldErrors
  notice?: string | null
  titleRef?: { current: HTMLHeadingElement | null }
  onCustomerChange: (customer: Customer) => void
  onShippingChange: (shipping: Shipping) => void
  onContinue: () => void
  onBack: () => void
}

function firstErrorField(errors: FieldErrors): string | null {
  const order = [
    'customer.email',
    'customer.name',
    'customer.phone',
    'customer.rut',
    'shipping.address.line1',
    'shipping.address.line2',
    'shipping.address.comuna',
    'shipping.address.region',
  ]
  for (const key of order) {
    if (errors[key]) return key
  }
  return Object.keys(errors)[0] ?? null
}

export function DetailsView({
  config,
  customer,
  shipping,
  fieldErrors,
  notice,
  titleRef,
  onCustomerChange,
  onShippingChange,
  onContinue,
  onBack,
}: Props) {
  const delivery = config.shipping.delivery.enabled
  const pickup = config.shipping.pickup.enabled
  const both = delivery && pickup
  const showAddress = shipping.method === 'delivery'

  function focusFirstError() {
    const key = firstErrorField(fieldErrors)
    if (!key) return
    const id = key.replace(/\./g, '-')
    document.getElementById(id)?.focus()
  }

  return (
    <div class="oc-view">
      <h2 class="oc-step-title" tabindex={-1} ref={titleRef}>
        {es.detailsTitle}
      </h2>
      {notice ? <Notice>{notice}</Notice> : null}

      <form
        class="oc-form"
        onSubmit={(event) => {
          event.preventDefault()
          onContinue()
          queueMicrotask(focusFirstError)
        }}
      >
        <Field id="customer-email" label={es.email} error={fieldErrors['customer.email']}>
          <input
            {...inputA11y('customer-email', fieldErrors['customer.email'])}
            class="oc-input"
            type="email"
            name="email"
            autocomplete="email"
            inputMode="email"
            value={customer.email}
            onInput={(event) =>
              onCustomerChange({ ...customer, email: (event.target as HTMLInputElement).value })
            }
          />
        </Field>

        <Field id="customer-name" label={es.name} error={fieldErrors['customer.name']}>
          <input
            {...inputA11y('customer-name', fieldErrors['customer.name'])}
            class="oc-input"
            type="text"
            name="name"
            autocomplete="name"
            value={customer.name}
            onInput={(event) =>
              onCustomerChange({ ...customer, name: (event.target as HTMLInputElement).value })
            }
          />
        </Field>

        <Field id="customer-phone" label={es.phone} error={fieldErrors['customer.phone']}>
          <input
            {...inputA11y('customer-phone', fieldErrors['customer.phone'])}
            class="oc-input"
            type="tel"
            name="tel"
            autocomplete="tel"
            inputMode="tel"
            value={customer.phone}
            onInput={(event) =>
              onCustomerChange({ ...customer, phone: (event.target as HTMLInputElement).value })
            }
          />
        </Field>

        <Field id="customer-rut" label={es.rut} error={fieldErrors['customer.rut']}>
          <input
            {...inputA11y('customer-rut', fieldErrors['customer.rut'])}
            class="oc-input"
            type="text"
            name="rut"
            value={customer.rut}
            onInput={(event) =>
              onCustomerChange({ ...customer, rut: (event.target as HTMLInputElement).value })
            }
          />
        </Field>

        {both ? (
          <fieldset class="oc-fieldset">
            <legend class="oc-label">{es.shippingMethod}</legend>
            <label class="oc-radio">
              <input
                type="radio"
                name="shipping-method"
                checked={shipping.method === 'delivery'}
                onChange={() =>
                  onShippingChange({
                    method: 'delivery',
                    line1: shipping.method === 'delivery' ? shipping.line1 : '',
                    line2: shipping.method === 'delivery' ? shipping.line2 : '',
                    comuna: shipping.method === 'delivery' ? shipping.comuna : '',
                    region: shipping.method === 'delivery' ? shipping.region : '',
                  })
                }
              />
              {es.deliveryOption(config.shipping.delivery.cost)}
            </label>
            <label class="oc-radio">
              <input
                type="radio"
                name="shipping-method"
                checked={shipping.method === 'pickup'}
                onChange={() => onShippingChange({ method: 'pickup' })}
              />
              {es.pickupOption}
            </label>
          </fieldset>
        ) : null}

        {showAddress ? (
          <>
            <Field
              id="shipping-address-line1"
              label={es.addressLine1}
              error={fieldErrors['shipping.address.line1']}
            >
              <input
                {...inputA11y('shipping-address-line1', fieldErrors['shipping.address.line1'])}
                class="oc-input"
                type="text"
                autocomplete="address-line1"
                value={shipping.method === 'delivery' ? shipping.line1 : ''}
                onInput={(event) => {
                  if (shipping.method !== 'delivery') return
                  onShippingChange({
                    ...shipping,
                    line1: (event.target as HTMLInputElement).value,
                  })
                }}
              />
            </Field>
            <Field
              id="shipping-address-line2"
              label={es.addressLine2}
              error={fieldErrors['shipping.address.line2']}
            >
              <input
                {...inputA11y('shipping-address-line2', fieldErrors['shipping.address.line2'])}
                class="oc-input"
                type="text"
                autocomplete="address-line2"
                value={shipping.method === 'delivery' ? shipping.line2 : ''}
                onInput={(event) => {
                  if (shipping.method !== 'delivery') return
                  onShippingChange({
                    ...shipping,
                    line2: (event.target as HTMLInputElement).value,
                  })
                }}
              />
            </Field>
            <Field
              id="shipping-address-comuna"
              label={es.comuna}
              error={fieldErrors['shipping.address.comuna']}
            >
              <input
                {...inputA11y('shipping-address-comuna', fieldErrors['shipping.address.comuna'])}
                class="oc-input"
                type="text"
                autocomplete="address-level2"
                value={shipping.method === 'delivery' ? shipping.comuna : ''}
                onInput={(event) => {
                  if (shipping.method !== 'delivery') return
                  onShippingChange({
                    ...shipping,
                    comuna: (event.target as HTMLInputElement).value,
                  })
                }}
              />
            </Field>
            <Field
              id="shipping-address-region"
              label={es.region}
              error={fieldErrors['shipping.address.region']}
            >
              <select
                {...inputA11y('shipping-address-region', fieldErrors['shipping.address.region'])}
                class="oc-input"
                value={shipping.method === 'delivery' ? shipping.region : ''}
                onChange={(event) => {
                  if (shipping.method !== 'delivery') return
                  onShippingChange({
                    ...shipping,
                    region: (event.target as HTMLSelectElement).value,
                  })
                }}
              >
                <option value="">Selecciona una región</option>
                {REGIONS.map((region) => (
                  <option key={region.code} value={region.code}>
                    {region.name}
                  </option>
                ))}
              </select>
            </Field>
          </>
        ) : null}

        {shipping.method === 'pickup' && pickup ? (
          <p class="oc-pickup-instructions">
            <strong>{es.pickupInstructions}</strong>
            <br />
            {config.shipping.pickup.instructions}
          </p>
        ) : null}

        <div class="oc-actions">
          <button type="button" class="oc-secondary" onClick={onBack}>
            {es.back}
          </button>
          <button type="submit" class="oc-continue">
            {es.continue}
          </button>
        </div>
      </form>
    </div>
  )
}
