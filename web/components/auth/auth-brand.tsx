import { Link } from '@inertiajs/react'
import { AppLogo } from '@/components/app-logo'

type AuthBrandProps = {
  homeHref?: string
  nativeLink?: boolean
}

export function AuthBrand({ homeHref = '/', nativeLink = false }: AuthBrandProps) {
  const className = 'flex flex-col items-center gap-2 font-medium'
  const content = (
    <>
      <AppLogo compact />
      <span className="sr-only">Opencarrito</span>
    </>
  )

  if (nativeLink) {
    return (
      <a href={homeHref} className={className}>
        {content}
      </a>
    )
  }

  return (
    <Link href={homeHref} className={className}>
      {content}
    </Link>
  )
}
