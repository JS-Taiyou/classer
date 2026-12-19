import { Outlet, useLocation, NavLink } from "react-router"
import {
  BookOpenIcon,
  Building2Icon,
  CalendarDaysIcon,
  CalendarRangeIcon,
  DatabaseIcon,
  LayersIcon,
  SearchIcon,
  SettingsIcon,
  UsersIcon,
  type LucideIcon,
} from "lucide-react"
import { toast, Toaster } from "@/components/ui/toast"
import { Badge } from "@/components/ui/badge"
import { AvisoColisiones } from "@/components/AvisoColisiones"
import { SelectorDeTema } from "@/components/SelectorDeTema"
import {
  Sidebar,
  SidebarContent,
  SidebarGroup,
  SidebarGroupContent,
  SidebarHeader,
  SidebarInset,
  SidebarMenu,
  SidebarMenuButton,
  SidebarMenuItem,
  SidebarProvider,
  SidebarTrigger,
} from "@/components/ui/sidebar"
import { Tooltip, TooltipContent, TooltipTrigger } from "@/components/ui/tooltip"
import { useApp } from "@/app/EstadoApp"

interface ItemMenu {
  to: string
  etiqueta: string
  icono: LucideIcon
}

// ITEMS_MENU es la barra lateral.
const ITEMS_MENU: ItemMenu[] = [
  { to: "/sedes", etiqueta: "Sedes", icono: Building2Icon },
  { to: "/profesores", etiqueta: "Profesores", icono: UsersIcon },
  { to: "/materias", etiqueta: "Materias", icono: BookOpenIcon },
  { to: "/ciclos", etiqueta: "Ciclos", icono: CalendarRangeIcon },
  { to: "/grupos", etiqueta: "Grupos", icono: LayersIcon },
  { to: "/calendario", etiqueta: "Calendario", icono: CalendarDaysIcon },
  { to: "/busqueda", etiqueta: "Búsqueda avanzada", icono: SearchIcon },
  { to: "/configuracion", etiqueta: "Configuración", icono: SettingsIcon },
]

// AppShell es el marco de la aplicación: barra lateral, encabezado, área de
// contenido y notificaciones.
export function AppShell() {
  const location = useLocation()
  const { estado } = useApp()

  return (
    <SidebarProvider>
      <Sidebar collapsible="icon">
        <SidebarHeader>
          <div className="flex h-12 items-center gap-2 px-2 group-data-[collapsible=icon]:justify-center group-data-[collapsible=icon]:px-0">
            <CalendarDaysIcon className="size-5 shrink-0" aria-hidden="true" />
            <span className="text-base font-semibold group-data-[collapsible=icon]:hidden">Classer</span>
          </div>
        </SidebarHeader>
        <SidebarContent>
          <SidebarGroup>
            <SidebarGroupContent>
              <SidebarMenu>
                {ITEMS_MENU.map((item) => (
                  <SidebarMenuItem key={item.to}>
                    <SidebarMenuButton
                      render={<NavLink to={item.to} />}
                      isActive={location.pathname.startsWith(item.to)}
                      tooltip={item.etiqueta}
                    >
                      <item.icono aria-hidden="true" />
                      <span>{item.etiqueta}</span>
                    </SidebarMenuButton>
                  </SidebarMenuItem>
                ))}
              </SidebarMenu>
            </SidebarGroupContent>
          </SidebarGroup>
        </SidebarContent>
      </Sidebar>

      {/* min-w-0 para que una tabla ancha se desplace por dentro, en vez de
          ensanchar la ventana. */}
      <SidebarInset className="min-w-0">
        <header className="flex h-12 items-center gap-3 border-b bg-background px-4">
          <SidebarTrigger />
          <span className="text-sm text-muted-foreground">Asignación de horarios</span>
          <span className="flex-1" />
          {estado?.conectada ? (
            <Tooltip>
              <TooltipTrigger
                render={
                  <Badge variant="outline" className="gap-1.5 font-normal">
                    <DatabaseIcon className="size-3.5" aria-hidden="true" />
                    Base de datos conectada
                  </Badge>
                }
              />
              <TooltipContent side="bottom" className="max-w-md font-mono text-[11px] leading-relaxed">
                {estado.detalle}
              </TooltipContent>
            </Tooltip>
          ) : null}
          <SelectorDeTema />
        </header>
        {/* El área de contenido mide lo que queda de la ventana: así una página
            puede dejar que una tabla o un calendario se desplace por dentro. */}
        <main className="flex h-[calc(100svh-3rem)] flex-col overflow-auto p-6">
          <AvisoColisiones />
          <Outlet />
        </main>
      </SidebarInset>

      <Toaster toaster={toast} />
    </SidebarProvider>
  )
}
