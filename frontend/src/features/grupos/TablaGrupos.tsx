import { Link } from "react-router"
import { CalendarDaysIcon, PencilIcon, Trash2Icon } from "lucide-react"
import { etiquetaEstado, formatearHoras, type GrupoEnLista, VARIANTE_ESTADO } from "@/lib/api"
import { rutaAlCalendario } from "@/lib/calendario"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"

interface TablaGruposProps {
  grupos: GrupoEnLista[]
  // mostrarSede y mostrarCiclo añaden esas columnas, para listas que las mezclan.
  mostrarSede?: boolean
  mostrarCiclo?: boolean
  alEditar?: (grupo: GrupoEnLista) => void
  alEliminar?: (grupo: GrupoEnLista) => void
}

// TablaGrupos enumera grupos. La usan la lista global y la pestaña de grupos
// de la sede; cada una decide si muestra la sede y el ciclo, y si permite
// verlos en el calendario, editarlos o borrarlos.
export function TablaGrupos({ grupos, mostrarSede = false, mostrarCiclo = false, alEditar, alEliminar }: TablaGruposProps) {
  return (
    // Con nueve columnas no cabe en una ventana común: la tabla se desplaza a
    // un lado por dentro, sin ensanchar la página.
    <div className="min-w-0 overflow-x-auto rounded-lg border">
      <Table>
        <TableHeader>
          <TableRow>
            <TableHead>Grupo</TableHead>
            {mostrarCiclo ? <TableHead>Ciclo</TableHead> : null}
            <TableHead>Materia</TableHead>
            <TableHead>Profesor</TableHead>
            {mostrarSede ? <TableHead>Sede</TableHead> : null}
            <TableHead>Horario</TableHead>
            <TableHead>Aula</TableHead>
            <TableHead className="text-right">Horas por semana</TableHead>
            {alEditar || alEliminar ? <TableHead className="text-right">Acciones</TableHead> : null}
          </TableRow>
        </TableHeader>
        <TableBody>
          {grupos.map((item) => {
            const { resumen: grupo, aulas } = item
            return (
              <TableRow key={grupo.id}>
                <TableCell>
                  <Link to={`/grupos/${grupo.id}`} className="flex items-center gap-2 font-medium hover:underline">
                    <span
                      aria-hidden="true"
                      className="size-2.5 shrink-0 rounded-full border border-foreground/20"
                      style={{ backgroundColor: grupo.materiaColor || "transparent" }}
                    />
                    {grupo.nombre}
                  </Link>
                </TableCell>
                {mostrarCiclo ? (
                  <TableCell>
                    <span className="flex flex-col items-start gap-0.5">
                      <span>{grupo.ciclo}</span>
                      <Badge variant={VARIANTE_ESTADO[grupo.estado] ?? "outline"}>{etiquetaEstado(grupo.estado)}</Badge>
                    </span>
                  </TableCell>
                ) : null}
                <TableCell>{grupo.materia}</TableCell>
                <TableCell>{grupo.profesor || <span className="italic text-muted-foreground">Sin asignar</span>}</TableCell>
                {mostrarSede ? <TableCell>{grupo.sede}</TableCell> : null}
                <TableCell className="text-muted-foreground">{grupo.horario}</TableCell>
                <TableCell className="text-muted-foreground">
                  {aulas && aulas.length > 0 ? aulas.join(", ") : <span className="italic">A distancia</span>}
                </TableCell>
                <TableCell className="text-right whitespace-nowrap tabular-nums">{formatearHoras(grupo.minutos)}</TableCell>
                {alEditar || alEliminar ? (
                  <TableCell>
                    <div className="flex justify-end gap-1">
                      <Button
                        variant="ghost"
                        size="icon-sm"
                        aria-label={`Ver el grupo ${grupo.nombre} en el calendario`}
                        render={<Link to={rutaAlCalendario({ gruposIds: [grupo.id], cicloId: grupo.cicloId })} />}
                      >
                        <CalendarDaysIcon aria-hidden="true" />
                      </Button>
                      {alEditar ? (
                        <Button variant="ghost" size="icon-sm" aria-label={`Editar el grupo ${grupo.nombre}`} onClick={() => alEditar(item)}>
                          <PencilIcon aria-hidden="true" />
                        </Button>
                      ) : null}
                      {alEliminar ? (
                        <Button
                          variant="ghost"
                          size="icon-sm"
                          className="text-destructive hover:text-destructive"
                          aria-label={`Eliminar el grupo ${grupo.nombre}`}
                          onClick={() => alEliminar(item)}
                        >
                          <Trash2Icon aria-hidden="true" />
                        </Button>
                      ) : null}
                    </div>
                  </TableCell>
                ) : null}
              </TableRow>
            )
          })}
        </TableBody>
      </Table>
    </div>
  )
}
