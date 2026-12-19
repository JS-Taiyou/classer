import { RouterProvider } from "react-router"
import { router } from "@/app/router"
import { AppProvider } from "@/app/EstadoApp"
import { TemaProvider } from "@/app/TemaApp"
import type { Tema } from "@/lib/api"

// temaInicial es el tema que Go tenía guardado cuando arrancó la aplicación.
function App({ temaInicial }: { temaInicial: Tema }) {
  return (
    <AppProvider>
      <TemaProvider inicial={temaInicial}>
        <RouterProvider router={router} />
      </TemaProvider>
    </AppProvider>
  )
}

export default App
