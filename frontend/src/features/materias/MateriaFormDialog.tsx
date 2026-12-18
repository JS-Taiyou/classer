import { useState } from "react"
import { Loader2Icon, XIcon } from "lucide-react"
import { aErrorApi, ErrorApi, MateriasService, type Materia, type MateriaEntrada } from "@/lib/api"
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
import { Textarea } from "@/components/ui/textarea"

// COLOR_VACIO es el que muestra el selector mientras la materia no tiene color.
const COLOR_VACIO = "#9ca3af"

// colorValido acepta un color hexadecimal de seis dígitos, o ninguno.
// Debe coincidir con domain.patronColor en Go.
export function colorValido(color: string): boolean {
  return color === "" || /^#[0-9a-fA-F]{6}$/.test(color)
}

interface MateriaFormDialogProps {
  // materia es null cuando se crea una materia nueva.
  materia: Materia | null
  alCerrar: () => void
  alGuardar: (materia: Materia) => void
}

// MateriaFormDialog crea o edita una materia. El nombre es obligatorio y único;
// el código, la descripción y el color son opcionales.
export function MateriaFormDialog({ materia, alCerrar, alGuardar }: MateriaFormDialogProps) {
  const editando = materia !== null
  const [nombre, setNombre] = useState(materia?.nombre ?? "")
  const [codigo, setCodigo] = useState(materia?.codigo ?? "")
  const [descripcion, setDescripcion] = useState(materia?.descripcion ?? "")
  const [color, setColor] = useState(materia?.color ?? "")
  const [errores, setErrores] = useState<Record<string, string>>({})
  const [error, setError] = useState<ErrorApi | null>(null)
  const [guardando, setGuardando] = useState(false)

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
    if (!colorValido(color.trim())) {
      locales.color = "Usa un color hexadecimal de seis dígitos, como #2563EB, o déjalo vacío."
    }
    if (Object.keys(locales).length > 0) {
      setErrores(locales)
      return
    }

    setGuardando(true)
    try {
      const entrada: MateriaEntrada = {
        nombre,
        codigo: codigo.trim() === "" ? null : codigo,
        descripcion,
        color,
      }
      const guardada = editando
        ? await MateriasService.Actualizar(materia.id, entrada)
        : await MateriasService.Crear(entrada)
      toast.success(editando ? "Materia actualizada" : "Materia creada")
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
      <DialogContent className="sm:max-w-lg">
        <DialogHeader>
          <DialogTitle>{editando ? "Editar materia" : "Nueva materia"}</DialogTitle>
          <DialogDescription>
            El nombre de la materia es único. El código también, si lo tiene.
          </DialogDescription>
        </DialogHeader>

        <FieldGroup>
          <div className="grid gap-4 sm:grid-cols-[1fr_10rem]">
            <Field data-invalid={Boolean(errores.nombre)}>
              <FieldLabel htmlFor="materia-nombre">Nombre</FieldLabel>
              <Input
                id="materia-nombre"
                value={nombre}
                onChange={(e) => {
                  setNombre(e.target.value)
                  quitarError("nombre")
                }}
                placeholder="p. ej. Matemáticas I"
                autoFocus
              />
              {errores.nombre ? <FieldError>{errores.nombre}</FieldError> : null}
            </Field>

            <Field data-invalid={Boolean(errores.codigo)}>
              <FieldLabel htmlFor="materia-codigo">Código</FieldLabel>
              <Input
                id="materia-codigo"
                value={codigo}
                onChange={(e) => {
                  setCodigo(e.target.value)
                  quitarError("codigo")
                }}
                placeholder="Opcional"
                autoComplete="off"
                spellCheck={false}
                maxLength={40}
              />
              {errores.codigo ? <FieldError>{errores.codigo}</FieldError> : null}
            </Field>
          </div>

          <Field data-invalid={Boolean(errores.descripcion)}>
            <FieldLabel htmlFor="materia-descripcion">Descripción</FieldLabel>
            <Textarea
              id="materia-descripcion"
              value={descripcion}
              onChange={(e) => {
                setDescripcion(e.target.value)
                quitarError("descripcion")
              }}
              placeholder="Opcional"
              rows={3}
            />
            {errores.descripcion ? <FieldError>{errores.descripcion}</FieldError> : null}
          </Field>

          <Field data-invalid={Boolean(errores.color)}>
            <FieldLabel htmlFor="materia-color">Color</FieldLabel>
            <div className="flex items-center gap-2">
              <input
                type="color"
                aria-label="Elegir el color de la materia"
                title="Elegir el color de la materia"
                // El selector nativo no admite "sin color": se le muestra uno
                // neutro hasta que el usuario elige.
                value={colorValido(color) && color !== "" ? color : COLOR_VACIO}
                onChange={(e) => {
                  setColor(e.target.value.toUpperCase())
                  quitarError("color")
                }}
                className="size-8 shrink-0 cursor-pointer rounded-lg border border-input bg-transparent p-0.5"
              />
              <Input
                id="materia-color"
                value={color}
                onChange={(e) => {
                  setColor(e.target.value.trim())
                  quitarError("color")
                }}
                placeholder="#2563EB"
                autoComplete="off"
                spellCheck={false}
                maxLength={7}
                className="w-32 font-mono uppercase"
              />
              {color !== "" ? (
                <Button variant="ghost" size="icon-sm" aria-label="Quitar el color" onClick={() => setColor("")}>
                  <XIcon aria-hidden="true" />
                </Button>
              ) : null}
            </div>
            <FieldDescription>
              Es el color de sus grupos en el calendario. Puedes escribirlo como hexadecimal o dejarlo vacío. Mejor no uses el rojo: el calendario lo reserva para las clases en colisión.
            </FieldDescription>
            {errores.color ? <FieldError>{errores.color}</FieldError> : null}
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
            {editando ? "Guardar cambios" : "Crear materia"}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
