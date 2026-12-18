// El calendario semanal: qué horas abarca, cómo se acomodan las clases que se
// pisan y con qué color y qué texto se pinta cada una. Todo es puro.
import type { ClaseDelCalendario, Semana } from "@/lib/api"
import { finDeBloque, formatearHorario } from "@/lib/horario"

// ColorearPor es el criterio con que se colorean las clases del calendario.
export type ColorearPor = "materia" | "profesor" | "sede"

export const COLOREAR_POR: ReadonlyArray<{ value: ColorearPor; label: string }> = [
  { value: "materia", label: "Materia" },
  { value: "profesor", label: "Profesor" },
  { value: "sede", label: "Sede" },
]

// COLOR_SIN_ASIGNAR es el de las clases sin profesor cuando se colorea por
// profesor.
export const COLOR_SIN_ASIGNAR = "var(--muted-foreground)"

// TramoOcupado es lo que una clase ocupa en su día, descanso incluido.
export interface TramoOcupado {
  dia: number
  inicio: number
  fin: number
}

export const tramoDeClase = (clase: ClaseDelCalendario): TramoOcupado => ({
  dia: clase.bloque.diaSemana,
  inicio: clase.bloque.inicioMin,
  fin: finDeBloque(clase.bloque),
})

// repartir acomoda lado a lado los tramos que se pisan en un mismo día, para
// que se vean todos: cada uno va a la primera pista libre cuando empieza, y
// los que están abiertos a la vez se reparten el ancho. Devuelve, en el mismo
// orden que recibió, a qué fracción del ancho va cada tramo.
export function repartir(tramos: readonly TramoOcupado[]): Array<{ izquierda: number; ancho: number }> {
  const porInicio = tramos.map((_, i) => i).sort((a, b) => tramos[a].inicio - tramos[b].inicio || tramos[a].fin - tramos[b].fin)
  const finDePista: number[] = []
  const pista = new Array<number>(tramos.length)
  for (const i of porInicio) {
    let libre = finDePista.findIndex((fin) => fin <= tramos[i].inicio)
    if (libre === -1) {
      libre = finDePista.length
      finDePista.push(0)
    }
    finDePista[libre] = tramos[i].fin
    pista[i] = libre
  }
  return tramos.map((tramo, i) => {
    const abiertas = new Set<number>()
    tramos.forEach((otra, j) => {
      if (otra.inicio < tramo.fin && tramo.inicio < otra.fin) abiertas.add(pista[j])
    })
    const pistas = [...abiertas].sort((a, b) => a - b)
    return { izquierda: pistas.indexOf(pista[i]) / pistas.length, ancho: 1 / pistas.length }
  })
}

// rangoDeHoras abarca todas las clases con una hora de aire, y nunca menos
// de 7 a 21. Las horas caen en punto.
export function rangoDeHoras(tramos: readonly TramoOcupado[]): { desde: number; hasta: number } {
  const primeras = tramos.map((tramo) => tramo.inicio)
  const ultimas = tramos.map((tramo) => tramo.fin)
  return {
    desde: Math.max(0, Math.floor(Math.min(8 * 60, ...primeras) / 60) * 60 - 60),
    hasta: Math.min(1440, Math.ceil(Math.max(20 * 60, ...ultimas) / 60) * 60 + 60),
  }
}

// coloresDe da el color de cada materia, profesor o sede de la semana, según
// el criterio. Los colores los resuelve el backend.
export function coloresDe(semana: Semana, colorear: ColorearPor): Record<string, string> {
  const colores: Record<string, string> = {}
  if (colorear === "materia") {
    for (const clase of semana.clases ?? []) colores[clase.materiaId] = clase.materiaColor
  } else if (colorear === "profesor") {
    for (const horas of semana.porProfesor ?? []) colores[horas.profesorId] = horas.color
  } else {
    for (const sede of semana.sedes ?? []) colores[sede.sedeId] = sede.color
  }
  return colores
}

// EntradaDeLeyenda es una línea de la leyenda: color, nombre y horas de clase.
export interface EntradaDeLeyenda {
  id: string
  nombre: string
  color: string
  minutos: number
}

// leyendaDe son las entradas de la leyenda según el criterio de color. Las
// horas son las de los grupos que pasa el filtro, no las de las clases que
// solo se dibujan por una colisión.
export function leyendaDe(semana: Semana, colorear: ColorearPor): EntradaDeLeyenda[] {
  const colores = coloresDe(semana, colorear)
  if (colorear === "materia") {
    return (semana.porMateria ?? []).map(({ materia, minutos }) => ({
      id: materia.id,
      nombre: materia.nombre,
      color: colores[materia.id] ?? "",
      minutos,
    }))
  }
  if (colorear === "profesor") {
    return (semana.porProfesor ?? []).map(({ profesorId, nombre, minutos, color }) => ({ id: profesorId, nombre, color, minutos }))
  }
  return (semana.sedes ?? []).map(({ sedeId, nombre, minutos, color }) => ({ id: sedeId, nombre, color, minutos }))
}

// colorDeClase es el color con que se pinta la clase según el criterio.
export function colorDeClase(clase: ClaseDelCalendario, colores: Record<string, string>, colorear: ColorearPor): string {
  switch (colorear) {
    case "materia":
      return clase.materiaColor
    case "profesor":
      return clase.profesorId ? (colores[clase.profesorId] ?? "") : COLOR_SIN_ASIGNAR
    case "sede":
      return colores[clase.sedeId] ?? ""
  }
}

// textoDeClase son las dos líneas que lleva la clase dibujada: qué la
// identifica según el criterio de color, y quién la da o dónde.
export function textoDeClase(clase: ClaseDelCalendario, colorear: ColorearPor): { titulo: string; subtitulo: string } {
  const quien = clase.profesorNombre || clase.sedeNombre
  switch (colorear) {
    case "materia":
      return { titulo: clase.grupoNombre, subtitulo: quien }
    case "profesor":
      return { titulo: clase.profesorNombre || "Sin profesor", subtitulo: clase.materiaNombre }
    case "sede":
      return { titulo: clase.grupoNombre, subtitulo: clase.profesorNombre || clase.sedeNombre }
  }
}

// detalleDeClase describe la clase para su aviso emergente. Las clases que se
// pisen dicen que están en colisión, y las de otro ciclo, a cuál pertenecen.
export function detalleDeClase(clase: ClaseDelCalendario, cicloNombre: string): string {
  const partes = [formatearHorario(clase.bloque.diaSemana, clase.bloque.inicioMin, finDeBloque(clase.bloque))]
  if (clase.soloPorColision && clase.cicloNombre && clase.cicloNombre !== cicloNombre) {
    partes.push(`Ciclo ${clase.cicloNombre}`)
  }
  partes.push(clase.grupoNombre, clase.materiaNombre, clase.profesorNombre, clase.sedeNombre, clase.aulaNombre)
  if (clase.enColision) {
    partes.push("Se pisa con otra clase de este profesor")
  }
  return partes.filter(Boolean).join(" · ")
}

// rutaAlCalendario arma la dirección del calendario con los filtros dados. Los
// vacíos no se ponen.
export function rutaAlCalendario(filtro: { cicloId?: string; sedeId?: string; materiaId?: string; profesorId?: string; gruposIds?: string[] }): string {
  const parametros = new URLSearchParams()
  const poner = (clave: string, valor: string | undefined) => {
    if (valor) parametros.set(clave, valor)
  }
  poner("ciclo", filtro.cicloId)
  poner("sede", filtro.sedeId)
  poner("materia", filtro.materiaId)
  poner("profesor", filtro.profesorId)
  poner("grupos", filtro.gruposIds?.filter(Boolean).join(","))
  const busqueda = parametros.toString()
  return busqueda ? `/calendario?${busqueda}` : "/calendario"
}
