import { useCallback, useEffect, useRef, useState } from "react"
import { aErrorApi, ErrorApi } from "@/lib/api"

// cancelar interrumpe una promesa de las que deja cancelar Wails: la llamada
// se cancela también en el backend. Con una promesa corriente no hace nada.
function cancelar(promesa: unknown) {
  const cancelarLa = (promesa as { cancel?: () => void } | null)?.cancel
  if (typeof cancelarLa === "function") cancelarLa.call(promesa)
}

// useCarga ejecuta una función de carga del backend y expone el resultado, el
// estado de carga y el error. Vuelve a cargar cuando cambian las dependencias,
// que deben pasarse en el mismo orden en cada render. La carga que queda
// obsoleta se cancela, y con ella la consulta en el backend.
export function useCarga<T>(cargar: () => Promise<T>, dependencias: unknown[]) {
  const [datos, setDatos] = useState<T | null>(null)
  const [cargando, setCargando] = useState(true)
  const [error, setError] = useState<ErrorApi | null>(null)
  // El contador evita aplicar el resultado de una carga que quedó obsoleta.
  const version = useRef(0)
  const enCurso = useRef<unknown>(null)

  const recargar = useCallback(async () => {
    const miVersion = ++version.current
    cancelar(enCurso.current)
    setCargando(true)
    try {
      const promesa = cargar()
      enCurso.current = promesa
      const resultado = await promesa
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
    return () => {
      // Lo que sigue en curso ya no tiene quién lo muestre.
      version.current++
      cancelar(enCurso.current)
    }
  }, [recargar])

  return { datos, cargando, error, recargar, fijarDatos: setDatos }
}
