import { useState } from "react"
import { Loader2Icon, PlusIcon, XIcon } from "lucide-react"
import { aErrorApi, ErrorApi, ProfesoresService, type Profesor, type ProfesorEntrada } from "@/lib/api"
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

interface ProfesorFormDialogProps {
  // profesor es null cuando se crea un profesor nuevo.
  profesor: Profesor | null
  alCerrar: () => void
  alGuardar: (profesor: Profesor) => void
}

// ProfesorFormDialog crea o edita un profesor. Nombres, apellidos, RFC y correo
// son obligatorios; los teléfonos son opcionales y puede haber varios.
export function ProfesorFormDialog({ profesor, alCerrar, alGuardar }: ProfesorFormDialogProps) {
  const editando = profesor !== null
  const [nombres, setNombres] = useState(profesor?.nombres ?? "")
  const [apellidos, setApellidos] = useState(profesor?.apellidos ?? "")
  const [rfc, setRfc] = useState(profesor?.rfc ?? "")
  const [email, setEmail] = useState(profesor?.email ?? "")
  const [telefonos, setTelefonos] = useState<string[]>(profesor?.telefonos ?? [])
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
    if (nombres.trim() === "") locales.nombres = "Este campo es obligatorio."
    if (apellidos.trim() === "") locales.apellidos = "Este campo es obligatorio."
    if (rfc.trim() === "") locales.rfc = "Este campo es obligatorio."
    if (email.trim() === "") locales.email = "Este campo es obligatorio."
    if (Object.keys(locales).length > 0) {
      setErrores(locales)
      return
    }

    setGuardando(true)
    try {
      const entrada: ProfesorEntrada = { nombres, apellidos, rfc, email, telefonos }
      const guardado = editando
        ? await ProfesoresService.Actualizar(profesor.id, entrada)
        : await ProfesoresService.Crear(entrada)
      toast.success(editando ? "Profesor actualizado" : "Profesor creado")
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
          <DialogTitle>{editando ? "Editar profesor" : "Nuevo profesor"}</DialogTitle>
          <DialogDescription>
            Nombres, apellidos, RFC y correo son obligatorios y te permiten encontrar al profesor en las búsquedas.
          </DialogDescription>
        </DialogHeader>

        <FieldGroup>
          <div className="grid gap-4 sm:grid-cols-2">
            <Field data-invalid={Boolean(errores.nombres)}>
              <FieldLabel htmlFor="prof-nombres">Nombres</FieldLabel>
              <Input
                id="prof-nombres"
                value={nombres}
                onChange={(e) => {
                  setNombres(e.target.value)
                  quitarError("nombres")
                }}
                placeholder="p. ej. Ana Elena"
                autoFocus
              />
              {errores.nombres ? <FieldError>{errores.nombres}</FieldError> : null}
            </Field>

            <Field data-invalid={Boolean(errores.apellidos)}>
              <FieldLabel htmlFor="prof-apellidos">Apellidos</FieldLabel>
              <Input
                id="prof-apellidos"
                value={apellidos}
                onChange={(e) => {
                  setApellidos(e.target.value)
                  quitarError("apellidos")
                }}
                placeholder="p. ej. Torres Rangel"
              />
              {errores.apellidos ? <FieldError>{errores.apellidos}</FieldError> : null}
            </Field>
          </div>

          <div className="grid gap-4 sm:grid-cols-2">
            <Field data-invalid={Boolean(errores.rfc)}>
              <FieldLabel htmlFor="prof-rfc">RFC</FieldLabel>
              <Input
                id="prof-rfc"
                value={rfc}
                onChange={(e) => {
                  setRfc(e.target.value)
                  quitarError("rfc")
                }}
                placeholder="p. ej. TORA850212MQ7"
                maxLength={13}
                autoCapitalize="characters"
                autoComplete="off"
                spellCheck={false}
                className="uppercase"
              />
              {errores.rfc ? <FieldError>{errores.rfc}</FieldError> : null}
            </Field>

            <Field data-invalid={Boolean(errores.email)}>
              <FieldLabel htmlFor="prof-email">Correo</FieldLabel>
              <Input
                id="prof-email"
                type="email"
                inputMode="email"
                value={email}
                onChange={(e) => {
                  setEmail(e.target.value)
                  quitarError("email")
                }}
                placeholder="nombre@institucion.mx"
                autoComplete="off"
                spellCheck={false}
              />
              {errores.email ? <FieldError>{errores.email}</FieldError> : null}
            </Field>
          </div>

          <Field data-invalid={Boolean(errores.telefonos)}>
            <FieldLabel>Teléfonos</FieldLabel>
            <FieldDescription>Opcionales. Puedes agregar cuantos hagan falta.</FieldDescription>
            <div className="flex flex-col gap-2">
              {telefonos.map((telefono, i) => (
                <div key={i} className="flex gap-2">
                  <Input
                    value={telefono}
                    onChange={(e) => {
                      const copia = [...telefonos]
                      copia[i] = e.target.value
                      setTelefonos(copia)
                      quitarError("telefonos")
                    }}
                    placeholder="p. ej. 55 1234 5678"
                    inputMode="tel"
                    autoComplete="off"
                    aria-label={`Teléfono ${i + 1}`}
                  />
                  <Button
                    variant="ghost"
                    size="icon-sm"
                    aria-label={`Quitar el teléfono ${i + 1}`}
                    onClick={() => setTelefonos(telefonos.filter((_, j) => j !== i))}
                  >
                    <XIcon aria-hidden="true" />
                  </Button>
                </div>
              ))}
            </div>
            <Button variant="outline" size="sm" className="self-start" onClick={() => setTelefonos([...telefonos, ""])}>
              <PlusIcon aria-hidden="true" />
              Agregar teléfono
            </Button>
            {errores.telefonos ? <FieldError>{errores.telefonos}</FieldError> : null}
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
            {editando ? "Guardar cambios" : "Crear profesor"}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
