// La disponibilidad de un profesor: en qué sedes, días y horarios puede dar
// clase. Es opcional: sin ella, puede en cualquier sede y a cualquier hora.
// Todo es puro, como el editor de horario (lib/horario.ts).
// Las reglas son las de §7.2 de docs/SPEC.md.

import type { DisponibilidadEntrada, ErrorDeCampo, FranjaEntrada } from "@/lib/api"
import { nombreDiaCorto } from "@/lib/horario"
import { formatearHora, horaDeInput, minutosDeHora } from "@/lib/texto"

// FilaDeDisponibilidad es una franja tal como se captura: una sede, unos días
// y un tramo de horas.
export interface FilaDeDisponibilidad {
  sedeId: string
  // dias son los activos, en orden.
  dias: number[]
  // inicio y fin son lo que muestra un campo de hora: "07:00", o vacío.
  inicio: string
  fin: string
}

// ErroresDeFila es lo que falta o no vale en una fila, por campo. Vacío si la
// fila está completa.
export interface ErroresDeFila {
  sedeId?: string
  dias?: string
  horario?: string
}

export const sinErroresDeFila = (): ErroresDeFila => ({})

export const filaCompleta = (errores: ErroresDeFila) => Object.keys(errores).length === 0

// filaInicial es lo que trae un horario recién agregado: lunes a viernes, de
// 7:00 a 10:00, en la sede que se le indique.
export function filaInicial(sedeId = ""): FilaDeDisponibilidad {
  return { sedeId, dias: [1, 2, 3, 4, 5], inicio: "07:00", fin: "10:00" }
}

// desdeFranjas convierte lo que guardó el backend en filas del editor.
export function desdeFranjas(franjas: FranjaEntrada[]): FilaDeDisponibilidad[] {
  return franjas.map((f) => ({ sedeId: f.sedeId, dias: [...(f.dias ?? [])], inicio: horaDeInput(f.inicioMin), fin: horaDeInput(f.finMin) }))
}

// aFranjas convierte filas completas en lo que recibe el backend. La fila a la
// que le falta algo se queda fuera: para avisar de eso está revisarFilas.
export function aFranjas(filas: FilaDeDisponibilidad[]): FranjaEntrada[] {
  const franjas: FranjaEntrada[] = []
  for (const fila of filas) {
    const inicioMin = minutosDeHora(fila.inicio)
    const finMin = minutosDeHora(fila.fin)
    if (!fila.sedeId || fila.dias.length === 0 || inicioMin === null || finMin === null) continue
    franjas.push({ sedeId: fila.sedeId, dias: [...fila.dias], inicioMin, finMin })
  }
  return franjas
}

// aEntrada arma lo que se envía al backend: sin franjas, el profesor queda sin
// restricciones.
export const aEntrada = (filas: FilaDeDisponibilidad[]): DisponibilidadEntrada => ({ franjas: aFranjas(filas) })

// revisarFilas dice qué le falta a cada fila, en el mismo orden. Es lo mismo
// que revisa el backend (DisponibilidadEntrada.validar en Go), para avisar de
// una fila a medio capturar sin ir hasta la base de datos.
export function revisarFilas(filas: FilaDeDisponibilidad[]): ErroresDeFila[] {
  return filas.map((fila) => {
    const errores = sinErroresDeFila()
    if (!fila.sedeId) errores.sedeId = "Este campo es obligatorio."
    if (fila.dias.length === 0) errores.dias = "Elige al menos un día."
    const inicio = minutosDeHora(fila.inicio)
    const fin = minutosDeHora(fila.fin)
    if (inicio === null || fin === null) errores.horario = "Captura la hora de inicio y la de fin."
    else if (fin <= inicio) errores.horario = "La franja debe terminar después de empezar."
    return errores
  })
}

// erroresPorFila lleva a cada fila los errores que devolvió el backend, que
// nombra cada campo como `franjas.N.campo`. Lo que no es de una fila se deja
// aparte: es de toda la disponibilidad, como los grupos que quedarían fuera.
export function erroresPorFila(errores: ErrorDeCampo[], cuantas: number): ErroresDeFila[] {
  const porFila: ErroresDeFila[] = Array.from({ length: cuantas }, sinErroresDeFila)
  for (const { campo, mensaje } of errores) {
    const m = /^franjas\.(\d+)\.(sedeId|dias|inicioMin|finMin)$/.exec(campo)
    if (!m) continue
    const fila = Number(m[1])
    if (fila >= cuantas) continue
    const deLaFila = porFila[fila]
    if (m[2] === "sedeId") deLaFila.sedeId ??= mensaje
    else if (m[2] === "dias") deLaFila.dias ??= mensaje
    else deLaFila.horario ??= mensaje
  }
  return porFila
}

// unirConY une una lista en español: "a y b", "a, b y c".
function unirConY(partes: string[]): string {
  if (partes.length <= 1) return partes.join("")
  return partes.slice(0, -1).join(", ") + " y " + partes[partes.length - 1]
}

// describirDias nombra varios días, con los seguidos en un tramo: "Lun–Vie",
// "Lun, Mar y Sáb", "Mié y Jue".
export function describirDias(dias: number[]): string {
  const ordenados = [...dias].sort((a, b) => a - b)
  const partes: string[] = []
  for (let i = 0; i < ordenados.length; ) {
    let j = i
    while (j + 1 < ordenados.length && ordenados[j + 1] === ordenados[j] + 1) j++
    // De tres en adelante vale la pena el tramo; dos seguidos se nombran cada uno.
    if (j - i >= 2) partes.push(`${nombreDiaCorto(ordenados[i])}–${nombreDiaCorto(ordenados[j])}`)
    else partes.push(...ordenados.slice(i, j + 1).map(nombreDiaCorto))
    i = j + 1
  }
  return unirConY(partes)
}

// describirFranja nombra una franja guardada: "Lun–Vie · 7:00 – 10:00".
export const describirFranja = (franja: FranjaEntrada) =>
  `${describirDias(franja.dias ?? [])} · ${formatearHora(franja.inicioMin)} – ${formatearHora(franja.finMin)}`

// franjasPorSede reparte las franjas por sede, en el orden en que aparece cada
// sede.
export function franjasPorSede(franjas: FranjaEntrada[]): Array<{ sedeId: string; franjas: FranjaEntrada[] }> {
  const porSede = new Map<string, FranjaEntrada[]>()
  for (const franja of franjas) {
    const lista = porSede.get(franja.sedeId)
    if (lista) lista.push(franja)
    else porSede.set(franja.sedeId, [franja])
  }
  return [...porSede].map(([sedeId, lista]) => ({ sedeId, franjas: lista }))
}
