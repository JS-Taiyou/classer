import { useState } from "react"
import {
  CircleCheckIcon,
  CircleXIcon,
  DatabaseIcon,
  EyeIcon,
  EyeOffIcon,
  Loader2Icon,
} from "lucide-react"
import { aErrorApi, AppService, ErrorApi } from "@/lib/api"
import { useApp } from "@/app/EstadoApp"
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert"
import { Button } from "@/components/ui/button"
import {
  Card,
  CardContent,
  CardDescription,
  CardFooter,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import { Field, FieldDescription, FieldError, FieldGroup, FieldLabel } from "@/components/ui/field"
import { Input } from "@/components/ui/input"
import { Switch } from "@/components/ui/switch"

const EJEMPLO_DSN = "postgres://usuario:contraseña@servidor:5432/basedatos?sslmode=require"

// ConexionScreen se muestra cuando la aplicación no tiene base de datos.
// Permite probar una cadena de conexión antes de guardarla.
export function ConexionScreen() {
  const { estado, refrescar } = useApp()
  const [dsn, setDsn] = useState(estado?.dsn ?? "")
  const [mostrar, setMostrar] = useState(false)
  const [ocupado, setOcupado] = useState<"probar" | "guardar" | null>(null)
  const [prueba, setPrueba] = useState<{ ok: boolean; detalle: string } | null>(null)
  const [error, setError] = useState<ErrorApi | null>(null)

  const probar = async () => {
    setOcupado("probar")
    setError(null)
    try {
      const resultado = await AppService.ProbarConexion(dsn)
      setPrueba({ ok: resultado.conectada, detalle: resultado.detalle })
    } catch (e) {
      setError(aErrorApi(e))
    } finally {
      setOcupado(null)
    }
  }

  const guardar = async () => {
    setOcupado("guardar")
    setError(null)
    try {
      await AppService.GuardarConexion(dsn)
      await refrescar()
    } catch (e) {
      setError(aErrorApi(e))
    } finally {
      setOcupado(null)
    }
  }

  const vacio = dsn.trim() === ""

  return (
    <main className="grid min-h-svh place-items-center bg-muted/40 p-6">
      <div className="flex w-full max-w-xl flex-col gap-4">
        <Card>
          <CardHeader>
            <div className="mb-2 flex size-10 items-center justify-center rounded-lg bg-primary/10 text-primary">
              <DatabaseIcon className="size-5" aria-hidden="true" />
            </div>
            <CardTitle>Conectar a la base de datos</CardTitle>
            <CardDescription>
              Classer guarda toda la información en PostgreSQL. Pega la cadena de conexión y conéctate.
            </CardDescription>
          </CardHeader>

          <CardContent>
            <FieldGroup>
              {estado && !estado.conectada ? (
                <p className="text-sm text-muted-foreground">Estado actual: {estado.detalle}</p>
              ) : null}

              <Field data-invalid={Boolean(error?.erroresPorCampo.dsn)}>
                <FieldLabel htmlFor="dsn">Cadena de conexión</FieldLabel>
                <Input
                  id="dsn"
                  type={mostrar ? "text" : "password"}
                  value={dsn}
                  onChange={(e) => {
                    setDsn(e.target.value)
                    setPrueba(null)
                  }}
                  placeholder={EJEMPLO_DSN}
                  className="font-mono text-sm"
                  autoComplete="off"
                  spellCheck={false}
                />
                {error?.erroresPorCampo.dsn ? <FieldError>{error.erroresPorCampo.dsn}</FieldError> : null}
                <FieldDescription className="break-all font-mono text-xs">
                  Formato: {EJEMPLO_DSN}
                </FieldDescription>
              </Field>

              <Field orientation="horizontal">
                <Switch id="mostrar-dsn" checked={mostrar} onCheckedChange={(c) => setMostrar(c === true)} />
                <FieldLabel htmlFor="mostrar-dsn" className="font-normal">
                  {mostrar ? <EyeOffIcon aria-hidden="true" /> : <EyeIcon aria-hidden="true" />}
                  Mostrar la cadena
                </FieldLabel>
              </Field>

              {prueba ? (
                <Alert variant={prueba.ok ? "default" : "destructive"}>
                  <AlertTitle className="flex items-center gap-2">
                    {prueba.ok ? (
                      <CircleCheckIcon className="size-4 text-primary" aria-hidden="true" />
                    ) : (
                      <CircleXIcon className="size-4" aria-hidden="true" />
                    )}
                    {prueba.ok ? "Conexión correcta" : "No se pudo conectar"}
                  </AlertTitle>
                  <AlertDescription className="break-all">{prueba.detalle}</AlertDescription>
                </Alert>
              ) : null}

              {error && error.tipo !== "validacion" ? (
                <Alert variant="destructive">
                  <AlertTitle>No se pudo conectar</AlertTitle>
                  <AlertDescription className="break-all">{error.message}</AlertDescription>
                </Alert>
              ) : null}
            </FieldGroup>
          </CardContent>

          <CardFooter className="gap-2">
            <Button onClick={() => void guardar()} disabled={ocupado !== null || vacio}>
              {ocupado === "guardar" ? <Loader2Icon className="animate-spin" aria-hidden="true" /> : null}
              {estado?.configurada ? "Guardar y conectar" : "Conectar"}
            </Button>
            <Button variant="outline" onClick={() => void probar()} disabled={ocupado !== null || vacio}>
              {ocupado === "probar" ? <Loader2Icon className="animate-spin" aria-hidden="true" /> : null}
              Probar conexión
            </Button>
          </CardFooter>
        </Card>

        {estado?.rutaConfig ? (
          <p className="text-center text-xs text-muted-foreground">
            La conexión se guarda en <span className="font-mono">{estado.rutaConfig}</span>
          </p>
        ) : null}
      </div>
    </main>
  )
}
