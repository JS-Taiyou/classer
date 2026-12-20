import { useState } from "react"
import { ArrowLeftIcon, CalendarDaysIcon, FileSpreadsheetIcon, MailIcon, PencilIcon, PhoneIcon, Trash2Icon, TriangleAlertIcon } from "lucide-react"
import { Link, useNavigate, useParams } from "react-router"
import {
  etiquetaEstado,
  formatearHoras,
  ProfesoresService,
  type Colision,
  type ResumenDeGrupo,
  VARIANTE_ESTADO,
} from "@/lib/api"
import { rutaAlCalendario } from "@/lib/calendario"
import { agruparPor } from "@/lib/listas"
import { cuandoDe, clasesDe, contarColisiones } from "@/lib/colisiones"
import { useCarga } from "@/hooks/useCarga"
import { AvisoError } from "@/components/AvisoError"
import { ConfirmDialog } from "@/components/ConfirmDialog"
import { EmptyState } from "@/components/EmptyState"
import { ListaGrupos } from "@/components/ListaGrupos"
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { Skeleton } from "@/components/ui/skeleton"
import { toast } from "@/components/ui/toast"
import { TarjetaCalendario } from "@/features/calendario/TarjetaCalendario"
import { DialogoDeExportacion } from "@/features/profesores/DialogoDeExportacion"
import { ProfesorFormDialog } from "@/features/profesores/ProfesorFormDialog"
import { TarjetaDisponibilidad } from "@/features/profesores/TarjetaDisponibilidad"

// ProfesorDetailPage es la ficha de un profesor: sus datos, sus horas por
// semana con el desglose por materia, sus sedes, su disponibilidad, sus grupos
// y su calendario.
export function ProfesorDetailPage() {
  const { id = "" } = useParams()
  const navigate = useNavigate()
  const { datos: ficha, cargando, error, recargar, fijarDatos } = useCarga(() => ProfesoresService.Ficha(id), [id])
  const [editando, setEditando] = useState(false)
  const [confirmandoBorrado, setConfirmandoBorrado] = useState(false)
  const [exportandoHorario, setExportandoHorario] = useState(false)

  if (error) {
    if (error.tipo === "noEncontrado") {
      return (
        <EmptyState
          titulo="Este profesor ya no existe"
          descripcion="Puede que otro usuario lo haya eliminado."
          accion={
            <Button variant="outline" render={<Link to="/profesores" />}>
              <ArrowLeftIcon aria-hidden="true" />
              Volver a profesores
            </Button>
          }
        />
      )
    }
    return <AvisoError error={error} alReintentar={() => void recargar()} />
  }

  if (!ficha) {
    return cargando ? (
      <div className="flex flex-col gap-3">
        <Skeleton className="h-5 w-48" />
        <Skeleton className="h-8 w-72" />
        <Skeleton className="h-64 w-full" />
      </div>
    ) : null
  }

  const { profesor, carga, grupos } = ficha
  const colisiones = ficha.colisiones ?? []
  const telefonos = profesor.telefonos ?? []
  const porMateria = carga.porMateria ?? []
  const sedes = carga.sedes ?? []
  const porCiclo = agruparPor(grupos ?? [], (grupo: ResumenDeGrupo) => grupo.cicloId)
  const nombreDeCiclo = (cicloId: string) => grupos?.find((g) => g.cicloId === cicloId)

  const eliminar = async () => {
    await ProfesoresService.Eliminar(profesor.id)
    toast.success(`Profesor «${profesor.nombres} ${profesor.apellidos}» eliminado`)
    navigate("/profesores")
  }

  return (
    <div className="flex flex-col gap-6">
      <nav aria-label="Ruta" className="text-sm text-muted-foreground">
        <Link to="/profesores" className="hover:text-foreground">
          Profesores
        </Link>
        <span aria-hidden="true"> / </span>
        <span className="text-foreground">
          {profesor.nombres} {profesor.apellidos}
        </span>
      </nav>

      <header className="flex flex-wrap items-start justify-between gap-4">
        <div className="flex flex-col gap-1">
          <h1 className="text-2xl font-semibold">
            {profesor.nombres} {profesor.apellidos}
          </h1>
          <p className="text-sm text-muted-foreground">RFC {profesor.rfc}</p>
          <p className="flex items-center gap-1.5 text-sm text-muted-foreground">
            <MailIcon className="size-4 shrink-0" aria-hidden="true" />
            {profesor.email}
          </p>
          {telefonos.length > 0 ? (
            <ul className="flex flex-wrap gap-x-4 gap-y-1 text-sm text-muted-foreground">
              {telefonos.map((telefono, i) => (
                <li key={i} className="flex items-center gap-1.5">
                  <PhoneIcon className="size-4 shrink-0" aria-hidden="true" />
                  {telefono}
                </li>
              ))}
            </ul>
          ) : null}
        </div>
        <div className="flex flex-wrap items-center gap-2">
          <Button variant="outline" onClick={() => setEditando(true)}>
            <PencilIcon aria-hidden="true" />
            Editar
          </Button>
          <Button variant="outline" render={<Link to={rutaAlCalendario({ profesorId: profesor.id })} />}>
            <CalendarDaysIcon aria-hidden="true" />
            Ver en el calendario
          </Button>
          <Button
            variant="destructive"
            onClick={() => setConfirmandoBorrado(true)}
          >
            <Trash2Icon aria-hidden="true" />
            Eliminar
          </Button>
        </div>
      </header>

      {colisiones.length > 0 ? <AvisoDeColisiones colisiones={colisiones} /> : null}

      <div className="grid gap-6 xl:grid-cols-[minmax(0,22rem)_1fr]">
        <div className="flex flex-col gap-6">
          <Card>
            <CardHeader>
              <CardTitle>Horas por semana</CardTitle>
              <CardDescription>
                {carga.deUltimoCiclo
                  ? "Hoy no hay ningún ciclo activo con grupos suyos: son las de su último ciclo."
                  : "Clase, sin descansos, en los ciclos activos hoy y en todas sus sedes."}
              </CardDescription>
            </CardHeader>
            <CardContent className="flex flex-col gap-4">
              <p className="text-4xl font-semibold tabular-nums">{formatearHoras(carga.minutos)}</p>
              {porMateria.length > 0 ? (
                <ul className="flex flex-col gap-2">
                  {porMateria.map(({ materia, minutos }) => (
                    <li key={materia.id} className="flex items-center justify-between gap-3 text-sm">
                      <span className="flex min-w-0 items-center gap-2">
                        <span
                          aria-hidden="true"
                          className="size-2.5 shrink-0 rounded-full border border-foreground/20"
                          style={{ backgroundColor: materia.color || "transparent" }}
                        />
                        <span className="truncate">{materia.nombre}</span>
                      </span>
                      <span className="tabular-nums text-muted-foreground">{formatearHoras(minutos)}</span>
                    </li>
                  ))}
                </ul>
              ) : null}
            </CardContent>
          </Card>

          <Card>
            <CardHeader>
              <CardTitle>Sedes</CardTitle>
              <CardDescription>Donde imparte en los ciclos activos.</CardDescription>
            </CardHeader>
            <CardContent>
              {sedes.length > 0 ? (
                <div className="flex flex-wrap gap-1">
                  {sedes.map((sede) => (
                    <Badge key={sede} variant="outline">
                      {sede}
                    </Badge>
                  ))}
                </div>
              ) : (
                <p className="text-sm text-muted-foreground">Todavía no da clase en ninguna sede.</p>
              )}
            </CardContent>
          </Card>

          <TarjetaDisponibilidad profesorId={profesor.id} profesorNombre={`${profesor.nombres} ${profesor.apellidos}`} />
        </div>

        <Card>
          <CardHeader>
            <CardTitle>Grupos</CardTitle>
            <CardDescription>Los de los ciclos que no han terminado.</CardDescription>
          </CardHeader>
          <CardContent className="flex flex-col gap-6">
            {porCiclo.length === 0 ? (
              <p className="text-sm text-muted-foreground">
                Todavía no tiene grupos. Se abren con «Abrir grupo», en la ficha de cada sede.
              </p>
            ) : (
              porCiclo.map(({ clave: cicloId, items }) => {
                const ejemplo = nombreDeCiclo(cicloId)
                return (
                  <section key={cicloId} className="flex flex-col gap-2">
                    <h3 className="flex items-center gap-2 text-sm font-medium">
                      {ejemplo?.ciclo}
                      <Badge variant={VARIANTE_ESTADO[ejemplo?.estado ?? ""] ?? "outline"}>
                        {etiquetaEstado(ejemplo?.estado ?? "")}
                      </Badge>
                    </h3>
                    <ListaGrupos grupos={items} mostrarSede mostrarProfesor={false} />
                  </section>
                )
              })
            )}
          </CardContent>
        </Card>
      </div>

      <TarjetaCalendario
        filtro={{ profesorId: profesor.id }}
        colorear="materia"
        titulo="Calendario"
        descripcion="Sus clases en el ciclo que elijas, coloreadas por materia. Las que se pisan con otra suya se ven en rojo."
        accion={
          <Button variant="outline" size="sm" onClick={() => setExportandoHorario(true)}>
            <FileSpreadsheetIcon aria-hidden="true" />
            Exportar a Excel
          </Button>
        }
      />

      {exportandoHorario ? (
        <DialogoDeExportacion
          profesorId={profesor.id}
          profesorNombre={`${profesor.nombres} ${profesor.apellidos}`}
          alCerrar={() => setExportandoHorario(false)}
        />
      ) : null}

      {editando ? (
        <ProfesorFormDialog
          key={profesor.id}
          profesor={profesor}
          alCerrar={() => setEditando(false)}
          alGuardar={(guardado) => {
            fijarDatos({ ...ficha, profesor: guardado })
            setEditando(false)
          }}
        />
      ) : null}

      {confirmandoBorrado ? (
        <ConfirmDialog
          abierto
          titulo={`Eliminar a ${profesor.nombres} ${profesor.apellidos}`}
          descripcion="Se borrará el profesor. No se puede deshacer."
          alCerrar={() => setConfirmandoBorrado(false)}
          alConfirmar={eliminar}
        />
      ) : null}
    </div>
  )
}

// AvisoDeColisiones lista en rojo las clases de este profesor que compiten
// por el mismo horario; el calendario de abajo las pinta. Cada clase lleva a
// editar su grupo, que es donde se corrigen.
function AvisoDeColisiones({ colisiones }: { colisiones: Colision[] }) {
  return (
    <Alert variant="destructive">
      <TriangleAlertIcon />
      <AlertTitle>{contarColisiones(colisiones.length)} sin resolver</AlertTitle>
      <AlertDescription>
        <p>Estas clases compiten por el mismo horario. Edita alguno de sus grupos para corregirlo.</p>
        <ul className="flex flex-col gap-2">
          {colisiones.map((colision, i) => (
            <li key={i} className="flex flex-col gap-0.5">
              <span className="font-semibold text-destructive">{cuandoDe(colision)}</span>
              <ul className="flex flex-col">
                {clasesDe(colision).map((clase) => (
                  <li key={clase.bloqueId}>
                    <Link
                      to={`/grupos/${clase.grupoId}/editar`}
                      className="font-medium text-destructive underline underline-offset-3 hover:text-destructive/80"
                    >
                      {clase.grupoNombre}
                    </Link>
                    <span className="text-destructive/80">
                      {" "}
                      · {clase.sedeNombre}
                      {clase.cicloNombre ? ` · ${clase.cicloNombre}` : ""}
                    </span>
                  </li>
                ))}
              </ul>
            </li>
          ))}
        </ul>
      </AlertDescription>
    </Alert>
  )
}
