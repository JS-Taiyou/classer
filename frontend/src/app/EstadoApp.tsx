import { createContext, useCallback, useContext, useEffect, useMemo, useState, type ReactNode } from "react"
import { aErrorApi, AppService, type EstadoConexion } from "@/lib/api"

interface ValorEstadoApp {
  // estado es null hasta que termina la primera consulta.
  estado: EstadoConexion | null
  error: string | null
  refrescar: () => Promise<void>
}

const ContextoEstadoApp = createContext<ValorEstadoApp | null>(null)

// AppProvider consulta cómo está la base de datos y lo comparte con toda la
// aplicación. Es la puerta que decide entre la pantalla de conexión y la app.
export function AppProvider({ children }: { children: ReactNode }) {
  const [estado, setEstado] = useState<EstadoConexion | null>(null)
  const [error, setError] = useState<string | null>(null)

  const refrescar = useCallback(async () => {
    try {
      setEstado(await AppService.Estado())
      setError(null)
    } catch (e) {
      setError(aErrorApi(e).message)
    }
  }, [])

  useEffect(() => {
    void refrescar()
  }, [refrescar])

  const valor = useMemo(() => ({ estado, error, refrescar }), [estado, error, refrescar])
  return <ContextoEstadoApp.Provider value={valor}>{children}</ContextoEstadoApp.Provider>
}

export function useApp(): ValorEstadoApp {
  const valor = useContext(ContextoEstadoApp)
  if (!valor) throw new Error("useApp debe usarse dentro de AppProvider.")
  return valor
}
