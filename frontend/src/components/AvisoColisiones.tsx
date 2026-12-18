import { useEffect, useState } from "react"
import { useLocation, useNavigate } from "react-router"
import { ArrowRightIcon, TriangleAlertIcon } from "lucide-react"
import { GruposService, type Colision } from "@/lib/api"
import { clasesDe, cuandoDe, contarColisiones, describirClase, porProfesor } from "@/lib/colisiones"
import { CAMBIO_DE_HORARIO } from "@/lib/eventos"
import { useCarga } from "@/hooks/useCarga"
import { Button } from "@/components/ui/button"
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from "@/components/ui/dialog"

// LISTADOS son las vistas generales donde se muestra el aviso.
const LISTADOS = ["/sedes", "/profesores", "/materias", "/ciclos", "/grupos", "/calendario"]

// COLISIONES_DE_MUESTRA es cuántos choques se muestran por profesor en el
// listado: con pocos se ve a más profesores de un vistazo.
const COLISIONES_DE_MUESTRA = 2

// AvisoColisiones es el aviso de las colisiones sin resolver: una franja con la
// cantidad y un botón que abre el listado de profesores en esa situación. De
// ahí se llega a la ficha de cada profesor para corregir sus clases.
export function AvisoColisiones() {
  const { pathname } = useLocation()
  const navigate = useNavigate()
  const visible = LISTADOS.includes(pathname)
  // En las páginas donde no se muestra no se consulta nada. Se vuelve a
  // consultar al cambiar de página: corregir un grupo se nota al volver.
  // Mientras carga se sigue viendo la cantidad anterior, sin parpadeos.
  const { datos, error, recargar } = useCarga(
    () => (visible ? GruposService.ColisionesSinResolver() : Promise.resolve<Colision[] | null>(null)),
    [visible, pathname],
  )
  const [listadoAbierto, setListadoAbierto] = useState(false)

  useEffect(() => {
    if (!visible) return
    const oirCambio = () => void recargar()
    window.addEventListener(CAMBIO_DE_HORARIO, oirCambio)
    return () => window.removeEventListener(CAMBIO_DE_HORARIO, oirCambio)
  }, [visible, recargar])

  if (!visible || error || datos === null) return null
  const colisiones = datos
  if (colisiones.length === 0) return null

  const verProfesor = (profesorId: string) => {
    setListadoAbierto(false)
    navigate(`/profesores/${profesorId}`)
  }

  return (
    <>
      <div
        role="alert"
        className="mb-4 flex flex-wrap items-center gap-x-3 gap-y-2 rounded-lg border border-amber-600/40 bg-amber-600/10 px-4 py-2.5 text-sm text-amber-700 dark:text-amber-400"
      >
        <TriangleAlertIcon aria-hidden="true" className="size-4 shrink-0" />
        <p className="font-medium">{contarColisiones(colisiones.length)} sin resolver</p>
        <p className="text-muted-foreground">Hay clases del mismo profesor que se pisan.</p>
        <span className="flex-1" />
        <Button
          size="sm"
          variant="outline"
          className="border-amber-600/50 bg-background text-amber-800 hover:bg-amber-600/15 hover:text-amber-800 dark:text-amber-300 dark:hover:text-amber-300"
          onClick={() => setListadoAbierto(true)}
        >
          Solucionar
          <ArrowRightIcon aria-hidden="true" />
        </Button>
      </div>

      <Dialog open={listadoAbierto} onOpenChange={setListadoAbierto}>
        <DialogContent className="max-h-[calc(100svh-2rem)] overflow-y-auto sm:max-w-xl">
          <DialogHeader>
            <DialogTitle>{contarColisiones(colisiones.length)} sin resolver</DialogTitle>
            <DialogDescription>
              Clases del mismo profesor que se pisan porque sus ciclos se solapan. Entra a la ficha del profesor para
              corregirlas.
            </DialogDescription>
          </DialogHeader>
          <ul className="flex flex-col gap-2">
            {porProfesor(colisiones).map(({ profesorId, nombre, colisiones: suyas }) => (
              <li key={profesorId}>
                <button
                  type="button"
                  onClick={() => verProfesor(profesorId)}
                  className="flex w-full cursor-pointer flex-col gap-1 rounded-lg border p-3 text-left transition-colors hover:border-amber-600/50 hover:bg-amber-600/5"
                >
                  <span className="flex flex-wrap items-center justify-between gap-2">
                    <span className="font-medium">{nombre}</span>
                    <span className="text-sm text-muted-foreground">{contarColisiones(suyas.length)}</span>
                  </span>
                  {/* Dos choques de muestra: el detalle completo está en la ficha. */}
                  {suyas.slice(0, COLISIONES_DE_MUESTRA).map((colision, i) => (
                    <span key={i} className="text-sm text-muted-foreground">
                      <span className="font-medium text-destructive">{cuandoDe(colision)}</span>
                      {": "}
                      {clasesDe(colision).map(describirClase).join(" · ")}
                    </span>
                  ))}
                  {suyas.length > COLISIONES_DE_MUESTRA ? (
                    <span className="text-sm text-muted-foreground">
                      y {suyas.length - COLISIONES_DE_MUESTRA} más en su ficha
                    </span>
                  ) : null}
                  <span className="text-xs text-muted-foreground">Ver la ficha del profesor</span>
                </button>
              </li>
            ))}
          </ul>
        </DialogContent>
      </Dialog>
    </>
  )
}
