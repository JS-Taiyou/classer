import { useState } from "react"
import { ArrowLeftIcon, CalendarDaysIcon, PencilIcon, PlusIcon } from "lucide-react"
import { Link, useNavigate, useParams } from "react-router"
import { SedesService } from "@/lib/api"
import { rutaAlCalendario } from "@/lib/calendario"
import { useCarga } from "@/hooks/useCarga"
import { AvisoError } from "@/components/AvisoError"
import { EmptyState } from "@/components/EmptyState"
import { Button } from "@/components/ui/button"
import { Skeleton } from "@/components/ui/skeleton"
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs"
import { AulasTab } from "@/features/aulas/AulasTab"
import { GruposTab } from "@/features/sedes/GruposTab"
import { SedeFormDialog } from "@/features/sedes/SedeFormDialog"

// SedeDetailPage es la ficha de una sede: sus datos, los botones de abrir grupo
// y de ver su calendario, y las pestañas de aulas y grupos. Los ciclos no están
// aquí porque son globales.
export function SedeDetailPage() {
  const { id = "" } = useParams()
  const navigate = useNavigate()
  const { datos: sede, cargando, error, recargar, fijarDatos } = useCarga(() => SedesService.Obtener(id), [id])
  const [editando, setEditando] = useState(false)
  const [pestania, setPestania] = useState<string | null>("aulas")

  if (error) {
    if (error.tipo === "noEncontrado") {
      return (
        <EmptyState
          titulo="Esta sede ya no existe"
          descripcion="Puede que otro usuario la haya eliminado."
          accion={
            <Button variant="outline" render={<Link to="/sedes" />}>
              <ArrowLeftIcon aria-hidden="true" />
              Volver a sedes
            </Button>
          }
        />
      )
    }
    return <AvisoError error={error} alReintentar={() => void recargar()} />
  }

  if (!sede) {
    return cargando ? (
      <div className="flex flex-col gap-3">
        <Skeleton className="h-8 w-64" />
        <Skeleton className="h-5 w-96" />
        <Skeleton className="h-64 w-full" />
      </div>
    ) : null
  }

  return (
    <div className="flex flex-col gap-6">
      <nav aria-label="Ruta" className="text-sm text-muted-foreground">
        <Link to="/sedes" className="hover:text-foreground">
          Sedes
        </Link>
        <span aria-hidden="true"> / </span>
        <span className="text-foreground">{sede.nombre}</span>
      </nav>

      <header className="flex flex-wrap items-start justify-between gap-4">
        <div className="flex flex-col gap-1">
          <h1 className="text-2xl font-semibold">{sede.nombre}</h1>
          <p className="text-sm text-muted-foreground">{sede.direccion || "Sin dirección"}</p>
        </div>
        <div className="flex flex-wrap items-center gap-2">
          <Button variant="outline" onClick={() => setEditando(true)}>
            <PencilIcon aria-hidden="true" />
            Editar
          </Button>
          <Button onClick={() => navigate(`/sedes/${sede.id}/grupos/nuevo`)}>
            <PlusIcon aria-hidden="true" />
            Abrir grupo
          </Button>
          <Button variant="outline" render={<Link to={rutaAlCalendario({ sedeId: sede.id })} />}>
            <CalendarDaysIcon aria-hidden="true" />
            Calendario
          </Button>
        </div>
      </header>

      <Tabs value={pestania} onValueChange={setPestania} className="gap-4">
        <TabsList>
          <TabsTrigger value="aulas">Aulas</TabsTrigger>
          <TabsTrigger value="grupos">Grupos</TabsTrigger>
        </TabsList>
        <TabsContent value="aulas">
          <AulasTab sedeId={sede.id} />
        </TabsContent>
        <TabsContent value="grupos">
          <GruposTab sedeId={sede.id} />
        </TabsContent>
      </Tabs>

      {editando ? (
        <SedeFormDialog
          key={sede.id}
          sede={sede}
          alCerrar={() => setEditando(false)}
          alGuardar={(guardada) => {
            fijarDatos(guardada)
            setEditando(false)
          }}
        />
      ) : null}
    </div>
  )
}
