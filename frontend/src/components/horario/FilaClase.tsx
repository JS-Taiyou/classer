import { XIcon } from "lucide-react"
import { ModalidadBloque, type Aula } from "@/lib/api"
import {
  CLASE_ANTES_DEL_DESCANSO,
  DESCANSO_MAX,
  DESCANSO_MIN,
  DESCANSO_PASO,
  DURACION_PASO,
  descansoEnMaximo,
  describirClase,
  formatearDuracion,
  limiteDuracion,
  nombreDia,
  segmentosDe,
  type Tramo,
} from "@/lib/horario"
import { horaDeInput } from "@/lib/texto"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Select, SelectContent, SelectGroup, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select"
import { Slider } from "@/components/ui/slider"
import { Switch } from "@/components/ui/switch"
import { MensajesDeClase, type ProblemasDeClase } from "@/components/horario/MensajesDeClase"

// ACCESOS_DURACION son los botones rápidos de la duración (§5.1).
const ACCESOS_DURACION = [60, 90, 120, 180, 240, 360]
const SIN_AULA = "__sin_aula__"

// valorDe saca el número de un deslizador, que trabaja con listas.
const valorDe = (valor: number | number[]) => (Array.isArray(valor) ? valor[0] : valor)

// minutosDe interpreta lo escrito en un campo de hora; null si está a medio
// escribir.
function minutosDe(texto: string): number | null {
  const [h, m] = texto.split(":").map(Number)
  if (!Number.isInteger(h) || !Number.isInteger(m)) return null
  return h * 60 + m
}

interface FilaClaseProps {
  tramo: Tramo
  alCambiar: (cambio: Partial<Tramo>) => void
  // aulas son las de la sede del grupo, para elegirla.
  aulas: Aula[]
  // mostrarAula dice si la modalidad y el aula se eligen en esta fila.
  mostrarAula: boolean
  dia: number
  sePuedeQuitar: boolean
  alQuitar: () => void
  problemas: ProblemasDeClase
}

// LineaDeTiempo dibuja la clase: la clase en color y el descanso como una
// franja más clara, con la hora de cada parte debajo.
function LineaDeTiempo({ tramo, dia }: { tramo: Tramo; dia: number }) {
  const total = Math.max(1, tramo.duracion + tramo.descanso)
  const partes = segmentosDe(tramo)
  return (
    <div className="flex flex-col gap-1">
      <div className="flex h-3 w-full overflow-hidden rounded-full bg-muted" aria-hidden="true">
        {partes.map((parte, i) => (
          <div
            key={i}
            className={parte.tipo === "clase" ? "bg-primary" : "bg-amber-400 dark:bg-amber-500"}
            style={{ width: `${((parte.fin - parte.inicio) / total) * 100}%` }}
          />
        ))}
      </div>
      <p className="text-xs text-muted-foreground">
        {nombreDia(dia)} {describirClase(tramo)}
      </p>
    </div>
  )
}

// SelectorAula elige la modalidad y, en aula, el aula (o dejarla por asignar).
export function SelectorAula({
  modalidad,
  aulaId,
  aulas,
  alCambiar,
}: {
  modalidad: ModalidadBloque
  aulaId: string | null
  aulas: Aula[]
  alCambiar: (cambio: Partial<Tramo>) => void
}) {
  const enAula = modalidad !== ModalidadBloque.ModalidadDistancia
  const OPCIONES_AULAS = [{ value: SIN_AULA, label: "Por asignar" }, ...aulas.map((aula) => ({ value: aula.id, label: aula.nombre }))]
  return (
    <div className="grid gap-3 sm:grid-cols-[10rem_1fr]">
      <Select
        items={[
          { value: ModalidadBloque.ModalidadAula, label: "En aula" },
          { value: ModalidadBloque.ModalidadDistancia, label: "A distancia" },
        ]}
        value={enAula ? ModalidadBloque.ModalidadAula : ModalidadBloque.ModalidadDistancia}
        onValueChange={(v) => {
          if (!v) return
          alCambiar(v === ModalidadBloque.ModalidadDistancia ? { modalidad: v, aulaId: null } : { modalidad: v })
        }}
      >
        <SelectTrigger className="w-full" aria-label="Modalidad">
          <SelectValue />
        </SelectTrigger>
        <SelectContent>
          <SelectGroup>
            <SelectItem value={ModalidadBloque.ModalidadAula}>En aula</SelectItem>
            <SelectItem value={ModalidadBloque.ModalidadDistancia}>A distancia</SelectItem>
          </SelectGroup>
        </SelectContent>
      </Select>
      <Select
        items={OPCIONES_AULAS}
        value={aulaId ?? SIN_AULA}
        onValueChange={(v) => {
          if (v) alCambiar({ aulaId: v === SIN_AULA ? null : v })
        }}
        disabled={!enAula}
      >
        <SelectTrigger className="w-full" aria-label="Aula">
          <SelectValue />
        </SelectTrigger>
        <SelectContent>
          <SelectGroup>
            {OPCIONES_AULAS.map((opcion) => (
              <SelectItem key={opcion.value} value={opcion.value}>
                {opcion.label}
              </SelectItem>
            ))}
          </SelectGroup>
        </SelectContent>
      </Select>
    </div>
  )
}

// FilaClase es una clase semanal en el editor: inicio, duración, descanso y
// dónde se imparte, con sus avisos debajo.
export function FilaClase({
  tramo,
  alCambiar,
  aulas,
  mostrarAula,
  dia,
  sePuedeQuitar,
  alQuitar,
  problemas,
}: FilaClaseProps) {
  const duracionMax = limiteDuracion(tramo.inicio, tramo.descanso)
  const posicionMax = descansoEnMaximo(tramo.duracion, tramo.descanso)

  return (
    <div className="flex flex-col gap-3 rounded-lg border p-3">
      <div className="grid gap-4 md:grid-cols-[7rem_1fr_1fr]">
        <div className="flex flex-col gap-1.5">
          <label htmlFor={`inicio-${dia}`} className="text-xs font-medium text-muted-foreground">
            Inicio
          </label>
          <Input
            id={`inicio-${dia}`}
            type="time"
            step={DURACION_PASO * 60}
            value={horaDeInput(tramo.inicio)}
            onChange={(e) => {
              const minutos = minutosDe(e.target.value)
              if (minutos !== null) alCambiar({ inicio: minutos })
            }}
            className="w-full tabular-nums"
          />
        </div>

        <fieldset className="flex min-w-0 flex-col gap-1.5">
          <legend className="mb-1.5 flex items-baseline justify-between gap-2 text-xs font-medium text-muted-foreground">
            <span>Duración</span>
            <span className="text-sm tabular-nums text-foreground">{formatearDuracion(tramo.duracion)}</span>
          </legend>
          <Slider
            aria-label="Duración de la clase"
            value={[Math.min(tramo.duracion, duracionMax)]}
            min={30}
            max={duracionMax}
            step={DURACION_PASO}
            onValueChange={(v) => alCambiar({ duracion: valorDe(v) })}
          />
          <div className="mt-1 flex flex-wrap gap-1">
            {ACCESOS_DURACION.filter((minutos) => minutos <= duracionMax).map((minutos) => (
              <Button
                key={minutos}
                type="button"
                variant={tramo.duracion === minutos ? "secondary" : "outline"}
                size="xs"
                aria-pressed={tramo.duracion === minutos}
                onClick={() => alCambiar({ duracion: minutos })}
              >
                {formatearDuracion(minutos)}
              </Button>
            ))}
          </div>
        </fieldset>

        <fieldset className="flex min-w-0 flex-col gap-1.5">
          <legend className="mb-1.5 text-xs font-medium text-muted-foreground">Descanso</legend>
          <div className="flex items-center gap-2">
            <Switch
              aria-label="Con descanso"
              checked={tramo.descanso > 0}
              onCheckedChange={(c) => alCambiar({ descanso: c === true ? 30 : 0 })}
            />
            <span className="text-sm tabular-nums">
              {tramo.descanso > 0 ? formatearDuracion(tramo.descanso) : "Sin descanso"}
            </span>
          </div>
          {tramo.descanso > 0 ? (
            <>
              <Slider
                aria-label="Duración del descanso"
                value={[tramo.descanso]}
                min={DESCANSO_MIN}
                max={DESCANSO_MAX}
                step={DESCANSO_PASO}
                onValueChange={(v) => alCambiar({ descanso: valorDe(v) })}
              />
              <div className="mt-1 flex flex-col gap-1.5">
                <span className="text-xs text-muted-foreground">
                  Tras <span className="tabular-nums">{formatearDuracion(tramo.descansoEn)}</span> de clase
                </span>
                <Slider
                  aria-label="Minutos de clase antes del descanso"
                  value={[tramo.descansoEn]}
                  min={CLASE_ANTES_DEL_DESCANSO}
                  max={posicionMax}
                  step={DESCANSO_PASO}
                  onValueChange={(v) => alCambiar({ descansoEn: valorDe(v) })}
                />
              </div>
            </>
          ) : null}
        </fieldset>
      </div>

      <LineaDeTiempo tramo={tramo} dia={dia} />

      {mostrarAula ? (
        <div className="flex flex-col gap-1.5">
          <span className="text-xs font-medium text-muted-foreground">Modalidad y aula</span>
          <SelectorAula modalidad={tramo.modalidad} aulaId={tramo.aulaId} aulas={aulas} alCambiar={alCambiar} />
        </div>
      ) : null}

      {sePuedeQuitar ? (
        <div className="flex justify-end">
          <Button variant="ghost" size="xs" className="text-destructive hover:text-destructive" onClick={alQuitar}>
            <XIcon aria-hidden="true" />
            Quitar esta clase
          </Button>
        </div>
      ) : null}

      <MensajesDeClase problemas={problemas} />
    </div>
  )
}
