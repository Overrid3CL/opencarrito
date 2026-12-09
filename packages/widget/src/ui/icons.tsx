import type { ComponentChildren } from 'preact'

type IconProps = { size?: number }

function IconFrame({ size = 20, children }: { size?: number; children: ComponentChildren }) {
  return (
    <svg width={size} height={size} viewBox="0 0 24 24" aria-hidden="true" fill="none">
      {children}
    </svg>
  )
}

export function IconClose(props: IconProps) {
  return (
    <IconFrame size={props.size}>
      <path d="M6 6 L18 18 M18 6 L6 18" stroke="currentColor" stroke-width="2" />
    </IconFrame>
  )
}

export function IconPlus(props: IconProps) {
  return (
    <IconFrame size={props.size}>
      <path d="M12 5 V19 M5 12 H19" stroke="currentColor" stroke-width="2" />
    </IconFrame>
  )
}

export function IconMinus(props: IconProps) {
  return (
    <IconFrame size={props.size}>
      <path d="M5 12 H19" stroke="currentColor" stroke-width="2" />
    </IconFrame>
  )
}

export function IconTrash(props: IconProps) {
  return (
    <IconFrame size={props.size}>
      <path
        d="M4 7 H20 M9 7 V4 H15 V7 M7 7 L8 20 H16 L17 7"
        stroke="currentColor"
        stroke-width="2"
      />
    </IconFrame>
  )
}
