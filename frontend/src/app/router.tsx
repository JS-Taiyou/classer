import { createHashRouter, Navigate } from "react-router"
import { AppLayout } from "@/app/AppLayout"
import { ConfiguracionPage } from "@/features/configuracion/ConfiguracionPage"
import { CiclosPage } from "@/features/ciclos/CiclosPage"
import { PorHacerPage } from "@/features/PorHacerPage"
import { SedesPage } from "@/features/sedes/SedesPage"
import { SedeDetailPage } from "@/features/sedes/SedeDetailPage"

// Se usan rutas con hash (#/sedes) porque la interfaz se sirve desde el
// esquema propio de la ventana, donde una ruta profunda no existe como archivo.
export const router = createHashRouter([
  {
    path: "/",
    Component: AppLayout,
    children: [
      { index: true, element: <Navigate to="/sedes" replace /> },
      { path: "sedes", Component: SedesPage },
      { path: "sedes/:id", Component: SedeDetailPage },
      { path: "profesores", Component: () => <PorHacerPage titulo="Profesores" /> },
      { path: "materias", Component: () => <PorHacerPage titulo="Materias" /> },
      { path: "ciclos", Component: CiclosPage },
      { path: "grupos", Component: () => <PorHacerPage titulo="Grupos" /> },
      { path: "calendario", Component: () => <PorHacerPage titulo="Calendario" /> },
      { path: "busqueda", Component: () => <PorHacerPage titulo="Búsqueda avanzada" /> },
      { path: "configuracion", Component: ConfiguracionPage },
      { path: "*", element: <Navigate to="/sedes" replace /> },
    ],
  },
])
