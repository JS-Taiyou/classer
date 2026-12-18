import { XIcon } from "lucide-react"
import { useState } from "react"
import { useSearchParams } from "react-router"
import {
  CalendariosService,
  CiclosService,
  etiquetaEstado,
  MateriasService,
  ProfesoresService,
  SedesService,
  VARIANTE_ESTADO,
} from "@/lib/api"
import { COLOREAR_POR, type ColorearPor } from "@/lib/calendario"
import { enPlural } from "@/lib/listas"
import { formatearFecha } from "@/lib/texto"
import { useCarga } from "@/hooks/useCarga"
import { FiltroSelect } from "@/components/FiltroSelect"
import { SelectorDeCiclo } from "@/components/calendario/SelectorDeCiclo"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { ToggleGroup, ToggleGroupItem } from "@/components/ui/toggle-group"
import { CuerpoDelCalendario } from "@/features/calendario/CuerpoDelCalendario"

// CalendarioPage es el calendario semanal: la semana de un ciclo, acotada por
// los filtros, que viajan en la dirección para poder compartirse y para que
// las demás páginas traigan los suyos.
export function CalendarioPage() {
  const [parametros, setParametros] = useSearchParams()
  const cicloId = parametros.get("ciclo") ?? ""
  const sedeId = parametros.get("sede") ?? ""
  const materiaId = parametros.get("materia") ?? ""
  const profesorId = parametros.get("profesor") ?? ""
  const gruposIds = (parametros.get("grupos") ?? "").split(",").filter(Boolean)
  const [colorear, setColorear] = useState<ColorearPor>("materia")

  const { datos: catalogos } = useCarga(
    () => Promise.all([CiclosService.Listar(), SedesService.Listar(""), MateriasService.Listar(""), ProfesoresService.Listar("")]),
    [],
  )
  // Sin ciclo en la dirección, el backend elige el que se muestra por defecto.
  const { datos: calendario, cargando, error, recargar } = useCarga(
    () => CalendariosService.Ver({ cicloId, sedeId, materiaId, profesorId, gruposIds }),
    [cicloId, sedeId, materiaId, profesorId, gruposIds.join(",")],
  )

  // Los filtros se reemplazan en la dirección: atrás se vuelve a la página
  // de donde se vino, no al filtro anterior.
  const poner = (clave: string, valor: string) => {
    const siguientes = new URLSearchParams(parametros)
    if (valor) siguientes.set(clave, valor)
    else siguientes.delete(clave)
    setParametros(siguientes, { replace: true })
  }
  const quitarFiltros = () => setParametros(new URLSearchParams(), { replace: true })

  const ciclos = catalogos?.[0] ?? []
  const sedes = catalogos?.[1] ?? []
  const materias = catalogos?.[2] ?? []
  const profesores = catalogos?.[3] ?? []
  const clases = calendario?.semana.clases ?? []
  // Las clases que solo se dibujan por una colisión no cuentan como mostradas.
  const mostradas = clases.filter((clase) => !clase.soloPorColision)
  const gruposMostrados = [...new Set(mostradas.map((clase) => clase.grupoNombre))]
  const hayFiltros = sedeId !== "" || materiaId !== "" || profesorId !== "" || gruposIds.length > 0
  const nombreDelCiclo = calendario?.ciclo.nombre ?? ""
  const vacio = hayFiltros
    ? {
        titulo: "No hay clases que mostrar con estos filtros",
        descripcion: "Prueba con otros filtros o quítalos para ver todo el ciclo.",
        accion: (
          <Button variant="outline" onClick={quitarFiltros}>
            <XIcon aria-hidden="true" />
            Quitar filtros
          </Button>
        ),
      }
    : {
        titulo: `«${nombreDelCiclo}» todavía no tiene clases`,
        descripcion: "Las clases se crean al abrir grupos, desde la ficha de cada sede.",
      }

  return (
    // La semana llena lo que queda de ventana y se desplaza por dentro: el
    // título y los filtros se quedan a la vista.
    <div className="flex min-h-0 flex-1 flex-col gap-4">
      <header className="flex flex-wrap items-start justify-between gap-3">
        <div className="flex flex-col gap-1">
          <h1 className="text-xl font-semibold">Calendario</h1>
          <p className="text-sm text-muted-foreground">
            La semana de un ciclo. Cada clase lleva a su grupo; las que se pisan se ven en rojo.
          </p>
        </div>
        {hayFiltros ? (
          <Button variant="ghost" size="sm" onClick={quitarFiltros}>
            <XIcon aria-hidden="true" />
            Quitar filtros
          </Button>
        ) : null}
      </header>

      <div className="flex flex-wrap gap-3">
        <SelectorDeCiclo
          ciclos={ciclos}
          valor={cicloId || calendario?.ciclo.id || ""}
          alCambiar={(id) => poner("ciclo", id)}
          etiqueta="Ciclo"
          className="min-w-48"
        />
        <FiltroSelect
          etiqueta="Sede"
          valor={sedeId}
          alCambiar={(v) => poner("sede", v)}
          opciones={sedes.map((s) => ({ value: s.id, label: s.nombre }))}
          etiquetaDeTodos="Todas"
        />
        <FiltroSelect
          etiqueta="Materia"
          valor={materiaId}
          alCambiar={(v) => poner("materia", v)}
          opciones={materias.map((m) => ({ value: m.materia.id, label: m.materia.nombre }))}
          etiquetaDeTodos="Todas"
        />
        <FiltroSelect
          etiqueta="Profesor"
          valor={profesorId}
          alCambiar={(v) => poner("profesor", v)}
          opciones={profesores.map((p) => ({ value: p.profesor.id, label: `${p.profesor.nombres} ${p.profesor.apellidos}` }))}
          etiquetaDeTodos="Todos"
        />
        <div className="flex min-w-40 flex-col gap-1">
          <span className="text-xs font-medium text-muted-foreground">Colorear por</span>
          <ToggleGroup
            variant="outline"
            size="sm"
            aria-label="Colorear por"
            value={[colorear]}
            onValueChange={(valores) => {
              const elegido = COLOREAR_POR.find((c) => c.value === valores[0])
              if (elegido) setColorear(elegido.value)
            }}
          >
            {COLOREAR_POR.map((c) => (
              <ToggleGroupItem key={c.value} value={c.value}>
                {c.label}
              </ToggleGroupItem>
            ))}
          </ToggleGroup>
        </div>
      </div>

      {gruposIds.length > 0 ? (
        <p className="flex flex-wrap items-center gap-2 text-sm text-muted-foreground">
          <span>
            Mostrando {enPlural("grupos", gruposIds.length)}
            {gruposMostrados.length > 0 ? ` en este ciclo: ${gruposMostrados.join(", ")}` : " en este ciclo"}
          </span>
          <Button variant="ghost" size="sm" className="ml-auto h-auto whitespace-nowrap py-0" onClick={() => poner("grupos", "")}>
            Ver todos los grupos del ciclo
          </Button>
        </p>
      ) : null}

      {calendario && calendario.ciclo.id !== "" && mostradas.length > 0 ? (
        <p className="flex flex-wrap items-center gap-2 text-sm text-muted-foreground">
          <span className="font-medium text-foreground">{calendario.ciclo.nombre}</span>
          <Badge variant={VARIANTE_ESTADO[calendario.estado] ?? "outline"}>{etiquetaEstado(calendario.estado)}</Badge>
          <span>
            {formatearFecha(String(calendario.ciclo.fechaInicio))} – {formatearFecha(String(calendario.ciclo.fechaFin))}
          </span>
          <span aria-hidden="true">·</span>
          <span>{enPlural("clases", mostradas.length)} por semana</span>
        </p>
      ) : null}

      <div className="min-h-0 flex-1">
        <CuerpoDelCalendario
          calendario={calendario}
          cargando={cargando}
          error={error}
          colorear={colorear}
          alReintentar={() => void recargar()}
          claseDelCalendario="h-full"
          vacio={vacio}
        />
      </div>
    </div>
  )
}
