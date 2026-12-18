import { useState } from "react"
import { Loader2Icon } from "lucide-react"
import { aErrorApi, AulasService, ErrorApi, type Aula, type AulaEntrada } from "@/lib/api"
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
import { Field, FieldError, FieldGroup, FieldLabel } from "@/components/ui/field"
import { Input } from "@/components/ui/input"
import { Textarea } from "@/components/ui/textarea"

interface AulaFormDialogProps {
  sedeId: string
  // aula es null cuando se crea un aula nueva.
  aula: Aula | null
  alCerrar: () => void
  alGuardar: (aula: Aula) => void
}

// AulaFormDialog crea o edita un aula dentro de una sede.
export function AulaFormDialog({ sedeId, aula, alCerrar, alGuardar }: AulaFormDialogProps) {
  const editando = aula !== null
  const [nombre, setNombre] = useState(aula?.nombre ?? "")
  const [capacidad, setCapacidad] = useState(aula?.capacidad != null ? String(aula.capacidad) : "")
  const [notas, setNotas] = useState(aula?.notas ?? "")
  const [errores, setErrores] = useState<Record<string, string>>({})
  const [error, setError] = useState<ErrorApi | null>(null)
  const [guardando, setGuardando] = useState(false)

  const guardar = async () => {
    setError(null)
    // Lo que ya se sabe aquí no hace falta preguntarlo a la base de datos.
    const locales: Record<string, string> = {}
    if (nombre.trim() === "") locales.nombre = "Este campo es obligatorio."
    const capacidadTexto = capacidad.trim()
    let capacidadValor: number | null = null
    if (capacidadTexto !== "") {
      capacidadValor = Number(capacidadTexto)
      if (!Number.isInteger(capacidadValor) || capacidadValor <= 0) {
        locales.capacidad = "Debe ser un número entero mayor que cero, o dejarse vacío."
      }
    }
    if (Object.keys(locales).length > 0) {
      setErrores(locales)
      return
    }

    setGuardando(true)
    try {
      const entrada: AulaEntrada = { sedeId, nombre, capacidad: capacidadValor, notas }
      const guardada = editando ? await AulasService.Actualizar(aula.id, entrada) : await AulasService.Crear(entrada)
      toast.success(editando ? "Aula actualizada" : "Aula creada")
      alGuardar(guardada)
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
      <DialogContent className="sm:max-w-md">
        <DialogHeader>
          <DialogTitle>{editando ? "Editar aula" : "Nueva aula"}</DialogTitle>
          <DialogDescription>El nombre del aula debe ser único dentro de la sede.</DialogDescription>
        </DialogHeader>

        <FieldGroup>
          <Field data-invalid={Boolean(errores.nombre)}>
            <FieldLabel htmlFor="aula-nombre">Nombre</FieldLabel>
            <Input
              id="aula-nombre"
              value={nombre}
              onChange={(e) => {
                setNombre(e.target.value)
                setErrores((prev) => ({ ...prev, nombre: "" }))
              }}
              placeholder="p. ej. 101 o Laboratorio"
              autoFocus
            />
            {errores.nombre ? <FieldError>{errores.nombre}</FieldError> : null}
          </Field>

          <Field data-invalid={Boolean(errores.capacidad)}>
            <FieldLabel htmlFor="aula-capacidad">Capacidad</FieldLabel>
            <Input
              id="aula-capacidad"
              type="number"
              min={1}
              step={1}
              value={capacidad}
              onChange={(e) => {
                setCapacidad(e.target.value)
                setErrores((prev) => ({ ...prev, capacidad: "" }))
              }}
              placeholder="Opcional"
            />
            {errores.capacidad ? <FieldError>{errores.capacidad}</FieldError> : null}
          </Field>

          <Field data-invalid={Boolean(errores.notas)}>
            <FieldLabel htmlFor="aula-notas">Notas</FieldLabel>
            <Textarea
              id="aula-notas"
              value={notas}
              onChange={(e) => setNotas(e.target.value)}
              placeholder="Opcional"
              rows={3}
            />
            {errores.notas ? <FieldError>{errores.notas}</FieldError> : null}
          </Field>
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
            {editando ? "Guardar cambios" : "Crear aula"}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
