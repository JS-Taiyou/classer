import { useState, type Dispatch, type ReactNode, type SetStateAction } from "react"
import { GruposService, type GrupoEnLista } from "@/lib/api"
import { avisarCambioDeHorario } from "@/lib/eventos"
import { ConfirmDialog } from "@/components/ConfirmDialog"
import { toast } from "@/components/ui/toast"

// useEliminarGrupo maneja el borrado de un grupo desde la lista donde está:
// pide la confirmación, lo borra, lo quita de la lista y avisa del cambio de
// horario. dialogo es el diálogo de confirmación, para pintarlo en la página.
export function useEliminarGrupo(fijarDatos: Dispatch<SetStateAction<GrupoEnLista[] | null>>) {
  const [aEliminar, setAEliminar] = useState<GrupoEnLista | null>(null)

  const confirmarBorrado = async () => {
    if (!aEliminar) return
    await GruposService.Eliminar(aEliminar.resumen.id)
    fijarDatos((actuales) => (actuales ?? []).filter((g) => g.resumen.id !== aEliminar.resumen.id))
    toast.success(`Grupo «${aEliminar.resumen.nombre}» eliminado`)
    // Borrar un grupo puede resolver una colisión: el aviso se vuelve a consultar.
    avisarCambioDeHorario()
  }

  const dialogo: ReactNode = aEliminar ? (
    <ConfirmDialog
      abierto
      titulo={`Eliminar el grupo «${aEliminar.resumen.nombre}»`}
      descripcion="Se borrará el grupo con todo su horario. No se puede deshacer."
      alCerrar={() => setAEliminar(null)}
      alConfirmar={confirmarBorrado}
    />
  ) : null

  return { pedirEliminar: setAEliminar, dialogo }
}
