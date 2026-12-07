import { router } from '@inertiajs/react'
import { Switch } from '@/components/ui/switch'
import type { ModuleFlagDTO } from '@/types'

type Props = {
  moduleCode: string
  flag: ModuleFlagDTO
}

export function ModuleFlagRow({ moduleCode, flag }: Props) {
  const toggle = (enabled: boolean) => {
    router.post(
      '/settings/modules/flag',
      { module: moduleCode, flag: flag.key, enabled: enabled ? 'true' : 'false' },
      { preserveScroll: true },
    )
  }

  return (
    <div className="flex flex-col gap-2 rounded-md border bg-muted/30 px-3 py-3 sm:flex-row sm:items-center sm:justify-between">
      <div className="min-w-0 space-y-1">
        <p className="text-sm font-medium leading-none">{flag.name}</p>
        <p className="text-sm text-muted-foreground">{flag.description}</p>
      </div>
      <Switch
        checked={flag.enabled}
        onCheckedChange={toggle}
        aria-label={`${flag.enabled ? 'Desactivar' : 'Activar'} ${flag.name}`}
      />
    </div>
  )
}
