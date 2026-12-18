// Utilidades para presentar listas.

export interface GrupoDeLista<T> {
  clave: string
  items: T[]
}

// agruparPor reúne en bloques los elementos consecutivos que comparten clave,
// sin reordenarlos: el que llama decide el orden de la lista.
export function agruparPor<T>(items: T[], clave: (item: T) => string): GrupoDeLista<T>[] {
  const grupos: GrupoDeLista<T>[] = []
  for (const item of items) {
    const ultima = grupos[grupos.length - 1]
    if (ultima && ultima.clave === clave(item)) {
      ultima.items.push(item)
    } else {
      grupos.push({ clave: clave(item), items: [item] })
    }
  }
  return grupos
}

// enPlural elige la forma plural de una palabra con un conteo: "1 grupo", "3 grupos".
export function enPlural(palabra: string, conteo: number): string {
  return `${conteo} ${conteo === 1 ? palabra.replace(/s$/, "") : palabra}`
}
