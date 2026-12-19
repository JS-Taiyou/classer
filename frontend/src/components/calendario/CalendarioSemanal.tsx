import type { CSSProperties } from "react"
import { TriangleAlertIcon } from "lucide-react"
import { Link } from "react-router"
import type { ClaseDelCalendario, Semana } from "@/lib/api"
import {
  colorDeClase,
  coloresDe,
  detallesDeClase,
  leyendaDe,
  queSeDistingue,
  repartir,
  rangoDeHoras,
  textoDeClase,
  tramoDeClase,
  type ColorearPor,
  type DetalleDeClase,
  type QueSeDistingue,
} from "@/lib/calendario"
import { DIAS, nombreDia, nombreDiaCorto } from "@/lib/horario"
import { formatearHora } from "@/lib/texto"
import { LeyendaDelCalendario } from "@/components/calendario/LeyendaDelCalendario"
import { Tooltip, TooltipContent, TooltipTrigger } from "@/components/ui/tooltip"
import { cn } from "cn"

const PX_POR_HORA = 48
const ALTO_MINIMO = 16

interface CalendarioSemanalProps {
  semana: Semana
  colorear: ColorearPor
  // cicloNombre es el del ciclo que se muestra: las clases que vienen de otro
  // ciclo lo dicen en su aviso.
  cicloNombre?: string
  // altoMaximo limita la altura de la semana; lo que sobre se desplaza dentro.
  // Sin él, la semana mide lo que tenga la clase que la contiene.
  altoMaximo?: string
  className?: string
}

// CalendarioSemanal dibuja la semana de lunes a domingo con las clases en su
// hora. Se colorea por materia, profesor o sede; las clases en colisión sin
// resolver van en rojo, y con ellas la de otro ciclo con que se pisan. Los
// días sin clases quedan atenuados. Cada clase lleva a su grupo.
export function CalendarioSemanal({ semana, colorear, cicloNombre = "", altoMaximo, className }: CalendarioSemanalProps) {
  const clases = semana.clases ?? []
  const colores = coloresDe(semana, colorear)
  // En la ficha de un profesor no hace falta repetir su nombre en cada
  // tarjeta, ni la sede si todas las clases son de la misma.
  const distingue = queSeDistingue(clases)
  const { desde, hasta } = rangoDeHoras(clases.map(tramoDeClase))
  const alto = ((hasta - desde) / 60) * PX_POR_HORA
  const cada = hasta - desde > 16 * 60 ? 120 : 60

  const etiquetas: number[] = []
  const marcas: Array<{ minuto: number; media: boolean }> = []
  for (let minuto = desde + 30; minuto < hasta; minuto += 30) {
    if (minuto % 60 !== 0) marcas.push({ minuto, media: true })
    else {
      marcas.push({ minuto, media: false })
      if (minuto % cada === 0) etiquetas.push(minuto)
    }
  }
  const diasConClases = new Set(clases.map((clase) => clase.bloque.diaSemana))
  const porDia = DIAS.map((dia) => {
    const delDia = clases.filter((clase) => clase.bloque.diaSemana === dia)
    const posiciones = repartir(delDia.map(tramoDeClase))
    return delDia.map((clase, i) => ({ clase, posicion: posiciones[i] }))
  })

  return (
    <div className={cn("flex flex-col gap-3", className)}>
      <LeyendaDelCalendario
        entradas={leyendaDe(semana, colorear)}
        hayColisiones={clases.some((clase) => clase.enColision)}
        hayDeOtroCiclo={clases.some((clase) => clase.soloPorColision)}
      />

      <div className="min-h-0 flex-1 overflow-auto rounded-xl border" style={altoMaximo ? { maxHeight: altoMaximo } : undefined}>
        <div className="@container min-w-[22rem]">
          <div className="sticky top-0 z-10 grid grid-cols-[3rem_repeat(7,minmax(0,1fr))] border-b bg-background text-xs">
            <div className="sticky left-0 z-20 bg-background" />
            {DIAS.map((dia) => (
              <div
                key={dia}
                className={cn(
                  "px-0.5 py-1.5 text-center font-medium",
                  diasConClases.has(dia) ? "text-foreground" : "text-muted-foreground/60",
                )}
              >
                <span className="hidden @lg:inline">{nombreDia(dia)}</span>
                <span className="@lg:hidden">{nombreDiaCorto(dia)}</span>
              </div>
            ))}
          </div>

          <div className="relative grid grid-cols-[3rem_repeat(7,minmax(0,1fr))]" style={{ height: alto }}>
            {/* El callejón de las horas se queda visible al desplazarse a un lado. */}
            <div aria-hidden="true" className="sticky left-0 z-[5] border-r bg-background">
              {etiquetas.map((hora) => (
                <span
                  key={hora}
                  className="absolute right-1.5 text-[10px] leading-none tabular-nums text-muted-foreground"
                  style={{ top: ((hora - desde) / 60) * PX_POR_HORA + 2 }}
                >
                  {formatearHora(hora)}
                </span>
              ))}
            </div>

            {DIAS.map((dia, i) => (
              <div key={dia} className={cn("relative border-l", !diasConClases.has(dia) && "bg-muted/40")}>
                {marcas.map(({ minuto, media }) => (
                  <div
                    key={minuto}
                    aria-hidden="true"
                    className={cn(
                      "pointer-events-none absolute inset-x-0 border-t",
                      media ? "border-dashed border-border/50" : "border-border/80",
                    )}
                    style={{ top: ((minuto - desde) / 60) * PX_POR_HORA }}
                  />
                ))}
                {porDia[i].map(({ clase, posicion }) => (
                  <ClaseDibujada
                    key={clase.bloque.id}
                    clase={clase}
                    colorear={colorear}
                    colores={colores}
                    cicloNombre={cicloNombre}
                    distingue={distingue}
                    desde={desde}
                    posicion={posicion}
                  />
                ))}
              </div>
            ))}
          </div>
        </div>
      </div>
    </div>
  )
}

interface ClaseDibujadaProps {
  clase: ClaseDelCalendario
  colorear: ColorearPor
  colores: Record<string, string>
  cicloNombre: string
  distingue: QueSeDistingue
  desde: number
  posicion: { izquierda: number; ancho: number }
}

// ClaseDibujada es una clase en el calendario. En colisión se pinta de rojo
// sólido; la de otro ciclo con que se pisa, en rojo con borde punteado. Al
// pasar el puntero, un aviso da el detalle que no cabe en la tarjeta.
function ClaseDibujada({ clase, colorear, colores, cicloNombre, distingue, desde, posicion }: ClaseDibujadaProps) {
  const { inicio, fin } = tramoDeClase(clase)
  const { titulo, lineas, sede } = textoDeClase(clase, colorear, distingue)
  const detalles = detallesDeClase(clase, cicloNombre)
  const detalle = detalles.map(({ valor }) => valor).join(" · ")
  const alto = ((fin - inicio) / 60) * PX_POR_HORA - 2
  const estilo: CSSProperties = {
    top: ((inicio - desde) / 60) * PX_POR_HORA + 1,
    height: Math.max(ALTO_MINIMO, alto),
    left: `calc(${posicion.izquierda * 100}% + 2px)`,
    width: `calc(${posicion.ancho * 100}% - 4px)`,
  }
  if (!clase.enColision) {
    const color = colorDeClase(clase, colores, colorear)
    estilo.backgroundColor = `color-mix(in srgb, ${color} 28%, var(--background))`
    estilo.borderLeftColor = color
  }
  // Lo que va debajo del título se atenúa, o se aclara si el fondo es el rojo
  // de la colisión.
  const textoSecundario = cn(
    "relative block truncate",
    !clase.enColision && "text-muted-foreground",
    clase.enColision && !clase.soloPorColision && "text-white/85",
    clase.soloPorColision && "text-destructive/85 dark:text-red-200/85",
  )

  return (
    <Tooltip delay={150}>
      <TooltipTrigger
        render={
          <Link
            to={`/grupos/${clase.grupoId}`}
            aria-label={detalle}
            className={cn(
              "absolute block overflow-hidden rounded-md border px-1 py-0.5 text-left text-[11px] leading-tight outline-none transition-[filter] hover:brightness-95 focus-visible:ring-2 focus-visible:ring-ring dark:hover:brightness-110",
              clase.enColision && "z-10",
              !clase.enColision && "border-l-4 border-black/10 dark:border-white/10",
              clase.enColision && !clase.soloPorColision && "border-destructive bg-destructive font-medium text-white",
              clase.soloPorColision &&
                "border-dashed border-destructive bg-destructive/15 font-medium text-destructive dark:bg-destructive/25 dark:text-red-200",
            )}
            style={estilo}
          />
        }
      >
        <span className="relative line-clamp-2">
          {clase.enColision ? <TriangleAlertIcon aria-hidden="true" className="mr-0.5 inline-block size-3 align-[-2px]" /> : null}
          {titulo}
        </span>
        {lineas.map((linea, i) => (
          <span key={i} className={textoSecundario}>
            {linea}
          </span>
        ))}
        {clase.aulaNombre ? <span className="relative block truncate opacity-80">{clase.aulaNombre}</span> : null}
        {sede ? <span className={textoSecundario}>{sede}</span> : null}
        {clase.bloque.descansoMin > 0 ? (
          // El descanso es una franja dentro de la clase.
          <span
            aria-hidden="true"
            className={cn("absolute inset-x-0", !clase.enColision ? "bg-foreground/15" : "bg-white/30")}
            style={{
              top: `${(clase.bloque.descansoEnMin / (fin - inicio)) * 100}%`,
              height: `${(clase.bloque.descansoMin / (fin - inicio)) * 100}%`,
            }}
          />
        ) : null}
      </TooltipTrigger>
      <TooltipContent side="top" className="flex-col items-start gap-1.5 text-left">
        <AvisoDeClase detalles={detalles} enColision={clase.enColision} />
      </TooltipContent>
    </Tooltip>
  )
}

// AvisoDeClase es lo que se lee al pasar el puntero por una clase: sus datos,
// una línea por cada uno, y el aviso si se pisa con otra.
function AvisoDeClase({ detalles, enColision }: { detalles: DetalleDeClase[]; enColision: boolean }) {
  return (
    <>
      <dl className="flex w-full flex-col gap-0.5">
        {detalles.map(({ etiqueta, valor }) => (
          <div key={etiqueta} className="flex gap-2">
            <dt className="shrink-0 opacity-70">{etiqueta}</dt>
            <dd className="min-w-0 font-medium break-words">{valor}</dd>
          </div>
        ))}
      </dl>
      {enColision ? (
        <p className="flex w-full items-start gap-1.5 font-medium">
          <TriangleAlertIcon aria-hidden="true" className="mt-0.5 size-3.5 shrink-0" />
          Se pisa con otra clase de este profesor
        </p>
      ) : null}
    </>
  )
}
