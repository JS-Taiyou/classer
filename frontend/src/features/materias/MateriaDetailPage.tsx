import { useState } from "react"
import { ArrowLeftIcon, BookOpenIcon, CalendarDaysIcon, PencilIcon, Trash2Icon } from "lucide-react"
import { Link, useNavigate, useParams } from "react-router"
import {
  CiclosService,
  etiquetaEstado,
  MateriasService,
  type CicloConEstado,
} from "@/lib/api"
import { agruparPor } from "@/lib/listas"
import { useCarga } from "@/hooks/useCarga"
import { AvisoError } from "@/components/AvisoError"
import { ConfirmDialog } from "@/components/ConfirmDialog"
import { EmptyState } from "@/components/EmptyState"
import { ListaGrupos } from "@/components/ListaGrupos"
import { ProximoHito } from "@/components/ProximoHito"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { Select, SelectContent, SelectGroup, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select"
import { Skeleton } from "@/components/ui/skeleton"
import { toast } from "@/components/ui/toast"
import { MateriaFormDialog } from "@/features/materias/MateriaFormDialog"

// VARIANTE_ESTADO es el aspecto de la insignia de cada estado del ciclo.
const VARIANTE_ESTADO: Record<string, "default" | "secondary" | "outline"> = {
  activo: "default",
  programado: "secondary",
  finalizado: "outline",
}

// cicloInicial es el ciclo que se muestra al abrir la materia: el que se toma
// por defecto si está activo; si hoy no hay ninguno activo, el último que
// terminó, que es donde están sus grupos más recientes.
function cicloInicial(ciclos: CicloConEstado[]): string {
  const porDefecto = ciclos.find((c) => c.porDefecto)
  if (porDefecto?.estado === "activo") return porDefecto.ciclo.id
  const ultimoTerminado = ciclos.find((c) => c.estado === "finalizado")
  return ultimoTerminado?.ciclo.id ?? porDefecto?.ciclo.id ?? ""
}

// MateriaDetailPage es la ficha de una materia: sus datos y sus grupos por
// sede, ciclo por ciclo. El calendario llega en un hito posterior.
export function MateriaDetailPage() {
  const { id = "" } = useParams()
  const navigate = useNavigate()
  const { datos, cargando, error, recargar, fijarDatos } = useCarga(
    () => Promise.all([MateriasService.Obtener(id), CiclosService.Listar()]),
    [id],
  )
  // cicloElegido es null hasta que el usuario escoge otro ciclo.
  const [cicloElegido, setCicloElegido] = useState<string | null>(null)
  const [editando, setEditando] = useState(false)
  const [confirmandoBorrado, setConfirmandoBorrado] = useState(false)

  const materia = datos?.[0] ?? null
  const ciclos = datos?.[1] ?? []
  const cicloId = cicloElegido ?? cicloInicial(ciclos)
  const grupos = useCarga(
    () => (cicloId === "" ? Promise.resolve([]) : MateriasService.Grupos(id, cicloId)),
    [id, cicloId],
  )

  if (error) {
    if (error.tipo === "noEncontrado") {
      return (
        <EmptyState
          titulo="Esta materia ya no existe"
          descripcion="Puede que otro usuario la haya eliminado."
          accion={
            <Button variant="outline" render={<Link to="/materias" />}>
              <ArrowLeftIcon aria-hidden="true" />
              Volver a materias
            </Button>
          }
        />
      )
    }
    return <AvisoError error={error} alReintentar={() => void recargar()} />
  }

  if (!materia) {
    return cargando ? (
      <div className="flex flex-col gap-3">
        <Skeleton className="h-5 w-48" />
        <Skeleton className="h-8 w-72" />
        <Skeleton className="h-64 w-full" />
      </div>
    ) : null
  }

  const cicloActual = ciclos.find((c) => c.ciclo.id === cicloId)
  const porSede = agruparPor(grupos.datos ?? [], (grupo) => grupo.sede)
  // El nombre basta como etiqueta de cada opción: el estado se muestra junto a él.
  const opcionesDeCiclo = ciclos.map((c) => ({ value: c.ciclo.id, label: c.ciclo.nombre }))

  const eliminar = async () => {
    await MateriasService.Eliminar(materia.id)
    toast.success(`Materia «${materia.nombre}» eliminada`)
    navigate("/materias")
  }

  return (
    <div className="flex flex-col gap-6">
      <nav aria-label="Ruta" className="text-sm text-muted-foreground">
        <Link to="/materias" className="hover:text-foreground">
          Materias
        </Link>
        <span aria-hidden="true"> / </span>
        <span className="text-foreground">{materia.nombre}</span>
      </nav>

      <header className="flex flex-wrap items-start justify-between gap-4">
        <div className="flex flex-col gap-1">
          <h1 className="flex items-center gap-3 text-2xl font-semibold">
            <span
              aria-hidden="true"
              className="size-3.5 shrink-0 rounded-full border border-foreground/20"
              style={{ backgroundColor: materia.color || "transparent" }}
            />
            {materia.nombre}
          </h1>
          <p className="flex flex-wrap items-center gap-2 text-sm text-muted-foreground">
            {materia.codigo ? <Badge variant="outline">Código {materia.codigo}</Badge> : null}
            {materia.descripcion ? <span>{materia.descripcion}</span> : null}
          </p>
        </div>
        <div className="flex flex-wrap items-center gap-2">
          <Button variant="outline" onClick={() => setEditando(true)}>
            <PencilIcon aria-hidden="true" />
            Editar
          </Button>
          <ProximoHito>
            <Button variant="outline" disabled>
              <CalendarDaysIcon aria-hidden="true" />
              Calendario
            </Button>
          </ProximoHito>
          <Button variant="destructive" onClick={() => setConfirmandoBorrado(true)}>
            <Trash2Icon aria-hidden="true" />
            Eliminar
          </Button>
        </div>
      </header>

      <Card>
        <CardHeader>
          <CardTitle>Grupos por sede</CardTitle>
          <CardDescription>Los grupos de esta materia en el ciclo que elijas. Los grupos se abren desde cada sede.</CardDescription>
        </CardHeader>
        <CardContent className="flex flex-col gap-6">
          {ciclos.length === 0 ? (
            <EmptyState
              titulo="Todavía no hay ciclos"
              descripcion="Los grupos pertenecen a un ciclo. Crea uno para poder abrir grupos."
              icono={<BookOpenIcon aria-hidden="true" />}
              accion={
                <Button variant="outline" render={<Link to="/ciclos" />}>
                  Ir a ciclos
                </Button>
              }
            />
          ) : (
            <>
              <Select items={opcionesDeCiclo} value={cicloId} onValueChange={(v) => setCicloElegido(v)}>
                <SelectTrigger className="w-72 max-w-full" aria-label="Ciclo">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectGroup>
                    {ciclos.map((c) => (
                      <SelectItem key={c.ciclo.id} value={c.ciclo.id}>
                        {c.ciclo.nombre}
                        <Badge variant={VARIANTE_ESTADO[c.estado] ?? "outline"}>{etiquetaEstado(c.estado)}</Badge>
                      </SelectItem>
                    ))}
                  </SelectGroup>
                </SelectContent>
              </Select>

              {grupos.error ? <AvisoError error={grupos.error} alReintentar={() => void grupos.recargar()} /> : null}

              {!grupos.error && grupos.cargando && (grupos.datos ?? []).length === 0 ? (
                <div className="flex flex-col gap-2">
                  <Skeleton className="h-9 w-full" />
                  <Skeleton className="h-9 w-full" />
                </div>
              ) : null}

              {!grupos.error && !grupos.cargando && porSede.length === 0 ? (
                <p className="text-sm text-muted-foreground">
                  Esta materia no tiene grupos{cicloActual ? ` en «${cicloActual.ciclo.nombre}»` : ""}. Se abren
                  desde la ficha de cada sede.
                </p>
              ) : null}

              {porSede.map(({ clave: sede, items }) => (
                <section key={sede} className="flex flex-col gap-2">
                  <h3 className="text-sm font-medium">{sede}</h3>
                  <ListaGrupos grupos={items} />
                </section>
              ))}
            </>
          )}
        </CardContent>
      </Card>

      {editando ? (
        <MateriaFormDialog
          key={materia.id}
          materia={materia}
          alCerrar={() => setEditando(false)}
          alGuardar={(guardada) => {
            fijarDatos([guardada, ciclos])
            setEditando(false)
          }}
        />
      ) : null}

      {confirmandoBorrado ? (
        <ConfirmDialog
          abierto
          titulo={`Eliminar la materia «${materia.nombre}»`}
          descripcion="Solo se puede borrar una materia que ya no tiene grupos. No se puede deshacer."
          alCerrar={() => setConfirmandoBorrado(false)}
          alConfirmar={eliminar}
        />
      ) : null}
    </div>
  )
}
