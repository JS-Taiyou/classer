import { useState } from "react"
import { Loader2Icon } from "lucide-react"
import { aErrorApi, ErrorApi, SedesService, type Sede, type SedeEntrada } from "@/lib/api"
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

interface SedeFormDialogProps {
  // sede es null cuando se crea una sede nueva.
  sede: Sede | null
  alCerrar: () => void
  alGuardar: (sede: Sede) => void
}

interface Valores {
  nombre: string
  direccion: string
}

// SedeFormDialog crea o edita una sede. Los errores de campo que devuelve el
// backend se pintan junto a su input.
export function SedeFormDialog({ sede, alCerrar, alGuardar }: SedeFormDialogProps) {
  const editando = sede !== null
  const [valores, setValores] = useState<Valores>({
    nombre: sede?.nombre ?? "",
    direccion: sede?.direccion ?? "",
  })
  const [errores, setErrores] = useState<Record<string, string>>({})
  const [error, setError] = useState<ErrorApi | null>(null)
  const [guardando, setGuardando] = useState(false)

  const fijar = (campo: keyof Valores, valor: string) => {
    setValores((v) => ({ ...v, [campo]: valor }))
    // Al corregir un campo se quita su mensaje, para no insistir con un error viejo.
    setErrores((e) => {
      if (!(campo in e)) return e
      const resto = { ...e }
      delete resto[campo]
      return resto
    })
  }

  const guardar = async () => {
    setError(null)
    // Lo que ya se sabe aquí no hace falta preguntarlo a la base de datos.
    if (valores.nombre.trim() === "") {
      setErrores({ nombre: "Este campo es obligatorio." })
      return
    }
    setGuardando(true)
    try {
      const entrada: SedeEntrada = {
        nombre: valores.nombre,
        direccion: valores.direccion,
      }
      const guardada = editando ? await SedesService.Actualizar(sede.id, entrada) : await SedesService.Crear(entrada)
      toast.success(editando ? "Sede actualizada" : "Sede creada")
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
          <DialogTitle>{editando ? "Editar sede" : "Nueva sede"}</DialogTitle>
          <DialogDescription>
            {editando ? "Modifica los datos de la sede." : "Las sedes agrupan aulas y grupos."}
          </DialogDescription>
        </DialogHeader>

        <FieldGroup>
          <Field data-invalid={Boolean(errores.nombre)}>
            <FieldLabel htmlFor="sede-nombre">Nombre</FieldLabel>
            <Input
              id="sede-nombre"
              value={valores.nombre}
              onChange={(e) => fijar("nombre", e.target.value)}
              placeholder="p. ej. Sede Norte"
              autoFocus
            />
            {errores.nombre ? <FieldError>{errores.nombre}</FieldError> : null}
          </Field>

          <Field data-invalid={Boolean(errores.direccion)}>
            <FieldLabel htmlFor="sede-direccion">Dirección</FieldLabel>
            <Input
              id="sede-direccion"
              value={valores.direccion}
              onChange={(e) => fijar("direccion", e.target.value)}
              placeholder="Calle, número, colonia"
            />
            {errores.direccion ? <FieldError>{errores.direccion}</FieldError> : null}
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
            {editando ? "Guardar cambios" : "Crear sede"}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
