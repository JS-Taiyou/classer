import { useState } from "react"
import { DoorOpenIcon, PencilIcon, PlusIcon, Trash2Icon } from "lucide-react"
import { AulasService, type Aula } from "@/lib/api"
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
import { AulaFormDialog } from "@/features/aulas/AulaFormDialog"

type Formulario = { aula: Aula | null } | null

// AulasTab lista las aulas de una sede, con búsqueda, alta, edición y borrado.
export function AulasTab({ sedeId }: { sedeId: string }) {
  const { datos, cargando, error, recargar, fijarDatos } = useCarga(() => AulasService.Listar(sedeId, ""), [sedeId])
  const [busqueda, setBusqueda] = useState("")
  // formulario es null cuando el diálogo está cerrado; aula null significa "crear".
  const [formulario, setFormulario] = useState<Formulario>(null)
  const [aEliminar, setAEliminar] = useState<Aula | null>(null)

  const aulas = datos ?? []
  const texto = busqueda.trim()
  const visibles = texto === "" ? aulas : aulas.filter((a) => coincide(a.nombre, texto) || coincide(a.notas, texto))

  // Tras guardar o borrar se actualiza la lista en memoria, sin recargar todo.
  const reemplazar = (guardada: Aula) =>
    fijarDatos((actuales) => {
      const lista = actuales ?? []
      const posicion = lista.findIndex((a) => a.id === guardada.id)
      if (posicion === -1) return [...lista, guardada]
      const copia = [...lista]
      copia[posicion] = guardada
      return copia
    })

  const confirmarBorrado = async () => {
    if (!aEliminar) return
    await AulasService.Eliminar(aEliminar.id)
    fijarDatos((actuales) => (actuales ?? []).filter((a) => a.id !== aEliminar.id))
    toast.success(`Aula «${aEliminar.nombre}» eliminada`)
  }

  return (
    <section className="flex flex-col gap-4" aria-label="Aulas">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <p className="text-sm text-muted-foreground">
          {aulas.length === 0 ? "Todavía no hay aulas." : `${aulas.length} ${aulas.length === 1 ? "aula" : "aulas"}`}
        </p>
        <div className="flex flex-wrap items-center gap-2">
          <Buscador valor={busqueda} alCambiar={setBusqueda} placeholder="Buscar aulas…" className="w-56" />
          <Button size="sm" onClick={() => setFormulario({ aula: null })}>
            <PlusIcon aria-hidden="true" />
            Nueva aula
          </Button>
        </div>
      </div>

      {error ? <AvisoError error={error} alReintentar={() => void recargar()} /> : null}

      {!error && cargando && aulas.length === 0 ? (
        <div className="flex flex-col gap-2">
          <Skeleton className="h-9 w-full" />
          <Skeleton className="h-9 w-full" />
        </div>
      ) : null}

      {!error && !cargando && visibles.length === 0 ? (
        <EmptyState
          titulo={texto === "" ? "Todavía no hay aulas" : "Ningún aula coincide con la búsqueda"}
          descripcion={texto === "" ? "Las aulas son los espacios donde se imparte clase en esta sede." : undefined}
          icono={<DoorOpenIcon aria-hidden="true" />}
          accion={
            texto === "" ? (
              <Button variant="outline" size="sm" onClick={() => setFormulario({ aula: null })}>
                <PlusIcon aria-hidden="true" />
                Nueva aula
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
                <TableHead>Aula</TableHead>
                <TableHead>Capacidad</TableHead>
                <TableHead>Notas</TableHead>
                <TableHead className="text-right">Acciones</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {visibles.map((aula) => (
                <TableRow key={aula.id}>
                  <TableCell className="font-medium">{aula.nombre}</TableCell>
                  <TableCell>{aula.capacidad ?? <span className="text-muted-foreground">—</span>}</TableCell>
                  <TableCell className="max-w-xs truncate text-muted-foreground">{aula.notas || "—"}</TableCell>
                  <TableCell>
                    <div className="flex justify-end gap-1">
                      <Button
                        variant="ghost"
                        size="icon-sm"
                        aria-label={`Editar aula ${aula.nombre}`}
                        onClick={() => setFormulario({ aula })}
                      >
                        <PencilIcon aria-hidden="true" />
                      </Button>
                      <Button
                        variant="ghost"
                        size="icon-sm"
                        className="text-destructive hover:text-destructive"
                        aria-label={`Eliminar aula ${aula.nombre}`}
                        onClick={() => setAEliminar(aula)}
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
        <AulaFormDialog
          key={formulario.aula?.id ?? "nueva"}
          sedeId={sedeId}
          aula={formulario.aula}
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
          titulo={`Eliminar el aula «${aEliminar.nombre}»`}
          descripcion="Se borrará el aula. No se puede deshacer."
          alCerrar={() => setAEliminar(null)}
          alConfirmar={confirmarBorrado}
        />
      ) : null}
    </section>
  )
}
