import { Link, usePage } from "@inertiajs/react";
import { ArrowLeft, Home, Package, Settings, Shield, ShoppingBag, Ticket } from "lucide-react";
import { useEffect, useLayoutEffect, useState } from "react";
import { AppLogo } from "@/components/app-logo";
import { NavMain, type NavMainItem } from "@/components/nav-main";
import { OrgSwitcher } from "@/components/org-switcher";
import { PWAInstallButton } from "@/components/pwa-install-button";
import {
  Sidebar,
  SidebarContent,
  SidebarFooter,
  SidebarGroup,
  SidebarHeader,
  SidebarMenu,
  SidebarMenuButton,
  SidebarMenuItem,
  useSidebar,
} from "@/components/ui/sidebar";
import { OPERATION_NAV_GROUP_LABEL } from "@/lib/nav-groups";
import { usePermissions } from "@/hooks/use-permissions";
import { PERM } from "@/lib/permissions";
import {
  canAccessSettings,
  findSettingsSection,
  isSettingsPath,
  readLastAppPath,
  rememberLastAppPath,
  resolveSettingsSectionsByGroup,
  SETTINGS_ADVANCED_GROUP_LABEL,
  SETTINGS_WORKSPACE_GROUP_LABEL,
  settingsEntryUrl,
  type SettingsSection,
} from "@/lib/settings-nav";
import type { NavProps, OrgNavItem, PageProps } from "@/types";

/**
 * Persisten entre remounts de Inertia (el layout se vuelve a montar al navegar)
 * para animar el deslizamiento y recordar a dónde lleva «Volver».
 * `lastNonSettingsPath` nace null: tras una recarga completa en Configuración
 * se recupera de sessionStorage (ver `readLastAppPath`).
 */
let prevSettingsPanelOpen: boolean | null = null;
let lastNonSettingsPath: string | null = null;

/** sessionStorage puede lanzar solo con tocarlo (modo privado, cookies bloqueadas). */
function sessionStore(): Storage | null {
  try {
    return typeof window === "undefined" ? null : window.sessionStorage;
  } catch {
    return null;
  }
}

/** Porcentaje de translateX del contenedor de dos paneles (0 = menú, -50 = configuración). */
function useSidebarPanelSlide(settingsOpen: boolean) {
  const shouldAnimate =
    prevSettingsPanelOpen !== null && prevSettingsPanelOpen !== settingsOpen;
  const target = settingsOpen ? -50 : 0;

  // Si hay cambio de panel se arranca en la posición anterior y, tras el primer
  // pintado, se pasa a la nueva para que la transición CSS la anime.
  const [translatePercent, setTranslatePercent] = useState(() =>
    shouldAnimate ? (settingsOpen ? 0 : -50) : target,
  );

  useLayoutEffect(() => {
    if (shouldAnimate) {
      const id = requestAnimationFrame(() => setTranslatePercent(target));
      prevSettingsPanelOpen = settingsOpen;
      return () => cancelAnimationFrame(id);
    }
    setTranslatePercent(target);
    prevSettingsPanelOpen = settingsOpen;
  }, [settingsOpen, shouldAnimate, target]);

  return translatePercent;
}

function settingsSectionToNavItem(
  section: SettingsSection,
  currentPath: string,
): NavMainItem {
  const Icon = section.icon;
  return {
    title: section.title,
    url: section.url,
    icon: <Icon className="size-4" aria-hidden />,
    destructive: section.destructive,
    active: findSettingsSection(currentPath)?.code === section.code,
  };
}

function SettingsSidebarPanel({
  currentPath,
  backHref,
  showBack,
}: {
  currentPath: string;
  backHref: string;
  /** «Volver» solo existe con el panel visible: fuera de Configuración
      apuntaría a la página actual. */
  showBack: boolean;
}) {
  const { nav } = usePage<PageProps>().props;
  const { isMobile, setOpenMobile } = useSidebar();
  const { workspace, advanced } = resolveSettingsSectionsByGroup(nav);
  const handleNavClick = () => {
    if (isMobile) setOpenMobile(false);
  };

  return (
    <>
      {showBack ? (
        <SidebarGroup>
          <SidebarMenu>
            <SidebarMenuItem>
              <SidebarMenuButton asChild tooltip="Volver">
                <Link href={backHref} prefetch onClick={handleNavClick}>
                  <ArrowLeft className="size-4" aria-hidden />
                  <span>Volver</span>
                </Link>
              </SidebarMenuButton>
            </SidebarMenuItem>
          </SidebarMenu>
        </SidebarGroup>
      ) : null}
      {workspace.length ? (
        <NavMain
          items={workspace.map((s) => settingsSectionToNavItem(s, currentPath))}
          currentPath={currentPath}
          label={SETTINGS_WORKSPACE_GROUP_LABEL}
        />
      ) : null}
      {advanced.length ? (
        <NavMain
          items={advanced.map((s) => settingsSectionToNavItem(s, currentPath))}
          currentPath={currentPath}
          label={SETTINGS_ADVANCED_GROUP_LABEL}
        />
      ) : null}
    </>
  );
}

function buildOperationNavItems(
  _nav: NavProps,
  isAuthenticated: boolean,
  showCatalog: boolean,
  showOrders: boolean,
  showCoupons: boolean,
): NavMainItem[] {
  const items: NavMainItem[] = [];

  if (isAuthenticated) {
    items.push({
      title: "Inicio",
      url: "/",
      icon: <Home className="size-4" aria-hidden />,
    });
    if (showOrders) {
      items.push({
        title: "Pedidos",
        url: "/orders",
        icon: <ShoppingBag className="size-4" aria-hidden />,
      });
    }
    if (showCatalog) {
      items.push({
        title: "Catálogo",
        url: "/catalog",
        icon: <Package className="size-4" aria-hidden />,
      });
    }
    if (showCoupons) {
      items.push({
        title: "Cupones",
        url: "/coupons",
        icon: <Ticket className="size-4" aria-hidden />,
      });
    }
  }
  return items;
}

function activeOrgName(orgs: OrgNavItem[] | undefined, activeOrgId?: string) {
  if (!orgs?.length) return null;
  const active = orgs.find((o) => o.id === activeOrgId);
  return active?.name ?? orgs[0]?.name;
}

function SidebarBrand({
  appName,
  subtitle,
}: {
  appName: string;
  subtitle?: string | null;
}) {
  return (
    <SidebarMenu>
      <SidebarMenuItem>
        <SidebarMenuButton size="lg" asChild>
          <Link href="/">
            <AppLogo compact />
            <div className="grid flex-1 text-left text-sm leading-tight">
              <span className="truncate font-medium">{appName}</span>
              {subtitle ? (
                <span className="truncate text-xs text-muted-foreground">
                  {subtitle}
                </span>
              ) : null}
            </div>
          </Link>
        </SidebarMenuButton>
      </SidebarMenuItem>
    </SidebarMenu>
  );
}

export function AppSidebar({ ...props }: React.ComponentProps<typeof Sidebar>) {
  const { auth, nav, appName } = usePage<PageProps>().props;
  const { can } = usePermissions();
  const user = auth.user;
  const operationNavItems = buildOperationNavItems(
    nav,
    !!user,
    can(PERM.catalogView),
    can(PERM.orderView),
    can(PERM.couponManage),
  );
  const orgSubtitle = nav.multitenant
    ? activeOrgName(nav.orgs, nav.activeOrgId)
    : null;
  const showOrgSwitcher = nav.multitenant && (nav.orgs?.length ?? 0) > 1;
  const showSettings = !!user && canAccessSettings(nav);
  const settingsActive = showSettings && isSettingsPath(nav.currentPath);

  if (!isSettingsPath(nav.currentPath)) {
    lastNonSettingsPath = nav.currentPath || "/";
  }
  const backHref = lastNonSettingsPath ?? readLastAppPath(sessionStore());

  useEffect(() => {
    if (!isSettingsPath(nav.currentPath)) {
      rememberLastAppPath(sessionStore(), nav.currentPath || "/");
    }
  }, [nav.currentPath]);

  const translatePercent = useSidebarPanelSlide(settingsActive);

  const showAdmin = !!user && !!nav.platformAdmin;
  const adminActive =
    nav.currentPath === "/admin" || nav.currentPath.startsWith("/admin/");

  return (
    <Sidebar {...props} variant="sidebar" collapsible="icon">
      <SidebarHeader className="gap-2">
        <SidebarBrand appName={appName} subtitle={orgSubtitle} />
        {showOrgSwitcher ? (
          <OrgSwitcher orgs={nav.orgs!} activeOrgId={nav.activeOrgId} />
        ) : null}
      </SidebarHeader>
      <SidebarContent className="min-h-0 overflow-x-hidden overflow-y-hidden group-data-[collapsible=icon]:overflow-hidden">
        <div className="min-h-0 flex-1 overflow-x-hidden overflow-y-hidden">
          <div
            className="flex h-full w-[200%] max-w-none transition-transform duration-200 ease-[cubic-bezier(0.32,0.72,0,1)] motion-reduce:transition-none"
            style={{ transform: `translateX(${translatePercent}%)` }}
          >
            {/* El panel fuera de pantalla queda `inert`: sin esto el teclado y
                los lectores de pantalla llegarían a sus enlaces. */}
            <div
              className="no-scrollbar flex min-h-0 w-1/2 min-w-0 flex-col overflow-x-hidden overflow-y-auto"
              inert={settingsActive}
            >
              <NavMain
                items={operationNavItems}
                currentPath={nav.currentPath}
                label={OPERATION_NAV_GROUP_LABEL.toUpperCase()}
              />
            </div>
            <div
              className="no-scrollbar flex min-h-0 w-1/2 min-w-0 flex-col overflow-x-hidden overflow-y-auto"
              inert={!settingsActive}
            >
              {showSettings ? (
                <SettingsSidebarPanel
                  currentPath={nav.currentPath}
                  backHref={backHref}
                  showBack={settingsActive}
                />
              ) : null}
            </div>
          </div>
        </div>
      </SidebarContent>
      <SidebarFooter>
        <SidebarMenu>
          {showAdmin ? (
            <SidebarMenuItem>
              <SidebarMenuButton
                asChild
                isActive={adminActive}
                tooltip="Administración"
              >
                <Link href="/admin" prefetch>
                  <Shield className="size-4" />
                  <span>Administración</span>
                </Link>
              </SidebarMenuButton>
            </SidebarMenuItem>
          ) : null}
          {showSettings ? (
            <SidebarMenuItem>
              <SidebarMenuButton
                asChild
                isActive={settingsActive}
                tooltip="Configuración"
              >
                <Link
                  href={settingsEntryUrl(nav)}
                  prefetch
                  aria-current={settingsActive ? "page" : undefined}
                >
                  <Settings className="size-4" />
                  <span>Configuración</span>
                </Link>
              </SidebarMenuButton>
            </SidebarMenuItem>
          ) : null}
          <PWAInstallButton />
        </SidebarMenu>
      </SidebarFooter>
    </Sidebar>
  );
}
