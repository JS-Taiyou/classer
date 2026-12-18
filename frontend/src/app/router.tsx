import { createHashRouter, Navigate } from "react-router"
import { AppLayout } from "@/app/AppLayout"
import { ConfiguracionPage } from "@/features/configuracion/ConfiguracionPage"
import { CiclosPage } from "@/features/ciclos/CiclosPage"
import { MateriaDetailPage } from "@/features/materias/MateriaDetailPage"
import { MateriasPage } from "@/features/materias/MateriasPage"
import { PorHacerPage } from "@/features/PorHacerPage"
import { ProfesorDetailPage } from "@/features/profesores/ProfesorDetailPage"
import { ProfesoresPage } from "@/features/profesores/ProfesoresPage"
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
      { path: "profesores", Component: ProfesoresPage },
      { path: "profesores/:id", Component: ProfesorDetailPage },
      { path: "materias", Component: MateriasPage },
      { path: "materias/:id", Component: MateriaDetailPage },
      { path: "ciclos", Component: CiclosPage },
      // Grupos, Calendario y Búsqueda avanzada son hitos posteriores (H2–H4).
      { path: "grupos", Component: () => <PorHacerPage titulo="Grupos" /> },
      { path: "calendario", Component: () => <PorHacerPage titulo="Calendario" /> },
      { path: "busqueda", Component: () => <PorHacerPage titulo="Búsqueda avanzada" /> },
      { path: "configuracion", Component: ConfiguracionPage },
      { path: "*", element: <Navigate to="/sedes" replace /> },
    ],
  },
])
