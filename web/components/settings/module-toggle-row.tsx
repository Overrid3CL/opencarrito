import type { ReactNode } from "react";
import { ChevronDown } from "lucide-react";
import { router } from "@inertiajs/react";
import { Badge } from "@/components/ui/badge";
import {
  Collapsible,
  CollapsibleContent,
  CollapsibleTrigger,
} from "@/components/ui/collapsible";
import { Switch } from "@/components/ui/switch";
import { ModuleFlagRow } from "@/components/settings/module-flag-row";
import { semanticBadge } from "@/lib/semantic-styles";
import type { ModuleDTO } from "@/types";

type Props = {
  module: ModuleDTO;
  icon: ReactNode;
  disabled?: boolean;
};

export function ModuleToggleRow({ module, icon, disabled }: Props) {
  const toggle = (enabled: boolean) => {
    router.post(
      "/settings/modules",
      { module: module.code, enabled: enabled ? "true" : "false" },
      { preserveScroll: true },
    );
  };

  const hasFlags = module.flags.length > 0;

  return (
    <Collapsible defaultOpen={module.core && hasFlags}>
      <div className="rounded-lg border">
        <div className="flex flex-col gap-3 px-4 py-4 sm:flex-row sm:items-center sm:justify-between sm:gap-4">
          <div className="flex min-w-0 flex-1 items-start gap-3">
            <span className="mt-0.5 shrink-0 text-muted-foreground">
              {icon}
            </span>
            <div className="min-w-0 space-y-1">
              <div className="flex flex-wrap items-center gap-2">
                <h3 className="font-medium leading-none">{module.name}</h3>
                {module.core ? (
                  <Badge variant="secondary">Incluido</Badge>
                ) : null}
                {module.status === "coming_soon" ? (
                  <Badge variant="secondary" className={semanticBadge.warning}>
                    Próximamente
                  </Badge>
                ) : null}
              </div>
              <p className="text-sm text-muted-foreground">
                {module.description}
              </p>
            </div>
          </div>
          <div className="flex items-center gap-2 self-end sm:self-center">
            {hasFlags ? (
              <CollapsibleTrigger className="inline-flex items-center gap-1 rounded-md px-2 py-1 text-sm text-muted-foreground hover:bg-muted">
                Opciones
                <ChevronDown className="size-4" />
              </CollapsibleTrigger>
            ) : null}
            {!module.core ? (
              <Switch
                checked={module.enabled}
                disabled={disabled}
                onCheckedChange={toggle}
                aria-label={`${module.enabled ? "Desactivar" : "Activar"} ${module.name}`}
              />
            ) : null}
          </div>
        </div>
        {hasFlags ? (
          <CollapsibleContent>
            <div className="space-y-2 border-t px-4 py-4">
              {module.flags.map((flag) => (
                <ModuleFlagRow
                  key={flag.key}
                  moduleCode={module.code}
                  flag={flag}
                />
              ))}
            </div>
          </CollapsibleContent>
        ) : null}
      </div>
    </Collapsible>
  );
}
