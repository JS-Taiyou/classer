package scheduling

import "github.com/JS-Taiyou/classer/internal/domain"

// ContextoHorario reúne con qué se compara el horario de un grupo. Lo prepara
// el llamador con datos de la base: aquí no se consulta nada.
type ContextoHorario struct {
	// Ciclo es el del grupo que se guarda: decide qué otros grupos cuentan.
	Ciclo domain.Ciclo
	// SedeID es la sede del grupo, para el aviso de traslado.
	SedeID string
	// BloquesDelProfesor son las clases que el profesor ya tiene, en todas las
	// sedes y en los ciclos que se solapan con el del grupo. Si el grupo no
	// tiene profesor, va vacío.
	BloquesDelProfesor []BloqueExistente
	// Cargas es lo que el profesor ya tiene cada semana en cada uno de sus
	// otros grupos, sumando todas las sedes.
	Cargas []CargaAsignada
	// BloquesDeAulas son las clases que ya usan las aulas del horario, en los
	// ciclos que se solapan con el del grupo.
	BloquesDeAulas []BloqueExistente
	// MaximoHoras es el tope semanal de clase por profesor; con 0 no se revisa.
	MaximoHoras int
	// MargenEntreSedesMin son los minutos libres mínimos entre dos clases en
	// sedes distintas; con 0 el aviso se apaga.
	MargenEntreSedesMin int
	// Disponibilidad es lo que el profesor puede dar clase, por sede (ver
	// NuevaDisponibilidad). Vacía si no la capturó: entonces no restringe.
	Disponibilidad Disponibilidad
}

// Revision es el resultado de revisar el horario de un grupo antes de
// guardarlo: lo que impide guardarlo y lo que solo requiere atención. Los
// índices de bloque refieren a la lista candidata tal como se recibió.
type Revision struct {
	// Errores son los de cada bloque aislado (reglas de §5 del spec) y los de
	// las clases que quedan fuera de la disponibilidad del profesor en la sede
	// del grupo. Si el profesor no puede en esa sede, el error es del campo
	// profesorId.
	Errores domain.ErroresValidacion `json:"errores"`
	// Conflictos son los solapes con clases que el profesor ya tiene en otros
	// grupos, o entre dos bloques de este mismo grupo. Impiden guardar.
	Conflictos []Conflicto `json:"conflictos"`
	// AvisosAula son los solapes con clases que ya usan el aula. Solo advierten.
	AvisosAula []Conflicto `json:"avisosAula"`
	// ExcesoDeHoras se informa cuando el profesor quedaría, alguna semana del
	// ciclo, por encima de su máximo. Impide guardar.
	ExcesoDeHoras *ExcesoHoras `json:"excesoDeHoras"`
	// Traslados son las clases en otra sede demasiado seguidas. Piden confirmar.
	Traslados []AdvertenciaTraslado `json:"traslados"`
	// Horas totaliza el horario candidato.
	Horas ResumenHoras `json:"horas"`
}

// Bloquea indica si la revisión impide guardar: hay bloques inválidos o fuera
// de la disponibilidad del profesor, el profesor ya tiene clase en ese horario
// o se pasa de su máximo de horas. Los avisos de aula y de traslado no bloquean.
func (r Revision) Bloquea() bool {
	return len(r.Errores) > 0 || len(r.Conflictos) > 0 || r.ExcesoDeHoras != nil
}

// RevisarHorario aplica todas las reglas de §7 del spec al horario de un grupo.
// candidatos son los bloques del grupo en el orden en que los conoce la
// interfaz; los índices de los resultados apuntan a esa misma lista.
//
// Quien llama ya filtró lo existente: solo los ciclos que se solapan con el
// del grupo, y sin el propio grupo cuando se está editando. También decide si
// la disponibilidad del profesor cuenta: la deja fuera de contexto cuando no.
func RevisarHorario(candidatos []domain.BloqueHorario, contexto ContextoHorario) Revision {
	revision := Revision{
		Horas: HorasSemanales(candidatos),
	}

	// Lo que no depende de otros: cada bloque aislado, y que quepa en lo que el
	// profesor puede dar clase en la sede del grupo.
	revision.Errores = ValidarBloques(candidatos)
	revision.Errores = append(revision.Errores, FueraDeDisponibilidad(candidatos, contexto.SedeID, contexto.Disponibilidad)...)

	// Un choque entre dos bloques del mismo grupo es tan inválido como uno
	// contra otra clase del profesor.
	revision.Conflictos = ConflictosInternos(candidatos)
	revision.Conflictos = append(revision.Conflictos, Conflictos(candidatos, contexto.BloquesDelProfesor)...)

	revision.AvisosAula = Conflictos(candidatos, contexto.BloquesDeAulas)

	if len(candidatos) > 0 {
		if exceso, sePasa := ExcesoDeHoras(contexto.Ciclo, candidatos, contexto.Cargas, contexto.MaximoHoras); sePasa {
			revision.ExcesoDeHoras = &exceso
		}
		revision.Traslados = AdvertenciasTraslado(candidatos, contexto.BloquesDelProfesor, contexto.SedeID, contexto.MargenEntreSedesMin)
	}

	return revision
}

// DiasConProblema devuelve los días de la semana con un conflicto de profesor,
// sin repetir. Sirve para que la interfaz marque la fila del editor.
func DiasConProblema(conflictos []Conflicto) []int {
	vistos := map[int]bool{}
	var dias []int
	for _, conflicto := range conflictos {
		if conflicto.DiaSemana > 0 && !vistos[conflicto.DiaSemana] {
			vistos[conflicto.DiaSemana] = true
			dias = append(dias, conflicto.DiaSemana)
		}
	}
	return dias
}

// BloquesDeGrupos convierte los bloques de una lista de grupos en bloques
// existentes, con los datos de su grupo para poder explicar un conflicto. Si
// solapanCon no es nil, solo entran los de los ciclos que se solapan con él:
// un grupo de septiembre y otro de enero pueden usar la misma hora.
func BloquesDeGrupos(grupos []domain.GrupoDetalle, solapanCon *domain.Ciclo) []BloqueExistente {
	var existentes []BloqueExistente
	for _, grupo := range grupos {
		if solapanCon != nil && !CiclosSeSolapan(grupo.Ciclo, *solapanCon) {
			continue
		}
		for _, bloque := range grupo.Bloques {
			existente := BloqueExistente{
				Bloque:        bloque,
				GrupoID:       grupo.Grupo.ID,
				GrupoNombre:   grupo.Grupo.Nombre,
				MateriaNombre: grupo.Materia.Nombre,
				SedeID:        grupo.Grupo.SedeID,
				SedeNombre:    grupo.Sede.Nombre,
				AulaID:        bloque.AulaID,
			}
			if grupo.Profesor != nil {
				profesorID := grupo.Profesor.ID
				existente.ProfesorID = &profesorID
			}
			existentes = append(existentes, existente)
		}
	}
	return existentes
}

// CargasDeGrupos suma, para cada ciclo, los minutos de clase por semana de los
// grupos de ese ciclo. Es lo que un profesor ya tiene asignado, por ciclo.
func CargasDeGrupos(grupos []domain.GrupoDetalle) []CargaAsignada {
	var cargas []CargaAsignada
	for _, grupo := range grupos {
		carga := CargaAsignada{Ciclo: grupo.Ciclo, Minutos: HorasSemanales(grupo.Bloques).ClaseMin}
		cargas = append(cargas, carga)
	}
	return cargas
}
