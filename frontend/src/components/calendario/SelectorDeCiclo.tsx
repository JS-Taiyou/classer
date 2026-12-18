import { type CicloConEstado, etiquetaEstado, VARIANTE_ESTADO } from "@/lib/api"
import { cn } from "cn"
import { Badge } from "@/components/ui/badge"
import { Select, SelectContent, SelectGroup, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select"

interface SelectorDeCicloProps {
  ciclos: CicloConEstado[]
  // valor es el ciclo elegido; vacío mientras no se sabe cuál se muestra.
  valor: string
  alCambiar: (cicloId: string) => void
  // etiqueta, si se da, va encima del selector como en los demás filtros.
  etiqueta?: string
  className?: string
}

// SelectorDeCiclo elige un ciclo de la lista, cada uno con su estado. Lo usan
// el calendario y las listas de grupos por ciclo.
export function SelectorDeCiclo({ ciclos, valor, alCambiar, etiqueta, className }: SelectorDeCicloProps) {
  return (
    <div className={cn("flex flex-col gap-1", className)}>
      {etiqueta ? <span className="text-xs font-medium text-muted-foreground">{etiqueta}</span> : null}
      <Select
        // El nombre basta como etiqueta de cada opción: el estado se muestra junto a él.
        items={ciclos.map((c) => ({ value: c.ciclo.id, label: c.ciclo.nombre }))}
        value={valor}
        onValueChange={(v) => alCambiar(v ?? "")}
      >
        <SelectTrigger size="sm" className="w-full" aria-label={etiqueta ?? "Ciclo"}>
          <SelectValue />
        </SelectTrigger>
        <SelectContent>
          <SelectGroup>
            {ciclos.map((c) => (
              <SelectItem key={c.ciclo.id} value={c.ciclo.id}>
                {c.ciclo.nombre}
                <Badge variant={VARIANTE_ESTADO[c.estado] ?? "outline"}>{etiquetaEstado(c.estado)}</Badge>
              </SelectItem>
            ))}
          </SelectGroup>
        </SelectContent>
      </Select>
    </div>
  )
}
