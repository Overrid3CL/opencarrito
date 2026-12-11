import { es } from '../texts-entry'

type StepKey = 'cart' | 'details' | 'review'

type Props = {
  current: StepKey
}

const STEPS: Array<{ key: StepKey; label: string }> = [
  { key: 'cart', label: es.stepsCart },
  { key: 'details', label: es.stepsDetails },
  { key: 'review', label: es.stepsReview },
]

export function Steps({ current }: Props) {
  const currentIndex = STEPS.findIndex((step) => step.key === current)
  return (
    <ol class="oc-steps" aria-label="Pasos del checkout">
      {STEPS.map((step, index) => {
        const active = index === currentIndex
        const done = index < currentIndex
        return (
          <li
            key={step.key}
            class={`oc-step${active ? ' oc-step-active' : ''}${done ? ' oc-step-done' : ''}`}
            aria-current={active ? 'step' : undefined}
          >
            {step.label}
          </li>
        )
      })}
    </ol>
  )
}
