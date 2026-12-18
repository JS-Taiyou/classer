import type { BloqueExistente, Conflicto } from "@/lib/api"
import { DIAS, clasesDe, finDe, finDeBloque, nombreDia, nombreDiaCorto, type EstadoHorario } from "@/lib/horario"
import { formatearHora } from "@/lib/texto"
import { cn } from "cn"

const PX_POR_HORA = 48

// Caja es un bloque dibujado: el tramo que ocupa en el día y cómo se pinta.
interface Caja {
  dia: number
  inicio: number
  fin: number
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
  // color es el de la materia del grupo.
  color: string
  // nombreDelGrupo es el que aparece en las clases candidatas.
  nombreDelGrupo: string
}

// repartir acomoda lado a lado a los bloques que se pisan en un mismo día,
// para que se vean los dos: cada uno va a la primera "pista" libre cuando
// empieza, y los que están abiertos a la vez se reparten el ancho.
function repartir(cajas: Caja[]): Array<{ caja: Caja; izquierda: number; ancho: number }> {
  const ordenadas = [...cajas].sort((a, b) => a.inicio - b.inicio || a.fin - b.fin)
  const finDePista: number[] = []
  const pista = ordenadas.map((caja) => {
    let libre = finDePista.findIndex((fin) => fin <= caja.inicio)
    if (libre === -1) {
      libre = finDePista.length
      finDePista.push(0)
    }
    finDePista[libre] = caja.fin
    return libre
  })
  return ordenadas.map((caja, i) => {
    const abiertas = new Set<number>()
    ordenadas.forEach((otra, j) => {
      if (otra.inicio < caja.fin && caja.inicio < otra.fin) abiertas.add(pista[j])
    })
    const orden = [...abiertas].sort((a, b) => a - b)
    return { caja, izquierda: orden.indexOf(pista[i]) / orden.length, ancho: 1 / orden.length }
  })
}

// VistaPreviaSemanal dibuja la semana: las clases que el profesor ya tiene y,
// encima, las del grupo que se está capturando. Las que chocan se pintan en
// rojo. Es una vista fija, más simple que el calendario de §11 del spec.
export function VistaPreviaSemanal({ horario, semana, conflictos, color, nombreDelGrupo }: VistaPreviaSemanalProps) {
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

  // El rango de horas abarca todas las clases, con una hora de aire.
  const primeras = todas.map((caja) => caja.inicio)
  const ultimas = todas.map((caja) => caja.fin)
  const desde = Math.max(0, Math.floor(Math.min(8 * 60, ...primeras) / 60) * 60 - 60)
  const hasta = Math.min(1440, Math.ceil(Math.max(20 * 60, ...ultimas) / 60) * 60 + 60)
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

            {DIAS.map((dia) => (
              <div key={dia} className={cn("relative border-l", diasActivos.has(dia) ? "bg-accent/20" : "")}>
                {repartir(todas.filter((caja) => caja.dia === dia)).map(({ caja, izquierda, ancho }, i) => (
                  <div
                    key={i}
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
                    title={`${nombreDiaCorto(dia)} ${formatearHora(caja.inicio)} – ${formatearHora(caja.fin)} · ${caja.titulo}`}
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
                  </div>
                ))}
              </div>
            ))}
          </div>
        </div>
      </div>
      {semana.length === 0 ? <p className="text-xs text-muted-foreground">Sin profesor asignado: no hay clases con las que comparar.</p> : null}
    </div>
  )
}
