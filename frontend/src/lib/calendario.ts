// El calendario semanal: qué horas abarca, cómo se acomodan las clases que se
// pisan y con qué color y qué texto se pinta cada una. Todo es puro.
import { ModalidadBloque, type ClaseDelCalendario, type Semana } from "@/lib/api"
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
const COLOR_SIN_ASIGNAR = "var(--muted-foreground)"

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

// QueSeDistingue dice qué conviene repetir en cada tarjeta porque la semana no
// lo da por sabido: el profesor, cuando hay más de uno (o clases sin
// profesor); la sede, cuando hay clases en más de una. En la ficha de un
// profesor todas las clases son suyas y en la de una sede todas son de esa
// sede: repetirlo en cada tarjeta no aporta.
export interface QueSeDistingue {
  profesor: boolean
  sede: boolean
}

// queSeDistingue calcula lo anterior para las clases de una semana.
export function queSeDistingue(clases: readonly ClaseDelCalendario[]): QueSeDistingue {
  return {
    profesor: new Set(clases.map((clase) => clase.profesorId)).size > 1,
    sede: new Set(clases.map((clase) => clase.sedeId)).size > 1,
  }
}

// TextoDeClase es lo que se lee en la clase dibujada: el título, que la
// identifica según el criterio de color, y las líneas de debajo.
export interface TextoDeClase {
  titulo: string
  // lineas son quién la da, y la materia cuando el título es el profesor.
  lineas: string[]
  // sede va al final, después del aula: en una clase de una hora no cabe
  // todo, y el aula importa más que la sede, que también dice la leyenda
  // cuando se colorea por sede.
  sede: string
}

// textoDeClase arma el texto de una clase. Coloreando por profesor, su nombre
// es el título y va siempre.
export function textoDeClase(clase: ClaseDelCalendario, colorear: ColorearPor, distingue: QueSeDistingue): TextoDeClase {
  const profesor = clase.profesorNombre || "Sin profesor"
  const sede = distingue.sede ? clase.sedeNombre : ""
  if (colorear === "profesor") {
    return { titulo: profesor, lineas: [clase.materiaNombre].filter(Boolean), sede }
  }
  return { titulo: clase.grupoNombre, lineas: distingue.profesor ? [profesor] : [], sede }
}

// DetalleDeClase es una línea del aviso de una clase: qué dice y cuánto.
export interface DetalleDeClase {
  etiqueta: string
  valor: string
}

// detallesDeClase describe la clase para su aviso al pasar el puntero. Las de
// otro ciclo dicen a cuál pertenecen; que una clase se pisa con otra se dice
// aparte, con el aviso (ver ClaseDibujada).
export function detallesDeClase(clase: ClaseDelCalendario, cicloNombre: string): DetalleDeClase[] {
  const detalles: DetalleDeClase[] = [
    {
      etiqueta: "Horario",
      valor: formatearHorario(clase.bloque.diaSemana, clase.bloque.inicioMin, finDeBloque(clase.bloque)),
    },
    { etiqueta: "Grupo", valor: clase.grupoNombre },
    { etiqueta: "Materia", valor: clase.materiaNombre },
    { etiqueta: "Profesor", valor: clase.profesorNombre || "Sin profesor" },
    { etiqueta: "Sede", valor: clase.sedeNombre },
    {
      etiqueta: "Lugar",
      valor: clase.bloque.modalidad === ModalidadBloque.ModalidadDistancia ? "A distancia" : clase.aulaNombre,
    },
  ]
  if (clase.soloPorColision && clase.cicloNombre && clase.cicloNombre !== cicloNombre) {
    detalles.push({ etiqueta: "Ciclo", valor: clase.cicloNombre })
  }
  return detalles.filter((detalle) => detalle.valor)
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
