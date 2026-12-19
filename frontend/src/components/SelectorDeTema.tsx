import { MonitorIcon, MoonIcon, SunIcon, type LucideIcon } from "lucide-react"
import { Button } from "@/components/ui/button"
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuRadioGroup,
  DropdownMenuRadioItem,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu"
import { Tooltip, TooltipContent, TooltipTrigger } from "@/components/ui/tooltip"
import { Tema } from "@/lib/api"
import { useTema } from "@/app/TemaApp"

interface OpcionDeTema {
  tema: Tema
  etiqueta: string
  icono: LucideIcon
}

// OPCIONES es lo que ofrece el menú, en su orden.
const OPCIONES: ReadonlyArray<OpcionDeTema> = [
  { tema: Tema.TemaClaro, etiqueta: "Claro", icono: SunIcon },
  { tema: Tema.TemaOscuro, etiqueta: "Oscuro", icono: MoonIcon },
  { tema: Tema.TemaSistema, etiqueta: "Sistema", icono: MonitorIcon },
]

// SelectorDeTema es el control con el que se elige el tema. El botón muestra el
// que está en uso; el menú, cuál está elegido.
export function SelectorDeTema() {
  const { tema, efectivo, elegir } = useTema()
  const Icono = efectivo === "oscuro" ? MoonIcon : SunIcon

  return (
    <DropdownMenu>
      <Tooltip>
        <TooltipTrigger
          render={
            <DropdownMenuTrigger render={<Button variant="ghost" size="icon-sm" aria-label="Tema" />} />
          }
        >
          <Icono aria-hidden="true" />
        </TooltipTrigger>
        <TooltipContent side="bottom">Tema</TooltipContent>
      </Tooltip>
      <DropdownMenuContent align="end" className="min-w-44">
        <DropdownMenuRadioGroup value={tema} onValueChange={(valor: Tema) => void elegir(valor)}>
          {OPCIONES.map(({ tema: opcion, etiqueta, icono: IconoDeOpcion }) => (
            // closeOnSelect porque una opción tipo radio deja el menú abierto
            // para ver el cambio: aquí conviene que se cierre al elegir.
            <DropdownMenuRadioItem key={opcion} value={opcion} closeOnSelect>
              <IconoDeOpcion aria-hidden="true" />
              {etiqueta}
            </DropdownMenuRadioItem>
          ))}
        </DropdownMenuRadioGroup>
      </DropdownMenuContent>
    </DropdownMenu>
  )
}
