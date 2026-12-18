import { useEffect, useState } from "react"
import { Loader2Icon } from "lucide-react"
import {
  aErrorApi,
  CiclosService,
  DURACIONES_CICLO,
  DuracionCiclo,
  ErrorApi,
  type Ciclo,
  type CicloEntrada,
} from "@/lib/api"
import { fechaDeHoy } from "@/lib/texto"
import { toast } from "@/components/ui/toast"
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

const OPCIONES_DURACION = DURACIONES_CICLO.map((d) => ({ label: d.etiqueta, value: d.valor }))

interface CicloFormDialogProps {
  // ciclo es null cuando se crea un ciclo nuevo.
  ciclo: Ciclo | null
  // duracionPorDefecto es el ajuste global que se propone al crear un ciclo.
  duracionPorDefecto: DuracionCiclo
  alCerrar: () => void
  alGuardar: (ciclo: Ciclo) => void
}

// CicloFormDialog crea o edita un ciclo. La fecha de fin se propone a partir
// del inicio y la duración (ver scheduling.FechaFinSugerida) y se puede
// corregir a mano.
export function CicloFormDialog({ ciclo, duracionPorDefecto, alCerrar, alGuardar }: CicloFormDialogProps) {
  const editando = ciclo !== null
  const [nombre, setNombre] = useState(ciclo?.nombre ?? "")
  const [duracion, setDuracion] = useState<DuracionCiclo>((ciclo?.duracion as DuracionCiclo) || duracionPorDefecto)
  const [inicio, setInicio] = useState(ciclo ? String(ciclo.fechaInicio) : fechaDeHoy())
  // finSugerido es lo que propone el backend para el inicio y la duración
  // actuales; finFijado es lo que escribió el usuario, o null si acepta la
  // propuesta. Al editar, la fecha guardada cuenta como fijada: solo se
  // vuelve a proponer cuando cambian el inicio o la duración.
  const [finSugerido, setFinSugerido] = useState("")
  const [finFijado, setFinFijado] = useState<string | null>(ciclo ? String(ciclo.fechaFin) : null)
  const [consultandoFin, setConsultandoFin] = useState(false)
  const [errores, setErrores] = useState<Record<string, string>>({})
  const [error, setError] = useState<ErrorApi | null>(null)
  const [guardando, setGuardando] = useState(false)

  const fin = finFijado ?? finSugerido

  // Cada cambio de inicio o duración pide al backend la fecha de fin propuesta.
  useEffect(() => {
    if (inicio === "") {
      setFinSugerido("")
      return
    }
    let vigente = true
    setConsultandoFin(true)
    CiclosService.FechaFinSugerida(inicio, duracion)
      .then((propuesta) => {
        if (vigente) setFinSugerido(propuesta)
      })
      .catch(() => {
        // Sin fecha de inicio válida no hay propuesta: el usuario la escribe.
        if (vigente) setFinSugerido("")
      })
      .finally(() => {
        if (vigente) setConsultandoFin(false)
      })
    return () => {
      vigente = false
    }
  }, [inicio, duracion])

  // quitarError borra el mensaje de un campo al corregirlo, para no insistir
  // con un error viejo.
  const quitarError = (campo: string) =>
    setErrores((prev) => {
      if (!(campo in prev)) return prev
      const resto = { ...prev }
      delete resto[campo]
      return resto
    })

  const guardar = async () => {
    setError(null)
    // Lo que ya se sabe aquí no hace falta preguntarlo a la base de datos.
    const locales: Record<string, string> = {}
    if (nombre.trim() === "") locales.nombre = "Este campo es obligatorio."
    if (inicio === "") locales.fechaInicio = "Indica la fecha de inicio."
    if (fin === "") locales.fechaFin = "Indica la fecha de fin."
    if (Object.keys(locales).length > 0) {
      setErrores(locales)
      return
    }

    setGuardando(true)
    try {
      const entrada: CicloEntrada = { nombre, duracion, fechaInicio: inicio, fechaFin: fin }
      const guardado = editando ? await CiclosService.Actualizar(ciclo.id, entrada) : await CiclosService.Crear(entrada)
      toast.success(editando ? "Ciclo actualizado" : "Ciclo creado")
      alGuardar(guardado)
    } catch (e) {
      const err = aErrorApi(e)
      setErrores(err.erroresPorCampo)
      setError(err.tipo === "validacion" ? null : err)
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
      <DialogContent className="sm:max-w-lg">
        <DialogHeader>
          <DialogTitle>{editando ? "Editar ciclo" : "Nuevo ciclo"}</DialogTitle>
          <DialogDescription>
            Los ciclos son globales: valen para todas las sedes. El nombre del ciclo es único.
          </DialogDescription>
        </DialogHeader>

        <FieldGroup>
          <Field data-invalid={Boolean(errores.nombre)}>
            <FieldLabel htmlFor="ciclo-nombre">Nombre</FieldLabel>
            <Input
              id="ciclo-nombre"
              value={nombre}
              onChange={(e) => {
                setNombre(e.target.value)
                quitarError("nombre")
              }}
              placeholder="p. ej. Enero 2027"
              autoFocus
              maxLength={120}
            />
            {errores.nombre ? <FieldError>{errores.nombre}</FieldError> : null}
          </Field>

          <Field data-invalid={Boolean(errores.duracion)}>
            <FieldLabel htmlFor="ciclo-duracion">Duración</FieldLabel>
            <Select
              items={OPCIONES_DURACION}
              value={duracion}
              onValueChange={(v) => {
                if (!v) return
                setDuracion(v as DuracionCiclo)
                setFinFijado(null)
                quitarError("duracion")
              }}
            >
              <SelectTrigger id="ciclo-duracion" className="w-full">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                <SelectGroup>
                  {OPCIONES_DURACION.map((opcion) => (
                    <SelectItem key={opcion.value} value={opcion.value}>
                      {opcion.label}
                    </SelectItem>
                  ))}
                </SelectGroup>
              </SelectContent>
            </Select>
            <FieldDescription>
              {editando
                ? "Determina cuántos meses dura y propone la fecha de fin."
                : "Por defecto es la del ajuste global de Configuración. Determina cuántos meses dura y propone la fecha de fin."}
            </FieldDescription>
            {errores.duracion ? <FieldError>{errores.duracion}</FieldError> : null}
          </Field>

          <div className="grid gap-4 sm:grid-cols-2">
            <Field data-invalid={Boolean(errores.fechaInicio)}>
              <FieldLabel htmlFor="ciclo-inicio">Inicio</FieldLabel>
              <Input
                id="ciclo-inicio"
                type="date"
                value={inicio}
                onChange={(e) => {
                  setInicio(e.target.value)
                  setFinFijado(null)
                  quitarError("fechaInicio")
                }}
              />
              {errores.fechaInicio ? <FieldError>{errores.fechaInicio}</FieldError> : null}
            </Field>

            <Field data-invalid={Boolean(errores.fechaFin)}>
              <FieldLabel htmlFor="ciclo-fin">Fin</FieldLabel>
              <div className="relative">
                <Input
                  id="ciclo-fin"
                  type="date"
                  value={fin}
                  onChange={(e) => {
                    // Al borrarla se vuelve a la fecha propuesta.
                    setFinFijado(e.target.value || null)
                    quitarError("fechaFin")
                  }}
                  className={consultandoFin ? "opacity-60" : undefined}
                />
                {consultandoFin ? (
                  <Loader2Icon
                    className="pointer-events-none absolute top-1/2 right-2 size-4 -translate-y-1/2 animate-spin text-muted-foreground"
                    aria-label="Calculando la fecha propuesta"
                  />
                ) : null}
              </div>
              {errores.fechaFin ? (
                <FieldError>{errores.fechaFin}</FieldError>
              ) : (
                <FieldDescription>
                  {finFijado !== null
                    ? "Cambiada a mano."
                    : inicio === ""
                      ? "Indica el inicio para proponerla."
                      : "Propuesta: el mismo día, N meses después del inicio, menos un día. Puedes cambiarla."}
                </FieldDescription>
              )}
            </Field>
          </div>
        </FieldGroup>

        {error ? (
          <Alert variant="destructive">
            <AlertTitle>No se pudo guardar</AlertTitle>
            <AlertDescription>{error.message}</AlertDescription>
          </Alert>
        ) : null}

        <DialogFooter>
          <DialogClose render={<Button variant="outline" />} disabled={guardando}>
            Cancelar
          </DialogClose>
          <Button onClick={() => void guardar()} disabled={guardando}>
            {guardando ? <Loader2Icon className="animate-spin" aria-hidden="true" /> : null}
            {editando ? "Guardar cambios" : "Crear ciclo"}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
