import { useEffect, useState } from "react"
import { Link, useNavigate, useParams } from "react-router"
import { ArrowLeftIcon, Loader2Icon } from "lucide-react"
import {
  aErrorApi,
  AulasService,
  CiclosService,
  ConfiguracionService,
  DuracionCiclo,
  ErrorApi,
  EstadoCiclo,
  GruposService,
  MateriasService,
  ProfesoresService,
  type GrupoEntrada,
  type RevisionEnVivo,
} from "@/lib/api"
import { rutaAlCalendario } from "@/lib/calendario"
import { aBloques, clasesDe, desdeBloques, horarioInicial, type EstadoHorario } from "@/lib/horario"
import { useCarga } from "@/hooks/useCarga"
import { AvisoError } from "@/components/AvisoError"
import { NoDisponible } from "@/components/NoDisponible"
import { EditorHorario, claveDeClase } from "@/components/horario/EditorHorario"
import { sinProblemas, type ProblemasDeClase } from "@/components/horario/MensajesDeClase"
import { VistaPreviaSemanal } from "@/components/horario/VistaPreviaSemanal"
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { Skeleton } from "@/components/ui/skeleton"
import { toast } from "@/components/ui/toast"
import { CicloFormDialog } from "@/features/ciclos/CicloFormDialog"
import { DatosDelGrupo, type CampoDeDatos } from "@/features/grupos/DatosDelGrupo"
import { DialogoDeTraslados } from "@/features/grupos/DialogoDeTraslados"
import { RevisionDelHorario } from "@/features/grupos/RevisionDelHorario"

// BotonesDeGuardado son los dos botones del formulario. Los pinta la página
// arriba y abajo, cada vez con su acomodo; por eso no traen contenedor.
function BotonesDeGuardado({
  editando,
  guardando,
  puedeGuardar,
  alGuardar,
  alCancelar,
}: {
  editando: boolean
  guardando: boolean
  puedeGuardar: boolean
  alGuardar: () => void
  alCancelar: () => void
}) {
  return (
    <>
      <Button variant="outline" onClick={alCancelar} disabled={guardando}>
        Cancelar
      </Button>
      <Button onClick={alGuardar} disabled={!puedeGuardar}>
        {guardando ? <Loader2Icon className="animate-spin" aria-hidden="true" /> : null}
        {editando ? "Guardar cambios" : "Abrir grupo"}
      </Button>
    </>
  )
}

// GrupoFormPage abre un grupo nuevo (desde la ficha de su sede) o edita uno
// existente. Lleva el estado del formulario y lo que responde el backend:
// mientras se edita, la revisión en vivo del horario; al guardar, lo que
// bloquea o pide confirmar. Lo que se pinta está en tres piezas: los datos del
// grupo, la revisión del horario y el diálogo de los traslados.
export function GrupoFormPage() {
  const { sedeId: sedeDeLaRuta = "", id = "" } = useParams()
  const editando = id !== ""
  const navigate = useNavigate()

  const { datos, cargando, error, recargar } = useCarga(
    () =>
      Promise.all([
        MateriasService.Listar(""),
        ProfesoresService.Listar(""),
        CiclosService.Listar(),
        ConfiguracionService.Obtener(),
        editando ? GruposService.Obtener(id) : null,
      ]),
    [id],
  )
  const sedeDelGrupo = editando ? (datos?.[4]?.sede.id ?? "") : sedeDeLaRuta
  const { datos: aulas } = useCarga(
    () => (sedeDelGrupo ? AulasService.Listar(sedeDelGrupo, "") : Promise.resolve([])),
    [sedeDelGrupo],
  )

  // --- Lo que el usuario captura
  const [iniciado, setIniciado] = useState(false)
  const [materiaId, setMateriaId] = useState("")
  const [profesorId, setProfesorId] = useState("")
  const [cicloId, setCicloId] = useState("")
  const [cicloElegido, setCicloElegido] = useState(false)
  const [nombre, setNombre] = useState("")
  const [nombreEditado, setNombreEditado] = useState(false)
  const [notas, setNotas] = useState("")
  const [horario, setHorario] = useState<EstadoHorario>(horarioInicial)

  // --- Lo que dice el backend
  const [revisado, setRevisado] = useState<RevisionEnVivo | null>(null)
  const [revisando, setRevisando] = useState(false)
  const [errores, setErrores] = useState<Record<string, string>>({})
  const [fallo, setFallo] = useState<ErrorApi | null>(null)
  const [confirmacion, setConfirmacion] = useState<ErrorApi | null>(null)
  const [guardando, setGuardando] = useState(false)
  const [nuevoCiclo, setNuevoCiclo] = useState(false)

  const materias = datos?.[0] ?? []
  const profesores = datos?.[1] ?? []
  const ciclos = datos?.[2] ?? []
  const configuracion = datos?.[3] ?? null
  const existente = datos?.[4] ?? null

  // Al llegar los datos se llena el formulario una sola vez: con el grupo que
  // se edita, o con el ciclo que se preselecciona al abrir uno nuevo.
  useEffect(() => {
    if (!datos || iniciado) return
    if (existente) {
      setMateriaId(existente.grupo.materiaId)
      setProfesorId(existente.grupo.profesorId ?? "")
      setCicloId(existente.grupo.cicloId)
      setCicloElegido(true)
      setNombre(existente.grupo.nombre)
      setNombreEditado(true)
      setNotas(existente.grupo.notas)
      setHorario(desdeBloques(existente.bloques ?? []))
    } else {
      const porDefecto = ciclos.find((c) => c.porDefecto)?.ciclo.id ?? ""
      setCicloId(porDefecto)
      // Sin ciclo que proponer, el selector es obligatorio desde el principio.
      setCicloElegido(porDefecto === "")
    }
    setIniciado(true)
  }, [datos, iniciado, existente, ciclos])

  // El nombre se sugiere («Materia – G n») hasta que el usuario lo escribe.
  useEffect(() => {
    if (editando || nombreEditado || !sedeDelGrupo || !materiaId || !cicloId) return
    let vigente = true
    GruposService.SugerirNombre(sedeDelGrupo, materiaId, cicloId)
      .then((sugerido) => {
        if (vigente && sugerido) setNombre(sugerido)
      })
      .catch(() => {
        // Sin sugerencia, el usuario escribe el nombre.
      })
    return () => {
      vigente = false
    }
  }, [editando, nombreEditado, sedeDelGrupo, materiaId, cicloId])

  // Revisión en vivo: un cuarto de segundo después de cada cambio del
  // horario, el profesor o el ciclo. El resultado de una llamada que quedó
  // obsoleta se descarta.
  useEffect(() => {
    let vigente = true
    setRevisando(true)
    const temporizador = setTimeout(() => {
      // Al editar se excluye el propio grupo, para que no se compare consigo mismo.
      GruposService.Revisar(id, entrada())
        .then((resultado) => {
          if (!vigente) return
          setRevisado(resultado)
          setRevisando(false)
        })
        .catch(() => {
          // Los errores de datos se muestran al guardar.
          if (vigente) setRevisando(false)
        })
    }, 250)
    return () => {
      vigente = false
      clearTimeout(temporizador)
    }
    // `entrada` se arma con el estado actual; estas son sus dependencias.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [sedeDelGrupo, cicloId, materiaId, profesorId, nombre, notas, horario])

  const quitarError = (campo: string) =>
    setErrores((prev) => {
      if (!(campo in prev)) return prev
      const resto = { ...prev }
      delete resto[campo]
      return resto
    })

  // cambiarDato recibe lo que el usuario capturó en los datos del grupo, y le
  // quita al campo el error que le hubiera dejado un guardado.
  const cambiarDato = (campo: CampoDeDatos, valor: string) => {
    quitarError(campo)
    switch (campo) {
      case "materiaId":
        setMateriaId(valor)
        break
      case "profesorId":
        setProfesorId(valor)
        break
      case "cicloId":
        setCicloId(valor)
        break
      case "nombre":
        setNombre(valor)
        setNombreEditado(true)
        break
      case "notas":
        setNotas(valor)
        break
    }
  }

  const revision = revisado?.revision ?? null
  const materia = materias.find((m) => m.materia.id === materiaId)?.materia
  // El error de la sede del grupo —el profesor no puede dar clase en ella— no es
  // de una clase: se muestra junto al profesor, en vivo, igual que al guardar.
  const profesorFueraDeSede = revision?.errores?.find((e) => e.campo === "profesorId")?.mensaje
  const erroresDelGrupo: Record<string, string> = profesorFueraDeSede ? { profesorId: profesorFueraDeSede, ...errores } : errores
  const cicloTerminado = ciclos.find((c) => c.ciclo.id === cicloId)?.estado === EstadoCiclo.CicloFinalizado
  // problemas reúne, por clase del editor, lo que la revisión dijo de ella.
  const problemas: Record<string, ProblemasDeClase> = {}
  for (const { dia, posicion, indice } of clasesDe(horario)) {
    const p = sinProblemas()
    if (revision) {
      const campo = `bloques.${indice}.`
      p.errores = (revision.errores ?? []).filter((e) => e.campo.startsWith(campo)).map((e) => e.mensaje)
      p.conflictos = (revision.conflictos ?? []).filter((c) => c.indiceBloque === indice)
      p.avisosAula = (revision.avisosAula ?? []).filter((c) => c.indiceBloque === indice)
      p.traslados = (revision.traslados ?? []).filter((t) => t.indiceBloque === indice)
    }
    problemas[claveDeClase(dia, posicion)] = p
  }

  // --- Si se puede guardar, y si no, por qué
  const faltanDatos = materiaId === "" || cicloId === "" || nombre.trim() === ""
  // Bloquea lo que impide guardar: una clase inválida o fuera de la
  // disponibilidad del profesor, la sede donde no puede dar clase, un choque
  // con otra clase suya o pasarse de su máximo de horas. Los traslados y el
  // aula ocupada solo avisan.
  const bloquea = Boolean(
    revision && ((revision.errores?.length ?? 0) > 0 || (revision.conflictos?.length ?? 0) > 0 || revision.excesoDeHoras),
  )
  const puedeGuardar = !guardando && !faltanDatos && !bloquea && !revisando && clasesDe(horario).length > 0
  const motivo = revisando
    ? "Revisando el horario…"
    : faltanDatos
      ? `Falta ${[materiaId === "" ? "la materia" : null, cicloId === "" ? "el ciclo" : null, nombre.trim() === "" ? "el nombre" : null].filter(Boolean).join(", ")}.`
      : revision?.excesoDeHoras
        ? "Con este horario el profesor se pasa de su máximo de horas: quita clase o baja la duración."
        : profesorFueraDeSede
          ? "Este profesor no puede dar clase en esta sede: elige otro o captura su disponibilidad."
          : bloquea
            ? "El horario tiene clases inválidas, fuera de la disponibilidad del profesor o que chocan con otras suyas: corrige las marcadas."
            : clasesDe(horario).length === 0
              ? "Agrega al menos una clase al horario."
              : ""

  // La entrada es lo que se enviaría al backend tal como está el formulario.
  const entrada = (confirmarTraslado = false): GrupoEntrada => ({
    sedeId: sedeDelGrupo,
    cicloId,
    materiaId,
    profesorId: profesorId === "" ? null : profesorId,
    nombre,
    notas,
    bloques: aBloques(horario),
    confirmarTraslado,
  })

  const guardar = async (confirmarTraslado: boolean) => {
    setGuardando(true)
    setFallo(null)
    setErrores({})
    try {
      const guardado = editando ? await GruposService.Actualizar(id, entrada(confirmarTraslado)) : await GruposService.Crear(entrada(confirmarTraslado))
      toast.success(editando ? "Grupo actualizado" : "Grupo abierto")
      navigate(`/grupos/${guardado.grupo.id}`)
    } catch (e) {
      const err = aErrorApi(e)
      setErrores(err.erroresPorCampo)
      // La revisión que trae el error manda sobre la que se tenía.
      if (err.revision) {
        setRevisado({
          revision: err.revision,
          semana: revisado?.semana ?? null,
          disponibilidad: revisado?.disponibilidad ?? null,
          maximoHoras: revisado?.maximoHoras ?? 0,
          margenEntreSedesMin: revisado?.margenEntreSedesMin ?? 0,
        })
      }
      // El backend pide confirmar una sola vez: si ya se confirmó, un error
      // del mismo tipo es algo que ver como fallo.
      if (err.tipo === "confirmacion" && !confirmarTraslado) setConfirmacion(err)
      else if (err.tipo !== "validacion") setFallo(err)
    } finally {
      setGuardando(false)
    }
  }

  if (error) return <AvisoError error={error} alReintentar={() => void recargar()} />
  if (cargando || !iniciado || !configuracion) {
    return (
      <div className="flex flex-col gap-3">
        <Skeleton className="h-5 w-48" />
        <Skeleton className="h-8 w-72" />
        <Skeleton className="h-96 w-full" />
      </div>
    )
  }

  const cancelar = () => navigate(editando ? `/grupos/${id}` : `/sedes/${sedeDelGrupo}`)

  return (
    <div className="flex flex-col gap-6">
      <nav aria-label="Ruta" className="text-sm text-muted-foreground">
        <button type="button" className="flex items-center gap-1 hover:text-foreground" onClick={cancelar}>
          <ArrowLeftIcon className="size-4" aria-hidden="true" />
          {editando ? "Volver al grupo" : "Volver a la sede"}
        </button>
      </nav>

      <header className="flex flex-wrap items-end justify-between gap-4">
        <div>
          <h1 className="text-xl font-semibold">{editando ? "Editar grupo" : "Abrir grupo"}</h1>
          <p className="text-sm text-muted-foreground">
            El horario se repite cada semana del ciclo. Classer revisa en vivo la disponibilidad del profesor y los choques con sus clases.
          </p>
        </div>
        <div className="flex flex-col items-end gap-1.5">
          <div className="flex items-center gap-2">
            <BotonesDeGuardado
              editando={editando}
              guardando={guardando}
              puedeGuardar={puedeGuardar}
              alGuardar={() => void guardar(false)}
              alCancelar={cancelar}
            />
          </div>
          {!puedeGuardar && motivo ? <p className="text-sm text-muted-foreground">{motivo}</p> : null}
        </div>
      </header>

      {/* En pantallas anchas la vista previa va al lado del editor y se queda
          fija; en las demás va debajo, como en el spec. */}
      <div className="grid items-start gap-6 2xl:grid-cols-[minmax(0,1fr)_minmax(22rem,28rem)]">
        <div className="flex min-w-0 flex-col gap-6">
          <DatosDelGrupo
            materias={materias}
            profesores={profesores}
            ciclos={ciclos}
            materiaId={materiaId}
            profesorId={profesorId}
            cicloId={cicloId}
            cicloElegido={cicloElegido}
            nombre={nombre}
            notas={notas}
            errores={erroresDelGrupo}
            // sedeId y cicloTerminado dicen, para cada profesor, si conviene avisar de que no puede dar clase aquí.
            sedeId={sedeDelGrupo}
            cicloTerminado={cicloTerminado}
            alCambiar={cambiarDato}
            alAlternarCicloElegido={() => setCicloElegido((v) => !v)}
            alCrearCiclo={() => setNuevoCiclo(true)}
          />

          <Card>
            <CardHeader>
              <CardTitle>Horario</CardTitle>
              <CardDescription>
                Los avisos aparecen junto a la clase a la que afectan. Lo que está en rojo impide guardar; lo que está en ámbar, no.
              </CardDescription>
            </CardHeader>
            <CardContent>
              <EditorHorario estado={horario} alCambiar={setHorario} aulas={aulas ?? []} problemas={problemas} />
              {errores.bloques ? <p className="mt-3 text-sm text-destructive">{errores.bloques}</p> : null}
            </CardContent>
          </Card>
        </div>

        <div className="flex min-w-0 flex-col gap-6 2xl:sticky 2xl:top-0">
          <Card>
            <CardHeader>
              <CardTitle>Vista previa de la semana</CardTitle>
              <CardDescription>
                {profesorId === ""
                  ? "Sin profesor asignado: no hay clases con las que comparar."
                  : "Encima de las clases que el profesor ya tiene en los ciclos que se solapan."}
              </CardDescription>
            </CardHeader>
            <CardContent>
              <VistaPreviaSemanal
                horario={horario}
                semana={revisado?.semana ?? []}
                conflictos={revision?.conflictos ?? []}
                disponibilidad={revisado?.disponibilidad ?? []}
                color={materia?.color ?? ""}
                nombreDelGrupo={nombre.trim()}
                // Solo cuando ya llegó una revisión: antes, aún no se sabe.
                sinOtrasClases={profesorId !== "" && revisado !== null && (revisado.semana?.length ?? 0) === 0}
              />
            </CardContent>
          </Card>

          <RevisionDelHorario
            revisado={revisado}
            maximoHoras={configuracion.maximoHorasProfesor}
            conProfesor={profesorId !== ""}
            profesorId={profesorId}
            revisando={revisando}
            bloquea={bloquea}
            faltanDatos={faltanDatos}
            motivo={motivo}
          />

          {/* El calendario muestra lo guardado: hasta guardar no hay grupo que ver. */}
          {editando ? (
            <Button
              variant="outline"
              className="w-full"
              render={<Link to={rutaAlCalendario({ gruposIds: [id], cicloId: existente?.ciclo.id })} />}
            >
              Ver el calendario de este grupo
            </Button>
          ) : (
            <NoDisponible razon="Guarda el grupo para verlo en el calendario.">
              <Button variant="outline" className="w-full" disabled>
                Ver el calendario de este grupo
              </Button>
            </NoDisponible>
          )}
        </div>
      </div>

      <div className="flex flex-wrap items-center justify-end gap-x-4 gap-y-2">
        {!puedeGuardar && motivo ? <p className="text-sm text-muted-foreground">{motivo}</p> : null}
        <BotonesDeGuardado
          editando={editando}
          guardando={guardando}
          puedeGuardar={puedeGuardar}
          alGuardar={() => void guardar(false)}
          alCancelar={cancelar}
        />
      </div>

      {fallo ? (
        <Alert variant="destructive">
          <AlertTitle>No se pudo guardar</AlertTitle>
          <AlertDescription>{fallo.message}</AlertDescription>
        </Alert>
      ) : null}

      {nuevoCiclo ? (
        <CicloFormDialog
          ciclo={null}
          duracionPorDefecto={(configuracion.duracionCicloPorDefecto as DuracionCiclo) ?? DuracionCiclo.CicloMensual}
          alCerrar={() => setNuevoCiclo(false)}
          alGuardar={(ciclo) => {
            setNuevoCiclo(false)
            setCicloId(ciclo.id)
            // La lista de ciclos trae el estado y el ciclo por defecto.
            void recargar()
          }}
        />
      ) : null}

      {confirmacion ? (
        <DialogoDeTraslados
          traslados={confirmacion.revision?.traslados ?? []}
          horario={horario}
          margen={revisado?.margenEntreSedesMin ?? 0}
          alCerrar={() => setConfirmacion(null)}
          alConfirmar={async () => {
            await guardar(true)
          }}
        />
      ) : null}
    </div>
  )
}
