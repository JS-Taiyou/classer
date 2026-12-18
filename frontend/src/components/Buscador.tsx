import { SearchIcon } from "lucide-react"
import { InputGroup, InputGroupAddon, InputGroupInput } from "@/components/ui/input-group"

// Buscador es el campo de búsqueda de cada lista. Filtra al escribir, sin
// distinguir acentos ni mayúsculas (lo hace quien recibe el texto).
export function Buscador({
  valor,
  alCambiar,
  placeholder = "Buscar…",
  className,
}: {
  valor: string
  alCambiar: (valor: string) => void
  placeholder?: string
  className?: string
}) {
  return (
    <InputGroup className={className}>
      <InputGroupAddon>
        <SearchIcon aria-hidden="true" />
      </InputGroupAddon>
      <InputGroupInput
        type="search"
        value={valor}
        onChange={(e) => alCambiar(e.target.value)}
        placeholder={placeholder}
        aria-label={placeholder}
      />
    </InputGroup>
  )
}
