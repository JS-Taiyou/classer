import type { BloqueExistente, Conflicto, FranjaSemanal } from "@/lib/api"
import { repartir, rangoDeHoras, type TramoOcupado } from "@/lib/calendario"
import { DIAS, clasesDe, finDe, finDeBloque, formatearHorario, nombreDia, nombreDiaCorto, type EstadoHorario } from "@/lib/horario"
import { formatearHora } from "@/lib/texto"
import { Tooltip, TooltipContent, TooltipTrigger } from "@/components/ui/tooltip"
import { cn } from "cn"

const PX_POR_HORA = 48

// Caja es un bloque dibujado: el tramo que ocupa en el día y cómo se pinta.
interface Caja extends TramoOcupado {
  // descanso, si lo tiene, para pintarlo más claro dentro de la clase.
  descanso?: { inicio: number; fin: number }
  titulo: string
  subtitulo: string
  tipo: "existente" | "candidata" | "conflicto"
}

interface VistaPreviaSemanalProps {
  // horario es lo que el usuario está capturando.
  horario: EstadoHorario
  // semana son las clases que el profesor ya tiene, en las sedes y ciclos que
  // cuentan. Vacío si el grupo no tiene profesor.
  semana: BloqueExistente[]
  conflictos: Conflicto[]
  // disponibilidad es lo que el profesor puede en la sede del grupo, día por
  // día. Vacío si no la tiene capturada: entonces puede a cualquier hora.
  disponibilidad: FranjaSemanal[]
  // color es el de la materia del grupo.
  color: string
  // nombreDelGrupo es el que aparece en las clases candidatas.
  nombreDelGrupo: string
  // sinOtrasClases dice si el grupo ya tiene profesor y, aun así, la revisión
  // no trajo clases suyas con que comparar: se explica abajo.
  sinOtrasClases: boolean
}

// VistaPreviaSemanal dibuja la semana: lo que el profesor puede en esta sede,
// sombreado; encima, las clases que ya tiene y, sobre estas, las del grupo que
// se está capturando. Las que chocan se pintan en rojo. Es una vista fija, más
// simple que el calendario de §11 del spec; en cambio, comparte con él cómo se
// acomodan las clases que se pisan.
export function VistaPreviaSemanal({ horario, semana, conflictos, disponibilidad, color, nombreDelGrupo, sinOtrasClases }: VistaPreviaSemanalProps) {
  const candidatas: Caja[] = clasesDe(horario).map(({ dia, tramo, indice }) => {
    const choca = conflictos.some((conflicto) => conflicto.indiceBloque === indice)
    const descanso = tramo.descanso > 0 ? { inicio: tramo.inicio + tramo.descansoEn, fin: tramo.inicio + tramo.descansoEn + tramo.descanso } : undefined
    return {
      dia,
      inicio: tramo.inicio,
      fin: finDe(tramo),
      descanso,
      titulo: nombreDelGrupo || "Este grupo",
      subtitulo: "",
      tipo: choca ? "conflicto" : "candidata",
    }
  })
  const existentes: Caja[] = semana.map((clase) => ({
    dia: clase.bloque.diaSemana,
    inicio: clase.bloque.inicioMin,
    fin: finDeBloque(clase.bloque),
    titulo: clase.grupoNombre,
    subtitulo: clase.sedeNombre,
    tipo: "existente",
  }))
  const todas = [...candidatas, ...existentes]
  const porDia = DIAS.map((dia) => {
    const delDia = todas.filter((caja) => caja.dia === dia)
    const posiciones = repartir(delDia)
    return delDia.map((caja, i) => ({ caja, ...posiciones[i] }))
  })

  // El rango de horas abarca las clases y lo que el profesor puede, con una
  // hora de aire.
  const { desde, hasta } = rangoDeHoras([
    ...todas,
    ...disponibilidad.map((franja) => ({ dia: franja.diaSemana, inicio: franja.inicio, fin: franja.fin })),
  ])
  const alto = ((hasta - desde) / 60) * PX_POR_HORA
  const cada = hasta - desde > 16 * 60 ? 2 : 1
  const horas: number[] = []
  for (let h = desde; h <= hasta; h += cada * 60) horas.push(h)
  const diasActivos = new Set(horario.dias)

  return (
    <div className="flex flex-col gap-2">
      <div className="flex flex-wrap items-center gap-x-5 gap-y-1 text-xs text-muted-foreground">
        <span className="flex items-center gap-1.5">
          <span className="size-2.5 rounded-sm border border-foreground/20" style={{ backgroundColor: color || "var(--primary)" }} />
          Este grupo
        </span>
        {disponibilidad.length > 0 ? (
          <span className="flex items-center gap-1.5">
            <span className="size-2.5 rounded-sm border border-emerald-600/30 bg-emerald-500/15" />
            Horas en que el profesor puede en esta sede
          </span>
        ) : null}
        <span className="flex items-center gap-1.5">
          <span className="size-2.5 rounded-sm border border-foreground/25 bg-muted" />
          Clases que el profesor ya tiene
        </span>
        <span className="flex items-center gap-1.5">
          <span className="size-2.5 rounded-sm border border-destructive bg-destructive/20" />
          Choque de horario
        </span>
      </div>

      {/* La semana se ajusta al ancho que tenga; con poco espacio usa los días
          cortos, y solo en una ventana muy angosta sale con desplazamiento. */}
      <div className="overflow-x-auto overflow-y-hidden rounded-xl border">
        <div className="@container min-w-[22rem]">
          <div className="grid grid-cols-[3rem_repeat(7,minmax(0,1fr))] border-b bg-muted/40 text-xs">
            <div />
            {DIAS.map((dia) => (
              <div
                key={dia}
                className={cn(
                  "px-0.5 py-1.5 text-center font-medium",
                  diasActivos.has(dia) ? "text-foreground" : "text-muted-foreground/60",
                )}
              >
                <span className="hidden @lg:inline">{nombreDia(dia)}</span>
                <span className="@lg:hidden">{nombreDiaCorto(dia)}</span>
              </div>
            ))}
          </div>

          <div className="relative grid grid-cols-[3rem_repeat(7,minmax(0,1fr))]" style={{ height: alto }}>
            {/* La primera columna es el callejón de las horas; los días van
                después, cada uno en la suya. */}
            <div aria-hidden="true" />
            {/* Las líneas de hora cruzan toda la semana. */}
            {horas.map((hora) => (
              <div key={hora} className="col-span-8 pointer-events-none absolute inset-x-0 border-t" style={{ top: ((hora - desde) / 60) * PX_POR_HORA }}>
                <span className="bg-background px-1 text-[10px] tabular-nums text-muted-foreground">{formatearHora(hora)}</span>
              </div>
            ))}

            {porDia.map((cajas, i) => (
              <div key={DIAS[i]} className={cn("relative border-l", diasActivos.has(DIAS[i]) ? "bg-accent/20" : "")}>
                {/* Lo que el profesor puede ese día va detrás de las clases. */}
                {disponibilidad
                  .filter((franja) => franja.diaSemana === DIAS[i])
                  .map((franja, j) => (
                    <div
                      key={`disponible-${j}`}
                      aria-hidden="true"
                      className="pointer-events-none absolute inset-x-0 bg-emerald-500/15"
                      style={{
                        top: ((franja.inicio - desde) / 60) * PX_POR_HORA,
                        height: ((franja.fin - franja.inicio) / 60) * PX_POR_HORA,
                      }}
                    />
                  ))}
                {cajas.map(({ caja, izquierda, ancho }, j) => (
                  // Al pasar el puntero, un aviso da el horario y el grupo.
                  <Tooltip key={j} delay={150}>
                    <TooltipTrigger
                      render={
                        <div
                          className={cn(
                            "absolute overflow-hidden rounded-sm border px-1 py-0.5 text-[10px] leading-tight",
                            caja.tipo === "candidata" && "border-foreground/20 text-white",
                            caja.tipo === "existente" && "border-foreground/25 bg-muted text-foreground",
                            caja.tipo === "conflicto" && "border-destructive bg-destructive/15 text-destructive",
                          )}
                          style={{
                            top: ((caja.inicio - desde) / 60) * PX_POR_HORA + 1,
                            height: Math.max(14, ((caja.fin - caja.inicio) / 60) * PX_POR_HORA - 2),
                            left: `calc(${izquierda * 100}% + 2px)`,
                            width: `calc(${ancho * 100}% - 4px)`,
                            backgroundColor: caja.tipo === "candidata" ? color || "var(--primary)" : undefined,
                          }}
                        />
                      }
                    >
                      <span className="line-clamp-2 font-medium">{caja.titulo}</span>
                      {caja.subtitulo ? <span className="block truncate text-muted-foreground">{caja.subtitulo}</span> : null}
                      {caja.descanso ? (
                        <span
                          aria-hidden="true"
                          className="absolute inset-x-0 bg-amber-400/60 mix-blend-screen"
                          style={{
                            top: ((caja.descanso.inicio - caja.inicio) / Math.max(1, caja.fin - caja.inicio)) * 100,
                            height: ((caja.descanso.fin - caja.descanso.inicio) / Math.max(1, caja.fin - caja.inicio)) * 100,
                          }}
                        />
                      ) : null}
                    </TooltipTrigger>
                    <TooltipContent side="top">
                      {formatearHorario(DIAS[i], caja.inicio, caja.fin)} · {caja.titulo}
                      {caja.subtitulo ? ` · ${caja.subtitulo}` : ""}
                    </TooltipContent>
                  </Tooltip>
                ))}
              </div>
            ))}
          </div>
        </div>
      </div>
      {sinOtrasClases ? (
        <p className="text-xs text-muted-foreground">El profesor no tiene otras clases en los ciclos que se solapan.</p>
      ) : null}
    </div>
  )
}
