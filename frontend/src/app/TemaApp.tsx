import { createContext, useCallback, useContext, useEffect, useMemo, useState, type ReactNode } from "react"
import { toast } from "@/components/ui/toast"
import { aErrorApi, TemaService, type Tema } from "@/lib/api"
import { aplicarTema, recordarTema, temaEfectivo, type TemaEfectivo } from "@/lib/tema"
import { useSistemaOscuro } from "@/hooks/useSistemaOscuro"

interface ValorTema {
  // tema es el elegido: claro, oscuro o el del sistema.
  tema: Tema
  // efectivo es cómo se ve la interfaz con ese tema, ya resuelto.
  efectivo: TemaEfectivo
  // elegir cambia el tema y pide a Go que lo recuerde.
  elegir: (tema: Tema) => Promise<void>
}

const ContextoTema = createContext<ValorTema | null>(null)

// TemaProvider guarda el tema de la interfaz y lo aplica. inicial es el tema
// que Go tenía guardado cuando arrancó la aplicación.
export function TemaProvider({ inicial, children }: { inicial: Tema; children: ReactNode }) {
  const [tema, setTema] = useState(inicial)
  const sistemaOscuro = useSistemaOscuro()
  const efectivo = temaEfectivo(tema, sistemaOscuro)

  useEffect(() => {
    aplicarTema(efectivo)
  }, [efectivo])

  const elegir = useCallback(async (nuevo: Tema) => {
    // Se aplica de inmediato: guardar no debería verse a simple vista.
    setTema(nuevo)
    try {
      setTema(await TemaService.Guardar(nuevo))
      recordarTema(nuevo)
    } catch (e) {
      toast.warning(`El tema quedó aplicado solo por ahora: ${aErrorApi(e).message}`)
    }
  }, [])

  const valor = useMemo(() => ({ tema, efectivo, elegir }), [tema, efectivo, elegir])
  return <ContextoTema.Provider value={valor}>{children}</ContextoTema.Provider>
}

export function useTema(): ValorTema {
  const valor = useContext(ContextoTema)
  if (!valor) throw new Error("useTema debe usarse dentro de TemaProvider.")
  return valor
}
