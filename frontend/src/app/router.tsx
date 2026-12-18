import type { ComponentType } from "react"
import { createHashRouter, Navigate } from "react-router"
import { AppLayout } from "@/app/AppLayout"

// pagina carga la vista de una ruta la primera vez que se visita: así cada
// página va en su propio archivo y la primera carga no se trae toda la app.
function pagina(cargar: () => Promise<ComponentType>) {
	return {
		lazy: async () => ({ Component: await cargar() }),
	}
}

// Se usan rutas con hash (#/sedes) porque la interfaz se sirve desde el
// esquema propio de la ventana, donde una ruta profunda no existe como archivo.
export const router = createHashRouter([
	{
		path: "/",
		Component: AppLayout,
		children: [
			{ index: true, element: <Navigate to="/sedes" replace /> },
			{ path: "sedes", ...pagina(async () => (await import("@/features/sedes/SedesPage")).SedesPage) },
			{ path: "sedes/:id", ...pagina(async () => (await import("@/features/sedes/SedeDetailPage")).SedeDetailPage) },
			{ path: "profesores", ...pagina(async () => (await import("@/features/profesores/ProfesoresPage")).ProfesoresPage) },
			{ path: "profesores/:id", ...pagina(async () => (await import("@/features/profesores/ProfesorDetailPage")).ProfesorDetailPage) },
			{ path: "materias", ...pagina(async () => (await import("@/features/materias/MateriasPage")).MateriasPage) },
			{ path: "materias/:id", ...pagina(async () => (await import("@/features/materias/MateriaDetailPage")).MateriaDetailPage) },
			{ path: "ciclos", ...pagina(async () => (await import("@/features/ciclos/CiclosPage")).CiclosPage) },
			{ path: "grupos", ...pagina(async () => (await import("@/features/grupos/GruposPage")).GruposPage) },
			{ path: "grupos/:id", ...pagina(async () => (await import("@/features/grupos/GrupoDetailPage")).GrupoDetailPage) },
			{ path: "grupos/:id/editar", ...pagina(async () => (await import("@/features/grupos/GrupoFormPage")).GrupoFormPage) },
			// El grupo nace en una sede, así que su alta cuelga de la ficha de la sede.
			{ path: "sedes/:sedeId/grupos/nuevo", ...pagina(async () => (await import("@/features/grupos/GrupoFormPage")).GrupoFormPage) },
			{ path: "calendario", ...pagina(async () => (await import("@/features/calendario/CalendarioPage")).CalendarioPage) },
			{ path: "busqueda", ...pagina(async () => (await import("@/features/busqueda/BusquedaPage")).BusquedaPage) },
			{ path: "configuracion", ...pagina(async () => (await import("@/features/configuracion/ConfiguracionPage")).ConfiguracionPage) },
			{ path: "*", element: <Navigate to="/sedes" replace /> },
		],
	},
])
