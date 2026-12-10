type Props = {
  children: string
  tone?: 'alert' | 'status'
}

export function Notice({ children, tone = 'alert' }: Props) {
  return (
    <p class="oc-notice" role={tone === 'alert' ? 'alert' : 'status'}>
      {children}
    </p>
  )
}
