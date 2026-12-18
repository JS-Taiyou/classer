import type { ReactNode } from "react"
import { Tooltip, TooltipContent, TooltipTrigger } from "@/components/ui/tooltip"

// ProximoHito envuelve un control deshabilitado cuya función todavía no está
// construida, y explica por qué no se puede usar. El control va dentro de un
// span porque un botón deshabilitado no recibe eventos para mostrar el aviso.
export function ProximoHito({ children, etiqueta = "Todavía no está disponible: viene en un próximo hito del plan." }: { children: ReactNode; etiqueta?: string }) {
  return (
    <Tooltip>
      <TooltipTrigger render={<span className="inline-flex" />}>{children}</TooltipTrigger>
      <TooltipContent side="bottom">{etiqueta}</TooltipContent>
    </Tooltip>
  )
}
