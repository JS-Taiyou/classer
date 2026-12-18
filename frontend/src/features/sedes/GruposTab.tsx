import { useState } from "react"
import { PlusIcon } from "lucide-react"
import { useNavigate } from "react-router"
import {
  cicloParaVerGrupos,
  CiclosService,
  etiquetaEstado,
  GruposService,
  type CicloConEstado,
  type GrupoEnLista,
} from "@/lib/api"
import { useCarga } from "@/hooks/useCarga"
import { avisarCambioDeHorario } from "@/lib/eventos"
import { AvisoError } from "@/components/AvisoError"
import { ConfirmDialog } from "@/components/ConfirmDialog"
import { EmptyState } from "@/components/EmptyState"
import { Badge } from "@/components/ui/badge"
import { Select, SelectContent, SelectGroup, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select"
import { Skeleton } from "@/components/ui/skeleton"
import { toast } from "@/components/ui/toast"
import { TablaGrupos } from "@/features/grupos/TablaGrupos"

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
  const [aEliminar, setAEliminar] = useState<GrupoEnLista | null>(null)

  const grupos = datos ?? []
  const cicloActual = ciclos.find((c) => c.ciclo.id === cicloId)

  const confirmarBorrado = async () => {
    if (!aEliminar) return
    await GruposService.Eliminar(aEliminar.resumen.id)
    fijarDatos((actuales) => (actuales ?? []).filter((g) => g.resumen.id !== aEliminar.resumen.id))
    toast.success(`Grupo «${aEliminar.resumen.nombre}» eliminado`)
    // Borrar un grupo puede resolver una colisión: el aviso se vuelve a consultar.
    avisarCambioDeHorario()
  }

  return (
    <div className="flex flex-col gap-4">
      <div className="flex flex-wrap items-center gap-2">
        <span className="text-sm font-medium">Ciclo</span>
        <Select
          items={ciclos.map((c) => ({ value: c.ciclo.id, label: c.ciclo.nombre }))}
          value={cicloId}
          onValueChange={(v) => {
            if (v) setCicloElegido(v)
          }}
        >
          <SelectTrigger className="w-64 max-w-full" aria-label="Ciclo">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            <SelectGroup>
              {ciclos.map((c) => (
                <SelectItem key={c.ciclo.id} value={c.ciclo.id}>
                  {c.ciclo.nombre}
                  <Badge variant={c.estado === "activo" ? "default" : c.estado === "programado" ? "secondary" : "outline"}>
                    {etiquetaEstado(c.estado)}
                  </Badge>
                </SelectItem>
              ))}
            </SelectGroup>
          </SelectContent>
        </Select>
      </div>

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
          alEliminar={setAEliminar}
        />
      ) : null}

      {aEliminar ? (
        <ConfirmDialog
          abierto
          titulo={`Eliminar el grupo «${aEliminar.resumen.nombre}»`}
          descripcion="Se borrará el grupo con todo su horario. No se puede deshacer."
          alCerrar={() => setAEliminar(null)}
          alConfirmar={confirmarBorrado}
        />
      ) : null}
    </div>
  )
}
