import { useEffect, useState } from "react"
import { Link, useNavigate, useParams } from "react-router"
import { ArrowLeftIcon, CheckIcon, CircleCheckIcon, Loader2Icon, PlusIcon } from "lucide-react"
import {
  aErrorApi,
  AulasService,
  CiclosService,
  ConfiguracionService,
  DuracionCiclo,
  ErrorApi,
  etiquetaEstado,
  GruposService,
  MateriasService,
  ProfesoresService,
  type AdvertenciaTraslado,
  type GrupoEntrada,
  type RevisionEnVivo,
} from "@/lib/api"
import { rutaAlCalendario } from "@/lib/calendario"
import {
  aBloques,
  clasesDe,
  desdeBloques,
  finDe,
  finDeBloque,
  formatearDuracion,
  horarioInicial,
  nombreDia,
  type EstadoHorario,
} from "@/lib/horario"
import { formatearHora } from "@/lib/texto"
import { useCarga } from "@/hooks/useCarga"
import { AvisoError } from "@/components/AvisoError"
import { ConfirmDialog } from "@/components/ConfirmDialog"
import { NoDisponible } from "@/components/NoDisponible"
import { EditorHorario, claveDeClase } from "@/components/horario/EditorHorario"
import { sinProblemas, type ProblemasDeClase } from "@/components/horario/MensajesDeClase"
import { VistaPreviaSemanal } from "@/components/horario/VistaPreviaSemanal"
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { Field, FieldError, FieldGroup, FieldLabel } from "@/components/ui/field"
import { Input } from "@/components/ui/input"
import { Select, SelectContent, SelectGroup, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select"
import { Skeleton } from "@/components/ui/skeleton"
import { Textarea } from "@/components/ui/textarea"
import { toast } from "@/components/ui/toast"
import { CicloFormDialog } from "@/features/ciclos/CicloFormDialog"

const SIN_PROFESOR = "__sin_profesor__"

// VARIANTE_ESTADO es el aspecto de la insignia de cada estado del ciclo.
const VARIANTE_ESTADO: Record<string, "default" | "secondary" | "outline"> = {
  activo: "default",
  programado: "secondary",
  finalizado: "outline",
}

// describirTraslado explica un aviso en el diálogo de confirmación: qué clase
// queda demasiado cerca de cuál, y en qué sede.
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

// GrupoFormPage abre un grupo nuevo (desde la ficha de su sede) o edita uno
// existente: sus datos, el editor de horario y la vista previa. Mientras se
// edita, el backend revisa el horario en vivo y aquí se avisa junto a cada
// clase. Al guardar, el backend manda: si algo bloquea, no se guarda; si hay
// traslados entre sedes, pide confirmar.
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
  // cicloElegido en false muestra el ciclo preseleccionado en gris; la
  // palomita lo convierte en selector (§9.3 del spec).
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
  const cicloActual = ciclos.find((c) => c.ciclo.id === cicloId)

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

  const revision = revisado?.revision ?? null
  const choques = revision?.conflictos ?? []
  // Un choque es interno cuando es entre dos clases de este mismo grupo.
  const choquesInternos = choques.some((c) => c.con.grupoId === "")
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

  const faltanDatos = materiaId === "" || cicloId === "" || nombre.trim() === ""
  // Bloquea lo que impide guardar: una clase inválida, un choque con otra
  // clase del profesor o pasarse del máximo de horas. Los traslados y el aula
  // ocupada solo avisan.
  const bloquea = Boolean(
    revision && ((revision.errores?.length ?? 0) > 0 || (revision.conflictos?.length ?? 0) > 0 || revision.excesoDeHoras),
  )
  const puedeGuardar = !guardando && !faltanDatos && !bloquea && !revisando && clasesDe(horario).length > 0
  // motivo dice, junto a los botones, por qué todavía no se puede guardar.
  const motivo = revisando
    ? "Revisando el horario…"
    : faltanDatos
      ? `Falta ${[materiaId === "" ? "la materia" : null, cicloId === "" ? "el ciclo" : null, nombre.trim() === "" ? "el nombre" : null].filter(Boolean).join(", ")}.`
      : revision?.excesoDeHoras
        ? "Con este horario el profesor se pasa de su máximo de horas: quita clase o baja la duración."
        : bloquea
          ? "El horario tiene clases inválidas o que chocan con otras del profesor: corrige los días marcados."
        : clasesDe(horario).length === 0
          ? "Agrega al menos una clase al horario."
          : ""
  const hayAvisos =
    Boolean(revision?.excesoDeHoras) ||
    (revision && (revision.traslados?.length ?? 0) + (revision.avisosAula?.length ?? 0) > 0)

  const quitarError = (campo: string) =>
    setErrores((prev) => {
      if (!(campo in prev)) return prev
      const resto = { ...prev }
      delete resto[campo]
      return resto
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
  const OPCIONES_CICLOS = ciclos.map((c) => ({ value: c.ciclo.id, label: `${c.ciclo.nombre} · ${etiquetaEstado(c.estado)}` }))
  const OPCIONES_MATERIAS = materias.map((m) => ({ value: m.materia.id, label: m.materia.nombre }))
  const OPCIONES_PROFESORES = [
    { value: SIN_PROFESOR, label: "Sin asignar" },
    ...profesores.map((p) => ({ value: p.profesor.id, label: `${p.profesor.nombres} ${p.profesor.apellidos}` })),
  ]
  const materia = materias.find((m) => m.materia.id === materiaId)?.materia
  const traslados = confirmacion?.revision?.traslados ?? []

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
            El horario se repite cada semana del ciclo. Classer revisa en vivo los choques con las clases del profesor.
          </p>
        </div>
        <div className="flex flex-col items-end gap-1.5">
          <div className="flex items-center gap-2">
            <Button variant="outline" onClick={cancelar} disabled={guardando}>
              Cancelar
            </Button>
            <Button onClick={() => void guardar(false)} disabled={!puedeGuardar}>
              {guardando ? <Loader2Icon className="animate-spin" aria-hidden="true" /> : null}
              {editando ? "Guardar cambios" : "Abrir grupo"}
            </Button>
          </div>
          {!puedeGuardar && motivo ? <p className="text-sm text-muted-foreground">{motivo}</p> : null}
        </div>
      </header>

      {/* En pantallas anchas la vista previa va al lado del editor y se queda
          fija; en las demás va debajo, como en el spec. */}
      <div className="grid items-start gap-6 2xl:grid-cols-[minmax(0,1fr)_minmax(22rem,28rem)]">
        <div className="flex min-w-0 flex-col gap-6">
          <Card>
            <CardHeader>
              <CardTitle>Datos del grupo</CardTitle>
            </CardHeader>
            <CardContent>
              <FieldGroup>
                <div className="grid gap-4 md:grid-cols-2">
                  <Field data-invalid={Boolean(errores.materiaId)}>
                    <FieldLabel htmlFor="grupo-materia">Materia</FieldLabel>
                    <Select
                      items={OPCIONES_MATERIAS}
                      value={materiaId}
                      onValueChange={(v) => {
                        if (!v) return
                        setMateriaId(v)
                        quitarError("materiaId")
                      }}
                    >
                      <SelectTrigger id="grupo-materia" className="w-full">
                        <SelectValue placeholder="Elige la materia" />
                      </SelectTrigger>
                      <SelectContent>
                        <SelectGroup>
                          {OPCIONES_MATERIAS.map((opcion) => (
                            <SelectItem key={opcion.value} value={opcion.value}>
                              {opcion.label}
                            </SelectItem>
                          ))}
                        </SelectGroup>
                      </SelectContent>
                    </Select>
                    {errores.materiaId ? <FieldError>{errores.materiaId}</FieldError> : null}
                  </Field>

                  <Field data-invalid={Boolean(errores.profesorId)}>
                    <FieldLabel htmlFor="grupo-profesor">Profesor</FieldLabel>
                    <Select
                      items={OPCIONES_PROFESORES}
                      value={profesorId === "" ? SIN_PROFESOR : profesorId}
                      onValueChange={(v) => {
                        if (!v) return
                        setProfesorId(v === SIN_PROFESOR ? "" : v)
                        quitarError("profesorId")
                      }}
                    >
                      <SelectTrigger id="grupo-profesor" className="w-full">
                        <SelectValue />
                      </SelectTrigger>
                      <SelectContent>
                        <SelectGroup>
                          {OPCIONES_PROFESORES.map((opcion) => (
                            <SelectItem key={opcion.value} value={opcion.value}>
                              {opcion.label}
                            </SelectItem>
                          ))}
                        </SelectGroup>
                      </SelectContent>
                    </Select>
                    {errores.profesorId ? <FieldError>{errores.profesorId}</FieldError> : null}
                  </Field>
                </div>

                <Field data-invalid={Boolean(errores.cicloId)}>
                  <FieldLabel>Ciclo</FieldLabel>
                  <div className="flex flex-wrap items-center gap-2">
                    {cicloElegido ? (
                      <Select
                        items={OPCIONES_CICLOS}
                        value={cicloId}
                        onValueChange={(v) => {
                          if (!v) return
                          setCicloId(v)
                          quitarError("cicloId")
                        }}
                      >
                        <SelectTrigger className="w-64 max-w-full" aria-label="Ciclo">
                          <SelectValue placeholder="Elige el ciclo" />
                        </SelectTrigger>
                        <SelectContent>
                          <SelectGroup>
                            {ciclos.map((c) => (
                              <SelectItem key={c.ciclo.id} value={c.ciclo.id}>
                                {c.ciclo.nombre}
                                <Badge variant={VARIANTE_ESTADO[c.estado] ?? "outline"}>{etiquetaEstado(c.estado)}</Badge>
                              </SelectItem>
                            ))}
                          </SelectGroup>
                        </SelectContent>
                      </Select>
                    ) : (
                      // El ciclo preseleccionado aparece en gris, sin selector.
                      <p className="flex flex-wrap items-center gap-2 rounded-lg bg-muted px-3 py-1.5 text-sm text-muted-foreground">
                        <span>{cicloActual?.ciclo.nombre}</span>
                        {cicloActual ? <Badge variant={VARIANTE_ESTADO[cicloActual.estado] ?? "outline"}>{etiquetaEstado(cicloActual.estado)}</Badge> : null}
                        {cicloActual?.porDefecto ? <span className="text-xs">Es el ciclo que se toma al abrir un grupo.</span> : null}
                      </p>
                    )}
                    <Button
                      variant="ghost"
                      size="icon-sm"
                      aria-label={cicloElegido ? "Volver al ciclo propuesto" : "Cambiar de ciclo"}
                      aria-pressed={cicloElegido}
                      title={cicloElegido ? "Volver al ciclo propuesto" : "Cambiar de ciclo"}
                      onClick={() => setCicloElegido((v) => !v)}
                    >
                      <CheckIcon aria-hidden="true" />
                    </Button>
                    <Button variant="outline" size="sm" onClick={() => setNuevoCiclo(true)}>
                      <PlusIcon aria-hidden="true" />
                      Nuevo ciclo
                    </Button>
                  </div>
                  {errores.cicloId ? <FieldError>{errores.cicloId}</FieldError> : null}
                </Field>

                <Field data-invalid={Boolean(errores.nombre)}>
                  <FieldLabel htmlFor="grupo-nombre">Nombre del grupo</FieldLabel>
                  <Input
                    id="grupo-nombre"
                    value={nombre}
                    onChange={(e) => {
                      setNombre(e.target.value)
                      setNombreEditado(true)
                      quitarError("nombre")
                    }}
                    placeholder="p. ej. Inglés Básico – G1"
                    maxLength={160}
                    autoComplete="off"
                  />
                  {errores.nombre ? <FieldError>{errores.nombre}</FieldError> : null}
                </Field>

                <Field data-invalid={Boolean(errores.notas)}>
                  <FieldLabel htmlFor="grupo-notas">Notas</FieldLabel>
                  <Textarea id="grupo-notas" value={notas} onChange={(e) => setNotas(e.target.value)} placeholder="Opcional" rows={2} />
                  {errores.notas ? <FieldError>{errores.notas}</FieldError> : null}
                </Field>
              </FieldGroup>
            </CardContent>
          </Card>

          <Card>
            <CardHeader>
              <CardTitle>Horario</CardTitle>
              <CardDescription>
                Los avisos aparecen junto a la clase a la que afectan. Lo que está en rojo impide guardar; lo que está en
                ámbar, no.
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
                color={materia?.color ?? ""}
                nombreDelGrupo={nombre.trim()}
              />
            </CardContent>
          </Card>

          <Card>
            <CardHeader>
              <CardTitle>Revisión del horario</CardTitle>
              {profesorId !== "" ? (
                <CardDescription>Máximo del profesor: {revisado?.maximoHoras ?? configuracion.maximoHorasProfesor} h de clase por semana.</CardDescription>
              ) : null}
            </CardHeader>
            <CardContent className="flex flex-col gap-3">
              {revisando ? (
                <p className="flex items-center gap-2 text-sm text-muted-foreground">
                  <Loader2Icon className="size-4 animate-spin" aria-hidden="true" />
                  Revisando el horario…
                </p>
              ) : null}

              {revision?.excesoDeHoras ? (
                <Alert variant="destructive">
                  <AlertTitle>Supera el máximo de horas</AlertTitle>
                  <AlertDescription>
                    El profesor quedaría con {formatearDuracion(revision.excesoDeHoras.totalMin)} de clase por semana y el
                    máximo es {formatearDuracion(revision.excesoDeHoras.maximoMin)}.
                  </AlertDescription>
                </Alert>
              ) : null}

              {choques.length > 0 ? (
                <Alert variant="destructive">
                  <AlertTitle>El horario choca con clases del profesor</AlertTitle>
                  <AlertDescription>
                    {choques.length === 1
                      ? `Hay una clase que se pisa con otra ${choquesInternos ? "de este mismo grupo" : "que el profesor ya tiene"}. Corrige el día marcado para poder guardar.`
                      : `Hay ${choques.length} clases que se pisan con otras ${choquesInternos ? "de este mismo grupo" : "que el profesor ya tiene"}. Corrige los días marcados para poder guardar.`}
                  </AlertDescription>
                </Alert>
              ) : null}

              {(revision?.traslados?.length ?? 0) > 0 ? (
                <Alert>
                  <AlertTitle>Clases en sedes distintas muy seguidas</AlertTitle>
                  <AlertDescription>
                    {revision?.traslados?.length === 1 ? "Hay una clase" : `Hay ${revision?.traslados?.length} clases`} a
                    poco tiempo de otra en una sede distinta. Podrás guardar si confirmas{" "}
                    {revisado?.margenEntreSedesMin
                      ? `(se recomiendan al menos ${revisado.margenEntreSedesMin} min entre sedes)`
                      : ""}
                    .
                  </AlertDescription>
                </Alert>
              ) : null}

              {(revision?.avisosAula?.length ?? 0) > 0 ? (
                <Alert>
                  <AlertTitle>Aula ocupada</AlertTitle>
                  <AlertDescription>
                    {(revision?.avisosAula?.length ?? 0) === 1
                      ? "Una clase usa un aula que ya está ocupada a esa hora. Es solo un aviso: puedes guardar igualmente."
                      : `${revision?.avisosAula?.length} clases usan un aula que ya está ocupada a esa hora. Es solo un aviso: puedes guardar igualmente.`}
                  </AlertDescription>
                </Alert>
              ) : null}

              {revision && !revisando && !bloquea && !hayAvisos ? (
                <p className="flex items-center gap-2 text-sm text-emerald-700 dark:text-emerald-400">
                  <CircleCheckIcon className="size-4 shrink-0" aria-hidden="true" />
                  Sin problemas: se puede guardar.
                </p>
              ) : null}

              {faltanDatos ? <p className="text-sm text-muted-foreground">{motivo}</p> : null}
            </CardContent>
          </Card>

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
        <Button variant="outline" onClick={cancelar} disabled={guardando}>
          Cancelar
        </Button>
        <Button onClick={() => void guardar(false)} disabled={!puedeGuardar}>
          {guardando ? <Loader2Icon className="animate-spin" aria-hidden="true" /> : null}
          {editando ? "Guardar cambios" : "Abrir grupo"}
        </Button>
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
        <ConfirmDialog
          abierto
          titulo="Hay clases en sedes distintas muy seguidas"
          descripcion={
            <div className="flex flex-col gap-2">
              <p>El profesor tendría que cambiarse de sede entre estas clases. No se descuenta tiempo de traslado: tú decides.</p>
              <ul className="list-disc pl-5">
                {traslados.map((aviso, i) => (
                  <li key={i}>{describirTraslado(aviso, horario, revisado?.margenEntreSedesMin ?? 0)}</li>
                ))}
              </ul>
            </div>
          }
          etiquetaConfirmar="Continuar y guardar"
          alCerrar={() => setConfirmacion(null)}
          alConfirmar={async () => {
            await guardar(true)
          }}
        />
      ) : null}
    </div>
  )
}
