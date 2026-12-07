import { cn } from '@/lib/utils'

type AppLogoProps = React.ComponentProps<'div'> & {
  compact?: boolean
}

export function AppLogo({ className, compact = false, ...props }: AppLogoProps) {
  return (
    <div
      className={cn(
        'flex aspect-square size-8 shrink-0 items-center justify-center overflow-hidden rounded-lg bg-primary p-0 text-primary-foreground',
        className,
      )}
      {...props}
    >
      <svg
        xmlns="http://www.w3.org/2000/svg"
        viewBox="0 0 32 32"
        role="img"
        aria-label="Opencarrito"
        className={cn('!size-full origin-center', compact ? 'scale-100' : 'scale-125')}
      >
        <g fill="currentColor" stroke="none">
          <rect x="8" y="9" width="16" height="3" rx="1.5" />
          <rect x="8" y="14.5" width="16" height="3" rx="1.5" />
          <rect x="8" y="20" width="10" height="3" rx="1.5" />
        </g>
      </svg>
    </div>
  )
}
