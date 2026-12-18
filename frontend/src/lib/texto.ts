// Utilidades de texto y de formato para mostrar datos del dominio.

// normalizar quita acentos y pasa a minúsculas, para comparar sin fijarse en
// ellos: "José" y "jose" coinciden.
export function normalizar(texto: string): string {
  return texto
    .normalize("NFD")
    .replace(/[\u0300-\u036f]/g, "")
    .toLowerCase()
}

// coincide indica si el texto contiene la búsqueda, ignorando acentos y mayúsculas.
export function coincide(texto: string, busqueda: string): boolean {
  return normalizar(texto).includes(normalizar(busqueda.trim()))
}

const formatoFecha = new Intl.DateTimeFormat("es", { dateStyle: "medium" })

// formatearFecha muestra una fecha AAAA-MM-DD como "1 sep 2026", sin depender
// de la zona horaria: se interpreta como fecha local del día indicado.
export function formatearFecha(fechaIso: string): string {
  const [anio, mes, dia] = fechaIso.split("-").map(Number)
  if (!anio || !mes || !dia) return fechaIso
  return formatoFecha.format(new Date(anio, mes - 1, dia))
}

// formatearHora muestra minutos desde medianoche como "7:00" o "14:30".
export function formatearHora(minutos: number): string {
  const m = ((minutos % 1440) + 1440) % 1440
  return `${Math.floor(m / 60)}:${String(m % 60).padStart(2, "0")}`
}
