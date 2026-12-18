import { useState, type ReactNode } from "react"
import { Link, useNavigate, useParams } from "react-router"
import { ArrowLeftIcon, CalendarDaysIcon, PencilIcon, Trash2Icon } from "lucide-react"
import {
  CiclosService,
  etiquetaEstado,
  formatearHoras,
  GruposService,
  ModalidadBloque,
  type EstadoCiclo,
} from "@/lib/api"
import { describirClase, formatearDuracion, nombreDia, tramoDe } from "@/lib/horario"
import { formatearFecha } from "@/lib/texto"
import { enPlural } from "@/lib/listas"
import { useCarga } from "@/hooks/useCarga"
import { AvisoError } from "@/components/AvisoError"
import { ConfirmDialog } from "@/components/ConfirmDialog"
import { EmptyState } from "@/components/EmptyState"
import { ProximoHito } from "@/components/ProximoHito"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { Skeleton } from "@/components/ui/skeleton"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"
import { toast } from "@/components/ui/toast"

// VARIANTE_ESTADO es el aspecto de la insignia de cada estado del ciclo.
const VARIANTE_ESTADO: Record<string, "default" | "secondary" | "outline"> = {
  activo: "default",
  programado: "secondary",
  finalizado: "outline",
}

// GrupoDetailPage es la ficha de un grupo: sus datos y su horario semanal. El
// calendario llega en un hito posterior.
export function GrupoDetailPage() {
  const { id = "" } = useParams()
  const navigate = useNavigate()
  // El estado del ciclo no viene con el grupo: se toma de la lista de ciclos.
  const { datos, cargando, error, recargar } = useCarga(
    () => Promise.all([GruposService.Obtener(id), CiclosService.Listar()]),
    [id],
  )
  const [confirmandoBorrado, setConfirmandoBorrado] = useState(false)

  if (error) {
    if (error.tipo === "noEncontrado") {
      return (
        <EmptyState
          titulo="Este grupo ya no existe"
          descripcion="Puede que otro usuario lo haya eliminado."
          accion={
            <Button variant="outline" render={<Link to="/grupos" />}>
              <ArrowLeftIcon aria-hidden="true" />
              Volver a grupos
            </Button>
          }
        />
      )
    }
    return <AvisoError error={error} alReintentar={() => void recargar()} />
  }

  const grupo = datos?.[0] ?? null
  if (!grupo) {
    return cargando ? (
      <div className="flex flex-col gap-3">
        <Skeleton className="h-5 w-48" />
        <Skeleton className="h-8 w-72" />
        <Skeleton className="h-64 w-full" />
      </div>
    ) : null
  }

  const { grupo: datosDelGrupo, sede, ciclo, materia, profesor } = grupo
  const bloques = grupo.bloques ?? []
  const aulas = grupo.aulas ?? []
  const estado = (datos?.[1] ?? []).find((c) => c.ciclo.id === ciclo.id)?.estado
  const nombreDeAula = (aulaId: string | null) => aulas.find((aula) => aula.id === aulaId)?.nombre ?? "Sin asignar"
  const minutos = bloques.reduce((total, bloque) => total + bloque.duracionMin, 0)

  const eliminar = async () => {
    await GruposService.Eliminar(datosDelGrupo.id)
    toast.success(`Grupo «${datosDelGrupo.nombre}» eliminado`)
    navigate("/grupos")
  }

  return (
    <div className="flex flex-col gap-6">
      <nav aria-label="Ruta" className="text-sm text-muted-foreground">
        <Link to="/grupos" className="hover:text-foreground">
          Grupos
        </Link>
        <span aria-hidden="true"> / </span>
        <span className="text-foreground">{datosDelGrupo.nombre}</span>
      </nav>

      <header className="flex flex-wrap items-start justify-between gap-4">
        <div className="flex flex-col gap-1">
          <h1 className="flex items-center gap-3 text-2xl font-semibold">
            <span
              aria-hidden="true"
              className="size-3.5 shrink-0 rounded-full border border-foreground/20"
              style={{ backgroundColor: materia.color || "transparent" }}
            />
            {datosDelGrupo.nombre}
          </h1>
          <p className="flex flex-wrap items-center gap-2 text-sm text-muted-foreground">
            <Link to={`/sedes/${sede.id}`} className="hover:text-foreground hover:underline">
              {sede.nombre}
            </Link>
            <span aria-hidden="true">·</span>
            <Link to="/ciclos" className="hover:text-foreground hover:underline">
              {ciclo.nombre}
            </Link>
            {estado ? (
              <Badge variant={VARIANTE_ESTADO[estado] ?? "outline"}>{etiquetaEstado(estado as EstadoCiclo)}</Badge>
            ) : null}
          </p>
        </div>
        <div className="flex flex-wrap items-center gap-2">
          <Button variant="outline" onClick={() => navigate(`/grupos/${datosDelGrupo.id}/editar`)}>
            <PencilIcon aria-hidden="true" />
            Editar
          </Button>
          <ProximoHito>
            <Button variant="outline" disabled>
              <CalendarDaysIcon aria-hidden="true" />
              Ver calendario
            </Button>
          </ProximoHito>
          <Button variant="destructive" onClick={() => setConfirmandoBorrado(true)}>
            <Trash2Icon aria-hidden="true" />
            Eliminar
          </Button>
        </div>
      </header>

      <div className="grid gap-6 xl:grid-cols-[minmax(0,1fr)_20rem]">
        <Card>
          <CardHeader>
            <CardTitle>Horario</CardTitle>
            <CardDescription>
              Se repite cada semana del ciclo: {enPlural("clases", bloques.length)} y {formatearHoras(minutos)} de
              clase por semana.
            </CardDescription>
          </CardHeader>
          <CardContent>
            {bloques.length === 0 ? (
              <p className="text-sm text-muted-foreground">Este grupo todavía no tiene clases.</p>
            ) : (
              <div className="overflow-hidden rounded-lg border">
                <Table>
                  <TableHeader>
                    <TableRow>
                      <TableHead>Día</TableHead>
                      <TableHead>Horario</TableHead>
                      <TableHead>Modalidad</TableHead>
                      <TableHead>Aula</TableHead>
                      <TableHead className="text-right">Duración</TableHead>
                    </TableRow>
                  </TableHeader>
                  <TableBody>
                    {bloques.map((bloque) => (
                      <TableRow key={bloque.id}>
                        <TableCell className="font-medium">{nombreDia(bloque.diaSemana)}</TableCell>
                        <TableCell className="text-muted-foreground">{describirClase(tramoDe(bloque))}</TableCell>
                        <TableCell>{bloque.modalidad === ModalidadBloque.ModalidadAula ? "En aula" : "A distancia"}</TableCell>
                        <TableCell>
                          {bloque.modalidad === ModalidadBloque.ModalidadAula ? (
                            nombreDeAula(bloque.aulaId)
                          ) : (
                            <span className="italic text-muted-foreground">—</span>
                          )}
                        </TableCell>
                        <TableCell className="text-right whitespace-nowrap tabular-nums">
                          {formatearDuracion(bloque.duracionMin)}
                        </TableCell>
                      </TableRow>
                    ))}
                  </TableBody>
                </Table>
              </div>
            )}
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle>Datos del grupo</CardTitle>
          </CardHeader>
          <CardContent className="flex flex-col gap-4 text-sm">
            <Dato etiqueta="Materia">
              <Link to={`/materias/${materia.id}`} className="flex items-center gap-2 hover:underline">
                <span
                  aria-hidden="true"
                  className="size-2.5 shrink-0 rounded-full border border-foreground/20"
                  style={{ backgroundColor: materia.color || "transparent" }}
                />
                {materia.nombre}
              </Link>
            </Dato>
            <Dato etiqueta="Profesor">
              {profesor ? (
                <Link to={`/profesores/${profesor.id}`} className="hover:underline">
                  {profesor.nombres} {profesor.apellidos}
                </Link>
              ) : (
                <span className="italic text-muted-foreground">Sin asignar</span>
              )}
            </Dato>
            <Dato etiqueta="Ciclo">
              <span className="flex flex-col">
                <Link to="/ciclos" className="hover:underline">
                  {ciclo.nombre}
                </Link>
                <span className="text-xs text-muted-foreground">
                  {formatearFecha(String(ciclo.fechaInicio))} – {formatearFecha(String(ciclo.fechaFin))}
                </span>
              </span>
            </Dato>
            <Dato etiqueta="Sede">
              <Link to={`/sedes/${sede.id}`} className="hover:underline">
                {sede.nombre}
              </Link>
            </Dato>
            {datosDelGrupo.notas ? (
              <Dato etiqueta="Notas">
                <p className="whitespace-pre-wrap">{datosDelGrupo.notas}</p>
              </Dato>
            ) : null}
          </CardContent>
        </Card>
      </div>

      {confirmandoBorrado ? (
        <ConfirmDialog
          abierto
          titulo={`Eliminar el grupo «${datosDelGrupo.nombre}»`}
          descripcion="Se borrará el grupo con todo su horario. No se puede deshacer."
          alCerrar={() => setConfirmandoBorrado(false)}
          alConfirmar={eliminar}
        />
      ) : null}
    </div>
  )
}

// Dato es una etiqueta con su valor, en la tarjeta de datos.
function Dato({ etiqueta, children }: { etiqueta: string; children: ReactNode }) {
  return (
    <div className="flex flex-col gap-0.5">
      <span className="text-xs font-medium text-muted-foreground">{etiqueta}</span>
      {children}
    </div>
  )
}
