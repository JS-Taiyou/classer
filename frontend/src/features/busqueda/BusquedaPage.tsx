import { CalendarDaysIcon, SearchIcon, XIcon } from "lucide-react"
import { useMemo, useState } from "react"
import { Link } from "react-router"
import {
  AulasService,
  BusquedaService,
  CiclosService,
  etiquetaEstado,
  MateriasService,
  ModalidadBloque,
  ProfesoresService,
  SedesService,
  TODOS_LOS_CICLOS,
  VIGENTES,
  type CicloConEstado,
  type MateriaEnLista,
  type ProfesorEnLista,
  type ResultadoDeBusqueda,
  type Sede,
} from "@/lib/api"
import { rutaAlCalendario } from "@/lib/calendario"
import {
  aCriterios,
  CAMPO_DE_FILTRO,
  filtrosIniciales,
  FILTROS_POR_TIPO,
  filtroAplicado,
  type FiltrosDeBusqueda,
  type FiltroDeBusqueda,
  type QueSeBusca,
  TIPO_DE_RESULTADO,
  TIPOS_DE_RESULTADO,
} from "@/lib/busqueda"
import { DIAS, nombreDia } from "@/lib/horario"
import { enPlural } from "@/lib/listas"
import { formatearHora, minutosDeHora } from "@/lib/texto"
import { useCarga } from "@/hooks/useCarga"
import { AvisoError } from "@/components/AvisoError"
import { EmptyState } from "@/components/EmptyState"
import { FiltroSelect } from "@/components/FiltroSelect"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Skeleton } from "@/components/ui/skeleton"
import { ToggleGroup, ToggleGroupItem } from "@/components/ui/toggle-group"
import { Tooltip, TooltipContent, TooltipTrigger } from "@/components/ui/tooltip"
import { ResultadosDeBusqueda } from "@/features/busqueda/ResultadosDeBusqueda"

// BusquedaPage es la búsqueda avanzada (§10 del spec): se elige qué se busca,
// se combinan los filtros que aplican y los resultados salen en una tabla.
// Los grupos encontrados se pueden ver en el calendario.
export function BusquedaPage() {
  const [que, setQue] = useState<QueSeBusca>("grupos")
  const [filtros, setFiltros] = useState<FiltrosDeBusqueda>(filtrosIniciales)
  const aplicar = (cambio: Partial<FiltrosDeBusqueda>) => setFiltros((actuales) => ({ ...actuales, ...cambio }))

  const { datos: catalogos } = useCarga(
    () => Promise.all([SedesService.Listar(""), MateriasService.Listar(""), ProfesoresService.Listar(""), CiclosService.Listar()]),
    [],
  )
  // El filtro de aula necesita la sede: los nombres de aula solo son únicos dentro de una sede.
  const { datos: aulasDeLaSede } = useCarga(
    () => (filtros.sedeId ? AulasService.Listar(filtros.sedeId, "") : Promise.resolve([])),
    [filtros.sedeId],
  )

  // aplica dice si el filtro cuenta para lo que se busca.
  const aplica = (filtro: FiltroDeBusqueda) => FILTROS_POR_TIPO[que].includes(filtro)
  const criterios = useMemo(() => aCriterios(que, filtros), [que, filtros])
  const { datos, cargando, error, recargar } = useCarga(() => BusquedaService.Buscar(TIPO_DE_RESULTADO[que], criterios), [que, criterios])

  const sedes: Sede[] = catalogos?.[0] ?? []
  const materias: MateriaEnLista[] = catalogos?.[1] ?? []
  const profesores: ProfesorEnLista[] = catalogos?.[2] ?? []
  const ciclos: CicloConEstado[] = catalogos?.[3] ?? []
  const resultados = datos ? datos[que] ?? [] : []
  const erroresDeCampo = error?.tipo === "validacion" ? error.erroresPorCampo : {}

  const nombreDeSede = (id: string) => sedes.find((s) => s.id === id)?.nombre ?? id
  const nombreDeMateria = (id: string) => materias.find((m) => m.materia.id === id)?.materia.nombre ?? id
  const nombreDeProfesor = (id: string) => {
    const p = profesores.find((x) => x.profesor.id === id)?.profesor
    return p ? `${p.nombres} ${p.apellidos}` : id
  }
  const nombreDeAula = (id: string) => aulasDeLaSede?.find((a) => a.id === id)?.nombre ?? id

  // textoDeFiltro nombra un filtro aplicado para su chip; vacío si está por defecto.
  const textoDeFiltro = (filtro: FiltroDeBusqueda): string => {
    switch (filtro) {
      case "sede":
        return filtros.sedeId ? `Sede: ${nombreDeSede(filtros.sedeId)}` : ""
      case "materia":
        return filtros.materiaId ? `Materia: ${nombreDeMateria(filtros.materiaId)}` : ""
      case "profesor":
        return filtros.profesorId ? `Profesor: ${nombreDeProfesor(filtros.profesorId)}` : ""
      case "ciclo":
        if (filtros.ciclo === VIGENTES) return ""
        if (filtros.ciclo === TODOS_LOS_CICLOS) return "Ciclo: Todos los ciclos"
        return `Ciclo: ${ciclos.find((c) => c.ciclo.id === filtros.ciclo)?.ciclo.nombre ?? filtros.ciclo}`
      case "dia":
        return filtros.dia ? `Día: ${nombreDia(Number(filtros.dia))}` : ""
      case "aula":
        return filtros.aulaId ? `Aula: ${nombreDeAula(filtros.aulaId)}` : ""
      case "modalidad":
        return filtros.modalidad ? `Modalidad: ${filtros.modalidad === ModalidadBloque.ModalidadAula ? "En aula" : "A distancia"}` : ""
      case "inicio": {
        const desde = minutosDeHora(filtros.inicioDesde)
        const hasta = minutosDeHora(filtros.inicioHasta)
        if (desde === null && hasta === null) return ""
        if (hasta === null) return `Empiezan a partir de las ${formatearHora(desde as number)}`
        if (desde === null) return `Empiezan a más tardar a las ${formatearHora(hasta)}`
        return `Empiezan entre las ${formatearHora(desde)} y las ${formatearHora(hasta)}`
      }
      case "horas": {
        if (filtros.horasDesde.trim() === "" && filtros.horasHasta.trim() === "") return ""
        if (filtros.horasHasta.trim() === "") return `Horas: ${filtros.horasDesde} o más por semana`
        if (filtros.horasDesde.trim() === "") return `Horas: hasta ${filtros.horasHasta} por semana`
        return `Horas: de ${filtros.horasDesde} a ${filtros.horasHasta} por semana`
      }
    }
  }
  const aplicados = FILTROS_POR_TIPO[que].filter((filtro) => filtroAplicado(filtro, filtros) && textoDeFiltro(filtro) !== "")
  // quitar devuelve un filtro a su valor por defecto sin tocar los demás.
  const quitar = (filtro: FiltroDeBusqueda) => {
    const porDefecto = filtrosIniciales()
    const restaurados = Object.fromEntries(CAMPO_DE_FILTRO[filtro].map((campo) => [campo, porDefecto[campo]]))
    setFiltros({ ...filtros, ...restaurados } as FiltrosDeBusqueda)
  }
  const quitarTodos = () => setFiltros(filtrosIniciales())

  // Los grupos encontrados se ven en el calendario de un ciclo: hace falta que
  // todos sean del mismo.
  const ciclosDeLosGrupos = que === "grupos" ? [...new Set(datos?.grupos?.map((g) => g.resumen.cicloId) ?? [])] : []
  const unSoloCiclo = ciclosDeLosGrupos.length === 1 ? ciclosDeLosGrupos[0] : ""
  const calendarioDisponible = unSoloCiclo !== "" && (datos?.grupos?.length ?? 0) > 0

  return (
    <div className="flex min-w-0 flex-col gap-4">
      <header className="flex flex-col gap-1">
        <h1 className="text-xl font-semibold">Búsqueda avanzada</h1>
        <p className="text-sm text-muted-foreground">
          Combina los filtros que quieras: salen los que cumplen todos. Las horas por semana son las de la semana con más
          clases entre los grupos que cumplen.
        </p>
      </header>

      <div className="flex flex-wrap items-end gap-3">
        <div className="flex min-w-40 flex-col gap-1">
          <span id="etiqueta-de-que" className="text-xs font-medium text-muted-foreground">
            Buscar
          </span>
          <ToggleGroup
            variant="outline"
            size="sm"
            aria-labelledby="etiqueta-de-que"
            value={[que]}
            onValueChange={(valores) => {
              const elegido = TIPOS_DE_RESULTADO.find((t) => t.value === valores[0])
              if (elegido) setQue(elegido.value)
            }}
          >
            {TIPOS_DE_RESULTADO.map((tipo) => (
              <ToggleGroupItem key={tipo.value} value={tipo.value}>
                {tipo.label}
              </ToggleGroupItem>
            ))}
          </ToggleGroup>
        </div>
      </div>

      <div className="flex flex-wrap gap-3">
        {aplica("sede") ? (
          <FiltroSelect
            etiqueta="Sede"
            valor={filtros.sedeId}
            alCambiar={(v) => aplicar({ sedeId: v, aulaId: "" })}
            opciones={sedes.map((s) => ({ value: s.id, label: s.nombre }))}
            etiquetaDeTodos="Todas"
          />
        ) : null}
        {aplica("materia") ? (
          <FiltroSelect
            etiqueta="Materia"
            valor={filtros.materiaId}
            alCambiar={(v) => aplicar({ materiaId: v })}
            opciones={materias.map((m) => ({ value: m.materia.id, label: m.materia.nombre }))}
            etiquetaDeTodos="Todas"
          />
        ) : null}
        {aplica("profesor") ? (
          <FiltroSelect
            etiqueta="Profesor"
            valor={filtros.profesorId}
            alCambiar={(v) => aplicar({ profesorId: v })}
            opciones={profesores.map((p) => ({ value: p.profesor.id, label: `${p.profesor.nombres} ${p.profesor.apellidos}` }))}
            etiquetaDeTodos="Todos"
          />
        ) : null}
        {aplica("ciclo") ? (
          <FiltroSelect
            etiqueta="Ciclo"
            valor={filtros.ciclo}
            alCambiar={(v) => aplicar({ ciclo: v })}
            opciones={[
              { value: VIGENTES, label: "En curso y próximos" },
              { value: TODOS_LOS_CICLOS, label: "Todos los ciclos" },
              ...ciclos.map((c) => ({ value: c.ciclo.id, label: `${c.ciclo.nombre} · ${etiquetaEstado(c.estado)}` })),
            ]}
          />
        ) : null}
        {aplica("dia") ? (
          <FiltroSelect
            etiqueta="Día"
            valor={filtros.dia}
            alCambiar={(v) => aplicar({ dia: v })}
            opciones={DIAS.map((d) => ({ value: String(d), label: nombreDia(d) }))}
            etiquetaDeTodos="Cualquiera"
          />
        ) : null}
        {aplica("modalidad") ? (
          <FiltroSelect
            etiqueta="Modalidad"
            valor={filtros.modalidad}
            alCambiar={(v) => aplicar({ modalidad: (v || ModalidadBloque.$zero) as FiltrosDeBusqueda["modalidad"] })}
            opciones={[
              { value: ModalidadBloque.ModalidadAula, label: "En aula" },
              { value: ModalidadBloque.ModalidadDistancia, label: "A distancia" },
            ]}
            etiquetaDeTodos="Cualquiera"
          />
        ) : null}
        {aplica("aula") ? (
          <FiltroSelect
            etiqueta="Aula"
            valor={filtros.sedeId ? filtros.aulaId : ""}
            alCambiar={(v) => aplicar({ aulaId: v })}
            opciones={(aulasDeLaSede ?? []).map((a) => ({ value: a.id, label: a.nombre }))}
            etiquetaDeTodos={filtros.sedeId ? "Todas" : "Elige primero una sede"}
            deshabilitado={!filtros.sedeId}
          />
        ) : null}
        {aplica("inicio") ? (
          <Rango
            etiqueta="Hora de inicio"
            desde={filtros.inicioDesde}
            hasta={filtros.inicioHasta}
            alCambiar={(desde, hasta) => aplicar({ inicioDesde: desde, inicioHasta: hasta })}
            tipo="time"
            errores={{ inicioDesdeMin: erroresDeCampo.inicioDesdeMin }}
          />
        ) : null}
        {aplica("horas") ? (
          <Rango
            etiqueta="Horas por semana"
            desde={filtros.horasDesde}
            hasta={filtros.horasHasta}
            alCambiar={(desde, hasta) => aplicar({ horasDesde: desde, horasHasta: hasta })}
            tipo="number"
            errores={{ horasDesdeMin: erroresDeCampo.horasDesdeMin }}
          />
        ) : null}
      </div>

      {aplicados.length > 0 ? (
        <div className="flex flex-wrap items-center gap-2">
          <ul aria-label="Filtros aplicados" className="flex flex-wrap gap-2">
            {aplicados.map((filtro) => (
              <li key={filtro}>
                <button
                  type="button"
                  onClick={() => quitar(filtro)}
                  className="inline-flex cursor-pointer items-center gap-1 rounded-full border bg-background px-2.5 py-0.5 text-xs transition-colors hover:bg-muted"
                  aria-label={`Quitar el filtro ${textoDeFiltro(filtro)}`}
                >
                  {textoDeFiltro(filtro)}
                  <XIcon aria-hidden="true" className="size-3" />
                </button>
              </li>
            ))}
          </ul>
          <Button variant="ghost" size="sm" onClick={quitarTodos}>
            Quitar filtros
          </Button>
        </div>
      ) : null}

      <div className="flex flex-wrap items-center justify-between gap-3">
        <h2 className="text-sm font-medium">
          {datos && !error ? `${enPlural("resultados", resultados.length)} de ${etiquetaDe(que)}` : "Resultados"}
        </h2>
        {que === "grupos" && !error && resultados.length > 0 ? (
          calendarioDisponible ? (
            <Button
              variant="outline"
              size="sm"
              render={<Link to={rutaAlCalendario({ cicloId: unSoloCiclo, gruposIds: datos?.grupos?.map((g) => g.resumen.id) })} />}
            >
              <CalendarDaysIcon aria-hidden="true" />
              Ver en calendario
            </Button>
          ) : (
            <Tooltip>
              <TooltipTrigger render={<span className="inline-flex" />}>
                <Button variant="outline" size="sm" disabled>
                  <CalendarDaysIcon aria-hidden="true" />
                  Ver en calendario
                </Button>
              </TooltipTrigger>
              <TooltipContent side="bottom">El calendario muestra un ciclo: elige un ciclo concreto para verlos.</TooltipContent>
            </Tooltip>
          )
        ) : null}
      </div>

      {/* Un error de validación ya se lee junto a su campo; los demás llevan aviso. */}
      {error && error.tipo !== "validacion" ? <AvisoError error={error} alReintentar={() => void recargar()} /> : null}

      {!error && cargando && !datos ? <Skeleton className="h-40 w-full" /> : null}

      {!error && datos && resultados.length === 0 ? (
        <EmptyState
          titulo="Nada cumple todos los filtros"
          descripcion="Prueba con menos filtros o con otros valores."
          icono={<SearchIcon aria-hidden="true" />}
          accion={
            aplicados.length > 0 ? (
              <Button variant="outline" onClick={quitarTodos}>
                Quitar filtros
              </Button>
            ) : undefined
          }
        />
      ) : null}

      {!error && resultados.length > 0 ? <ResultadosDeBusqueda que={que} resultado={datos as ResultadoDeBusqueda} /> : null}
    </div>
  )
}

// etiquetaDe nombra, en plural, lo que se buscó.
function etiquetaDe(que: QueSeBusca): string {
  return TIPOS_DE_RESULTADO.find((t) => t.value === que)?.label.toLowerCase() ?? String(que)
}

interface RangoProps {
  etiqueta: string
  desde: string
  hasta: string
  alCambiar: (desde: string, hasta: string) => void
  // tipo es el de los campos: "time" para horas y "number" para horas por semana.
  tipo: "time" | "number"
  // errores lleva, por campo del backend, el mensaje que salió.
  errores: { inicioDesdeMin?: string; horasDesdeMin?: string }
}

// Rango es un filtro de mínimo a máximo: dos campos con una «a» en medio. Si
// solo se llena uno, acota ese lado.
function Rango({ etiqueta, desde, hasta, alCambiar, tipo, errores }: RangoProps) {
  const esHora = tipo === "time"
  const error = errores.inicioDesdeMin ?? errores.horasDesdeMin
  return (
    <div className="flex min-w-56 flex-col gap-1">
      <span className="text-xs font-medium text-muted-foreground">{etiqueta}</span>
      <div className="flex items-center gap-1.5">
        <Input
          type={tipo}
          aria-label={`${etiqueta}, mínimo`}
          placeholder={esHora ? undefined : "Mín."}
          min={esHora ? undefined : 0}
          step={esHora ? undefined : 0.5}
          className={esHora ? "w-28" : "w-20"}
          value={desde}
          onChange={(e) => alCambiar(e.target.value, hasta)}
        />
        <span className="text-xs text-muted-foreground">a</span>
        <Input
          type={tipo}
          aria-label={`${etiqueta}, máximo`}
          placeholder={esHora ? undefined : "Máx."}
          min={esHora ? undefined : 0}
          step={esHora ? undefined : 0.5}
          className={esHora ? "w-28" : "w-20"}
          value={hasta}
          onChange={(e) => alCambiar(desde, e.target.value)}
        />
      </div>
      {error ? <span className="text-xs text-destructive">{error}</span> : null}
    </div>
  )
}
