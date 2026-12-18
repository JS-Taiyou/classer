import type { ClaseEnColision, Colision } from "@/lib/api"
import { nombreDia } from "@/lib/horario"
import { formatearHora } from "@/lib/texto"

// ColisionesDeProfesor reúne las colisiones de un solo profesor, para listarlas.
export interface ColisionesDeProfesor {
  profesorId: string
  // nombre es el nombre completo, como se muestra.
  nombre: string
  colisiones: Colision[]
}

// porProfesor agrupa las colisiones por profesor. Ya vienen ordenadas por
// apellidos, así que se conserva ese orden.
export function porProfesor(colisiones: Colision[]): ColisionesDeProfesor[] {
  const agrupadas: ColisionesDeProfesor[] = []
  for (const colision of colisiones) {
    const ultima = agrupadas[agrupadas.length - 1]
    if (ultima && ultima.profesorId === colision.profesorId) {
      ultima.colisiones.push(colision)
    } else {
      agrupadas.push({
        profesorId: colision.profesorId,
        nombre: `${colision.profesorNombres} ${colision.profesorApellidos}`.trim(),
        colisiones: [colision],
      })
    }
  }
  return agrupadas
}

// clasesDe lista las clases de una colisión. El binding las trae como lista o
// como nulo según vengan de la base.
export const clasesDe = (colision: Colision): ClaseEnColision[] => colision.clases ?? []

// cuandoDe nombra el tramo de una colisión: "Lunes 10:00 – 13:00".
export const cuandoDe = (colision: Colision): string =>
  `${nombreDia(colision.diaSemana)} ${formatearHora(colision.inicio)} – ${formatearHora(colision.fin)}`

// describirClase nombra una clase con su sede y su ciclo: "Inglés Intermedio –
// G1 (Centro, Diciembre 2026)".
export function describirClase(clase: ClaseEnColision): string {
  const donde = [clase.sedeNombre, clase.cicloNombre].filter(Boolean).join(", ")
  return donde ? `${clase.grupoNombre} (${donde})` : clase.grupoNombre
}

// contarColisiones da la cantidad con su palabra: "1 colisión", "3 colisiones".
export const contarColisiones = (cantidad: number): string =>
  cantidad === 1 ? "1 colisión" : `${cantidad} colisiones`
