import { CheckIcon, PlusIcon } from "lucide-react"
import { etiquetaEstado, type CicloConEstado, type MateriaEnLista, type ProfesorEnLista, VARIANTE_ESTADO } from "@/lib/api"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { Field, FieldError, FieldGroup, FieldLabel } from "@/components/ui/field"
import { Input } from "@/components/ui/input"
import { Select, SelectContent, SelectGroup, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select"
import { Textarea } from "@/components/ui/textarea"

// SIN_PROFESOR es el valor de la opción que deja el grupo sin profesor: un
// selector no admite el valor vacío como opción.
const SIN_PROFESOR = "__sin_profesor__"

// CampoDeDatos es cada dato del grupo que el usuario captura en esta tarjeta.
export type CampoDeDatos = "materiaId" | "profesorId" | "cicloId" | "nombre" | "notas"

interface DatosDelGrupoProps {
  materias: MateriaEnLista[]
  profesores: ProfesorEnLista[]
  ciclos: CicloConEstado[]
  materiaId: string
  // profesorId queda vacío cuando el grupo no tiene profesor.
  profesorId: string
  cicloId: string
  // cicloElegido en false muestra el ciclo preseleccionado en gris; la
  // palomita lo convierte en selector (§9.3 del spec).
  cicloElegido: boolean
  nombre: string
  notas: string
  // errores son los que devolvió el backend al guardar, por campo, más los de
  // la revisión en vivo que no son de una clase (el profesor no puede en esta sede).
  errores: Record<string, string>
  // sedeId es la del grupo y cicloTerminado, si su ciclo ya acabó: juntos dice
  // cuándo conviene avisar, en cada profesor, de que no puede dar clase aquí.
  sedeId: string
  cicloTerminado: boolean
  // alCambiar recibe el dato nuevo; con profesorId vacío, que queda sin profesor.
  alCambiar: (campo: CampoDeDatos, valor: string) => void
  alAlternarCicloElegido: () => void
  alCrearCiclo: () => void
}

// DatosDelGrupo es la tarjeta con lo que identifica al grupo: materia,
// profesor, ciclo, nombre y notas. Es un formulario controlado: solo muestra
// los valores y avisa de los cambios.
export function DatosDelGrupo({
  materias,
  profesores,
  ciclos,
  materiaId,
  profesorId,
  cicloId,
  cicloElegido,
  nombre,
  notas,
  errores,
  sedeId,
  cicloTerminado,
  alCambiar,
  alAlternarCicloElegido,
  alCrearCiclo,
}: DatosDelGrupoProps) {
  const opcionesMaterias = materias.map((m) => ({ value: m.materia.id, label: m.materia.nombre }))
  const opcionesProfesores = [
    { value: SIN_PROFESOR, label: "Sin asignar" },
    ...profesores.map((p) => ({ value: p.profesor.id, label: `${p.profesor.nombres} ${p.profesor.apellidos}` })),
  ]
  // Quien tiene disponibilidad capturada y no incluye esta sede: se avisa en su
  // opción, para no elegirlo por descuido. En un ciclo terminado no importa.
  const sinDisponibilidadAqui = new Set(
    cicloTerminado
      ? []
      : profesores
          .filter((p) => (p.sedesDisponibles?.length ?? 0) > 0 && !p.sedesDisponibles?.includes(sedeId))
          .map((p) => p.profesor.id),
  )
  const opcionesCiclos = ciclos.map((c) => ({ value: c.ciclo.id, label: `${c.ciclo.nombre} · ${etiquetaEstado(c.estado)}` }))
  const cicloActual = ciclos.find((c) => c.ciclo.id === cicloId)

  return (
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
                items={opcionesMaterias}
                value={materiaId}
                onValueChange={(v) => {
                  if (v) alCambiar("materiaId", v)
                }}
              >
                <SelectTrigger id="grupo-materia" className="w-full">
                  <SelectValue placeholder="Elige la materia" />
                </SelectTrigger>
                <SelectContent>
                  <SelectGroup>
                    {opcionesMaterias.map((opcion) => (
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
                items={opcionesProfesores}
                value={profesorId === "" ? SIN_PROFESOR : profesorId}
                onValueChange={(v) => {
                  if (!v) return
                  alCambiar("profesorId", v === SIN_PROFESOR ? "" : v)
                }}
              >
                <SelectTrigger id="grupo-profesor" className="w-full">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectGroup>
                    {opcionesProfesores.map((opcion) => (
                      <SelectItem key={opcion.value} value={opcion.value}>
                        {opcion.label}
                        {sinDisponibilidadAqui.has(opcion.value) ? <span className="text-muted-foreground">sin disponibilidad en esta sede</span> : null}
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
                  items={opcionesCiclos}
                  value={cicloId}
                  onValueChange={(v) => {
                    if (v) alCambiar("cicloId", v)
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
                onClick={alAlternarCicloElegido}
              >
                <CheckIcon aria-hidden="true" />
              </Button>
              <Button variant="outline" size="sm" onClick={alCrearCiclo}>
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
              onChange={(e) => alCambiar("nombre", e.target.value)}
              placeholder="p. ej. Inglés Básico – G1"
              maxLength={160}
              autoComplete="off"
            />
            {errores.nombre ? <FieldError>{errores.nombre}</FieldError> : null}
          </Field>

          <Field data-invalid={Boolean(errores.notas)}>
            <FieldLabel htmlFor="grupo-notas">Notas</FieldLabel>
            <Textarea id="grupo-notas" value={notas} onChange={(e) => alCambiar("notas", e.target.value)} placeholder="Opcional" rows={2} />
            {errores.notas ? <FieldError>{errores.notas}</FieldError> : null}
          </Field>
        </FieldGroup>
      </CardContent>
    </Card>
  )
}
