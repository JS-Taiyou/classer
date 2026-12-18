import { useApp } from "@/app/EstadoApp"
import { AppShell } from "@/app/AppShell"
import { ConexionScreen } from "@/features/conexion/ConexionScreen"
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert"
import { Button } from "@/components/ui/button"

// AppLayout es la raíz de todas las rutas. Decide qué se ve según el estado de
// la base de datos: un aviso de error, la pantalla de conexión o la aplicación.
export function AppLayout() {
  const { estado, error, refrescar } = useApp()

  if (error) {
    return (
      <main className="mx-auto flex max-w-lg flex-col gap-4 p-8">
        <Alert variant="destructive">
          <AlertTitle>No se pudo consultar el estado de la aplicación</AlertTitle>
          <AlertDescription>{error}</AlertDescription>
        </Alert>
        <Button variant="outline" className="w-fit" onClick={() => void refrescar()}>
          Reintentar
        </Button>
      </main>
    )
  }

  // Hasta tener respuesta del backend no se muestra nada definitivo.
  if (!estado) {
    return (
      <main className="grid min-h-svh place-items-center">
        <p className="text-sm text-muted-foreground">Abriendo Classer…</p>
      </main>
    )
  }

  if (!estado.conectada) {
    return <ConexionScreen />
  }

  return <AppShell />
}
