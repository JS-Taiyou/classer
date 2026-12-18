import { useCallback, useEffect, useRef, useState } from "react"
import { aErrorApi, ErrorApi } from "@/lib/api"

// useCarga ejecuta una función de carga del backend y expone el resultado, el
// estado de carga y el error. Vuelve a cargar cuando cambian las dependencias,
// que deben pasarse en el mismo orden en cada render.
export function useCarga<T>(cargar: () => Promise<T>, dependencias: unknown[]) {
  const [datos, setDatos] = useState<T | null>(null)
  const [cargando, setCargando] = useState(true)
  const [error, setError] = useState<ErrorApi | null>(null)
  // El contador evita aplicar el resultado de una carga que quedó obsoleta.
  const version = useRef(0)

  const recargar = useCallback(async () => {
    const miVersion = ++version.current
    setCargando(true)
    try {
      const resultado = await cargar()
      if (miVersion !== version.current) return
      setDatos(resultado)
      setError(null)
    } catch (e) {
      if (miVersion !== version.current) return
      setError(aErrorApi(e))
    } finally {
      if (miVersion === version.current) setCargando(false)
    }
    // `cargar` se recrea en cada render de la página: se estabiliza con las
    // dependencias, que son las que de verdad deciden cuándo recargar.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, dependencias)

  useEffect(() => {
    void recargar()
  }, [recargar])

  return { datos, cargando, error, recargar, fijarDatos: setDatos }
}
