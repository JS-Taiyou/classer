import { useState } from "react"
import { Link, useNavigate } from "react-router"
import { Building2Icon, CalendarDaysIcon, PencilIcon, PlusIcon, Trash2Icon } from "lucide-react"
import { type Sede, SedesService } from "@/lib/api"
import { rutaAlCalendario } from "@/lib/calendario"
import { useCarga } from "@/hooks/useCarga"
import { coincide } from "@/lib/texto"
import { AvisoError } from "@/components/AvisoError"
import { Buscador } from "@/components/Buscador"
import { ConfirmDialog } from "@/components/ConfirmDialog"
import { EmptyState } from "@/components/EmptyState"
import { Button } from "@/components/ui/button"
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
import { SedeFormDialog } from "@/features/sedes/SedeFormDialog"

type Formulario = { sede: Sede | null } | null

// SedesPage es la lista de sedes con búsqueda, alta, edición y borrado.
export function SedesPage() {
  const navigate = useNavigate()
  const { datos, cargando, error, recargar, fijarDatos } = useCarga(() => SedesService.Listar(""), [])
  const [busqueda, setBusqueda] = useState("")
  // formulario es null cuando el diálogo está cerrado; sede null significa "crear".
  const [formulario, setFormulario] = useState<Formulario>(null)
  const [aEliminar, setAEliminar] = useState<Sede | null>(null)

  const sedes = datos ?? []
  const texto = busqueda.trim()
  const visibles =
    texto === "" ? sedes : sedes.filter((s) => coincide(s.nombre, texto) || coincide(s.direccion, texto))

  // Tras guardar o borrar se actualiza la lista en memoria, sin recargar todo.
  const reemplazar = (guardada: Sede) =>
    fijarDatos((actuales) => {
      const lista = actuales ?? []
      const posicion = lista.findIndex((s) => s.id === guardada.id)
      if (posicion === -1) return [...lista, guardada]
      const copia = [...lista]
      copia[posicion] = guardada
      return copia
    })

  const quitar = (id: string) => fijarDatos((actuales) => (actuales ?? []).filter((s) => s.id !== id))

  const confirmarBorrado = async () => {
    if (!aEliminar) return
    await SedesService.Eliminar(aEliminar.id)
    quitar(aEliminar.id)
    toast.success(`Sede «${aEliminar.nombre}» eliminada`)
  }

  return (
    <div className="flex flex-col gap-4">
      <header className="flex flex-wrap items-end justify-between gap-4">
        <div>
          <h1 className="text-xl font-semibold">Sedes</h1>
          <p className="text-sm text-muted-foreground">
            {sedes.length === 0 ? "Todavía no hay sedes." : `${sedes.length} ${sedes.length === 1 ? "sede" : "sedes"}`}
          </p>
        </div>
        <div className="flex flex-wrap items-center gap-2">
          <Buscador valor={busqueda} alCambiar={setBusqueda} placeholder="Buscar sedes…" className="w-64" />
          <Button onClick={() => setFormulario({ sede: null })}>
            <PlusIcon aria-hidden="true" />
            Nueva sede
          </Button>
        </div>
      </header>

      {error ? <AvisoError error={error} alReintentar={() => void recargar()} /> : null}

      {!error && cargando && sedes.length === 0 ? (
        <div className="flex flex-col gap-2">
          <Skeleton className="h-9 w-full" />
          <Skeleton className="h-9 w-full" />
          <Skeleton className="h-9 w-full" />
        </div>
      ) : null}

      {!error && !cargando && visibles.length === 0 ? (
        <EmptyState
          titulo={texto === "" ? "Todavía no hay sedes" : "Ninguna sede coincide con la búsqueda"}
          descripcion={
            texto === "" ? "Crea la primera sede para empezar a cargar aulas y grupos." : undefined
          }
          icono={<Building2Icon aria-hidden="true" />}
          accion={
            texto === "" ? (
              <Button variant="outline" onClick={() => setFormulario({ sede: null })}>
                <PlusIcon aria-hidden="true" />
                Nueva sede
              </Button>
            ) : null
          }
        />
      ) : null}

      {visibles.length > 0 ? (
        <div className="overflow-hidden rounded-lg border">
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>Sede</TableHead>
                <TableHead className="text-right">Acciones</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {visibles.map((sede) => (
                <TableRow key={sede.id}>
                  <TableCell>
                    <div className="flex flex-col">
                      <Link to={`/sedes/${sede.id}`} className="font-medium hover:underline">
                        {sede.nombre}
                      </Link>
                      {sede.direccion ? (
                        <span className="text-xs text-muted-foreground">{sede.direccion}</span>
                      ) : null}
                    </div>
                  </TableCell>
                  <TableCell>
                    <div className="flex justify-end gap-1">
                      <Button
                        variant="ghost"
                        size="sm"
                        onClick={() => navigate(`/sedes/${sede.id}/grupos/nuevo`)}
                      >
                        <PlusIcon aria-hidden="true" />
                        Abrir grupo
                      </Button>
                      <Button
                        variant="ghost"
                        size="icon-sm"
                        aria-label={`Calendario de ${sede.nombre}`}
                        render={<Link to={rutaAlCalendario({ sedeId: sede.id })} />}
                      >
                        <CalendarDaysIcon aria-hidden="true" />
                      </Button>
                      <Button variant="ghost" size="icon-sm" aria-label="Editar sede" onClick={() => setFormulario({ sede })}>
                        <PencilIcon aria-hidden="true" />
                      </Button>
                      <Button
                        variant="ghost"
                        size="icon-sm"
                        className="text-destructive hover:text-destructive"
                        aria-label="Eliminar sede"
                        onClick={() => setAEliminar(sede)}
                      >
                        <Trash2Icon aria-hidden="true" />
                      </Button>
                    </div>
                  </TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        </div>
      ) : null}

      {formulario ? (
        <SedeFormDialog
          key={formulario.sede?.id ?? "nueva"}
          sede={formulario.sede}
          alCerrar={() => setFormulario(null)}
          alGuardar={(guardada) => {
            reemplazar(guardada)
            setFormulario(null)
          }}
        />
      ) : null}

      {aEliminar ? (
        <ConfirmDialog
          abierto
          titulo={`Eliminar la sede «${aEliminar.nombre}»`}
          descripcion="Se borrará la sede. No se puede deshacer."
          alCerrar={() => setAEliminar(null)}
          alConfirmar={confirmarBorrado}
        />
      ) : null}
    </div>
  )
}
