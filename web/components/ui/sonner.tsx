import { useTheme } from "next-themes"
import { Toaster as Sonner, type ToasterProps } from "sonner"
import { CircleCheckIcon, InfoIcon, TriangleAlertIcon, OctagonXIcon, Loader2Icon } from "lucide-react"

const Toaster = ({ ...props }: ToasterProps) => {
  const { theme = "system" } = useTheme()

  return (
    <Sonner
      theme={theme as ToasterProps["theme"]}
      className="toaster group"
      closeButton
      icons={{
        success: (
          <span className="flex items-center justify-center rounded-full bg-green-500/15 p-2">
            <CircleCheckIcon className="size-6 text-green-500" />
          </span>
        ),
        info: (
          <span className="flex items-center justify-center rounded-full bg-blue-500/15 p-2">
            <InfoIcon className="size-6 text-blue-500" />
          </span>
        ),
        warning: (
          <span className="flex items-center justify-center rounded-full bg-amber-500/15 p-2">
            <TriangleAlertIcon className="size-6 text-amber-500" />
          </span>
        ),
        error: (
          <span className="flex items-center justify-center rounded-full bg-red-500/15 p-2">
            <OctagonXIcon className="size-6 text-red-500" />
          </span>
        ),
        loading: (
          <span className="flex items-center justify-center rounded-full bg-muted p-2">
            <Loader2Icon className="size-6 animate-spin text-muted-foreground" />
          </span>
        ),
      }}
      style={
        {
          "--normal-bg": "var(--popover)",
          "--normal-text": "var(--popover-foreground)",
          "--normal-border": "var(--border)",
          "--success-bg": "var(--popover)",
          "--success-text": "var(--popover-foreground)",
          "--success-border": "var(--border)",
          "--error-bg": "var(--popover)",
          "--error-text": "var(--popover-foreground)",
          "--error-border": "var(--border)",
          "--warning-bg": "var(--popover)",
          "--warning-text": "var(--popover-foreground)",
          "--warning-border": "var(--border)",
          "--info-bg": "var(--popover)",
          "--info-text": "var(--popover-foreground)",
          "--info-border": "var(--border)",
          "--border-radius": "var(--radius)",
          "--toast-icon-margin-end": "12px",
        } as React.CSSProperties
      }
      toastOptions={{
        classNames: {
          toast: "cn-toast",
          title: "text-sm font-semibold",
          description: "text-xs mt-0.5",
        },
      }}
      {...props}
    />
  )
}

export { Toaster }
