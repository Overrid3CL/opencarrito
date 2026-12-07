import { usePage } from "@inertiajs/react";
import type { ReactNode } from "react";
import { AppSidebar } from "@/components/app-sidebar";
import { FlashMessages } from "@/components/flash-messages";
import { ImpersonationBanner } from "@/components/impersonation-banner";
import { ModeToggle } from "@/components/mode-toggle";
import { NavbarSearch } from "@/components/navbar-search";
import { MAIN_CONTENT_ID, SkipToContent } from "@/components/skip-to-content";
import { NavUser } from "@/components/nav-user";
import { Separator } from "@/components/ui/separator";
import {
  SidebarInset,
  SidebarProvider,
  SidebarTrigger,
} from "@/components/ui/sidebar";
import type { PageProps } from "@/types";
import { Toaster } from "@/components/ui/sonner";
import { usePWAUpdate } from "@/hooks/use-pwa-update";

type AppLayoutProps = {
  children: ReactNode;
  /** Usa todo el ancho disponible del área principal (sin max-w-6xl ni padding lateral amplio). */
  wide?: boolean;
};

export default function AppLayout({ children, wide = false }: AppLayoutProps) {
  const { auth, nav } = usePage<PageProps>().props;
  const user = auth.user;
  usePWAUpdate();

  return (
    <>
    <ImpersonationBanner />
    <SidebarProvider>
      <SkipToContent />
      <AppSidebar />
      <SidebarInset>
        <header className="pwa-titlebar flex h-14 shrink-0 items-center gap-2 border-b bg-card px-4 md:border-b-0">
          <SidebarTrigger className="-ml-1 md:hidden" />
          <Separator
            orientation="vertical"
            className="mr-2 data-[orientation=vertical]:h-4 data-[orientation=vertical]:self-center md:hidden"
          />
          {user && nav?.activeOrgId ? <NavbarSearch /> : null}
          <div className="flex-1" />
          <div className="flex items-center gap-1">
            <ModeToggle />
            {user ? (
              <NavUser
                user={{
                  name: user.displayName || user.email,
                  email: user.email,
                  avatar: user.avatarPath ? "/account/avatar" : undefined,
                }}
              />
            ) : null}
          </div>
        </header>
        <main
          id={MAIN_CONTENT_ID}
          tabIndex={-1}
          className={
            wide
              ? "flex-1 bg-card px-4 py-6 focus:outline-none"
              : "flex-1 bg-card px-4 py-6 focus:outline-none sm:px-6 lg:px-16 xl:px-24"
          }
        >
          <div className={wide ? "w-full" : "mx-auto w-full max-w-screen-2xl"}>
            {children}
          </div>
        </main>
      </SidebarInset>
      <FlashMessages />
      <Toaster position="top-center" />
    </SidebarProvider>
    </>
  );
}
