import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert"
import { Button } from "@/components/ui/button"
import type { ErrorApi } from "@/lib/api"

// AvisoError muestra un error de backend con la opción de reintentar.
export function AvisoError({ error, alReintentar, titulo = "No se pudo cargar la información" }: { error: ErrorApi; alReintentar?: () => void; titulo?: string }) {
  return (
    <Alert variant="destructive">
      <AlertTitle>{titulo}</AlertTitle>
      <AlertDescription>
        <p>{error.message}</p>
        {alReintentar ? (
          <Button variant="outline" size="sm" className="mt-2" onClick={alReintentar}>
            Reintentar
          </Button>
        ) : null}
      </AlertDescription>
    </Alert>
  )
}
