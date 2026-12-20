import { CircleCheckIcon, Loader2Icon } from "lucide-react"
import { Link } from "react-router"
import type { RevisionEnVivo } from "@/lib/api"
import { formatearDuracion } from "@/lib/horario"
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert"
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"

interface RevisionDelHorarioProps {
  // revisado es la última revisión del backend; null hasta que llega la primera.
  revisado: RevisionEnVivo | null
  // maximoHoras, de los ajustes globales, se muestra mientras la revisión no trae el suyo.
  maximoHoras: number
  // conProfesor apaga lo que solo aplica a un grupo con profesor; profesorId es
  // el suyo, para llevar a su ficha cuando el problema es su disponibilidad.
  conProfesor: boolean
  profesorId: string
  revisando: boolean
  // bloquea dice si la revisión impide guardar.
  bloquea: boolean
  // faltanDatos y motivo dicen qué falta capturar para poder guardar.
  faltanDatos: boolean
  motivo: string
}

// RevisionDelHorario es la tarjeta lateral con lo que dijo el backend sobre el
// horario: lo que impide guardar, en rojo; lo que solo avisa; y, si no hay
// nada, la confirmación de que se puede guardar.
export function RevisionDelHorario({ revisado, maximoHoras, conProfesor, profesorId, revisando, bloquea, faltanDatos, motivo }: RevisionDelHorarioProps) {
  const revision = revisado?.revision ?? null
  const choques = revision?.conflictos ?? []
  // Un choque es interno cuando es entre dos clases de este mismo grupo.
  const choquesInternos = choques.some((c) => c.con.grupoId === "")
  // La sede del grupo no está entre las del profesor: es un error del grupo, no de una clase.
  const fueraDeSede = revision?.errores?.find((e) => e.campo === "profesorId")
  const traslados = revision?.traslados?.length ?? 0
  const aulasOcupadas = revision?.avisosAula?.length ?? 0
  const hayAvisos = Boolean(revision?.excesoDeHoras) || traslados + aulasOcupadas > 0

  return (
    <Card>
      <CardHeader>
        <CardTitle>Revisión del horario</CardTitle>
        {conProfesor ? <CardDescription>Máximo del profesor: {revisado?.maximoHoras || maximoHoras} h de clase por semana.</CardDescription> : null}
      </CardHeader>
      <CardContent className="flex flex-col gap-3">
        {revisando ? (
          <p className="flex items-center gap-2 text-sm text-muted-foreground">
            <Loader2Icon className="size-4 animate-spin" aria-hidden="true" />
            Revisando el horario…
          </p>
        ) : null}

        {revision?.excesoDeHoras ? (
          <Alert variant="destructive">
            <AlertTitle>Supera el máximo de horas</AlertTitle>
            <AlertDescription>
              El profesor quedaría con {formatearDuracion(revision.excesoDeHoras.totalMin)} de clase por semana y el máximo es{" "}
              {formatearDuracion(revision.excesoDeHoras.maximoMin)}.
            </AlertDescription>
          </Alert>
        ) : null}

        {fueraDeSede ? (
          <Alert variant="destructive">
            <AlertTitle>El profesor no puede dar clase en esta sede</AlertTitle>
            <AlertDescription>
              {profesorId ? (
                <>
                  Su disponibilidad no incluye esta sede. Elige otro profesor o{" "}
                  <Link to={`/profesores/${profesorId}`} className="font-medium underline underline-offset-3">
                    captura su disponibilidad
                  </Link>
                  .
                </>
              ) : (
                fueraDeSede.mensaje
              )}
            </AlertDescription>
          </Alert>
        ) : null}

        {choques.length > 0 ? (
          <Alert variant="destructive">
            <AlertTitle>El horario choca con clases del profesor</AlertTitle>
            <AlertDescription>
              {choques.length === 1
                ? `Hay una clase que se pisa con otra ${choquesInternos ? "de este mismo grupo" : "que el profesor ya tiene"}. Corrige el día marcado para poder guardar.`
                : `Hay ${choques.length} clases que se pisan con otras ${choquesInternos ? "de este mismo grupo" : "que el profesor ya tiene"}. Corrige los días marcados para poder guardar.`}
            </AlertDescription>
          </Alert>
        ) : null}

        {traslados > 0 ? (
          <Alert>
            <AlertTitle>Clases en sedes distintas muy seguidas</AlertTitle>
            <AlertDescription>
              {traslados === 1 ? "Hay una clase" : `Hay ${traslados} clases`} a poco tiempo de otra en una sede distinta. Podrás guardar si confirmas{" "}
              {revisado?.margenEntreSedesMin ? `(se recomiendan al menos ${revisado.margenEntreSedesMin} min entre sedes)` : ""}.
            </AlertDescription>
          </Alert>
        ) : null}

        {aulasOcupadas > 0 ? (
          <Alert>
            <AlertTitle>Aula ocupada</AlertTitle>
            <AlertDescription>
              {aulasOcupadas === 1
                ? "Una clase usa un aula que ya está ocupada a esa hora. Es solo un aviso: puedes guardar igualmente."
                : `${aulasOcupadas} clases usan un aula que ya está ocupada a esa hora. Es solo un aviso: puedes guardar igualmente.`}
            </AlertDescription>
          </Alert>
        ) : null}

        {revision && !revisando && !bloquea && !hayAvisos ? (
          <p className="flex items-center gap-2 text-sm text-emerald-700 dark:text-emerald-400">
            <CircleCheckIcon className="size-4 shrink-0" aria-hidden="true" />
            Sin problemas: se puede guardar.
          </p>
        ) : null}

        {faltanDatos ? <p className="text-sm text-muted-foreground">{motivo}</p> : null}
      </CardContent>
    </Card>
  )
}
