import { useState, type ReactNode } from "react"
import { aErrorApi, describirUso, ErrorApi } from "@/lib/api"
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert"
import { Button } from "@/components/ui/button"
import {
  Dialog,
  DialogClose,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"

interface ConfirmDialogProps {
  abierto: boolean
  titulo: string
  descripcion: ReactNode
  etiquetaConfirmar?: string
  // alConfirmar hace la operación. Si rechaza con un ErrorApi, el diálogo se
  // queda abierto y muestra el motivo; si termina bien, se cierra.
  alConfirmar: () => Promise<void>
  alCerrar: () => void
}

// ConfirmDialog pide confirmación para una acción delicada, normalmente un
// borrado, y explica en el sitio por qué no se pudo hacer.
export function ConfirmDialog({
  abierto,
  titulo,
  descripcion,
  etiquetaConfirmar = "Eliminar",
  alConfirmar,
  alCerrar,
}: ConfirmDialogProps) {
  const [ocupado, setOcupado] = useState(false)
  const [error, setError] = useState<ErrorApi | null>(null)

  const confirmar = async () => {
    setOcupado(true)
    try {
      await alConfirmar()
      alCerrar()
    } catch (e) {
      setError(aErrorApi(e))
    } finally {
      setOcupado(false)
    }
  }

  const cerrar = () => {
    if (ocupado) return
    setError(null)
    alCerrar()
  }

  return (
    <Dialog
      open={abierto}
      onOpenChange={(abiertoAhora) => {
        if (!abiertoAhora) cerrar()
      }}
    >
      <DialogContent>
        <DialogHeader>
          <DialogTitle>{titulo}</DialogTitle>
          <DialogDescription>{descripcion}</DialogDescription>
        </DialogHeader>

        {error ? (
          <Alert variant={error.tipo === "enUso" ? "default" : "destructive"}>
            <AlertTitle>{error.tipo === "enUso" ? "No se puede eliminar" : "Algo salió mal"}</AlertTitle>
            <AlertDescription>
              {error.tipo === "enUso" && Object.keys(error.uso).length > 0
                ? `Se usa en ${describirUso(error.uso)}. Quita primero esas dependencias.`
                : error.message}
            </AlertDescription>
          </Alert>
        ) : null}

        <DialogFooter>
          <DialogClose render={<Button variant="outline" />} disabled={ocupado}>
            Cancelar
          </DialogClose>
          <Button variant="destructive" onClick={() => void confirmar()} disabled={ocupado}>
            {etiquetaConfirmar}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
