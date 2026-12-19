import { useEffect, useState } from "react"
import { FileSpreadsheetIcon, Loader2Icon } from "lucide-react"
import {
  aErrorApi,
  type CicloConClases,
  EstadoCiclo,
  ErrorApi,
  etiquetaEstado,
  ProfesoresService,
  VARIANTE_ESTADO,
} from "@/lib/api"
import { descargarArchivo, TIPO_XLSX } from "@/lib/archivos"
import { enPlural } from "@/lib/listas"
import { useCarga } from "@/hooks/useCarga"
import { AvisoError } from "@/components/AvisoError"
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Checkbox } from "@/components/ui/checkbox"
import {
  Dialog,
  DialogClose,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
import { Skeleton } from "@/components/ui/skeleton"
import { toast } from "@/components/ui/toast"

interface DialogoDeExportacionProps {
  profesorId: string
  profesorNombre: string
  alCerrar: () => void
}

// DialogoDeExportacion deja elegir los ciclos del horario de un profesor que
// van al libro de Excel. Los activos vienen marcados y los demás se listan
// aparte, para agregarlos. Hace falta elegir por lo menos uno.
export function DialogoDeExportacion({ profesorId, profesorNombre, alCerrar }: DialogoDeExportacionProps) {
  const { datos: ciclos, cargando, error, recargar } = useCarga(() => ProfesoresService.CiclosDelProfesor(profesorId), [profesorId])
  const [iniciado, setIniciado] = useState(false)
  const [elegidos, setElegidos] = useState<ReadonlySet<string>>(new Set())
  const [exportando, setExportando] = useState(false)
  const [fallo, setFallo] = useState<ErrorApi | null>(null)

  // Al llegar los ciclos se marcan los activos, una sola vez.
  useEffect(() => {
    if (!ciclos || iniciado) return
    setElegidos(new Set(ciclos.filter((c) => c.estado === EstadoCiclo.CicloActivo).map((c) => c.ciclo.id)))
    setIniciado(true)
  }, [ciclos, iniciado])

  const alternar = (cicloId: string) =>
    setElegidos((actuales) => {
      const otros = new Set(actuales)
      if (otros.has(cicloId)) otros.delete(cicloId)
      else otros.add(cicloId)
      return otros
    })

  const exportar = async () => {
    setExportando(true)
    setFallo(null)
    try {
      const resultado = await ProfesoresService.ExportarExcel(profesorId, [...elegidos])
      const titulo = `Horario de ${profesorNombre} exportado`
      if (resultado.ruta) {
        toast.success(titulo, { description: resultado.ruta })
      } else if (resultado.contenidoBase64) {
        // Sin ventana nativa, el navegador descarga el archivo.
        descargarArchivo(resultado.nombreArchivo, resultado.contenidoBase64, TIPO_XLSX)
        toast.success(titulo, { description: resultado.nombreArchivo })
      } else {
        toast.info("Exportación cancelada")
      }
      alCerrar()
    } catch (e) {
      setFallo(aErrorApi(e))
    } finally {
      setExportando(false)
    }
  }

  const cerrar = () => {
    if (!exportando) alCerrar()
  }

  const listos = iniciado && !error
  const activos = ciclos?.filter((c) => c.estado === EstadoCiclo.CicloActivo) ?? []
  // Los que ya terminaron o todavía no empiezan.
  const demas = ciclos?.filter((c) => c.estado !== EstadoCiclo.CicloActivo) ?? []

  return (
    <Dialog
      open
      onOpenChange={(abiertoAhora) => {
        if (!abiertoAhora) cerrar()
      }}
    >
      <DialogContent className="sm:max-w-lg">
        <DialogHeader>
          <DialogTitle>Exportar a Excel</DialogTitle>
          <DialogDescription>
            El horario de {profesorNombre} en los ciclos que elijas. El libro trae una hoja por ciclo, con sus clases por día y por hora.
          </DialogDescription>
        </DialogHeader>

        {cargando || !iniciado ? (
          <div className="flex flex-col gap-2">
            <Skeleton className="h-4 w-32" />
            <Skeleton className="h-10 w-full" />
            <Skeleton className="h-10 w-full" />
          </div>
        ) : null}

        {error ? <AvisoError error={error} alReintentar={() => void recargar()} /> : null}

        {listos ? (
          <div className="flex flex-col gap-4">
            <GrupoDeCiclos
              titulo={activos.length > 0 ? "Ciclos activos" : "Ciclos"}
              descripcion={activos.length > 0 ? "Se incluyen a menos que los quites." : "Hoy no tiene clases en ningún ciclo activo."}
              ciclos={activos}
              elegidos={elegidos}
              alAlternar={alternar}
            />
            {activos.length > 0 ? (
              <GrupoDeCiclos
                titulo="Otros ciclos"
                descripcion={demas.length > 0 ? "Ya terminaron o todavía no empiezan. Marca los que quieras agregar." : "No tiene clases en ningún otro ciclo."}
                ciclos={demas}
                elegidos={elegidos}
                alAlternar={alternar}
              />
            ) : null}
          </div>
        ) : null}

        {elegidos.size === 0 && listos ? <p className="text-sm text-destructive">Elige al menos un ciclo.</p> : null}
        {fallo ? (
          <Alert variant="destructive">
            <AlertTitle>No se pudo exportar</AlertTitle>
            <AlertDescription>{fallo.message}</AlertDescription>
          </Alert>
        ) : null}

        <DialogFooter>
          <DialogClose render={<Button variant="outline" />} disabled={exportando}>
            Cancelar
          </DialogClose>
          <Button onClick={() => void exportar()} disabled={exportando || !listos || elegidos.size === 0}>
            {exportando ? <Loader2Icon className="animate-spin" aria-hidden="true" /> : <FileSpreadsheetIcon aria-hidden="true" />}
            Exportar
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}

interface GrupoDeCiclosProps {
  titulo: string
  // descripcion, si la hay, va debajo del título.
  descripcion?: string
  ciclos: CicloConClases[]
  elegidos: ReadonlySet<string>
  alAlternar: (cicloId: string) => void
}

// GrupoDeCiclos es una lista de ciclos con su casilla, su estado y cuántos
// grupos del profesor tiene cada uno.
function GrupoDeCiclos({ titulo, descripcion, ciclos, elegidos, alAlternar }: GrupoDeCiclosProps) {
  return (
    <section className="flex flex-col gap-2">
      <div className="flex flex-col">
        <h3 className="text-sm font-medium">{titulo}</h3>
        {descripcion ? <p className="text-xs text-muted-foreground">{descripcion}</p> : null}
      </div>
      {ciclos.length > 0 ? (
        <ul className="flex flex-col gap-1.5">
          {ciclos.map(({ ciclo, estado, grupos }) => (
            <li key={ciclo.id}>
              <label className="flex cursor-pointer items-center gap-3 rounded-lg border px-3 py-2 text-sm hover:bg-muted/50">
                <Checkbox checked={elegidos.has(ciclo.id)} onCheckedChange={() => alAlternar(ciclo.id)} />
                <span className="min-w-0 flex-1 truncate">{ciclo.nombre}</span>
                <Badge variant={VARIANTE_ESTADO[estado] ?? "outline"}>{etiquetaEstado(estado)}</Badge>
                <span className="shrink-0 text-xs text-muted-foreground">{enPlural("grupos", grupos)}</span>
              </label>
            </li>
          ))}
        </ul>
      ) : null}
    </section>
  )
}
