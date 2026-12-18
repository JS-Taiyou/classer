import type { ReactNode } from "react"
import { Link } from "react-router"
import { Badge } from "@/components/ui/badge"
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table"
import { TablaGrupos } from "@/features/grupos/TablaGrupos"
import type { QueSeBusca } from "@/lib/busqueda"
import {
  formatearHoras,
  type AulaEncontrada,
  type MateriaEncontrada,
  type ProfesorEncontrado,
  type ResultadoDeBusqueda,
  type SedeEncontrada,
} from "@/lib/api"

// ResultadosDeBusqueda es la tabla de lo que se buscó: cada tipo de resultado
// tiene la suya. Van solapadas en resultado y solo se lee la del tipo.
export function ResultadosDeBusqueda({ que, resultado }: { que: QueSeBusca; resultado: ResultadoDeBusqueda }) {
  switch (que) {
    case "profesores":
      return <TablaDeProfesores profesores={resultado.profesores ?? []} />
    case "sedes":
      return <TablaDeSedes sedes={resultado.sedes ?? []} />
    case "materias":
      return <TablaDeMaterias materias={resultado.materias ?? []} />
    case "grupos":
      return <TablaGrupos grupos={resultado.grupos ?? []} mostrarSede mostrarCiclo />
    case "aulas":
      return <TablaDeAulas aulas={resultado.aulas ?? []} />
  }
}

function Marco({ cabeceras, children }: { cabeceras: ReactNode; children: ReactNode }) {
  return (
    <div className="min-w-0 overflow-x-auto rounded-lg border">
      <Table>
        <TableHeader>
          <TableRow>{cabeceras}</TableRow>
        </TableHeader>
        <TableBody>{children}</TableBody>
      </Table>
    </div>
  )
}

// CabecerasDeHoras y CeldasDeHoras son las dos columnas que comparten las
// tablas: cuántos grupos cumplen y sus horas de la semana con más clases.
function CabecerasDeHoras() {
  return (
    <>
      <TableHead className="text-right">Grupos</TableHead>
      <TableHead className="text-right">Horas por semana</TableHead>
    </>
  )
}

function CeldasDeHoras({ grupos, minutos }: { grupos: number; minutos: number }) {
  return (
    <>
      <TableCell className="text-right tabular-nums">{grupos}</TableCell>
      <TableCell className="text-right whitespace-nowrap tabular-nums">{formatearHoras(minutos)}</TableCell>
    </>
  )
}

function TablaDeProfesores({ profesores }: { profesores: ProfesorEncontrado[] }) {
  return (
    <Marco
      cabeceras={
        <>
          <TableHead>Profesor</TableHead>
          <CabecerasDeHoras />
          <TableHead>Sedes</TableHead>
        </>
      }
    >
      {profesores.map(({ profesor, grupos, minutos, sedes }) => (
        <TableRow key={profesor.id}>
          <TableCell>
            <Link to={`/profesores/${profesor.id}`} className="font-medium hover:underline">
              {profesor.nombres} {profesor.apellidos}
            </Link>
          </TableCell>
          <CeldasDeHoras grupos={grupos} minutos={minutos} />
          <TableCell>
            <div className="flex flex-wrap gap-1">
              {(sedes ?? []).map((sede) => (
                <Badge key={sede} variant="outline">
                  {sede}
                </Badge>
              ))}
            </div>
          </TableCell>
        </TableRow>
      ))}
    </Marco>
  )
}

function TablaDeSedes({ sedes }: { sedes: SedeEncontrada[] }) {
  return (
    <Marco
      cabeceras={
        <>
          <TableHead>Sede</TableHead>
          <CabecerasDeHoras />
        </>
      }
    >
      {sedes.map(({ sede, grupos, minutos }) => (
        <TableRow key={sede.id}>
          <TableCell>
            <Link to={`/sedes/${sede.id}`} className="font-medium hover:underline">
              {sede.nombre}
            </Link>
            <span className="block text-xs text-muted-foreground">{sede.direccion}</span>
          </TableCell>
          <CeldasDeHoras grupos={grupos} minutos={minutos} />
        </TableRow>
      ))}
    </Marco>
  )
}

function TablaDeMaterias({ materias }: { materias: MateriaEncontrada[] }) {
  return (
    <Marco
      cabeceras={
        <>
          <TableHead>Materia</TableHead>
          <CabecerasDeHoras />
        </>
      }
    >
      {materias.map(({ materia, grupos, minutos }) => (
        <TableRow key={materia.id}>
          <TableCell>
            <Link to={`/materias/${materia.id}`} className="flex items-center gap-2 font-medium hover:underline">
              <span
                aria-hidden="true"
                className="size-2.5 shrink-0 rounded-full border border-foreground/20"
                style={{ backgroundColor: materia.color || "transparent" }}
              />
              {materia.nombre}
            </Link>
          </TableCell>
          <CeldasDeHoras grupos={grupos} minutos={minutos} />
        </TableRow>
      ))}
    </Marco>
  )
}

function TablaDeAulas({ aulas }: { aulas: AulaEncontrada[] }) {
  return (
    <Marco
      cabeceras={
        <>
          <TableHead>Aula</TableHead>
          <TableHead>Sede</TableHead>
          <TableHead>Capacidad</TableHead>
          <TableHead className="text-right">Grupos que la usan</TableHead>
          <TableHead className="text-right">Ocupación por semana</TableHead>
        </>
      }
    >
      {aulas.map(({ aula, sedeNombre, grupos, minutos }) => (
        <TableRow key={`${aula.sedeId}:${aula.id}`}>
          <TableCell className="font-medium">{aula.nombre}</TableCell>
          <TableCell>
            <Link to={`/sedes/${aula.sedeId}`} className="hover:underline">
              {sedeNombre}
            </Link>
          </TableCell>
          <TableCell className="text-muted-foreground">{aula.capacidad ? `${aula.capacidad} personas` : "Sin indicar"}</TableCell>
          <TableCell className="text-right tabular-nums">{grupos}</TableCell>
          <TableCell className="text-right whitespace-nowrap tabular-nums">{formatearHoras(minutos)}</TableCell>
        </TableRow>
      ))}
    </Marco>
  )
}
