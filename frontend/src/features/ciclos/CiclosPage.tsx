import { useState } from "react"
import { CalendarRangeIcon, FileSpreadsheetIcon, Loader2Icon, PencilIcon, PlusIcon, Trash2Icon } from "lucide-react"
import {
  aErrorApi,
  CiclosService,
  ConfiguracionService,
  DuracionCiclo,
  etiquetaDuracion,
  etiquetaEstado,
  type Ciclo,
} from "@/lib/api"
import { TIPO_XLSX, descargarArchivo } from "@/lib/archivos"
import { formatearFecha } from "@/lib/texto"
import { enPlural } from "@/lib/listas"
import { useCarga } from "@/hooks/useCarga"
import { AvisoError } from "@/components/AvisoError"
import { ConfirmDialog } from "@/components/ConfirmDialog"
import { EmptyState } from "@/components/EmptyState"
import { Badge } from "@/components/ui/badge"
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
import { CicloFormDialog } from "@/features/ciclos/CicloFormDialog"

// VARIANTE_ESTADO es el aspecto de la insignia de cada estado del ciclo.
const VARIANTE_ESTADO: Record<string, "default" | "secondary" | "outline"> = {
  activo: "default",
  programado: "secondary",
  finalizado: "outline",
}

type Formulario = { ciclo: Ciclo | null } | null

// CiclosPage lista los ciclos, que son globales, con su estado, la exportación
// a Excel de cada uno y el alta, la edición y el borrado.
export function CiclosPage() {
  // La duración por defecto de los ajustes globales es la que se propone al
  // crear un ciclo, así que se carga junto con la lista.
  const { datos, cargando, error, recargar } = useCarga(
    () => Promise.all([CiclosService.Listar(), ConfiguracionService.Obtener()]),
    [],
  )
  // exportando es el identificador del ciclo que se está exportando.
  const [exportando, setExportando] = useState<string | null>(null)
  // formulario es null cuando el diálogo está cerrado; ciclo null significa "crear".
  const [formulario, setFormulario] = useState<Formulario>(null)
  const [aEliminar, setAEliminar] = useState<Ciclo | null>(null)

  const ciclos = datos?.[0] ?? []
  const duracionPorDefecto = (datos?.[1].duracionCicloPorDefecto ?? DuracionCiclo.CicloMensual) as DuracionCiclo

  const exportar = async (ciclo: Ciclo) => {
    setExportando(ciclo.id)
    try {
      const resultado = await CiclosService.ExportarExcel(ciclo.id)
      if (resultado.ruta) {
        toast.success(`Ciclo «${ciclo.nombre}» exportado`, { description: resultado.ruta })
      } else if (resultado.contenidoBase64) {
        descargarArchivo(resultado.nombreArchivo, resultado.contenidoBase64, TIPO_XLSX)
        toast.success(`Ciclo «${ciclo.nombre}» exportado`, { description: resultado.nombreArchivo })
      } else {
        toast.info("Exportación cancelada")
      }
    } catch (e) {
      toast.error("No se pudo exportar el ciclo", { description: aErrorApi(e).message })
    } finally {
      setExportando(null)
    }
  }

  return (
    <div className="flex flex-col gap-4">
      <header className="flex flex-wrap items-end justify-between gap-4">
        <div>
          <h1 className="text-xl font-semibold">Ciclos</h1>
          <p className="text-sm text-muted-foreground">
            {ciclos.length === 0
              ? "Todavía no hay ciclos."
              : `${enPlural("ciclos", ciclos.length)}. Son globales: aplican a todas las sedes.`}
          </p>
        </div>
        <Button onClick={() => setFormulario({ ciclo: null })}>
          <PlusIcon aria-hidden="true" />
          Nuevo ciclo
        </Button>
      </header>

      {error ? <AvisoError error={error} alReintentar={() => void recargar()} /> : null}

      {!error && cargando && ciclos.length === 0 ? (
        <div className="flex flex-col gap-2">
          <Skeleton className="h-9 w-full" />
          <Skeleton className="h-9 w-full" />
          <Skeleton className="h-9 w-full" />
        </div>
      ) : null}

      {!error && !cargando && ciclos.length === 0 ? (
        <EmptyState
          titulo="Todavía no hay ciclos"
          descripcion="Los ciclos son los periodos en que se imparten los grupos. Son globales: valen para todas las sedes."
          icono={<CalendarRangeIcon aria-hidden="true" />}
          accion={
            <Button variant="outline" onClick={() => setFormulario({ ciclo: null })}>
              <PlusIcon aria-hidden="true" />
              Nuevo ciclo
            </Button>
          }
        />
      ) : null}

      {ciclos.length > 0 ? (
        <div className="overflow-hidden rounded-lg border">
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>Ciclo</TableHead>
                <TableHead>Duración</TableHead>
                <TableHead>Inicio</TableHead>
                <TableHead>Fin</TableHead>
                <TableHead>Estado</TableHead>
                <TableHead className="text-right">Acciones</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {ciclos.map(({ ciclo, estado, porDefecto }) => (
                <TableRow key={ciclo.id}>
                  <TableCell>
                    <div className="flex flex-col">
                      <span className="font-medium">{ciclo.nombre}</span>
                      {porDefecto ? (
                        <span className="text-xs text-muted-foreground">Es el ciclo que se toma al abrir un grupo.</span>
                      ) : null}
                    </div>
                  </TableCell>
                  <TableCell>{etiquetaDuracion(ciclo.duracion)}</TableCell>
                  <TableCell className="tabular-nums">{formatearFecha(String(ciclo.fechaInicio))}</TableCell>
                  <TableCell className="tabular-nums">{formatearFecha(String(ciclo.fechaFin))}</TableCell>
                  <TableCell>
                    <Badge variant={VARIANTE_ESTADO[estado] ?? "outline"}>{etiquetaEstado(estado)}</Badge>
                  </TableCell>
                  <TableCell>
                    <div className="flex justify-end gap-1">
                      <Button variant="outline" size="sm" onClick={() => void exportar(ciclo)} disabled={exportando !== null}>
                        {exportando === ciclo.id ? (
                          <Loader2Icon className="animate-spin" aria-hidden="true" />
                        ) : (
                          <FileSpreadsheetIcon aria-hidden="true" />
                        )}
                        Exportar a Excel
                      </Button>
                      <Button
                        variant="ghost"
                        size="icon-sm"
                        aria-label={`Editar el ciclo ${ciclo.nombre}`}
                        onClick={() => setFormulario({ ciclo })}
                      >
                        <PencilIcon aria-hidden="true" />
                      </Button>
                      <Button
                        variant="ghost"
                        size="icon-sm"
                        className="text-destructive hover:text-destructive"
                        aria-label={`Eliminar el ciclo ${ciclo.nombre}`}
                        onClick={() => setAEliminar(ciclo)}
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
        <CicloFormDialog
          key={formulario.ciclo?.id ?? "nuevo"}
          ciclo={formulario.ciclo}
          duracionPorDefecto={duracionPorDefecto}
          alCerrar={() => setFormulario(null)}
          alGuardar={() => {
            setFormulario(null)
            // El estado y el ciclo por defecto los calcula el backend: se
            // vuelve a pedir la lista.
            void recargar()
          }}
        />
      ) : null}

      {aEliminar ? (
        <ConfirmDialog
          abierto
          titulo={`Eliminar el ciclo «${aEliminar.nombre}»`}
          descripcion="Solo se puede borrar un ciclo que ya no tiene grupos. No se puede deshacer."
          alCerrar={() => setAEliminar(null)}
          alConfirmar={async () => {
            await CiclosService.Eliminar(aEliminar.id)
            toast.success(`Ciclo «${aEliminar.nombre}» eliminado`)
            void recargar()
          }}
        />
      ) : null}
    </div>
  )
}
