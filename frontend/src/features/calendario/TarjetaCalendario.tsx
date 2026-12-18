import { useState } from "react"
import { CalendariosService, CiclosService, type FiltroCalendario } from "@/lib/api"
import type { ColorearPor } from "@/lib/calendario"
import { useCarga } from "@/hooks/useCarga"
import { SelectorDeCiclo } from "@/components/calendario/SelectorDeCiclo"
import { Card, CardAction, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { CuerpoDelCalendario } from "@/features/calendario/CuerpoDelCalendario"

interface TarjetaCalendarioProps {
  // filtro acota las clases; el ciclo se elige en la propia tarjeta.
  filtro: Partial<Omit<FiltroCalendario, "cicloId">>
  colorear: ColorearPor
  titulo: string
  descripcion: string
}

// TarjetaCalendario es el calendario dentro de una ficha. Empieza con el ciclo
// que se toma por defecto y deja cambiarlo ahí mismo.
export function TarjetaCalendario({ filtro, colorear, titulo, descripcion }: TarjetaCalendarioProps) {
  const [cicloElegido, setCicloElegido] = useState("")
  const { datos: ciclos } = useCarga(() => CiclosService.Listar(), [])
  const { datos: calendario, cargando, error, recargar } = useCarga(
    () =>
      CalendariosService.Ver({ sedeId: "", materiaId: "", profesorId: "", gruposIds: [], ...filtro, cicloId: cicloElegido }),
    [filtro.sedeId, filtro.materiaId, filtro.profesorId, filtro.gruposIds?.join(","), cicloElegido],
  )

  return (
    <Card>
      <CardHeader>
        <CardTitle>{titulo}</CardTitle>
        <CardDescription>{descripcion}</CardDescription>
        {calendario ? (
          <CardAction>
            <SelectorDeCiclo
              ciclos={ciclos ?? []}
              valor={cicloElegido || calendario.ciclo.id}
              alCambiar={setCicloElegido}
              className="w-56"
            />
          </CardAction>
        ) : null}
      </CardHeader>
      <CardContent>
        <CuerpoDelCalendario
          calendario={calendario}
          cargando={cargando}
          error={error}
          colorear={colorear}
          alReintentar={() => void recargar()}
          altoMaximo="28rem"
          vacio={{
            titulo: `Sin clases en «${calendario?.ciclo.nombre ?? ""}»`,
            descripcion: "Este ciclo no tiene clases que mostrar. Elige otro ciclo.",
          }}
        />
      </CardContent>
    </Card>
  )
}
