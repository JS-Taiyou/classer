import { useEffect, useState } from "react"

const CONSULTA = "(prefers-color-scheme: dark)"

// useSistemaOscuro dice si el sistema usa el tema oscuro, y se entera si
// cambia mientras la aplicación está abierta.
export function useSistemaOscuro(): boolean {
  const [oscuro, setOscuro] = useState(() => window.matchMedia(CONSULTA).matches)

  useEffect(() => {
    const consulta = window.matchMedia(CONSULTA)
    const alCambiar = (e: MediaQueryListEvent) => setOscuro(e.matches)
    consulta.addEventListener("change", alCambiar)
    return () => consulta.removeEventListener("change", alCambiar)
  }, [])

  return oscuro
}
