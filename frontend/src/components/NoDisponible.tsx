import type { ReactNode } from "react"
import { Tooltip, TooltipContent, TooltipTrigger } from "@/components/ui/tooltip"

// NoDisponible envuelve un control deshabilitado y explica, en un aviso, por
// qué no se puede usar todavía. El control va dentro de un span porque un
// botón deshabilitado no recibe eventos para mostrar el aviso.
export function NoDisponible({ children, razon }: { children: ReactNode; razon: string }) {
  return (
    <Tooltip>
      <TooltipTrigger render={<span className="inline-flex" />}>{children}</TooltipTrigger>
      <TooltipContent side="bottom">{razon}</TooltipContent>
    </Tooltip>
  )
}
