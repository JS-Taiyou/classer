import { Select, SelectContent, SelectGroup, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select"

// NINGUNO es el valor de la opción que no filtra.
const NINGUNO = "__ninguno__"

interface FiltroSelectProps {
  etiqueta: string
  valor: string
  opciones: ReadonlyArray<{ value: string; label: string }>
  alCambiar: (valor: string) => void
  // etiquetaDeTodos, si se da, añade una opción que no filtra y que se
  // muestra cuando el valor está vacío.
  etiquetaDeTodos?: string
  // deshabilitado apaga el selector; sirve cuando falta un dato previo.
  deshabilitado?: boolean
  className?: string
}

// FiltroSelect es un selector de filtro rápido, con la etiqueta encima y,
// si se pide, una opción que no filtra. Se usa en las listas con varios filtros.
export function FiltroSelect({ etiqueta, valor, opciones, alCambiar, etiquetaDeTodos, deshabilitado = false, className }: FiltroSelectProps) {
  const items = [...(etiquetaDeTodos ? [{ value: NINGUNO, label: etiquetaDeTodos }] : []), ...opciones]
  return (
    <div className={className ?? "flex min-w-40 flex-col gap-1"}>
      <span className="text-xs font-medium text-muted-foreground">{etiqueta}</span>
      <Select
        items={items}
        value={valor === "" && etiquetaDeTodos ? NINGUNO : valor}
        onValueChange={(v) => {
          if (v) alCambiar(etiquetaDeTodos && v === NINGUNO ? "" : v)
        }}
      >
        <SelectTrigger size="sm" className="w-full" aria-label={etiqueta} disabled={deshabilitado}>
          <SelectValue />
        </SelectTrigger>
        <SelectContent>
          <SelectGroup>
            {items.map((opcion) => (
              <SelectItem key={opcion.value} value={opcion.value}>
                {opcion.label}
              </SelectItem>
            ))}
          </SelectGroup>
        </SelectContent>
      </Select>
    </div>
  )
}
