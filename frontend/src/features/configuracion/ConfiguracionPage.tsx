import { useState } from "react"
import { Loader2Icon } from "lucide-react"
import {
  aErrorApi,
  ConfiguracionService,
  DURACIONES_CICLO,
  DuracionCiclo,
  ErrorApi,
  type Configuracion,
  type ConfiguracionEntrada,
} from "@/lib/api"
import { useCarga } from "@/hooks/useCarga"
import { AvisoError } from "@/components/AvisoError"
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardDescription, CardFooter, CardHeader, CardTitle } from "@/components/ui/card"
import { Field, FieldDescription, FieldError, FieldGroup, FieldLabel } from "@/components/ui/field"
import { Input } from "@/components/ui/input"
import { Select, SelectContent, SelectGroup, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select"
import { Skeleton } from "@/components/ui/skeleton"
import { toast } from "@/components/ui/toast"

interface Valores {
  duracionCicloPorDefecto: DuracionCiclo
  maximoHorasProfesor: string
  margenEntreSedesMin: string
}

const OPCIONES_DURACION = DURACIONES_CICLO.map((d) => ({ label: d.etiqueta, value: d.valor }))

// valoresGuardados vuelca la configuración de la base en el formulario.
function valoresGuardados(cfg: Configuracion): Valores {
  return {
    duracionCicloPorDefecto: cfg.duracionCicloPorDefecto as DuracionCiclo,
    maximoHorasProfesor: String(cfg.maximoHorasProfesor),
    margenEntreSedesMin: String(cfg.margenEntreSedesMin),
  }
}

// enteroDe interpreta lo escrito en un campo numérico, o null si no es un entero.
function enteroDe(texto: string): number | null {
  if (texto.trim() === "") return null
  const n = Number(texto.replace(",", "."))
  return Number.isInteger(n) ? n : null
}

// ConfiguracionPage edita los ajustes globales de la institución. Aplican a
// todas las sedes.
export function ConfiguracionPage() {
  const { datos: guardada, cargando, error, recargar, fijarDatos } = useCarga(() => ConfiguracionService.Obtener(), [])
  // borrador existe mientras el usuario edita; al guardar o descartar se limpia
  // y el formulario vuelve a mostrar lo que hay guardado.
  const [borrador, setBorrador] = useState<Valores | null>(null)
  const [errores, setErrores] = useState<Record<string, string>>({})
  const [fallo, setFallo] = useState<ErrorApi | null>(null)
  const [guardando, setGuardando] = useState(false)

  if (error) {
    return <AvisoError error={error} alReintentar={() => void recargar()} />
  }
  if (!guardada) {
    return cargando ? (
      <div className="max-w-xl">
        <Skeleton className="mb-6 h-8 w-64" />
        <Skeleton className="h-96 w-full" />
      </div>
    ) : null
  }

  const valores = borrador ?? valoresGuardados(guardada)
  const hayCambios = borrador !== null

  const fijar = (campo: keyof Valores, valor: string) => {
    setBorrador({ ...valores, [campo]: valor })
    // Al corregir un campo se quita su mensaje, para no insistir con un error viejo.
    setErrores((e) => {
      if (!(campo in e)) return e
      const resto = { ...e }
      delete resto[campo]
      return resto
    })
  }

  const guardar = async () => {
    setFallo(null)
    // Lo que ya se sabe aquí no hace falta preguntarlo a la base de datos.
    const maximo = enteroDe(valores.maximoHorasProfesor)
    const margen = enteroDe(valores.margenEntreSedesMin)
    if (maximo === null || margen === null) {
      setErrores({
        ...(maximo === null ? { maximoHorasProfesor: "Escribe un número entero." } : {}),
        ...(margen === null ? { margenEntreSedesMin: "Escribe un número entero." } : {}),
      })
      return
    }

    setGuardando(true)
    try {
      const entrada: ConfiguracionEntrada = {
        duracionCicloPorDefecto: valores.duracionCicloPorDefecto,
        maximoHorasProfesor: maximo,
        margenEntreSedesMin: margen,
      }
      const nueva = await ConfiguracionService.Guardar(entrada)
      fijarDatos(nueva)
      setBorrador(null)
      setErrores({})
      toast.success("Configuración guardada")
    } catch (e) {
      const err = aErrorApi(e)
      setErrores(err.erroresPorCampo)
      setFallo(err.tipo === "validacion" ? null : err)
    } finally {
      setGuardando(false)
    }
  }

  return (
    <div className="flex flex-col gap-4">
      <header>
        <h1 className="text-xl font-semibold">Configuración</h1>
        <p className="text-sm text-muted-foreground">Ajustes globales: aplican a toda la institución, en todas las sedes.</p>
      </header>

      <Card className="max-w-2xl">
        <CardHeader>
          <CardTitle>Horarios</CardTitle>
          <CardDescription>
            Estas reglas se aplican al abrir un grupo y al asignar su horario.
          </CardDescription>
        </CardHeader>
        <CardContent>
          <FieldGroup className="max-w-md">
            <Field data-invalid={Boolean(errores.duracionCicloPorDefecto)}>
              <FieldLabel htmlFor="cfg-duracion">Duración de ciclo por defecto</FieldLabel>
              <Select
                items={OPCIONES_DURACION}
                value={valores.duracionCicloPorDefecto}
                onValueChange={(v) => {
                  if (v) fijar("duracionCicloPorDefecto", v)
                }}
              >
                <SelectTrigger id="cfg-duracion" className="w-full">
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
              <FieldDescription>Es la que se propone al crear un ciclo. Cada ciclo puede usar otra.</FieldDescription>
              {errores.duracionCicloPorDefecto ? <FieldError>{errores.duracionCicloPorDefecto}</FieldError> : null}
            </Field>

            <Field data-invalid={Boolean(errores.maximoHorasProfesor)}>
              <FieldLabel htmlFor="cfg-horas">Máximo de horas por semana</FieldLabel>
              <Input
                id="cfg-horas"
                type="number"
                inputMode="numeric"
                min={1}
                max={80}
                value={valores.maximoHorasProfesor}
                onChange={(e) => fijar("maximoHorasProfesor", e.target.value)}
              />
              <FieldDescription>
                Tope de horas de clase para cada profesor, sumando todas sus sedes. Los descansos no cuentan.
              </FieldDescription>
              {errores.maximoHorasProfesor ? <FieldError>{errores.maximoHorasProfesor}</FieldError> : null}
            </Field>

            <Field data-invalid={Boolean(errores.margenEntreSedesMin)}>
              <FieldLabel htmlFor="cfg-margen">Margen entre sedes</FieldLabel>
              <Input
                id="cfg-margen"
                type="number"
                inputMode="numeric"
                min={0}
                max={240}
                value={valores.margenEntreSedesMin}
                onChange={(e) => fijar("margenEntreSedesMin", e.target.value)}
              />
              <FieldDescription>
                Minutos libres mínimos entre dos clases del mismo profesor en sedes distintas. Si hay menos,
                Classer avisa antes de guardar. Con 0 el aviso se apaga.
              </FieldDescription>
              {errores.margenEntreSedesMin ? <FieldError>{errores.margenEntreSedesMin}</FieldError> : null}
            </Field>
          </FieldGroup>
        </CardContent>
        <CardFooter className="flex-wrap gap-2">
          <Button onClick={() => void guardar()} disabled={guardando || !hayCambios}>
            {guardando ? <Loader2Icon className="animate-spin" aria-hidden="true" /> : null}
            Guardar cambios
          </Button>
          <Button
            variant="outline"
            disabled={guardando || !hayCambios}
            onClick={() => {
              setBorrador(null)
              setErrores({})
              setFallo(null)
            }}
          >
            Descartar cambios
          </Button>
        </CardFooter>
      </Card>

      {fallo ? (
        <Alert variant="destructive" className="max-w-2xl">
          <AlertTitle>No se pudo guardar</AlertTitle>
          <AlertDescription>{fallo.message}</AlertDescription>
        </Alert>
      ) : null}
    </div>
  )
}
