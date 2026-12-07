import { router } from '@inertiajs/react'
import {
  Select,
  SelectContent,
  SelectGroup,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import type { OrgNavItem } from '@/types'

export function OrgSwitcher({
  orgs,
  activeOrgId,
  compact = false,
}: {
  orgs: OrgNavItem[]
  activeOrgId?: string
  compact?: boolean
}) {
  const value = activeOrgId ?? orgs[0]?.id ?? ''

  return (
    <div className={compact ? 'min-w-0' : 'flex w-full flex-col gap-1 px-2 py-1'}>
      {!compact ? (
        <span className="text-xs text-muted-foreground">Organización activa</span>
      ) : null}
      <Select
        value={value}
        onValueChange={(orgId) => {
          router.post('/orgs/switch', { org_id: orgId })
        }}
      >
        <SelectTrigger className={compact ? 'w-[180px]' : 'w-full'}>
          <SelectValue />
        </SelectTrigger>
        <SelectContent>
          <SelectGroup>
            {orgs.map((org) => (
              <SelectItem key={org.id} value={org.id}>
                {org.name}
              </SelectItem>
            ))}
          </SelectGroup>
        </SelectContent>
      </Select>
    </div>
  )
}
