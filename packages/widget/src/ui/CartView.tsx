import { formatCLP, subtotal, type Line } from '@opencarrito/core'
import { es } from '../texts'
import { IconMinus, IconPlus, IconTrash } from './icons'

type Props = {
  lines: Line[]
  notice?: string
  onIncrease: (line: Line) => void
  onDecrease: (line: Line) => void
  onRemove: (line: Line) => void
  onContinue: () => void
}

export function CartView({ lines, notice, onIncrease, onDecrease, onRemove, onContinue }: Props) {
  const total = subtotal({ lines })
  return (
    <>
      {notice ? (
        <p class="oc-notice" role="status">
          {notice}
        </p>
      ) : null}
      <div class="oc-lines">
        {lines.length === 0 ? <p class="oc-empty">{es.empty}</p> : null}
        {lines.map((line) => (
          <article class="oc-line" key={line.id}>
            {line.image ? <img src={line.image} alt="" loading="lazy" /> : <span />}
            <div>
              <h3 class="oc-line-name">{line.name}</h3>
              <p class="oc-line-price">{formatCLP(line.price)}</p>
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
                  {formatCLP(line.price * line.quantity)}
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
        <button type="button" class="oc-continue" disabled={lines.length === 0} onClick={onContinue}>
          {es.continue}
        </button>
      </footer>
    </>
  )
}
