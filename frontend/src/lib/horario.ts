// El editor de horario: el estado que captura el usuario y cómo se convierte
// a las clases que guarda el backend. Todo es puro: cada cambio devuelve un
// estado nuevo, sin tocar el que recibe.
// Las reglas son las de §5 y §5.1 de docs/SPEC.md.

import { ModalidadBloque, type BloqueEntrada, type BloqueHorario } from "@/lib/api"
import { formatearHora } from "@/lib/texto"

export const DIAS = [1, 2, 3, 4, 5, 6, 7] as const
export const NOMBRES_DIAS = ["Lunes", "Martes", "Miércoles", "Jueves", "Viernes", "Sábado", "Domingo"]
export const DIAS_CORTOS = ["Lun", "Mar", "Mié", "Jue", "Vie", "Sáb", "Dom"]

// Límites de los controles. El backend admite clases de 15 minutos a 12 horas;
// el editor propone de 30 minutos a 10 horas, que es lo cómodo.
export const DURACION_MIN = 30
export const DURACION_MAX = 600
export const DURACION_PASO = 15
export const DESCANSO_MIN = 5
export const DESCANSO_MAX = 120
export const DESCANSO_PASO = 5
export const CLASE_ANTES_DEL_DESCANSO = 15
export const CLASE_DESPUES_DEL_DESCANSO = 15
export const MINUTOS_POR_DIA = 1440

// PERIODICIDADES son los accesos rápidos de días activos.
export const PERIODICIDADES: ReadonlyArray<{ etiqueta: string; dias: number[] }> = [
  { etiqueta: "Lun–Vie", dias: [1, 2, 3, 4, 5] },
  { etiqueta: "Lun–Sáb", dias: [1, 2, 3, 4, 5, 6] },
  { etiqueta: "Sáb", dias: [6] },
]

// Tramo es una clase semanal tal como se captura: día aparte, que va en la clave.
export interface Tramo {
  inicio: number
  duracion: number
  descanso: number
  // descansoEn son los minutos de clase dados antes de tomar el descanso.
  descansoEn: number
  modalidad: ModalidadBloque
  aulaId: string | null
}

// EstadoHorario es lo que el editor muestra y modifica.
export interface EstadoHorario {
  // dias son los activos, en orden.
  dias: number[]
  // porDia: cada día tiene sus propios horarios. Apagado, una sola fila vale
  // para todos los días.
  porDia: boolean
  // aulaPorDia: la modalidad y el aula se eligen por día. Apagado, valen para
  // todo el grupo.
  aulaPorDia: boolean
  // tramos guarda, por día activo, sus clases en el orden capturado.
  tramos: Record<number, Tramo[]>
}

export const nombreDia = (dia: number) => NOMBRES_DIAS[dia - 1] ?? String(dia)
export const nombreDiaCorto = (dia: number) => DIAS_CORTOS[dia - 1] ?? String(dia)

// mismosDias compara dos listas de días sin fijarse en el orden.
export function mismosDias(a: number[], b: number[]): boolean {
  return a.length === b.length && [...a].sort().every((dia, i) => dia === [...b].sort()[i])
}

export const finDe = (tramo: Tramo) => tramo.inicio + tramo.duracion + tramo.descanso

// finDeBloque es el minuto en que termina una clase ya guardada, descanso
// incluido. Debe coincidir con scheduling.Fin en Go.
export const finDeBloque = (bloque: { inicioMin: number; duracionMin: number; descansoMin: number }) =>
  bloque.inicioMin + bloque.duracionMin + bloque.descansoMin

// formatearHorario nombra un tramo: "Miércoles 7:00 – 9:00".
export const formatearHorario = (dia: number, inicio: number, fin: number) =>
  `${nombreDia(dia)} ${formatearHora(inicio)} – ${formatearHora(fin)}`

export function tramoInicial(): Tramo {
  return { inicio: 7 * 60, duracion: 60, descanso: 0, descansoEn: 0, modalidad: ModalidadBloque.ModalidadAula, aulaId: null }
}

// horarioInicial es el que trae un grupo nuevo: una hora de lunes a viernes.
export function horarioInicial(): EstadoHorario {
  const dias = [1, 2, 3, 4, 5]
  return { dias, porDia: false, aulaPorDia: false, tramos: Object.fromEntries(dias.map((dia) => [dia, [tramoInicial()]])) }
}

// tramoDe convierte una clase guardada al formato del editor.
export function tramoDe(bloque: BloqueHorario): Tramo {
  return {
    inicio: bloque.inicioMin,
    duracion: bloque.duracionMin,
    descanso: bloque.descansoMin,
    descansoEn: bloque.descansoEnMin,
    modalidad: bloque.modalidad,
    aulaId: bloque.aulaId,
  }
}

// desdeBloques reconstruye el estado a partir de las clases guardadas. Enciende
// "por día" solo cuando hace falta: si todos los días tienen el mismo horario,
// se muestra una sola fila. El aula por día necesita una fila por día.
export function desdeBloques(bloques: BloqueHorario[]): EstadoHorario {
  const dias = [...new Set(bloques.map((b) => b.diaSemana))].sort((a, b) => a - b)
  if (dias.length === 0) return horarioInicial()
  const tramos: Record<number, Tramo[]> = {}
  for (const dia of dias) {
    tramos[dia] = bloques
      .filter((b) => b.diaSemana === dia)
      .sort((a, b) => a.inicioMin - b.inicioMin)
      .map(tramoDe)
  }
  const horarios = (dia: number) =>
    JSON.stringify(tramos[dia].map((t) => [t.inicio, t.duracion, t.descanso, t.descansoEn]))
  const aulas = (dia: number) => JSON.stringify(tramos[dia].map((t) => [t.modalidad, t.aulaId]))
  const aulaPorDia = !dias.every((dia) => aulas(dia) === aulas(dias[0]))
  return {
    dias,
    porDia: aulaPorDia || !dias.every((dia) => horarios(dia) === horarios(dias[0])),
    aulaPorDia,
    tramos,
  }
}

// Clase es una entrada del editor ya enumerada: el índice es su posición en la
// lista que recibe el backend, y con él se sabe a qué clase apunta cada
// conflicto o aviso de la revisión.
export interface Clase {
  dia: number
  posicion: number
  tramo: Tramo
  indice: number
}

// clasesDe recorre las clases activas por día y, dentro del día, en el orden
// capturado. Es el mismo orden en que se envían al backend.
export function clasesDe(estado: EstadoHorario): Clase[] {
  const clases: Clase[] = []
  let indice = 0
  for (const dia of estado.dias) {
    estado.tramos[dia]?.forEach((tramo, posicion) => {
      clases.push({ dia, posicion, tramo, indice: indice++ })
    })
  }
  return clases
}

export function aBloques(estado: EstadoHorario): BloqueEntrada[] {
  return clasesDe(estado).map(({ dia, tramo }) => ({
    diaSemana: dia,
    inicioMin: tramo.inicio,
    duracionMin: tramo.duracion,
    descansoMin: tramo.descanso,
    descansoEnMin: tramo.descansoEn,
    modalidad: tramo.modalidad,
    aulaId: tramo.aulaId,
  }))
}

// horasSemanales suma clase y descanso de todas las clases activas.
export function horasSemanales(estado: EstadoHorario): { claseMin: number; descansoMin: number } {
  let claseMin = 0
  let descansoMin = 0
  for (const { tramo } of clasesDe(estado)) {
    claseMin += tramo.duracion
    descansoMin += tramo.descanso
  }
  return { claseMin, descansoMin }
}

function clonar(estado: EstadoHorario): EstadoHorario {
  return {
    dias: [...estado.dias],
    porDia: estado.porDia,
    aulaPorDia: estado.aulaPorDia,
    tramos: Object.fromEntries(Object.entries(estado.tramos).map(([dia, lista]) => [dia, lista.map((t) => ({ ...t }))])),
  }
}

function ordenarDias(dias: number[]): number[] {
  return [...new Set(dias)].sort((a, b) => a - b)
}

// copiarDia aplica las clases de un día a todos los activos.
function copiarDia(estado: EstadoHorario, origen: number) {
  const plantilla = estado.tramos[origen].map((t) => ({ ...t }))
  for (const dia of estado.dias) {
    estado.tramos[dia] = plantilla.map((t) => ({ ...t }))
  }
}

// cambiarDias activa y desactiva días. Un día que se activa toma las clases
// del primer día activo; si no hay ninguno, una clase por defecto.
export function cambiarDias(estado: EstadoHorario, dias: number[]): EstadoHorario {
  const nuevo = clonar(estado)
  const activos = ordenarDias(dias)
  const primerActivo = nuevo.dias.find((dia) => activos.includes(dia)) ?? nuevo.dias[0]
  const plantilla = nuevo.tramos[primerActivo]?.map((t) => ({ ...t })) ?? [tramoInicial()]
  nuevo.dias = activos
  nuevo.tramos = Object.fromEntries(activos.map((dia) => [dia, nuevo.tramos[dia] ? estado.tramos[dia].map((t) => ({ ...t })) : plantilla.map((t) => ({ ...t }))]))
  return nuevo
}

// cambiarTramo modifica una clase. Lo que el editor muestra como "para todos
// los días" se aplica a todos: sin "duración distinta por día", los horarios;
// sin "aula distinta por día", la modalidad y el aula.
export function cambiarTramo(estado: EstadoHorario, dia: number, posicion: number, cambio: Partial<Tramo>): EstadoHorario {
  const nuevo = clonar(estado)
  const esAula = "modalidad" in cambio || "aulaId" in cambio
  const aplicar = (d: number, p: number) => {
    const lista = nuevo.tramos[d]
    if (lista?.[p]) lista[p] = corregir(ajustar({ ...lista[p], ...cambio }, cambio))
  }
  if (!estado.porDia && !esAula) {
    for (const d of estado.dias) aplicar(d, posicion)
  } else if (!estado.aulaPorDia && esAula) {
    for (const d of estado.dias) estado.tramos[d].forEach((_, p) => aplicar(d, p))
  } else {
    aplicar(dia, posicion)
  }
  return nuevo
}

export function cambiarPorDia(estado: EstadoHorario, porDia: boolean): EstadoHorario {
  // El aula por día necesita una fila por día: para compartir el horario, el
  // aula también deja de ser por día.
  if (!porDia && estado.aulaPorDia) return cambiarPorDia(cambiarAulaPorDia(estado, false), false)
  const nuevo = clonar(estado)
  nuevo.porDia = porDia
  // Al apagarlo, todos los días toman las clases del primero.
  if (!porDia) copiarDia(nuevo, nuevo.dias[0])
  return nuevo
}

export function cambiarAulaPorDia(estado: EstadoHorario, aulaPorDia: boolean): EstadoHorario {
  const nuevo = clonar(estado)
  nuevo.aulaPorDia = aulaPorDia
  // Cada día necesita su propia fila para llevar su aula.
  if (aulaPorDia) nuevo.porDia = true
  if (!aulaPorDia) {
    // Al apagarlo, la modalidad y el aula de la primera clase valen para todas.
    const { modalidad, aulaId } = nuevo.tramos[nuevo.dias[0]][0]
    for (const dia of nuevo.dias) {
      nuevo.tramos[dia] = nuevo.tramos[dia].map((t) => ({ ...t, modalidad, aulaId }))
    }
  }
  return nuevo
}

// aplicarATodos copia las clases de un día a los demás días activos.
export function aplicarATodos(estado: EstadoHorario, origen: number): EstadoHorario {
  const nuevo = clonar(estado)
  copiarDia(nuevo, origen)
  return nuevo
}

// agregarClase añade otra clase el día indicado, después de la última. Sin
// "duración distinta por día", la añade a todos los días a la misma hora.
export function agregarClase(estado: EstadoHorario, dia: number): EstadoHorario {
  const nuevo = clonar(estado)
  const agregar = (d: number) => {
    const lista = nuevo.tramos[d]
    const ultima = lista[lista.length - 1]
    const inicio = Math.min(finDe(ultima), MINUTOS_POR_DIA - DURACION_MIN)
    lista.push({ ...tramoInicial(), inicio, modalidad: ultima.modalidad, aulaId: ultima.aulaId })
  }
  if (estado.porDia) {
    agregar(dia)
  } else {
    for (const d of estado.dias) agregar(d)
  }
  return nuevo
}

// quitarClase retira una clase. Cada día conserva al menos una; si retirarla
// dejara algún día sin clases, no se retira.
export function quitarClase(estado: EstadoHorario, dia: number, posicion: number): EstadoHorario {
  const diasAfectados = estado.porDia ? [dia] : estado.dias
  if (diasAfectados.some((d) => estado.tramos[d].length <= 1)) return estado
  const nuevo = clonar(estado)
  for (const d of diasAfectados) {
    nuevo.tramos[d] = nuevo.tramos[d].filter((_, p) => p !== posicion)
  }
  return nuevo
}

// ajustar recorta la clase para que no cruce la medianoche cuando cambia la
// hora de inicio o el descanso. Si ni el mínimo cabe, se deja igual: la
// revisión lo señala.
function ajustar(tramo: Tramo, cambio: Partial<Tramo>): Tramo {
  if (!("inicio" in cambio || "descanso" in cambio) || finDe(tramo) <= MINUTOS_POR_DIA) return tramo
  const duracion = Math.min(tramo.duracion, limiteDuracion(tramo.inicio, tramo.descanso))
  return duracion === tramo.duracion ? tramo : { ...tramo, duracion }
}

// corregir deja una clase coherente: sin descanso no hay posición, y con
// descanso la posición queda entre lo permitido por la regla de los 15 minutos.
export function corregir(tramo: Tramo): Tramo {
  if (tramo.descanso <= 0) return { ...tramo, descanso: 0, descansoEn: 0 }
  const maximo = descansoEnMaximo(tramo.duracion, tramo.descanso)
  if (maximo < CLASE_ANTES_DEL_DESCANSO) return { ...tramo, descanso: 0, descansoEn: 0 }
  if (tramo.descansoEn < CLASE_ANTES_DEL_DESCANSO || tramo.descansoEn > maximo) {
    return { ...tramo, descansoEn: descansoEnSugerido(tramo.duracion, tramo.descanso) }
  }
  return { ...tramo }
}

// descansoEnMaximo es lo más tarde que puede tomarse el descanso: dejando la
// clase mínima después.
export function descansoEnMaximo(duracion: number, descanso: number): number {
  return duracion - descanso - CLASE_DESPUES_DEL_DESCANSO
}

// descansoEnSugerido propone tomar el descanso a la mitad de la clase, en el
// paso del editor y dentro de lo permitido. Debe coincidir con
// scheduling.DescansoEnSugerido en Go.
export function descansoEnSugerido(duracion: number, descanso: number): number {
  const maximo = descansoEnMaximo(duracion, descanso)
  if (descanso <= 0 || maximo < CLASE_ANTES_DEL_DESCANSO) return 0
  const mitad = Math.floor(duracion / 2 / DESCANSO_PASO) * DESCANSO_PASO
  return Math.min(Math.max(mitad, CLASE_ANTES_DEL_DESCANSO), maximo)
}

// limiteDuracion es lo más larga que puede ser la clase sin cruzar la
// medianoche, redondeado al paso del editor.
export function limiteDuracion(inicio: number, descanso: number): number {
  const cabe = Math.floor((MINUTOS_POR_DIA - inicio - descanso) / DURACION_PASO) * DURACION_PASO
  return Math.max(DURACION_MIN, Math.min(DURACION_MAX, cabe))
}

// Segmento es una parte de la clase: clase o descanso, en minutos del día.
export interface Segmento {
  tipo: "clase" | "descanso"
  inicio: number
  fin: number
}

// segmentosDe descompone la clase para dibujarla: clase, descanso y clase.
export function segmentosDe(tramo: Tramo): Segmento[] {
  if (tramo.descanso <= 0) return [{ tipo: "clase", inicio: tramo.inicio, fin: tramo.inicio + tramo.duracion }]
  const corte = tramo.inicio + tramo.descansoEn
  return [
    { tipo: "clase", inicio: tramo.inicio, fin: corte },
    { tipo: "descanso", inicio: corte, fin: corte + tramo.descanso },
    { tipo: "clase", inicio: corte + tramo.descanso, fin: finDe(tramo) },
  ]
}

// describirClase detalla las partes de una clase: "7:00 – 10:00 clase ·
// 10:00 – 10:20 descanso · 10:20 – 12:30 clase". Si no tiene descanso solo
// da el tramo: "15:00 – 16:00".
export function describirClase(tramo: Tramo): string {
  const partes = segmentosDe(tramo)
  if (partes.length === 1) return `${formatearHora(tramo.inicio)} – ${formatearHora(finDe(tramo))}`
  return partes
    .map((parte) => `${formatearHora(parte.inicio)} – ${formatearHora(parte.fin)} ${parte.tipo === "clase" ? "clase" : "descanso"}`)
    .join(" · ")
}

// formatearDuracion muestra minutos como "45 min", "2 h" o "2 h 30 min".
export function formatearDuracion(minutos: number): string {
  const h = Math.floor(minutos / 60)
  const m = minutos % 60
  if (h === 0) return `${m} min`
  return m === 0 ? `${h} h` : `${h} h ${m} min`
}

// listarDias nombra varios días: "Lun, Mar y Mié".
export function listarDias(dias: number[]): string {
  const nombres = dias.map(nombreDiaCorto)
  if (nombres.length <= 1) return nombres.join("")
  return nombres.slice(0, -1).join(", ") + " y " + nombres[nombres.length - 1]
}
