import { useState } from "react"
import { CalendarRangeIcon, FileSpreadsheetIcon, Loader2Icon, PlusIcon } from "lucide-react"
import { aErrorApi, CiclosService, etiquetaDuracion, etiquetaEstado, type Ciclo } from "@/lib/api"
import { TIPO_XLSX, descargarArchivo } from "@/lib/archivos"
import { formatearFecha } from "@/lib/texto"
import { useCarga } from "@/hooks/useCarga"
import { AvisoError } from "@/components/AvisoError"
import { EmptyState } from "@/components/EmptyState"
import { ProximoHito } from "@/components/ProximoHito"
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

// VARIANTE_ESTADO es el aspecto de la insignia de cada estado del ciclo.
const VARIANTE_ESTADO: Record<string, "default" | "secondary" | "outline"> = {
  activo: "default",
  programado: "secondary",
  finalizado: "outline",
}

// CiclosPage lista los ciclos, que son globales, con su estado y la exportación
// a Excel de cada uno.
export function CiclosPage() {
  const { datos, cargando, error, recargar } = useCarga(() => CiclosService.Listar(), [])
  // exportando es el identificador del ciclo que se está exportando.
  const [exportando, setExportando] = useState<string | null>(null)

  const ciclos = datos ?? []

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
              : `${ciclos.length} ${ciclos.length === 1 ? "ciclo" : "ciclos"}. Son globales: aplican a todas las sedes.`}
          </p>
        </div>
        <ProximoHito>
          <Button disabled>
            <PlusIcon aria-hidden="true" />
            Nuevo ciclo
          </Button>
        </ProximoHito>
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
            <ProximoHito>
              <Button variant="outline" disabled>
                <PlusIcon aria-hidden="true" />
                Nuevo ciclo
              </Button>
            </ProximoHito>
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
                  <TableCell className="tabular-nums">{formatearFecha(ciclo.fechaInicio)}</TableCell>
                  <TableCell className="tabular-nums">{formatearFecha(ciclo.fechaFin)}</TableCell>
                  <TableCell>
                    <Badge variant={VARIANTE_ESTADO[estado] ?? "outline"}>{etiquetaEstado(estado)}</Badge>
                  </TableCell>
                  <TableCell>
                    <div className="flex justify-end">
                      <Button variant="outline" size="sm" onClick={() => void exportar(ciclo)} disabled={exportando !== null}>
                        {exportando === ciclo.id ? (
                          <Loader2Icon className="animate-spin" aria-hidden="true" />
                        ) : (
                          <FileSpreadsheetIcon aria-hidden="true" />
                        )}
                        Exportar a Excel
                      </Button>
                    </div>
                  </TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        </div>
      ) : null}
    </div>
  )
}
