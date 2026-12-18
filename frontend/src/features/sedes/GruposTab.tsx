import { useState } from "react"
import { PlusIcon } from "lucide-react"
import { useNavigate } from "react-router"
import { cicloParaVerGrupos, CiclosService, GruposService, type CicloConEstado } from "@/lib/api"
import { useCarga } from "@/hooks/useCarga"
import { AvisoError } from "@/components/AvisoError"
import { EmptyState } from "@/components/EmptyState"
import { SelectorDeCiclo } from "@/components/calendario/SelectorDeCiclo"
import { Skeleton } from "@/components/ui/skeleton"
import { TablaGrupos } from "@/features/grupos/TablaGrupos"
import { useEliminarGrupo } from "@/features/grupos/useEliminarGrupo"

interface GruposTabProps {
  sedeId: string
}

// GruposTab lista los grupos de una sede en el ciclo que se elija. El botón
// «Abrir grupo» está en la cabecera de la sede, siempre visible.
export function GruposTab({ sedeId }: GruposTabProps) {
  const navigate = useNavigate()
  const { datos: ciclosLista } = useCarga(() => CiclosService.Listar(), [])
  const ciclos: CicloConEstado[] = ciclosLista ?? []
  // cicloElegido es null hasta que el usuario escoge otro ciclo.
  const [cicloElegido, setCicloElegido] = useState<string | null>(null)
  const cicloId = cicloElegido ?? cicloParaVerGrupos(ciclos)
  const { datos, cargando, error, recargar, fijarDatos } = useCarga(
    () => GruposService.Listar({ texto: "", sedeId, materiaId: "", profesorId: "", cicloId, vigentes: false, dia: 0 }),
    [sedeId, cicloId],
  )
  const { pedirEliminar, dialogo } = useEliminarGrupo(fijarDatos)

  const grupos = datos ?? []
  const cicloActual = ciclos.find((c) => c.ciclo.id === cicloId)

  return (
    <div className="flex min-w-0 flex-col gap-4">
      <SelectorDeCiclo ciclos={ciclos} valor={cicloId} alCambiar={setCicloElegido} className="w-64 max-w-full" />

      {error ? <AvisoError error={error} alReintentar={() => void recargar()} /> : null}

      {!error && cargando && grupos.length === 0
        ? Array.from({ length: 3 }, (_, i) => <Skeleton key={i} className="h-10 w-full" />)
        : null}

      {!error && !cargando && grupos.length === 0 ? (
        <EmptyState
          titulo={cicloActual ? `Todavía no hay grupos en «${cicloActual.ciclo.nombre}»` : "Todavía no hay ciclos"}
          descripcion={
            cicloActual
              ? "Abre el primero: se eligen la materia, el profesor y el horario de la semana."
              : "Los grupos pertenecen a un ciclo. Crea uno en Ciclos para poder abrir grupos."
          }
          icono={<PlusIcon aria-hidden="true" />}
        />
      ) : null}

      {grupos.length > 0 ? (
        <TablaGrupos
          grupos={grupos}
          alEditar={(g) => navigate(`/grupos/${g.resumen.id}/editar`)}
          alEliminar={pedirEliminar}
        />
      ) : null}

      {dialogo}
    </div>
  )
}
