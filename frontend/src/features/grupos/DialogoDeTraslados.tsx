import type { AdvertenciaTraslado } from "@/lib/api"
import { clasesDe, finDe, finDeBloque, nombreDia, type EstadoHorario } from "@/lib/horario"
import { formatearHora } from "@/lib/texto"
import { ConfirmDialog } from "@/components/ConfirmDialog"

// describirTraslado explica un aviso: qué clase queda demasiado cerca de cuál,
// y en qué sede.
function describirTraslado(aviso: AdvertenciaTraslado, horario: EstadoHorario, margen: number): string {
  const clase = clasesDe(horario).find((c) => c.indice === aviso.indiceBloque)
  const otra = aviso.con
  const dia = nombreDia(aviso.diaSemana)
  const margenTexto = aviso.holguraMin === 0 ? "no queda margen" : `solo quedan ${aviso.holguraMin} min`
  if (!clase) return `${dia}: «${otra.grupoNombre}» en ${otra.sedeNombre}.`
  if (clase.tramo.inicio >= finDeBloque(otra.bloque)) {
    return `${dia}: «${otra.grupoNombre}» termina a las ${formatearHora(finDeBloque(otra.bloque))} en ${otra.sedeNombre} y esta clase empieza a las ${formatearHora(clase.tramo.inicio)}: ${margenTexto} para cambiarte de sede (se recomiendan ${margen} min).`
  }
  return `${dia}: esta clase termina a las ${formatearHora(finDe(clase.tramo))} y «${otra.grupoNombre}» empieza a las ${formatearHora(otra.bloque.inicioMin)} en ${otra.sedeNombre}: ${margenTexto} para cambiarte de sede (se recomiendan ${margen} min).`
}

interface DialogoDeTrasladosProps {
  traslados: AdvertenciaTraslado[]
  // horario es el que se está guardando, para nombrar las clases del aviso.
  horario: EstadoHorario
  // margen es el mínimo recomendado entre sedes, en minutos.
  margen: number
  alCerrar: () => void
  alConfirmar: () => Promise<void>
}

// DialogoDeTraslados pide confirmar unas clases en sedes distintas demasiado
// seguidas. Lo abre el backend, con el detalle, cuando se intenta guardar.
export function DialogoDeTraslados({ traslados, horario, margen, alCerrar, alConfirmar }: DialogoDeTrasladosProps) {
  return (
    <ConfirmDialog
      abierto
      titulo="Hay clases en sedes distintas muy seguidas"
      descripcion={
        <div className="flex flex-col gap-2">
          <p>El profesor tendría que cambiarse de sede entre estas clases. No se descuenta tiempo de traslado: tú decides.</p>
          <ul className="list-disc pl-5">
            {traslados.map((aviso, i) => (
              <li key={i}>{describirTraslado(aviso, horario, margen)}</li>
            ))}
          </ul>
        </div>
      }
      etiquetaConfirmar="Continuar y guardar"
      alCerrar={alCerrar}
      alConfirmar={alConfirmar}
    />
  )
}
