/** Estilos compartidos — sidebar, sub-nav y tabs (patrón .nav-item.active). */
export const navItemInteractiveClassName =
  'nav-item cursor-pointer rounded-md text-sm text-sidebar-foreground transition-[background-color,color,box-shadow,border-radius,transform] duration-[150ms] ease-[cubic-bezier(0.23,1,0.32,1)] hover:bg-sidebar-accent hover:text-sidebar-accent-foreground [&_svg]:size-4 [&_svg]:shrink-0 [&_svg]:opacity-85 [&_svg]:transition-[transform,opacity] [&_svg]:duration-[150ms] [&_svg]:ease-[cubic-bezier(0.23,1,0.32,1)]'

/** Activo para sidebar y sub-nav: solo fondo tintado, radios completos */
export const navItemActiveClassName =
  'data-active:bg-sidebar-accent data-active:text-sidebar-accent-foreground data-active:[&_svg]:opacity-100 data-active:[&_svg]:text-sidebar-accent-foreground data-active:[&>span:last-child]:text-sidebar-accent-foreground data-active:active:bg-sidebar-accent hover:data-active:bg-sidebar-accent hover:data-active:text-sidebar-accent-foreground hover:data-active:[&_svg]:text-sidebar-accent-foreground hover:data-active:[&>span:last-child]:text-sidebar-accent-foreground'

/** Activo para tabs: solo color de texto e icono, el borde lo maneja el componente */
export const navItemActiveTabClassName =
  'data-[state=active]:text-sidebar-accent-foreground data-[state=active]:[&_svg]:opacity-100 data-[state=active]:[&_svg]:text-sidebar-accent-foreground'
