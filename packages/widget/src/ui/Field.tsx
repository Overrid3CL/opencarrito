import type { ComponentChildren, JSX } from 'preact'

type Props = {
  id: string
  label: string
  error?: string
  children: ComponentChildren
}

export function Field({ id, label, error, children }: Props) {
  const errorId = `${id}-error`
  return (
    <div class="oc-field">
      <label class="oc-label" for={id}>
        {label}
      </label>
      {children}
      {error ? (
        <p class="oc-field-error" id={errorId} role="alert">
          {error}
        </p>
      ) : null}
    </div>
  )
}

export function inputA11y(id: string, error?: string): Pick<
  JSX.HTMLAttributes<HTMLInputElement>,
  'id' | 'aria-invalid' | 'aria-describedby'
> {
  return {
    id,
    'aria-invalid': error ? true : undefined,
    'aria-describedby': error ? `${id}-error` : undefined,
  }
}
