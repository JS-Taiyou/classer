// Puerto único hacia el backend Go. Los bindings se regeneran solos a partir
// de los servicios de Wails; el resto de la aplicación importa desde aquí y
// nunca directo desde la carpeta bindings/.
import {
  AppService,
  AulasService,
  BusquedaService,
  CalendariosService,
  ConfiguracionService,
  CiclosService,
  GruposService,
  MateriasService,
  ProfesoresService,
  SedesService,
  TemaService,
} from "../../bindings/github.com/JS-Taiyou/classer"
import type { CicloConEstado } from "../../bindings/github.com/JS-Taiyou/classer"
import { Tema } from "../../bindings/github.com/JS-Taiyou/classer/internal/config/models"
import { DuracionCiclo, EstadoCiclo, ModalidadBloque } from "../../bindings/github.com/JS-Taiyou/classer/internal/domain/models"
import { TipoDeResultado } from "../../bindings/github.com/JS-Taiyou/classer/internal/scheduling/models"
import type { Revision } from "../../bindings/github.com/JS-Taiyou/classer/internal/scheduling/models"
import type { Colision } from "../../bindings/github.com/JS-Taiyou/classer/internal/scheduling/models"

export {
  AppService,
  AulasService,
  BusquedaService,
  CalendariosService,
  ConfiguracionService,
  CiclosService,
  GruposService,
  MateriasService,
  ProfesoresService,
  SedesService,
  TemaService,
  DuracionCiclo,
  EstadoCiclo,
  ModalidadBloque,
  Tema,
  TipoDeResultado,
}
export type {
  BloqueEntrada,
  CalendarioSemanal,
  FiltroCalendario,
  GrupoEnLista,
  GrupoEntrada,
  FiltroGrupos,
  FranjaEntrada,
  RevisionEnVivo,
  AulaEntrada,
  CicloConEstado,
  CicloConClases,
  CicloEntrada,
  ConfiguracionEntrada,
  DisponibilidadEntrada,
  EstadoConexion,
  Exportacion,
  FichaDeProfesor,
  MateriaEnLista,
  MateriaEntrada,
  ProfesorEnLista,
  ProfesorEntrada,
  SedeEntrada,
} from "../../bindings/github.com/JS-Taiyou/classer"
export type {
  Aula,
  BloqueHorario,
  Ciclo,
  Configuracion,
  ErrorCampo,
  Grupo,
  GrupoDetalle,
  Materia,
  Profesor,
  Sede,
} from "../../bindings/github.com/JS-Taiyou/classer/internal/domain/models"
export type {
  AdvertenciaTraslado,
  AulaEncontrada,
  BloqueExistente,
  CargaSemanal,
  ClaseDelCalendario,
  ClaseEnColision,
  Colision,
  Conflicto,
  CriteriosDeBusqueda,
  ExcesoHoras,
  FranjaSemanal,
  GrupoEncontrado,
  HorasDeProfesor,
  HorasPorMateria,
  MateriaEncontrada,
  ProfesorEncontrado,
  ResumenDeGrupo,
  ResumenHoras,
  ResultadoDeBusqueda,
  Revision,
  SedeDelCalendario,
  SedeEncontrada,
  Semana,
} from "../../bindings/github.com/JS-Taiyou/classer/internal/scheduling/models"

// DURACIONES_CICLO lista las duraciones en el orden en que se muestran.
// Debe coincidir con domain.DuracionesCiclo en Go.
export const DURACIONES_CICLO: ReadonlyArray<{ valor: DuracionCiclo; etiqueta: string }> = [
  { valor: DuracionCiclo.CicloMensual, etiqueta: "Mensual" },
  { valor: DuracionCiclo.CicloBimestral, etiqueta: "Bimestral" },
  { valor: DuracionCiclo.CicloTrimestral, etiqueta: "Trimestral" },
  { valor: DuracionCiclo.CicloCuatrimestral, etiqueta: "Cuatrimestral" },
  { valor: DuracionCiclo.CicloSemestral, etiqueta: "Semestral" },
  { valor: DuracionCiclo.CicloAnual, etiqueta: "Anual" },
]

export function etiquetaDuracion(valor: DuracionCiclo | string): string {
  return DURACIONES_CICLO.find((d) => d.valor === valor)?.etiqueta ?? String(valor)
}

// formatearHoras muestra minutos de clase como horas: "8 h", "7.5 h".
export function formatearHoras(minutos: number): string {
  const horas = minutos / 60
  return `${horas.toLocaleString("es-MX", { maximumFractionDigits: 2 })} h`
}

// etiquetaEstado nombra el estado de un ciclo. Debe coincidir con
// EstadoCiclo.Etiqueta en Go.
export function etiquetaEstado(estado: EstadoCiclo | string): string {
  switch (estado) {
    case EstadoCiclo.CicloActivo:
      return "Activo"
    case EstadoCiclo.CicloProgramado:
      return "Programado"
    case EstadoCiclo.CicloFinalizado:
      return "Finalizado"
    default:
      return String(estado)
  }
}

// VARIANTE_ESTADO es el aspecto de la insignia de cada estado del ciclo.
export const VARIANTE_ESTADO: Record<string, "default" | "secondary" | "outline"> = {
  activo: "default",
  programado: "secondary",
  finalizado: "outline",
}

// Los dos valores especiales del filtro de ciclo: VIGENTES deja solo los ciclos
// que no han terminado (lo habitual) y TODOS_LOS_CICLOS no filtra por ciclo.
export const VIGENTES = "__vigentes__"
export const TODOS_LOS_CICLOS = "__todos__"

// cicloParaVerGrupos es el ciclo que se muestra al abrir una lista de grupos:
// el que se toma por defecto si está activo; si hoy no hay ninguno activo, el
// último que terminó, que es donde están los grupos más recientes. Vacío si no
// hay ciclos.
export function cicloParaVerGrupos(ciclos: CicloConEstado[]): string {
  const porDefecto = ciclos.find((c) => c.porDefecto)
  if (porDefecto?.estado === EstadoCiclo.CicloActivo) return porDefecto.ciclo.id
  const ultimoTerminado = ciclos.find((c) => c.estado === EstadoCiclo.CicloFinalizado)
  return ultimoTerminado?.ciclo.id ?? porDefecto?.ciclo.id ?? ""
}

export interface ErrorDeCampo {
  campo: string
  mensaje: string
}

// Los tipos de error que envía el backend (ver conexion.go).
export type TipoError =
  | "validacion"
  | "enUso"
  | "duplicado"
  | "noEncontrado"
  | "sinConexion"
  | "referenciaInvalida"
  | "conflicto"
  | "confirmacion"
  | "colisiones"
  | "interno"

// ErrorApi es el error del backend ya interpretado: trae el tipo, el mensaje y
// los detalles (errores por campo, qué depende de lo que se quiso borrar, la
// revisión completa de un horario que no se pudo guardar o las colisiones que
// dejarían unas fechas de ciclo).
export class ErrorApi extends Error {
  readonly tipo: TipoError
  readonly errores: ErrorDeCampo[]
  readonly uso: Record<string, number>
  // revision solo viene con los tipos conflicto y confirmacion.
  readonly revision: Revision | null
  // colisiones solo viene con el tipo colisiones.
  readonly colisiones: Colision[] | null

  constructor(
    tipo: TipoError,
    mensaje: string,
    errores: ErrorDeCampo[] = [],
    uso: Record<string, number> = {},
    revision: Revision | null = null,
    colisiones: Colision[] | null = null,
  ) {
    super(mensaje)
    this.name = "ErrorApi"
    this.tipo = tipo
    this.errores = errores
    this.uso = uso
    this.revision = revision
    this.colisiones = colisiones
  }

  // erroresPorCampo devuelve el primer mensaje de cada campo, listo para pintar.
  get erroresPorCampo(): Record<string, string> {
    const mapa: Record<string, string> = {}
    for (const err of this.errores) {
      if (!(err.campo in mapa)) mapa[err.campo] = err.mensaje
    }
    return mapa
  }
}

// DescripcionDeError es el detalle de un error del backend, tal como lo deja
// Wails en la propiedad `cause` de la excepción (ver marshalingDeError en Go).
interface DescripcionDeError {
  tipo: string
  mensaje?: string
  errores?: ErrorDeCampo[]
  uso?: Record<string, number>
  revision?: Revision | null
  colisiones?: Colision[] | null
}

function esDescripcionDeError(valor: unknown): valor is DescripcionDeError {
  return typeof valor === "object" && valor !== null && typeof (valor as { tipo?: unknown }).tipo === "string"
}

// aErrorApi convierte lo que rechaza una llamada al backend en un ErrorApi.
// Cuando un servicio devuelve un error, Wails rechaza con una excepción cuyo
// `message` es el mensaje legible y cuya `cause` es el detalle. Lo que no viene
// de un servicio (un fallo de la red o de la propia llamada) se trata como
// error interno, con su mensaje.
export function aErrorApi(e: unknown): ErrorApi {
  if (e instanceof ErrorApi) return e
  const causa = (e as { cause?: unknown } | null)?.cause
  if (esDescripcionDeError(causa)) {
    return new ErrorApi(
      causa.tipo as TipoError,
      causa.mensaje ?? mensajeDe(e),
      causa.errores ?? [],
      causa.uso ?? {},
      causa.revision ?? null,
      causa.colisiones ?? null,
    )
  }
  return new ErrorApi("interno", mensajeDe(e))
}

function mensajeDe(e: unknown): string {
  return e instanceof Error ? e.message : String(e)
}

// describirUso convierte el conteo de dependencias en algo legible:
// { aulas: 3, grupos: 12 } → "3 aulas y 12 grupos".
export function describirUso(uso: Record<string, number>): string {
  // Con una sola unidad se quita la "s" final: "1 aula", "1 bloque de horario".
  const enNumero = (entidad: string, conteo: number) =>
    conteo === 1 ? entidad.replace(/s\b/, "") : entidad
  const partes = Object.entries(uso)
    .filter(([, conteo]) => conteo > 0)
    .map(([entidad, conteo]) => `${conteo} ${enNumero(entidad, conteo)}`)
  if (partes.length <= 1) return partes.join("")
  return partes.slice(0, -1).join(", ") + " y " + partes[partes.length - 1]
}
