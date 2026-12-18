import { RouterProvider } from "react-router"
import { router } from "@/app/router"
import { AppProvider } from "@/app/EstadoApp"

function App() {
  return (
    <AppProvider>
      <RouterProvider router={router} />
    </AppProvider>
  )
}

export default App
