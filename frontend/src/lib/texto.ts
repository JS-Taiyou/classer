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

// horaDeInput da la hora como la exige un campo de hora (input type="time"):
// "08:00", con el cero a la izquierda; sin él el campo se ve vacío.
export function horaDeInput(minutos: number): string {
  const m = ((minutos % 1440) + 1440) % 1440
  return `${String(Math.floor(m / 60)).padStart(2, "0")}:${String(m % 60).padStart(2, "0")}`
}

// minutosDeHora interpreta una hora "HH:MM" (la de un campo de hora) como
// minutos desde medianoche. Devuelve null si está vacía o no es una hora.
export function minutosDeHora(hora: string): number | null {
  const m = /^(\d{1,2}):(\d{2})$/.exec(hora.trim())
  if (!m) return null
  const horas = Number(m[1])
  const minutos = Number(m[2])
  if (horas > 23 || minutos > 59) return null
  return horas * 60 + minutos
}

// fechaDeHoy es la fecha local de hoy como AAAA-MM-DD, el formato que usan los
// campos de fecha y el backend.
export function fechaDeHoy(): string {
  const hoy = new Date()
  const mes = String(hoy.getMonth() + 1).padStart(2, "0")
  const dia = String(hoy.getDate()).padStart(2, "0")
  return `${hoy.getFullYear()}-${mes}-${dia}`
}
