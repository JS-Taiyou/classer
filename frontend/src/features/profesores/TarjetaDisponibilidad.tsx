import { useState } from "react"
import { CalendarCheckIcon, PencilIcon } from "lucide-react"
import { ProfesoresService, SedesService, type DisponibilidadEntrada } from "@/lib/api"
import { describirFranja, franjasPorSede } from "@/lib/disponibilidad"
import { useCarga } from "@/hooks/useCarga"
import { AvisoError } from "@/components/AvisoError"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { Skeleton } from "@/components/ui/skeleton"
import { DialogoDeDisponibilidad } from "@/features/profesores/DialogoDeDisponibilidad"

interface TarjetaDisponibilidadProps {
  profesorId: string
  // profesorNombre nombra al profesor en el diálogo de captura.
  profesorNombre: string
}

// TarjetaDisponibilidad muestra en qué sedes, días y horarios puede dar clase
// un profesor, y abre el diálogo para capturarlo. Es opcional: si no la tiene
// capturada, puede en cualquier sede y a cualquier hora, y aquí se dice.
export function TarjetaDisponibilidad({ profesorId, profesorNombre }: TarjetaDisponibilidadProps) {
  const { datos, cargando, error, recargar, fijarDatos } = useCarga(() => ProfesoresService.ObtenerDisponibilidad(profesorId), [profesorId])
  const { datos: sedes } = useCarga(() => SedesService.Listar(""), [])
  const [editando, setEditando] = useState(false)

  if (error) return <AvisoError error={error} alReintentar={() => void recargar()} titulo="No se pudo cargar la disponibilidad" />
  // Mientras carga se ocupa el mismo espacio, para que la columna no salte.
  if (!datos) return <Skeleton className="h-48 w-full" />

  const guardar = (guardada: DisponibilidadEntrada) => {
    fijarDatos(guardada)
    setEditando(false)
  }

  const franjas = datos.franjas ?? []
  const nombreDe = new Map((sedes ?? []).map((s) => [s.id, s.nombre]))
  // Cada sede con sus horarios, por nombre de sede.
  const porSede = [...franjasPorSede(franjas)].sort((a, b) =>
    (nombreDe.get(a.sedeId) ?? "").localeCompare(nombreDe.get(b.sedeId) ?? "", "es"),
  )

  return (
    <>
      <Card>
        <CardHeader>
          <CardTitle>Disponibilidad</CardTitle>
          <CardDescription>Dónde y cuándo puede dar clase.</CardDescription>
        </CardHeader>
        <CardContent className="flex flex-col gap-4">
          {franjas.length === 0 ? (
            <p className="text-sm text-muted-foreground">
              Sin capturar: puede dar clase en cualquier sede y a cualquier hora.
            </p>
          ) : (
            <div className="flex flex-col gap-3">
              {porSede.map(({ sedeId, franjas }) => (
                <section key={sedeId} className="flex flex-col gap-1">
                  <h3 className="flex items-center gap-1.5 text-sm font-medium">
                    <CalendarCheckIcon className="size-4 text-muted-foreground" aria-hidden="true" />
                    {nombreDe.get(sedeId) ?? "Sede eliminada"}
                  </h3>
                  <ul className="flex flex-col gap-0.5 text-sm">
                    {franjas.map((franja, i) => (
                      <li key={i} className="text-muted-foreground tabular-nums">
                        {describirFranja(franja)}
                      </li>
                    ))}
                  </ul>
                </section>
              ))}
            </div>
          )}
          {editando ? (
            <DialogoDeDisponibilidad
              profesorId={profesorId}
              profesorNombre={profesorNombre}
              franjas={franjas}
              sedes={sedes ?? []}
              alCerrar={() => setEditando(false)}
              alGuardar={guardar}
            />
          ) : null}
          <Button
            variant="outline"
            size="sm"
            className="self-start"
            disabled={cargando || sedes === null}
            onClick={() => setEditando(true)}
          >
            <PencilIcon aria-hidden="true" />
            {franjas.length === 0 ? "Capturar disponibilidad" : "Editar disponibilidad"}
          </Button>
        </CardContent>
      </Card>
    </>
  )
}
