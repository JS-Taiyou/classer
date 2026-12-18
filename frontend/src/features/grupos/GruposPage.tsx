import { useEffect, useState } from "react"
import { CalendarDaysIcon, PlusIcon } from "lucide-react"
import { Link, useNavigate } from "react-router"
import {
  CiclosService,
  etiquetaEstado,
  GruposService,
  MateriasService,
  ProfesoresService,
  SedesService,
  type GrupoEnLista,
} from "@/lib/api"
import { rutaAlCalendario } from "@/lib/calendario"
import { DIAS, nombreDia } from "@/lib/horario"
import { avisarCambioDeHorario } from "@/lib/eventos"
import { enPlural } from "@/lib/listas"
import { useCarga } from "@/hooks/useCarga"
import { AvisoError } from "@/components/AvisoError"
import { Buscador } from "@/components/Buscador"
import { ConfirmDialog } from "@/components/ConfirmDialog"
import { EmptyState } from "@/components/EmptyState"
import { FiltroSelect } from "@/components/FiltroSelect"
import { Button } from "@/components/ui/button"
import { Skeleton } from "@/components/ui/skeleton"
import { toast } from "@/components/ui/toast"
import { TablaGrupos } from "@/features/grupos/TablaGrupos"

// Los dos valores especiales del filtro de ciclo: VIGENTES deja solo los
// ciclos que no han terminado (lo habitual) y TODOS no filtra por ciclo.
const VIGENTES = "__vigentes__"
const TODOS = "__todos__"

// GruposPage es la lista global de grupos, con búsqueda y filtros rápidos por
// sede, materia, profesor, ciclo y día.
export function GruposPage() {
  const navigate = useNavigate()
  const [texto, setTexto] = useState("")
  const [textoAplicado, setTextoAplicado] = useState("")
  const [sedeId, setSedeId] = useState("")
  const [materiaId, setMateriaId] = useState("")
  const [profesorId, setProfesorId] = useState("")
  const [ciclo, setCiclo] = useState(VIGENTES)
  const [dia, setDia] = useState("")
  const [aEliminar, setAEliminar] = useState<GrupoEnLista | null>(null)

  const { datos: catalogos } = useCarga(
    () => Promise.all([SedesService.Listar(""), MateriasService.Listar(""), ProfesoresService.Listar(""), CiclosService.Listar()]),
    [],
  )
  // La búsqueda espera a que el usuario deje de escribir.
  useEffect(() => {
    const temporizador = setTimeout(() => setTextoAplicado(texto.trim()), 250)
    return () => clearTimeout(temporizador)
  }, [texto])

  const { datos, cargando, error, recargar, fijarDatos } = useCarga(
    () =>
      GruposService.Listar({
        texto: textoAplicado,
        sedeId,
        materiaId,
        profesorId,
        cicloId: ciclo === VIGENTES || ciclo === TODOS ? "" : ciclo,
        vigentes: ciclo === VIGENTES,
        dia: dia === "" ? 0 : Number(dia),
      }),
    [textoAplicado, sedeId, materiaId, profesorId, ciclo, dia],
  )

  const sedes = catalogos?.[0] ?? []
  const materias = catalogos?.[1] ?? []
  const profesores = catalogos?.[2] ?? []
  const ciclos = catalogos?.[3] ?? []
  const grupos = datos ?? []
  const hayFiltros =
    textoAplicado !== "" || sedeId !== "" || materiaId !== "" || profesorId !== "" || ciclo !== VIGENTES || dia !== ""
  const sinCicloConcreto = ciclo === VIGENTES || ciclo === TODOS

  const confirmarBorrado = async () => {
    if (!aEliminar) return
    await GruposService.Eliminar(aEliminar.resumen.id)
    fijarDatos((actuales) => (actuales ?? []).filter((g) => g.resumen.id !== aEliminar.resumen.id))
    toast.success(`Grupo «${aEliminar.resumen.nombre}» eliminado`)
    // Borrar un grupo puede resolver una colisión: el aviso se vuelve a consultar.
    avisarCambioDeHorario()
  }

  return (
    <div className="flex min-w-0 flex-col gap-4">
      <header className="flex flex-wrap items-end justify-between gap-4">
        <div>
          <h1 className="text-xl font-semibold">Grupos</h1>
          <p className="text-sm text-muted-foreground">
            {!error && !cargando && grupos.length > 0
              ? `${enPlural("grupos", grupos.length)}. Por defecto se muestran los de los ciclos que no han terminado.`
              : "Los grupos se abren desde la ficha de cada sede."}
          </p>
        </div>
        <div className="flex flex-wrap items-center gap-2">
          <Buscador valor={texto} alCambiar={setTexto} placeholder="Buscar grupos…" className="w-72" />
          {/* El calendario es de un ciclo: hace falta elegir uno concreto. */}
          <Button
            variant="outline"
            disabled={sinCicloConcreto || grupos.length === 0}
            title={sinCicloConcreto ? "Elige un ciclo concreto para ver los grupos en el calendario" : undefined}
            render={<Link to={rutaAlCalendario({ cicloId: sinCicloConcreto ? undefined : ciclo, gruposIds: grupos.map((g) => g.resumen.id) })} />}
          >
            <CalendarDaysIcon aria-hidden="true" />
            Ver en calendario
          </Button>
        </div>
      </header>

      <div className="flex flex-wrap gap-3">
        <FiltroSelect etiqueta="Sede" valor={sedeId} alCambiar={setSedeId} opciones={sedes.map((s) => ({ value: s.id, label: s.nombre }))} etiquetaDeTodos="Todas" />
        <FiltroSelect etiqueta="Materia" valor={materiaId} alCambiar={setMateriaId} opciones={materias.map((m) => ({ value: m.materia.id, label: m.materia.nombre }))} etiquetaDeTodos="Todas" />
        <FiltroSelect
          etiqueta="Profesor"
          valor={profesorId}
          alCambiar={setProfesorId}
          opciones={profesores.map((p) => ({ value: p.profesor.id, label: `${p.profesor.nombres} ${p.profesor.apellidos}` }))}
          etiquetaDeTodos="Todos"
        />
        <FiltroSelect
          etiqueta="Ciclo"
          valor={ciclo}
          alCambiar={setCiclo}
          opciones={[
            { value: VIGENTES, label: "En curso y próximos" },
            { value: TODOS, label: "Todos los ciclos" },
            ...ciclos.map((c) => ({ value: c.ciclo.id, label: `${c.ciclo.nombre} · ${etiquetaEstado(c.estado)}` })),
          ]}
        />
        <FiltroSelect
          etiqueta="Día"
          valor={dia}
          alCambiar={setDia}
          opciones={DIAS.map((d) => ({ value: String(d), label: nombreDia(d) }))}
          etiquetaDeTodos="Cualquiera"
        />
      </div>

      {error ? <AvisoError error={error} alReintentar={() => void recargar()} /> : null}

      {!error && cargando && grupos.length === 0
        ? Array.from({ length: 5 }, (_, i) => <Skeleton key={i} className="h-10 w-full" />)
        : null}

      {!error && !cargando && grupos.length === 0 ? (
        <EmptyState
          titulo={hayFiltros ? "Ningún grupo coincide con los filtros" : "Todavía no hay grupos en esos ciclos"}
          descripcion={
            hayFiltros
              ? "Prueba con otros filtros, o con «Todos los ciclos»."
              : "Los grupos se abren desde la ficha de cada sede, con el botón «Abrir grupo». Puedes ver los de ciclos anteriores con «Todos los ciclos»."
          }
          icono={<PlusIcon aria-hidden="true" />}
        />
      ) : null}

      {grupos.length > 0 ? (
        <TablaGrupos
          grupos={grupos}
          mostrarSede
          mostrarCiclo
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
