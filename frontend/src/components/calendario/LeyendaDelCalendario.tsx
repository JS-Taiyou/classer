import { TriangleAlertIcon } from "lucide-react"
import { formatearHoras } from "@/lib/api"
import type { EntradaDeLeyenda } from "@/lib/calendario"
import { cn } from "cn"

interface LeyendaDelCalendarioProps {
  entradas: EntradaDeLeyenda[]
  // hayColisiones añade la marca de las clases en colisión sin resolver.
  hayColisiones: boolean
  // hayDeOtroCiclo añade la marca de las clases que solo se dibujan porque
  // se pisan con una del calendario.
  hayDeOtroCiclo: boolean
  className?: string
}

// LeyendaDelCalendario explica los colores: una marca por materia, profesor o
// sede con sus horas de clase, y las de las clases en colisión.
export function LeyendaDelCalendario({ entradas, hayColisiones, hayDeOtroCiclo, className }: LeyendaDelCalendarioProps) {
  if (entradas.length === 0) return null
  return (
    <ul className={cn("flex flex-wrap gap-x-4 gap-y-1 text-xs", className)}>
      {entradas.map((entrada) => (
        <li key={entrada.id} className="flex items-center gap-1.5">
          <span
            aria-hidden="true"
            className="size-2.5 shrink-0 rounded-sm border border-foreground/20"
            style={{ backgroundColor: entrada.color }}
          />
          <span>{entrada.nombre}</span>
          <span className="tabular-nums text-muted-foreground">{formatearHoras(entrada.minutos)}</span>
        </li>
      ))}
      {hayColisiones ? (
        <li className="flex items-center gap-1.5 text-destructive">
          <span aria-hidden="true" className="flex size-2.5 shrink-0 items-center justify-center rounded-sm bg-destructive">
            <TriangleAlertIcon className="size-2 text-white" />
          </span>
          <span className="font-medium">En colisión sin resolver</span>
        </li>
      ) : null}
      {hayDeOtroCiclo ? (
        <li className="flex items-center gap-1.5 text-destructive">
          <span aria-hidden="true" className="size-2.5 shrink-0 rounded-sm border border-dashed border-destructive bg-destructive/20" />
          <span>De otro ciclo: se pisa con una de aquí</span>
        </li>
      ) : null}
    </ul>
  )
}
