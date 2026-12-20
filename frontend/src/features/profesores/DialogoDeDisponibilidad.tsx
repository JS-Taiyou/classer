import { useState } from "react"
import { Loader2Icon, PlusIcon, XIcon } from "lucide-react"
import {
  aErrorApi,
  ErrorApi,
  ProfesoresService,
  type DisponibilidadEntrada,
  type ErrorDeCampo,
  type FranjaEntrada,
  type Sede,
} from "@/lib/api"
import {
  aEntrada,
  desdeFranjas,
  erroresPorFila,
  filaCompleta,
  filaInicial,
  revisarFilas,
  type ErroresDeFila,
  type FilaDeDisponibilidad,
} from "@/lib/disponibilidad"
import { DIAS, nombreDia, nombreDiaCorto } from "@/lib/horario"
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert"
import { Button } from "@/components/ui/button"
import {
  Dialog,
  DialogClose,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
import { Field, FieldDescription, FieldError, FieldGroup, FieldLabel } from "@/components/ui/field"
import { Input } from "@/components/ui/input"
import { Select, SelectContent, SelectGroup, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select"
import { ToggleGroup, ToggleGroupItem } from "@/components/ui/toggle-group"
import { toast } from "@/components/ui/toast"

interface DialogoDeDisponibilidadProps {
  profesorId: string
  // profesorNombre nombra a quien se le captura la disponibilidad.
  profesorNombre: string
  // franjas es lo que ya tiene capturado; vacío si no tiene.
  franjas: FranjaEntrada[]
  sedes: Sede[]
  alCerrar: () => void
  alGuardar: (guardada: DisponibilidadEntrada) => void
}

// DialogoDeDisponibilidad captura en qué sedes, días y horarios puede dar clase
// un profesor. Cada fila es una franja: una sede, unos días y un tramo de
// horas. Las franjas pueden pisarse, en la misma sede o en otras: es válido.
// Al guardar se reemplaza toda la disponibilidad; sin filas, el profesor queda
// sin restricciones.
export function DialogoDeDisponibilidad({ profesorId, profesorNombre, franjas, sedes, alCerrar, alGuardar }: DialogoDeDisponibilidadProps) {
  const [filas, setFilas] = useState<FilaDeDisponibilidad[]>(() => desdeFranjas(franjas))
  const [errores, setErrores] = useState<ErroresDeFila[]>([])  // gruposFuera son los grupos que impedirían guardar, tal como los explicó el backend.
  const [gruposFuera, setGruposFuera] = useState<string[] | null>(null)
  const [fallo, setFallo] = useState<ErrorApi | null>(null)
  const [guardando, setGuardando] = useState(false)

  const opcionesSedes = sedes.map((s) => ({ value: s.id, label: s.nombre }))

  // cambiar deja la fila con lo capturado y le quita el error de ese campo.
  const cambiar = (i: number, cambio: Partial<FilaDeDisponibilidad>) => {
    setFilas((prev) => prev.map((fila, j) => (j === i ? { ...fila, ...cambio } : fila)))
    setErrores((prev) => {
      if (!prev[i]) return prev
      const copia = prev.map((e) => ({ ...e }))
      if ("sedeId" in cambio) delete copia[i].sedeId
      if ("dias" in cambio) delete copia[i].dias
      if ("inicio" in cambio || "fin" in cambio) delete copia[i].horario
      return copia
    })
  }

  const guardar = async () => {
    // Lo que ya se sabe aquí no hace falta preguntarlo a la base de datos.
    const locales = revisarFilas(filas)
    if (locales.some((e) => !filaCompleta(e))) {
      setErrores(locales)
      return
    }
    setGuardando(true)
    setFallo(null)
    setGruposFuera(null)
    try {
      const guardada = await ProfesoresService.GuardarDisponibilidad(profesorId, aEntrada(filas))
      toast.success(filas.length === 0 ? "Disponibilidad borrada: puede en cualquier sede y a cualquier hora" : "Disponibilidad guardada")
      alGuardar(guardada)
    } catch (e) {
      const err = aErrorApi(e)
      if (err.tipo === "validacion") setErrores(erroresPorFila(err.errores, filas.length))
      else if (err.tipo === "conflicto") setGruposFuera(err.errores.map((error: ErrorDeCampo) => error.mensaje))
      else setFallo(err)
    } finally {
      setGuardando(false)
    }
  }

  return (
    <Dialog
      open
      onOpenChange={(abierto) => {
        if (!abierto) alCerrar()
      }}
    >
      {/* Con varios horarios el diálogo pasa del alto de la ventana: se
          desplaza por dentro, con el título y los botones al alcance. */}
      <DialogContent className="max-h-[calc(100svh-2rem)] overflow-y-auto sm:max-w-xl">
        <DialogHeader>
          <DialogTitle>Disponibilidad de {profesorNombre}</DialogTitle>
          <DialogDescription>
            Las sedes, los días y las horas en que puede dar clase. Puede repetir una misma hora en varias sedes. Si no se captura nada, puede en
            cualquier sede y a cualquier hora.
          </DialogDescription>
        </DialogHeader>

        <FieldGroup>
          <Field>
            <FieldLabel>Horarios</FieldLabel>
            <div className="flex flex-col gap-3">
              {filas.length === 0 ? <p className="text-sm text-muted-foreground">Sin horarios capturados.</p> : null}
              {filas.map((fila, i) => (
                <FilaDeHorario
                  key={i}
                  fila={fila}
                  numero={i + 1}
                  opcionesSedes={opcionesSedes}
                  errores={errores[i] ?? {}}
                  alQuitar={() => {
                    setFilas(filas.filter((_, j) => j !== i))
                    setErrores([])
                  }}
                  alCambiar={(cambio) => cambiar(i, cambio)}
                />
              ))}
            </div>
            <Button
              variant="outline"
              size="sm"
              className="self-start"
              onClick={() => {
                // La sede de la última fila es la más probable para la siguiente.
                setFilas([...filas, filaInicial(filas[filas.length - 1]?.sedeId)])
                setErrores([])
              }}
            >
              <PlusIcon aria-hidden="true" />
              Agregar horario
            </Button>
            {errores.some((e) => e && !filaCompleta(e)) ? (
              <FieldDescription>Completa los horarios marcados para poder guardar.</FieldDescription>
            ) : null}
          </Field>
        </FieldGroup>

        {gruposFuera ? (
          <Alert variant="destructive">
            <AlertTitle>No se guardó</AlertTitle>
            <AlertDescription>
              <p>Con esta disponibilidad, los siguientes grupos quedarían con clases donde el profesor no puede dar clase. Corrige sus horarios o
              amplia la disponibilidad.</p>
              <ul className="flex flex-col gap-1">
                {gruposFuera.map((grupo, i) => (
                  <li key={i}>{grupo}</li>
                ))}
              </ul>
            </AlertDescription>
          </Alert>
        ) : null}

        {fallo ? (
          <Alert variant="destructive">
            <AlertTitle>No se pudo guardar</AlertTitle>
            <AlertDescription>{fallo.message}</AlertDescription>
          </Alert>
        ) : null}

        <DialogFooter>
          <DialogClose render={<Button variant="outline" />} disabled={guardando}>
            Cancelar
          </DialogClose>
          <Button onClick={() => void guardar()} disabled={guardando}>
            {guardando ? <Loader2Icon className="animate-spin" aria-hidden="true" /> : null}
            Guardar
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}

interface FilaDeHorarioProps {
  fila: FilaDeDisponibilidad
  // numero nombra la fila en los rótulos, para distinguirlas al leer en voz alta.
  numero: number
  opcionesSedes: Array<{ value: string; label: string }>
  errores: ErroresDeFila
  alQuitar: () => void
  alCambiar: (cambio: Partial<FilaDeDisponibilidad>) => void
}

// FilaDeHorario es una franja capturada: la sede, los días y el tramo de horas.
function FilaDeHorario({ fila, numero, opcionesSedes, errores, alQuitar, alCambiar }: FilaDeHorarioProps) {
  return (
    <div className="flex flex-col gap-3 rounded-lg border p-3">
      <div className="grid grid-cols-[1fr_auto] items-start gap-2">
        <Field data-invalid={Boolean(errores.sedeId)}>
          <FieldLabel htmlFor={`disp-sede-${numero}`}>Sede</FieldLabel>
          <Select
            items={opcionesSedes}
            value={fila.sedeId}
            onValueChange={(v) => {
              if (v) alCambiar({ sedeId: v })
            }}
          >
            <SelectTrigger id={`disp-sede-${numero}`} className="w-full">
              <SelectValue placeholder="Elige la sede" />
            </SelectTrigger>
            <SelectContent>
              <SelectGroup>
                {opcionesSedes.map((opcion) => (
                  <SelectItem key={opcion.value} value={opcion.value}>
                    {opcion.label}
                  </SelectItem>
                ))}
              </SelectGroup>
            </SelectContent>
          </Select>
          {errores.sedeId ? <FieldError>{errores.sedeId}</FieldError> : null}
        </Field>
        <Button variant="ghost" size="icon-sm" aria-label={`Quitar el horario ${numero}`} className="mt-6" onClick={alQuitar}>
          <XIcon aria-hidden="true" />
        </Button>
      </div>

      <Field data-invalid={Boolean(errores.dias)}>
        <FieldLabel>Días</FieldLabel>
        <ToggleGroup
          variant="default"
          size="sm"
          multiple
          aria-label={`Días del horario ${numero}`}
          value={fila.dias.map(String)}
          onValueChange={(v) => alCambiar({ dias: v.map(Number).filter((dia) => DIAS.includes(dia as (typeof DIAS)[number])) })}
        >
          {DIAS.map((dia) => (
            <ToggleGroupItem key={dia} value={String(dia)} aria-label={nombreDia(dia)}>
              {nombreDiaCorto(dia)}
            </ToggleGroupItem>
          ))}
        </ToggleGroup>
        {errores.dias ? <FieldError>{errores.dias}</FieldError> : null}
      </Field>

      <div className="grid grid-cols-2 gap-3">
        <Field>
          <FieldLabel htmlFor={`disp-inicio-${numero}`}>Inicio</FieldLabel>
          <Input
            id={`disp-inicio-${numero}`}
            type="time"
            value={fila.inicio}
            onChange={(e) => alCambiar({ inicio: e.target.value })}
            className="w-full tabular-nums"
          />
        </Field>
        <Field data-invalid={Boolean(errores.horario)}>
          <FieldLabel htmlFor={`disp-fin-${numero}`}>Fin</FieldLabel>
          <Input
            id={`disp-fin-${numero}`}
            type="time"
            value={fila.fin}
            onChange={(e) => alCambiar({ fin: e.target.value })}
            className="w-full tabular-nums"
          />
          {errores.horario ? <FieldError>{errores.horario}</FieldError> : null}
        </Field>
      </div>
    </div>
  )
}
