import { PlusIcon } from "lucide-react"
import type { Aula } from "@/lib/api"
import {
  DIAS,
  PERIODICIDADES,
  agregarClase,
  aplicarATodos,
  cambiarAulaPorDia,
  cambiarDias,
  cambiarPorDia,
  cambiarTramo,
  clasesDe,
  formatearDuracion,
  horasSemanales,
  listarDias,
  mismosDias,
  nombreDia,
  nombreDiaCorto,
  quitarClase,
  type EstadoHorario,
} from "@/lib/horario"
import { Button } from "@/components/ui/button"
import { Switch } from "@/components/ui/switch"
import { ToggleGroup, ToggleGroupItem } from "@/components/ui/toggle-group"
import { Tooltip, TooltipContent, TooltipTrigger } from "@/components/ui/tooltip"
import { FilaClase, SelectorAula } from "@/components/horario/FilaClase"
import { MensajesDeClase, sinProblemas, tieneProblemas, type ProblemasDeClase } from "@/components/horario/MensajesDeClase"

// claveDeClase identifica una clase del editor en el mapa de problemas.
export const claveDeClase = (dia: number, posicion: number) => `${dia}.${posicion}`

interface EditorHorarioProps {
  estado: EstadoHorario
  alCambiar: (nuevo: EstadoHorario) => void
  // aulas son las de la sede del grupo.
  aulas: Aula[]
  // problemas, por clase, es lo que devolvió la última revisión del backend.
  problemas: Record<string, ProblemasDeClase>
}

// InterruptorConTexto es un interruptor con su etiqueta a la izquierda: se
// lee como una frase, "Duración distinta por día". Con deshabilitadoPor, el
// interruptor no se puede mover y el aviso explica por qué.
function InterruptorConTexto({
  etiqueta,
  activo,
  alCambiar,
  deshabilitadoPor,
}: {
  etiqueta: string
  activo: boolean
  alCambiar: (v: boolean) => void
  deshabilitadoPor?: string
}) {
  const interruptor = (
    <Switch checked={activo} disabled={Boolean(deshabilitadoPor)} onCheckedChange={(c) => alCambiar(c === true)} />
  )
  return (
    <label className={deshabilitadoPor ? "flex items-center gap-2 text-sm" : "flex cursor-pointer items-center gap-2 text-sm"}>
      <span>{etiqueta}</span>
      {deshabilitadoPor ? (
        // El control deshabilitado no recibe eventos: el aviso va en un span.
        <Tooltip>
          <TooltipTrigger render={<span className="inline-flex" />}>{interruptor}</TooltipTrigger>
          <TooltipContent side="bottom">{deshabilitadoPor}</TooltipContent>
        </Tooltip>
      ) : (
        interruptor
      )}
    </label>
  )
}

// EditorHorario es el editor de §5.1 del spec: la periodicidad, si cada día
// tiene su horario, y una fila por clase con inicio, duración, descanso y aula.
export function EditorHorario({ estado, alCambiar, aulas, problemas }: EditorHorarioProps) {
  const periodicidad = PERIODICIDADES.find((p) => mismosDias(p.dias, estado.dias))
  const horas = horasSemanales(estado)
  const totalClases = clasesDe(estado).length

  return (
    <div className="flex flex-col gap-5">
      <div className="flex flex-col gap-2">
        <span className="text-sm font-medium">Periodicidad</span>
        <div className="flex flex-wrap items-center gap-3">
          <ToggleGroup
            variant="outline"
            size="sm"
            aria-label="Periodicidad"
            value={[periodicidad?.etiqueta ?? "Personalizado"]}
            onValueChange={(v) => {
              const elegida = PERIODICIDADES.find((p) => p.etiqueta === v[0])
              if (elegida) alCambiar(cambiarDias(estado, elegida.dias))
            }}
          >
            {[...PERIODICIDADES.map((p) => p.etiqueta), "Personalizado"].map((etiqueta) => (
              <ToggleGroupItem key={etiqueta} value={etiqueta}>
                {etiqueta}
              </ToggleGroupItem>
            ))}
          </ToggleGroup>
          <ToggleGroup
            variant="default"
            size="sm"
            multiple
            aria-label="Días de clase"
            value={estado.dias.map(String)}
            onValueChange={(v) => {
              // Siempre queda al menos un día activo.
              const dias = v.map(Number).filter((dia) => DIAS.includes(dia as (typeof DIAS)[number]))
              if (dias.length > 0) alCambiar(cambiarDias(estado, dias))
            }}
          >
            {DIAS.map((dia) => (
              <ToggleGroupItem key={dia} value={String(dia)} aria-label={nombreDia(dia)}>
                {nombreDiaCorto(dia)}
              </ToggleGroupItem>
            ))}
          </ToggleGroup>
        </div>
        <div className="flex flex-wrap gap-x-8 gap-y-3">
          <InterruptorConTexto
            etiqueta="Duración distinta por día"
            activo={estado.porDia}
            alCambiar={(v) => alCambiar(cambiarPorDia(estado, v))}
            deshabilitadoPor={estado.aulaPorDia ? "Cada día lleva su aula, así que el horario también va por día. Apaga primero «Aula distinta por día»." : undefined}
          />
          <InterruptorConTexto
            etiqueta="Aula distinta por día"
            activo={estado.aulaPorDia}
            alCambiar={(v) => alCambiar(cambiarAulaPorDia(estado, v))}
          />
        </div>
      </div>

      {/* Sin "aula distinta por día", la modalidad y el aula valen para todo el grupo. */}
      {!estado.aulaPorDia ? (
        <div className="flex flex-col gap-1.5">
          <span className="text-sm font-medium">Modalidad y aula del grupo</span>
          <SelectorAula
            modalidad={estado.tramos[estado.dias[0]][0].modalidad}
            aulaId={estado.tramos[estado.dias[0]][0].aulaId}
            aulas={aulas}
            alCambiar={(cambio) => alCambiar(cambiarTramo(estado, estado.dias[0], 0, cambio))}
          />
        </div>
      ) : null}

      {estado.porDia ? (
        estado.dias.map((dia) => (
          <DiaDeClases
              key={dia}
              estado={estado}
              dia={dia}
              titulo={nombreDia(dia)}
              aulas={aulas}
              problemas={problemas}
              alCambiar={alCambiar}
            />
          ))
      ) : (
        // Con una sola fila para todos los días, se edita la del primer día y
        // el cambio se aplica a todos (ver cambiarTramo).
        <DiaDeClases
          estado={estado}
          dia={estado.dias[0]}
          titulo={estado.dias.length === 1 ? nombreDia(estado.dias[0]) : `Todos los días: ${listarDias(estado.dias)}`}
          aulas={aulas}
          problemas={problemas}
          alCambiar={alCambiar}
        />
      )}

      <p className="text-sm text-muted-foreground" aria-live="polite">
        {formatearDuracion(horas.claseMin)} de clase por semana
        {horas.descansoMin > 0 ? ` · ${formatearDuracion(horas.descansoMin)} de descanso` : ""} ·{" "}
        {totalClases === 1 ? "una clase" : `${totalClases} clases`} a la semana
      </p>
    </div>
  )
}

interface DiaDeClasesProps {
  estado: EstadoHorario
  // dia es el día que se muestra. Si la duración no es distinta por día, es el
  // primer día activo y la fila representa a todos.
  dia: number
  titulo: string
  aulas: Aula[]
  problemas: Record<string, ProblemasDeClase>
  alCambiar: (nuevo: EstadoHorario) => void
}

function DiaDeClases({ estado, dia, titulo, aulas, problemas, alCambiar }: DiaDeClasesProps) {
  const compartido = !estado.porDia
  const diasRepresentados = compartido ? estado.dias : [dia]
  const tramos = estado.tramos[dia]

  return (
    <section className="flex flex-col gap-3 rounded-xl border p-4">
      <header className="flex flex-wrap items-center justify-between gap-2">
        <h4 className="text-sm font-medium">{titulo}</h4>
        <div className="flex flex-wrap gap-1">
          {!compartido && estado.dias.length > 1 ? (
            <Button
              variant="ghost"
              size="xs"
              onClick={() => alCambiar(aplicarATodos(estado, dia))}
              aria-label={`Aplicar el horario del ${nombreDia(dia).toLowerCase()} a todos los días`}
            >
              Aplicar a todos los días
            </Button>
          ) : null}
          <Button variant="outline" size="xs" onClick={() => alCambiar(agregarClase(estado, dia))}>
            <PlusIcon aria-hidden="true" />
            Agregar clase
          </Button>
        </div>
      </header>

      {tramos.map((tramo, posicion) => (
        <FilaClase
          key={posicion}
          tramo={tramo}
          dia={dia}
          aulas={aulas}
          mostrarAula={estado.aulaPorDia}
          sePuedeQuitar={tramos.length > 1}
          alQuitar={() => alCambiar(quitarClase(estado, dia, posicion))}
          alCambiar={(cambio) => alCambiar(cambiarTramo(estado, dia, posicion, cambio))}
          problemas={compartido ? sinProblemas() : (problemas[claveDeClase(dia, posicion)] ?? sinProblemas())}
        />
      ))}

      {/* Una fila compartida puede tener problemas solo algunos días: se
          muestran separados, cada uno con el nombre de su día. */}
      {compartido
        ? tramos.map((_, posicion) =>
            diasRepresentados
              .filter((d) => tieneProblemas(problemas[claveDeClase(d, posicion)]))
              .map((d) => (
                <MensajesDeClase
                  key={`${d}.${posicion}`}
                  problemas={problemas[claveDeClase(d, posicion)]}
                  prefijo={nombreDia(d)}
                />
              )),
          )
        : null}
    </section>
  )
}
