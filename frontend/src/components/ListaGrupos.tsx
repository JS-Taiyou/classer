import { formatearHoras, type ResumenDeGrupo } from "@/lib/api"
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table"

interface ListaGruposProps {
  grupos: ResumenDeGrupo[]
  // mostrarSede añade la columna de sede, para listas que mezclan sedes.
  mostrarSede?: boolean
  // mostrarProfesor oculta la columna de profesor cuando la lista es de un
  // solo profesor y repetiría siempre el mismo nombre.
  mostrarProfesor?: boolean
}

// ListaGrupos enumera grupos con su profesor, su horario y sus horas de clase.
// Cada grupo lleva el color de su materia. Se usa en las fichas de profesor y
// de materia.
export function ListaGrupos({ grupos, mostrarSede = false, mostrarProfesor = true }: ListaGruposProps) {
  return (
    <div className="overflow-hidden rounded-lg border">
      <Table>
        <TableHeader>
          <TableRow>
            <TableHead>Grupo</TableHead>
            {mostrarProfesor ? <TableHead>Profesor</TableHead> : null}
            {mostrarSede ? <TableHead>Sede</TableHead> : null}
            <TableHead>Horario</TableHead>
            <TableHead className="text-right">Horas por semana</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          {grupos.map((grupo) => (
            <TableRow key={grupo.id}>
              <TableCell className="font-medium">
                <span className="flex items-center gap-2">
                  <span
                    aria-hidden="true"
                    className="size-2.5 shrink-0 rounded-full border border-foreground/20"
                    style={{ backgroundColor: grupo.materiaColor || "transparent" }}
                  />
                  {grupo.nombre}
                </span>
              </TableCell>
              {mostrarProfesor ? (
                <TableCell className="max-w-[16rem] truncate">
                  {grupo.profesor || <span className="italic text-muted-foreground">Sin asignar</span>}
                </TableCell>
              ) : null}
              {mostrarSede ? <TableCell>{grupo.sede}</TableCell> : null}
              <TableCell className="text-muted-foreground whitespace-nowrap">{grupo.horario}</TableCell>
              <TableCell className="text-right whitespace-nowrap tabular-nums">{formatearHoras(grupo.minutos)}</TableCell>
            </TableRow>
          ))}
        </TableBody>
      </Table>
    </div>
  )
}
