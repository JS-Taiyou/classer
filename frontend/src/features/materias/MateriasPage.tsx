import { useState } from "react"
import { Link } from "react-router"
import { BookOpenIcon, PencilIcon, PlusIcon, Trash2Icon } from "lucide-react"
import { MateriasService, type Materia, type MateriaEnLista } from "@/lib/api"
import { enPlural } from "@/lib/listas"
import { coincide } from "@/lib/texto"
import { useCarga } from "@/hooks/useCarga"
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
import { MateriaFormDialog } from "@/features/materias/MateriaFormDialog"

type Formulario = { materia: Materia | null } | null

// MateriasPage es la lista de materias, con búsqueda, alta, edición y borrado.
export function MateriasPage() {
  const { datos, cargando, error, recargar, fijarDatos } = useCarga(() => MateriasService.Listar(""), [])
  const [busqueda, setBusqueda] = useState("")
  // formulario es null cuando el diálogo está cerrado; materia null significa "crear".
  const [formulario, setFormulario] = useState<Formulario>(null)
  const [aEliminar, setAEliminar] = useState<Materia | null>(null)

  const materias = datos ?? []
  const texto = busqueda.trim()
  // Se busca en los mismos campos que usa el backend: nombre, código y descripción.
  const visibles =
    texto === ""
      ? materias
      : materias.filter(
          ({ materia: m }) =>
            coincide(m.nombre, texto) || coincide(m.codigo ?? "", texto) || coincide(m.descripcion, texto),
        )

  // Tras guardar o borrar se actualiza la lista en memoria, sin recargar todo.
  const reemplazar = (guardada: Materia) =>
    fijarDatos((actuales) => {
      const lista = actuales ?? []
      const posicion = lista.findIndex((t) => t.materia.id === guardada.id)
      if (posicion === -1) return [...lista, { materia: guardada, grupos: 0 }]
      const copia = [...lista]
      copia[posicion] = { ...copia[posicion], materia: guardada }
      return copia
    })

  const quitar = (id: string) => fijarDatos((actuales) => (actuales ?? []).filter((t) => t.materia.id !== id))

  const confirmarBorrado = async () => {
    if (!aEliminar) return
    await MateriasService.Eliminar(aEliminar.id)
    quitar(aEliminar.id)
    toast.success(`Materia «${aEliminar.nombre}» eliminada`)
  }

  return (
    <div className="flex flex-col gap-4">
      <header className="flex flex-wrap items-end justify-between gap-4">
        <div>
          <h1 className="text-xl font-semibold">Materias</h1>
          <p className="text-sm text-muted-foreground">
            {materias.length === 0 ? "Todavía no hay materias." : enPlural("materias", materias.length)}
          </p>
        </div>
        <div className="flex flex-wrap items-center gap-2">
          <Buscador valor={busqueda} alCambiar={setBusqueda} placeholder="Buscar materias…" className="w-64" />
          <Button onClick={() => setFormulario({ materia: null })}>
            <PlusIcon aria-hidden="true" />
            Nueva materia
          </Button>
        </div>
      </header>

      {error ? <AvisoError error={error} alReintentar={() => void recargar()} /> : null}

      {!error && cargando && materias.length === 0 ? (
        <div className="flex flex-col gap-2">
          <Skeleton className="h-9 w-full" />
          <Skeleton className="h-9 w-full" />
          <Skeleton className="h-9 w-full" />
        </div>
      ) : null}

      {!error && !cargando && visibles.length === 0 ? (
        <EmptyState
          titulo={texto === "" ? "Todavía no hay materias" : "Ninguna materia coincide con la búsqueda"}
          descripcion={
            texto === "" ? "Crea la primera materia: cada grupo se abre sobre una de ellas." : undefined
          }
          icono={<BookOpenIcon aria-hidden="true" />}
          accion={
            texto === "" ? (
              <Button variant="outline" onClick={() => setFormulario({ materia: null })}>
                <PlusIcon aria-hidden="true" />
                Nueva materia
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
                <TableHead>Materia</TableHead>
                <TableHead className="text-right">Grupos</TableHead>
                <TableHead className="text-right">Acciones</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {visibles.map((tarjeta) => (
                <FilaMateria
                  key={tarjeta.materia.id}
                  tarjeta={tarjeta}
                  alEditar={() => setFormulario({ materia: tarjeta.materia })}
                  alEliminar={() => setAEliminar(tarjeta.materia)}
                />
              ))}
            </TableBody>
          </Table>
        </div>
      ) : null}

      {formulario ? (
        <MateriaFormDialog
          key={formulario.materia?.id ?? "nueva"}
          materia={formulario.materia}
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
          titulo={`Eliminar la materia «${aEliminar.nombre}»`}
          descripcion="Se borrará la materia. No se puede deshacer."
          alCerrar={() => setAEliminar(null)}
          alConfirmar={confirmarBorrado}
        />
      ) : null}
    </div>
  )
}

interface FilaMateriaProps {
  tarjeta: MateriaEnLista
  alEditar: () => void
  alEliminar: () => void
}

// FilaMateria es una materia en la lista: su nombre con el color de sus
// grupos, su código y cuántos grupos tiene en los ciclos que no han terminado.
function FilaMateria({ tarjeta, alEditar, alEliminar }: FilaMateriaProps) {
  const { materia, grupos } = tarjeta
  return (
    <TableRow>
      <TableCell>
        <div className="flex flex-col">
          <span className="flex items-center gap-2">
            <span
              aria-hidden="true"
              className="size-2.5 shrink-0 rounded-full border border-foreground/20"
              style={{ backgroundColor: materia.color || "transparent" }}
            />
            <Link to={`/materias/${materia.id}`} className="font-medium hover:underline">
              {materia.nombre}
            </Link>
          </span>
          {materia.codigo || materia.descripcion ? (
            <span className="line-clamp-1 pl-[18px] text-xs text-muted-foreground">
              {materia.codigo ? <span className="font-mono text-foreground/80">{materia.codigo}</span> : null}
              {materia.codigo && materia.descripcion ? " · " : ""}
              {materia.descripcion}
            </span>
          ) : null}
        </div>
      </TableCell>
      <TableCell className="text-right tabular-nums">
        {grupos === 0 ? (
          <span className="text-muted-foreground">Ninguno</span>
        ) : (
          enPlural("grupos", grupos)
        )}
      </TableCell>
      <TableCell>
        <div className="flex justify-end gap-1">
          <Button variant="ghost" size="icon-sm" aria-label="Editar materia" onClick={alEditar}>
            <PencilIcon aria-hidden="true" />
          </Button>
          <Button
            variant="ghost"
            size="icon-sm"
            className="text-destructive hover:text-destructive"
            aria-label="Eliminar materia"
            onClick={alEliminar}
          >
            <Trash2Icon aria-hidden="true" />
          </Button>
        </div>
      </TableCell>
    </TableRow>
  )
}
