import { Head } from '@inertiajs/react'
import type { LucideIcon } from 'lucide-react'
import {
  Bell,
  Blocks,
  FileText,
  Globe,
  Package,
  Receipt,
  Sparkles,
  Wallet,
  Wrench,
} from 'lucide-react'
import SettingsLayout from '@/layouts/SettingsLayout'
import { PageHeader } from '@/components/page-header'
import { ModuleToggleRow } from '@/components/settings/module-toggle-row'
import { semanticAiIcon } from '@/lib/semantic-styles'
import { cn } from '@/lib/utils'
import type { ModuleDTO, OrgSettingsDTO, PageProps, ViewerRoleDTO } from '@/types'

type Props = PageProps<{
  org: OrgSettingsDTO
  viewer: ViewerRoleDTO
  modules: ModuleDTO[]
}>

const CATEGORY_LABELS: Record<string, string> = {
  comercial: 'Comercial',
  financiero: 'Financiero',
  cliente: 'Experiencia del cliente',
  operaciones: 'Operaciones',
}

const CATEGORY_ORDER = ['comercial', 'financiero', 'cliente', 'operaciones']

const MODULE_ICONS: Record<string, LucideIcon> = {
  work_orders: Wrench,
  quotes: FileText,
  finance: Wallet,
  electronic_billing: Receipt,
  client_portal: Globe,
  notifications: Bell,
  inventory: Package,
  ai_assist: Sparkles,
}

function groupModules(modules: ModuleDTO[]) {
  const groups = new Map<string, ModuleDTO[]>()
  for (const mod of modules) {
    const list = groups.get(mod.category) ?? []
    list.push(mod)
    groups.set(mod.category, list)
  }
  return CATEGORY_ORDER.filter((key) => groups.has(key)).map((key) => ({
    key,
    label: CATEGORY_LABELS[key] ?? key,
    modules: groups.get(key) ?? [],
  }))
}

function Modules({ modules }: Props) {
  const list = modules ?? []
  const groups = groupModules(list)

  return (
    <>
      <Head title="Configuración — Módulos" />
      <PageHeader
        title="Módulos"
        description="Activa las funcionalidades que necesita tu espacio de trabajo"
      />
      <div className="space-y-8">
        {groups.map((group) => (
          <section key={group.key} className="space-y-3">
            <h2 className="text-sm font-medium text-muted-foreground">{group.label}</h2>
            <div className="space-y-3">
              {group.modules.map((mod) => {
                const Icon = MODULE_ICONS[mod.code] ?? Blocks
                const icon = (
                  <Icon
                    className={cn('size-5', mod.code === 'ai_assist' && semanticAiIcon)}
                    aria-hidden
                  />
                )
                return (
                  <ModuleToggleRow key={mod.code} module={mod} icon={icon} />
                )
              })}
            </div>
          </section>
        ))}
      </div>
      <p className="mt-6 text-xs text-muted-foreground">
        Algunos módulos están en desarrollo. Activarlos ahora los habilitará cuando estén listos.
      </p>
    </>
  )
}

Modules.layout = (page: React.ReactNode) => <SettingsLayout>{page}</SettingsLayout>
export default Modules
