import { formatCLP, isComplete, subtotal, unitPrice, type Line } from '@opencarrito/core'
import { useEffect, useRef, useState } from 'preact/hooks'
import { es } from '../texts-entry'
import { IconMinus, IconPlus, IconTrash } from './icons'
import { valueLabel } from './options'

type Props = {
  lines: Line[]
  notice?: string
  /** Texto y estado del botón mientras el checkout se descarga. */
  action?: 'continue' | 'loading' | 'retry'
  onIncrease: (line: Line) => void
  onDecrease: (line: Line) => void
  onRemove: (line: Line) => void
  onSelect: (line: Line, option: string, value: string) => void
  onContinue: () => void
}

export function CartView({ lines, notice, action = 'continue', onIncrease, onDecrease, onRemove, onSelect, onContinue }: Props) {
  const total = subtotal({ lines })
  const root = useRef<HTMLDivElement>(null)
  const [tried, setTried] = useState(false)
  const complete = isComplete({ lines })
  const pending = tried && !complete
  useEffect(() => {
    if (complete) setTried(false)
  }, [complete])
  const next = () => {
    if (!complete) {
      setTried(true)
      // El selector pendiente ya existe: se enfoca después de pintar el mensaje.
      setTimeout(() => root.current?.querySelector<HTMLSelectElement>('select:invalid')?.focus(), 0)
      return
    }
    setTried(false)
    onContinue()
  }
  return (
    <>
      {notice ? (
        <p class="oc-notice" role="status">
          {notice}
        </p>
      ) : null}
      {pending ? (
        <p class="oc-notice" role="alert">
          {es.chooseOptions}
        </p>
      ) : null}
      <div class="oc-lines" ref={root}>
        {lines.length === 0 ? <p class="oc-empty">{es.empty}</p> : null}
        {lines.map((line) => (
          <article class="oc-line" key={line.key}>
            {line.image ? <img src={line.image} alt="" loading="lazy" /> : <span />}
            <div>
              <h3 class="oc-line-name">{line.name}</h3>
              <p class="oc-line-price">{formatCLP(unitPrice(line))}</p>
              {(line.options ?? []).map((option) => (
                <label class="oc-field oc-option" key={option.name}>
                  <span class="oc-label">{option.name}</span>
                  <select
                    class="oc-input"
                    required
                    value={line.selected[option.name] ?? ''}
                    onChange={(event) => onSelect(line, option.name, event.currentTarget.value)}
                  >
                    <option value="" disabled>
                      {es.choose(option.name)}
                    </option>
                    {option.values.map((value) => (
                      <option key={value.name} value={value.name}>
                        {valueLabel(value)}
                      </option>
                    ))}
                  </select>
                </label>
              ))}
              <div class="oc-line-actions">
                <div class="oc-qty-controls">
                  <button
                    type="button"
                    class="oc-icon-button"
                    aria-label={es.decrease(line.name)}
                    onClick={() => onDecrease(line)}
                  >
                    <IconMinus />
                  </button>
                  <span class="oc-qty">{line.quantity}</span>
                  <button
                    type="button"
                    class="oc-icon-button"
                    aria-label={es.increase(line.name)}
                    onClick={() => onIncrease(line)}
                  >
                    <IconPlus />
                  </button>
                </div>
                <span class="oc-line-total" data-oc-line-total>
                  {formatCLP(unitPrice(line) * line.quantity)}
                </span>
                <button
                  type="button"
                  class="oc-icon-button"
                  aria-label={es.remove(line.name)}
                  onClick={() => onRemove(line)}
                >
                  <IconTrash />
                </button>
              </div>
            </div>
          </article>
        ))}
      </div>
      <footer class="oc-footer">
        <p class="oc-subtotal">
          <span>{es.subtotal}</span>
          <span data-oc-subtotal>{formatCLP(total)}</span>
        </p>
        <button
          type="button"
          class="oc-continue"
          disabled={lines.length === 0 || action === 'loading'}
          onClick={next}
        >
          {action === 'loading' ? es.loading : action === 'retry' ? es.retry : es.continue}
        </button>
      </footer>
    </>
  )
}
