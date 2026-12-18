import { useEffect, useState } from "react"
import { Loader2Icon, TriangleAlertIcon } from "lucide-react"
import {
  aErrorApi,
  CiclosService,
  DURACIONES_CICLO,
  DuracionCiclo,
  ErrorApi,
  type Ciclo,
  type CicloEntrada,
  type Colision,
} from "@/lib/api"
import { clasesDe, contarColisiones, cuandoDe, describirClase, porProfesor } from "@/lib/colisiones"
import { avisarCambioDeHorario } from "@/lib/eventos"
import { fechaDeHoy } from "@/lib/texto"
import { toast } from "@/components/ui/toast"
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert"
import { Button } from "@/components/ui/button"
import { Checkbox } from "@/components/ui/checkbox"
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
//
// Cambiar las fechas puede dejar clases del mismo profesor pisándose. El
// backend lo impide; aquí se le pide al usuario que corrija el horario o que
// declare que lo resolverá después, y con eso sí se guarda.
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
  // colisiones son las clases que se pisarían con las fechas capturadas, si el
  // backend bloqueó el guardado por eso. aceptarColisiones es la declaración
  // del usuario de que lo resolverá después.
  const [colisiones, setColisiones] = useState<Colision[] | null>(null)
  const [aceptarColisiones, setAceptarColisiones] = useState(false)

  const fin = finFijado ?? finSugerido

  // El aviso de colisiones es de unas fechas: en cuanto cambian, se va.
  const descartarColisiones = () => {
    setColisiones(null)
    setAceptarColisiones(false)
  }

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
      const entrada: CicloEntrada = { nombre, duracion, fechaInicio: inicio, fechaFin: fin, aceptarColisiones }
      const guardado = editando ? await CiclosService.Actualizar(ciclo.id, entrada) : await CiclosService.Crear(entrada)
      if (colisiones) {
        toast.warning(`Ciclo guardado con ${contarColisiones(colisiones.length)} sin resolver.`)
      } else {
        toast.success(editando ? "Ciclo actualizado" : "Ciclo creado")
      }
      avisarCambioDeHorario()
      alGuardar(guardado)
    } catch (e) {
      const err = aErrorApi(e)
      setErrores(err.erroresPorCampo)
      if (err.tipo === "colisiones") {
        setColisiones(err.colisiones ?? [])
        setError(null)
      } else {
        setError(err.tipo === "validacion" ? null : err)
        setColisiones(null)
      }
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
      {/* El aviso de colisiones puede ser largo: el diálogo no rebasa la ventana. */}
      <DialogContent className="max-h-[calc(100svh-2rem)] overflow-y-auto sm:max-w-lg">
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
                descartarColisiones()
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
                  descartarColisiones()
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
                    descartarColisiones()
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

        {colisiones ? (
          <Alert variant="destructive">
            <TriangleAlertIcon />
            <AlertTitle>Con estas fechas hay clases del mismo profesor que se pisan</AlertTitle>
            <AlertDescription>
              {/* Con muchos choques la lista se desplaza sola, para que el aviso
                  no saque de la vista el cuadro y los botones. */}
              <ul className="flex max-h-60 flex-col gap-2 overflow-y-auto pr-1">
                {porProfesor(colisiones).map(({ profesorId, nombre: delProfesor, colisiones: suyas }) => (
                  <li key={profesorId}>
                    <span className="font-medium">{delProfesor}</span>
                    <ul className="flex flex-col gap-0.5">
                      {suyas.map((colision, i) => (
                        <li key={i}>
                          {cuandoDe(colision)}: {clasesDe(colision).map(describirClase).join(" · ")}
                        </li>
                      ))}
                    </ul>
                  </li>
                ))}
              </ul>
              <label className="mt-3 flex cursor-pointer items-start gap-2 font-normal text-foreground">
                <Checkbox
                  checked={aceptarColisiones}
                  onCheckedChange={(marcado) => setAceptarColisiones(marcado === true)}
                  className="mt-0.5"
                />
                <span>Sé que esto ocasiona problemas pero lo solucionaré más tarde</span>
              </label>
            </AlertDescription>
          </Alert>
        ) : null}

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
          <Button onClick={() => void guardar()} disabled={guardando || (colisiones !== null && !aceptarColisiones)}>
            {guardando ? <Loader2Icon className="animate-spin" aria-hidden="true" /> : null}
            {colisiones && aceptarColisiones
              ? "Guardar y resolver después"
              : editando
                ? "Guardar cambios"
                : "Crear ciclo"}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
