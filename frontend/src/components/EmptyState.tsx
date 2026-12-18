import type { ReactNode } from "react"
import { cn } from "cn"

interface EmptyStateProps {
  titulo: string
  descripcion?: string
  icono?: ReactNode
  accion?: ReactNode
  className?: string
}

// EmptyState es lo que se muestra cuando una lista está vacía.
export function EmptyState({ titulo, descripcion, icono, accion, className }: EmptyStateProps) {
  return (
    <div className={cn("flex flex-col items-center justify-center gap-2 rounded-xl border border-dashed p-10 text-center", className)}>
      {icono ? <div className="text-muted-foreground [&_svg]:size-8">{icono}</div> : null}
      <p className="text-sm font-medium">{titulo}</p>
      {descripcion ? <p className="max-w-sm text-sm text-muted-foreground">{descripcion}</p> : null}
      {accion ? <div className="mt-2">{accion}</div> : null}
    </div>
  )
}
