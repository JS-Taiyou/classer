import { useState } from "react"
import { Link } from "react-router"
import { MailIcon, PencilIcon, PlusIcon, Trash2Icon, UsersIcon } from "lucide-react"
import { formatearHoras, ProfesoresService, type Profesor, type ProfesorEnLista } from "@/lib/api"
import { enPlural } from "@/lib/listas"
import { coincide } from "@/lib/texto"
import { useCarga } from "@/hooks/useCarga"
import { AvisoError } from "@/components/AvisoError"
import { Buscador } from "@/components/Buscador"
import { ConfirmDialog } from "@/components/ConfirmDialog"
import { EmptyState } from "@/components/EmptyState"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardFooter, CardHeader } from "@/components/ui/card"
import { Skeleton } from "@/components/ui/skeleton"
import { toast } from "@/components/ui/toast"
import { ProfesorFormDialog } from "@/features/profesores/ProfesorFormDialog"

type Formulario = { profesor: Profesor | null } | null

// ProfesoresPage es la lista de profesores: una tarjeta por profesor con sus
// horas por semana y sus sedes, con búsqueda, alta, edición y borrado.
export function ProfesoresPage() {
  const { datos, cargando, error, recargar } = useCarga(() => ProfesoresService.Listar(""), [])
  const [busqueda, setBusqueda] = useState("")
  // formulario es null cuando el diálogo está cerrado; profesor null significa "crear".
  const [formulario, setFormulario] = useState<Formulario>(null)
  const [aEliminar, setAEliminar] = useState<Profesor | null>(null)

  const profesores = datos ?? []
  const texto = busqueda.trim()
  // Se busca en los cuatro campos que deben ser buscables; los teléfonos no.
  const visibles =
    texto === ""
      ? profesores
      : profesores.filter(({ profesor: p }) =>
          coincide(p.nombres, texto) || coincide(p.apellidos, texto) || coincide(p.rfc, texto) || coincide(p.email, texto),
        )

  return (
    <div className="flex flex-col gap-4">
      <header className="flex flex-wrap items-end justify-between gap-4">
        <div>
          <h1 className="text-xl font-semibold">Profesores</h1>
          <p className="text-sm text-muted-foreground">
            {profesores.length === 0 ? "Todavía no hay profesores." : enPlural("profesores", profesores.length)}
          </p>
        </div>
        <div className="flex flex-wrap items-center gap-2">
          <Buscador valor={busqueda} alCambiar={setBusqueda} placeholder="Buscar por nombre, RFC o correo…" className="w-72" />
          <Button onClick={() => setFormulario({ profesor: null })}>
            <PlusIcon aria-hidden="true" />
            Nuevo profesor
          </Button>
        </div>
      </header>

      {error ? <AvisoError error={error} alReintentar={() => void recargar()} /> : null}

      {!error && cargando && profesores.length === 0
        ? Array.from({ length: 3 }, (_, i) => (
            <Skeleton key={i} className="h-44 w-full" />
          ))
        : null}

      {!error && !cargando && visibles.length === 0 ? (
        <EmptyState
          titulo={texto === "" ? "Todavía no hay profesores" : "Ningún profesor coincide con la búsqueda"}
          descripcion={
            texto === ""
              ? "Cada profesor necesita nombres, apellidos, RFC y correo. Los teléfonos son opcionales."
              : "Se busca en nombres, apellidos, RFC y correo. Los teléfonos no se buscan."
          }
          icono={<UsersIcon aria-hidden="true" />}
          accion={
            texto === "" ? (
              <Button variant="outline" onClick={() => setFormulario({ profesor: null })}>
                <PlusIcon aria-hidden="true" />
                Nuevo profesor
              </Button>
            ) : null
          }
        />
      ) : null}

      {visibles.length > 0 ? (
        <div className="grid gap-4 md:grid-cols-2 2xl:grid-cols-3">
          {visibles.map((tarjeta) => (
            <TarjetaProfesor
              key={tarjeta.profesor.id}
              tarjeta={tarjeta}
              alEditar={() => setFormulario({ profesor: tarjeta.profesor })}
              alEliminar={() => setAEliminar(tarjeta.profesor)}
            />
          ))}
        </div>
      ) : null}

      {formulario ? (
        <ProfesorFormDialog
          key={formulario.profesor?.id ?? "nuevo"}
          profesor={formulario.profesor}
          alCerrar={() => setFormulario(null)}
          alGuardar={() => {
            setFormulario(null)
            void recargar()
          }}
        />
      ) : null}

      {aEliminar ? (
        <ConfirmDialog
          abierto
          titulo={`Eliminar a ${aEliminar.nombres} ${aEliminar.apellidos}`}
          descripcion="Se borrará el profesor. No se puede deshacer."
          alCerrar={() => setAEliminar(null)}
          alConfirmar={async () => {
            await ProfesoresService.Eliminar(aEliminar.id)
            toast.success(`Profesor «${aEliminar.nombres} ${aEliminar.apellidos}» eliminado`)
            void recargar()
          }}
        />
      ) : null}
    </div>
  )
}

interface TarjetaProfesorProps {
  tarjeta: ProfesorEnLista
  alEditar: () => void
  alEliminar: () => void
}

// TarjetaProfesor resume a un profesor: quién es, cuántas horas tiene por
// semana y en qué sedes imparte.
function TarjetaProfesor({ tarjeta, alEditar, alEliminar }: TarjetaProfesorProps) {
  const { profesor, horasMin, deUltimoCiclo, sedes } = tarjeta
  return (
    <Card>
      <CardHeader>
        <Link to={`/profesores/${profesor.id}`} className="font-medium hover:underline">
          {profesor.nombres} {profesor.apellidos}
        </Link>
        <p className="text-xs text-muted-foreground">RFC {profesor.rfc}</p>
        <p className="flex items-center gap-1.5 text-xs text-muted-foreground">
          <MailIcon className="size-3.5 shrink-0" aria-hidden="true" />
          {profesor.email}
        </p>
      </CardHeader>
      <CardContent className="flex flex-1 flex-col gap-3">
        <div>
          <p className="text-2xl font-semibold tabular-nums">{formatearHoras(horasMin)}</p>
          <p className="text-xs text-muted-foreground">
            {deUltimoCiclo ? "por semana en su último ciclo (hoy no hay ninguno activo)" : "por semana en los ciclos activos"}
          </p>
        </div>
        {sedes && sedes.length > 0 ? (
          <div className="flex flex-wrap gap-1">
            {sedes.map((sede) => (
              <Badge key={sede} variant="outline">
                {sede}
              </Badge>
            ))}
          </div>
        ) : (
          <p className="text-xs text-muted-foreground">Sin grupos asignados</p>
        )}
      </CardContent>
      <CardFooter className="justify-end gap-1">
        <Button variant="ghost" size="icon-sm" aria-label="Editar profesor" onClick={alEditar}>
          <PencilIcon aria-hidden="true" />
        </Button>
        <Button
          variant="ghost"
          size="icon-sm"
          className="text-destructive hover:text-destructive"
          aria-label="Eliminar profesor"
          onClick={alEliminar}
        >
          <Trash2Icon aria-hidden="true" />
        </Button>
      </CardFooter>
    </Card>
  )
}
