import { CircleAlertIcon, InfoIcon, TriangleAlertIcon } from "lucide-react"
import { finDeBloque, formatearHorario } from "@/lib/horario"
import type { AdvertenciaTraslado, BloqueExistente, Conflicto } from "@/lib/api"
import { Button } from "@/components/ui/button"
import { Popover, PopoverContent, PopoverDescription, PopoverHeader, PopoverTitle, PopoverTrigger } from "@/components/ui/popover"

// ProblemasDeClase es lo que la revisión encontró sobre una clase del editor.
// Lo que bloquea (error de la clase, conflicto de profesor) se muestra en rojo;
// lo que solo advierte (aula ocupada, traslado entre sedes) en ámbar.
export interface ProblemasDeClase {
  errores: string[]
  conflictos: Conflicto[]
  avisosAula: Conflicto[]
  traslados: AdvertenciaTraslado[]
}

export const sinProblemas = (): ProblemasDeClase => ({ errores: [], conflictos: [], avisosAula: [], traslados: [] })

export const tieneProblemas = (p?: ProblemasDeClase) =>
  Boolean(p && (p.errores.length > 0 || p.conflictos.length > 0 || p.avisosAula.length > 0 || p.traslados.length > 0))

// DetalleDeClase es el popover de §7.1: el día y la hora en rojo, y la materia
// y la sede de la clase con la que choca.
function DetalleDeClase({ clase, titulo, descripcion }: { clase: BloqueExistente; titulo: string; descripcion: string }) {
  const { bloque } = clase
  return (
    <Popover>
      <PopoverTrigger
        render={
          <Button
            variant="ghost"
            size="icon-sm"
            aria-label={`Ver los detalles de la clase ${clase.grupoNombre}`}
            className="text-destructive hover:text-destructive"
          />
        }
      >
        <InfoIcon aria-hidden="true" />
      </PopoverTrigger>
      <PopoverContent>
        <PopoverHeader>
          <PopoverTitle className="text-destructive">
            {formatearHorario(bloque.diaSemana, bloque.inicioMin, finDeBloque(bloque))}
          </PopoverTitle>
          <PopoverDescription>{descripcion}</PopoverDescription>
        </PopoverHeader>
        <p className="text-sm">
          {clase.materiaNombre} · {clase.sedeNombre}
        </p>
        <p className="text-xs text-muted-foreground">{titulo}</p>
      </PopoverContent>
    </Popover>
  )
}

interface MensajesDeClaseProps {
  problemas: ProblemasDeClase
  // prefijo nombra el día cuando una fila representa a varios.
  prefijo?: string
}

// MensajesDeClase pinta junto a una clase lo que la revisión encontró. El
// mensaje de colisión es el de §7.1 del spec: dice por qué el profesor no es
// compatible y abre el detalle de la clase con la que choca.
export function MensajesDeClase({ problemas, prefijo }: MensajesDeClaseProps) {
  const con = <span className="font-medium">{prefijo ? `${prefijo}: ` : ""}</span>
  return (
    <div className="flex flex-col gap-1.5">
      {problemas.errores.map((error, i) => (
        <p key={`error-${i}`} className="flex items-start gap-1.5 text-sm text-destructive" role="alert">
          <CircleAlertIcon className="mt-0.5 size-4 shrink-0" aria-hidden="true" />
          <span>
            {con}
            {error}
          </span>
        </p>
      ))}

      {problemas.conflictos.map((conflicto, i) => {
        const externo = conflicto.con.grupoId !== ""
        // Con varias clases en contra basta con nombrar la primera; el icono
        // abre su detalle.
        return (
          <p key={i} className="flex items-start gap-1.5 text-sm text-destructive" role="alert">
            <TriangleAlertIcon className="mt-0.5 size-4 shrink-0" aria-hidden="true" />
            <span className="flex-1">
              {con}
              {externo ? (
                <>
                  Este profesor no es compatible con este horario porque ya tiene asignada la clase{" "}
                  <span className="font-medium">«{conflicto.con.grupoNombre}»</span>
                  {problemas.conflictos.length > 1 ? ` y ${problemas.conflictos.length - 1} más` : ""}.
                </>
              ) : (
                "Dos clases de este grupo se pisan a esta hora."
              )}
            </span>
            {externo ? (
              <DetalleDeClase clase={conflicto.con} titulo={conflicto.con.grupoNombre} descripcion="La clase que ya tiene el profesor:" />
            ) : null}
          </p>
        )
      })}

      {problemas.avisosAula.map((aviso, i) => (
        <p key={`aula-${i}`} className="flex items-start gap-1.5 text-sm text-amber-700 dark:text-amber-400">
          <TriangleAlertIcon className="mt-0.5 size-4 shrink-0" aria-hidden="true" />
          <span className="flex-1">
            {con}
            El aula ya está ocupada a esa hora por <span className="font-medium">«{aviso.con.grupoNombre}»</span>. Podrás
            guardar igualmente.
          </span>
          <DetalleDeClase
            clase={aviso.con}
            titulo={aviso.con.grupoNombre}
            descripcion="La clase que ya usa el aula:"
          />
        </p>
      ))}

      {problemas.traslados.map((aviso, i) => (
        <p key={`traslado-${i}`} className="flex items-start gap-1.5 text-sm text-amber-700 dark:text-amber-400">
          <TriangleAlertIcon className="mt-0.5 size-4 shrink-0" aria-hidden="true" />
          <span className="flex-1">
            {con}
            {aviso.holguraMin === 0 ? (
              <>
                No queda tiempo entre esta clase y <span className="font-medium">«{aviso.con.grupoNombre}»</span> en{" "}
                {aviso.con.sedeNombre}.
              </>
            ) : (
              <>
                Entre esta clase y <span className="font-medium">«{aviso.con.grupoNombre}»</span> en {aviso.con.sedeNombre}{" "}
                {aviso.holguraMin === 1 ? "solo queda 1 min" : `solo quedan ${aviso.holguraMin} min`}.
              </>
            )}{" "}
            Te pediremos confirmar al guardar.
          </span>
          <DetalleDeClase
            clase={aviso.con}
            titulo={aviso.con.grupoNombre}
            descripcion={`La clase en ${aviso.con.sedeNombre}, en otra sede que esta:`}
          />
        </p>
      ))}
    </div>
  )
}
