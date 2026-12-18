// La búsqueda avanzada (§10 del spec): qué filtros aplican según lo que se
// busca y cómo se arma el criterio que viaja al backend.
import { type CriteriosDeBusqueda, ModalidadBloque, TipoDeResultado } from "@/lib/api"
import { minutosDeHora } from "@/lib/texto"

// QueSeBusca es lo que se puede buscar: cada valor es el nombre de su lista de
// resultados.
export type QueSeBusca = "profesores" | "sedes" | "materias" | "grupos" | "aulas"

// TIPO_DE_RESULTADO relaciona cada búsqueda con el tipo que entiende el backend.
export const TIPO_DE_RESULTADO: Record<QueSeBusca, TipoDeResultado> = {
  profesores: TipoDeResultado.BuscarProfesores,
  sedes: TipoDeResultado.BuscarSedes,
  materias: TipoDeResultado.BuscarMaterias,
  grupos: TipoDeResultado.BuscarGrupos,
  aulas: TipoDeResultado.BuscarAulas,
}

// TIPOS_DE_RESULTADO lista lo que se puede buscar, en el orden en que se ofrece.
export const TIPOS_DE_RESULTADO: ReadonlyArray<{ value: QueSeBusca; label: string }> = [
  { value: "profesores", label: "Profesores" },
  { value: "sedes", label: "Sedes" },
  { value: "materias", label: "Materias" },
  { value: "grupos", label: "Grupos" },
  { value: "aulas", label: "Aulas" },
]

// FiltroDeBusqueda nombra cada filtro del formulario.
export type FiltroDeBusqueda = "sede" | "materia" | "profesor" | "ciclo" | "dia" | "aula" | "modalidad" | "inicio" | "horas"

// FILTROS_POR_TIPO dice qué filtros aplican a cada tipo de resultado. Los
// demás no se envían, aunque sigan escritos en el formulario.
export const FILTROS_POR_TIPO: Record<QueSeBusca, ReadonlyArray<FiltroDeBusqueda>> = {
  profesores: ["sede", "materia", "dia", "ciclo", "aula", "horas"],
  sedes: ["materia", "profesor", "dia", "ciclo"],
  materias: ["sede", "profesor", "dia", "ciclo"],
  grupos: ["sede", "materia", "profesor", "ciclo", "dia", "modalidad", "aula", "inicio", "horas"],
  aulas: ["sede", "dia", "ciclo"],
}

// CAMPO_DE_FILTRO relaciona cada filtro con los campos del formulario que lo
// componen.
export const CAMPO_DE_FILTRO: Record<FiltroDeBusqueda, ReadonlyArray<keyof FiltrosDeBusqueda>> = {
  sede: ["sedeId"],
  materia: ["materiaId"],
  profesor: ["profesorId"],
  ciclo: ["ciclo"],
  dia: ["dia"],
  aula: ["aulaId"],
  modalidad: ["modalidad"],
  inicio: ["inicioDesde", "inicioHasta"],
  horas: ["horasDesde", "horasHasta"],
}

// Los dos valores especiales del filtro de ciclo: VIGENTES deja solo los ciclos
// que no han terminado (lo habitual) y TODOS no filtra por ciclo.
export const VIGENTES = "__vigentes__"
export const TODOS = "__todos__"

// FiltrosDeBusqueda es lo que hay escrito en el formulario. Va todo como texto,
// tal como lo dejan los controles.
export interface FiltrosDeBusqueda {
  sedeId: string
  materiaId: string
  profesorId: string
  // ciclo es VIGENTES, TODOS o el identificador de un ciclo.
  ciclo: string
  // dia es el número del día (1 = lunes); vacío, cualquiera.
  dia: string
  aulaId: string
  // modalidad es vacío cuando no filtra.
  modalidad: "" | ModalidadBloque
  // inicioDesde e inicioHasta son horas "HH:MM".
  inicioDesde: string
  inicioHasta: string
  // horasDesde y horasHasta son horas por semana, con punto decimal.
  horasDesde: string
  horasHasta: string
}

export const filtrosIniciales = (): FiltrosDeBusqueda => ({
  sedeId: "",
  materiaId: "",
  profesorId: "",
  ciclo: VIGENTES,
  dia: "",
  aulaId: "",
  modalidad: "",
  inicioDesde: "",
  inicioHasta: "",
  horasDesde: "",
  horasHasta: "",
})

// minutosDeHoras interpreta horas escritas como "20" o "7.5". Devuelve null si
// está vacío o no es un número.
export function minutosDeHoras(horas: string): number | null {
  if (horas.trim() === "") return null
  const n = Number(horas)
  return Number.isNaN(n) ? null : Math.round(n * 60)
}

// aCriterios convierte el formulario en lo que espera el backend. Solo entran
// los filtros que aplican al tipo de resultado.
export function aCriterios(que: QueSeBusca, filtros: FiltrosDeBusqueda): CriteriosDeBusqueda {
  const aplica = (filtro: FiltroDeBusqueda) => FILTROS_POR_TIPO[que].includes(filtro)
  const cicloConcreto = filtros.ciclo !== VIGENTES && filtros.ciclo !== TODOS
  return {
    cicloId: aplica("ciclo") && cicloConcreto ? filtros.ciclo : "",
    vigentes: aplica("ciclo") && filtros.ciclo === VIGENTES,
    sedeId: aplica("sede") ? filtros.sedeId : "",
    materiaId: aplica("materia") ? filtros.materiaId : "",
    profesorId: aplica("profesor") ? filtros.profesorId : "",
    dia: aplica("dia") && filtros.dia !== "" ? Number(filtros.dia) : 0,
    aulaId: aplica("aula") ? filtros.aulaId : "",
    modalidad: aplica("modalidad") && filtros.modalidad !== "" ? filtros.modalidad : ModalidadBloque.$zero,
    inicioDesdeMin: aplica("inicio") ? minutosDeHora(filtros.inicioDesde) : null,
    inicioHastaMin: aplica("inicio") ? minutosDeHora(filtros.inicioHasta) : null,
    horasDesdeMin: aplica("horas") ? minutosDeHoras(filtros.horasDesde) : null,
    horasHastaMin: aplica("horas") ? minutosDeHoras(filtros.horasHasta) : null,
  }
}

// filtroAplicado dice si un filtro está distinto de su valor por defecto.
export function filtroAplicado(filtro: FiltroDeBusqueda, filtros: FiltrosDeBusqueda): boolean {
  const porDefecto = filtrosIniciales()
  return CAMPO_DE_FILTRO[filtro].some((campo) => filtros[campo] !== porDefecto[campo])
}
