import { BookOpenIcon, CalendarOffIcon } from "lucide-react"
import type { ReactNode } from "react"
import { Link } from "react-router"
import { type CalendarioSemanal as DatosDelCalendario, type ErrorApi } from "@/lib/api"
import type { ColorearPor } from "@/lib/calendario"
import { AvisoError } from "@/components/AvisoError"
import { CalendarioSemanal } from "@/components/calendario/CalendarioSemanal"
import { EmptyState } from "@/components/EmptyState"
import { Button } from "@/components/ui/button"
import { Skeleton } from "@/components/ui/skeleton"

interface CuerpoDelCalendarioProps {
  calendario: DatosDelCalendario | null
  cargando: boolean
  error: ErrorApi | null
  colorear: ColorearPor
  alReintentar: () => void
  // vacio describe el caso en que no hay clases que mostrar y lo que se puede
  // hacer al respecto.
  vacio: { titulo: string; descripcion: string; accion?: ReactNode }
  // altoMaximo limita la altura de la semana; lo que sobre se desplaza dentro.
  altoMaximo?: string
  // claseDelCalendario se aplica a la semana, para que llene el alto de la página.
  claseDelCalendario?: string
}

// CuerpoDelCalendario es el calendario con sus estados: cargando, error, sin
// ciclos dados de alta, sin clases, o la semana.
export function CuerpoDelCalendario({ calendario, cargando, error, colorear, alReintentar, vacio, altoMaximo, claseDelCalendario }: CuerpoDelCalendarioProps) {
  if (error) return <AvisoError error={error} alReintentar={alReintentar} />

  if (!calendario) {
    return cargando ? <Skeleton className="h-72 w-full" /> : null
  }

  if (calendario.ciclo.id === "") {
    return (
      <EmptyState
        titulo="Todavía no hay ciclos"
        descripcion="Las clases pertenecen a los grupos de un ciclo. Crea el primero para poder abrir grupos."
        icono={<BookOpenIcon aria-hidden="true" />}
        accion={
          <Button variant="outline" render={<Link to="/ciclos" />}>
            Ir a ciclos
          </Button>
        }
      />
    )
  }

  if ((calendario.semana.clases ?? []).length === 0) {
    return <EmptyState titulo={vacio.titulo} descripcion={vacio.descripcion} icono={<CalendarOffIcon aria-hidden="true" />} accion={vacio.accion} />
  }

  return (
    <CalendarioSemanal
      semana={calendario.semana}
      colorear={colorear}
      cicloNombre={calendario.ciclo.nombre}
      altoMaximo={altoMaximo}
      className={claseDelCalendario}
    />
  )
}
