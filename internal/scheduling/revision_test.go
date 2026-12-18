package scheduling

import (
	"testing"

	"github.com/JS-Taiyou/classer/internal/domain"
)

// detalleDe crea un grupo con un bloque por día indicado, para las pruebas de
// la revisión. Sede y materia toman el nombre que se les pasa.
func detalleDe(id, sedeID, nombre string, ciclo domain.Ciclo, profesorID *string, bloques ...domain.BloqueHorario) domain.GrupoDetalle {
	detalle := domain.GrupoDetalle{
		Grupo:   domain.Grupo{SedeID: sedeID, Nombre: nombre},
		Sede:    domain.Sede{Nombre: "Sede " + sedeID},
		Ciclo:   ciclo,
		Materia: domain.Materia{Nombre: "Materia de " + nombre},
		Bloques: bloques,
	}
	detalle.Grupo.ID = id
	if profesorID != nil {
		detalle.Profesor = &domain.Profesor{Nombres: "Ana"}
		detalle.Profesor.ID = *profesorID
	}
	return detalle
}

func TestBloquesDeGruposSoloTraeLosCiclosQueSeSolapan(t *testing.T) {
	enero := cicloDe("2027-01-10", "2027-02-08")
	septiembre := cicloDe("2026-09-01", "2026-09-30")
	intensivo := cicloDe("2027-01-20", "2027-01-29")
	profesor := "p1"
	grupos := []domain.GrupoDetalle{
		detalleDe("g1", "norte", "Enero – G1", enero, &profesor, bloque(1, 420, 60, 0, 0)),
		detalleDe("g2", "sur", "Septiembre – G1", septiembre, &profesor, bloque(1, 420, 60, 0, 0)),
		detalleDe("g3", "norte", "Intensivo – G1", intensivo, &profesor, bloque(2, 420, 60, 0, 0)),
	}

	var existentes []BloqueExistente
	if existentes = BloquesDeGrupos(grupos, &enero); len(existentes) != 2 {
		t.Fatalf("con enero entran los grupos que se solapan con enero, salieron %d: %+v", len(existentes), existentes)
	}
	if existentes[0].GrupoNombre != "Enero – G1" || existentes[1].GrupoNombre != "Intensivo – G1" {
		t.Errorf("se coló un grupo de un ciclo que no se solapa: %+v", existentes)
	}
	// El intensivo está dentro de enero: cuenta, aunque sea más corto.
	if existentes[1].SedeNombre != "Sede norte" || existentes[1].ProfesorID == nil || *existentes[1].ProfesorID != "p1" {
		t.Errorf("el bloque existente no trae los datos de su grupo: %+v", existentes[1])
	}
	if todas := BloquesDeGrupos(grupos, nil); len(todas) != 3 {
		t.Errorf("sin ciclo de referencia entran todos, salieron %d", len(todas))
	}
}

func TestCargasDeGrupos(t *testing.T) {
	enero := cicloDe("2027-01-10", "2027-02-08")
	profesor := "p1"
	cargas := CargasDeGrupos([]domain.GrupoDetalle{
		detalleDe("g1", "norte", "A", enero, &profesor, bloque(1, 420, 120, 0, 0), bloque(3, 420, 120, 0, 0)),
		detalleDe("g2", "sur", "B", enero, &profesor, bloque(2, 420, 90, 30, 45)),
	})
	// Dos grupos del mismo ciclo producen dos cargas: CargaMaxima las suma por semana.
	if len(cargas) != 2 || cargas[0].Minutos != 240 || cargas[1].Minutos != 90 {
		t.Errorf("CargasDeGrupos() = %+v; se esperaba 240 y 90 minutos (el descanso no cuenta)", cargas)
	}
	if cargas[0].Ciclo != enero {
		t.Errorf("la carga no trae su ciclo: %+v", cargas[0])
	}
}

func TestRevisarHorario(t *testing.T) {
	ciclo := cicloDe("2027-01-10", "2027-02-08")
	profesor := "p1"
	// El profesor ya da clase los lunes y miércoles de 7:00 a 9:00 en la sede norte.
	yaTiene := []domain.GrupoDetalle{
		detalleDe("g1", "norte", "Matemáticas I – G1", ciclo, &profesor, bloque(1, 420, 120, 0, 0), bloque(3, 420, 120, 0, 0)),
	}
	aula := "aula1"
	// Otra clase usa el aula los martes de 8:00 a 10:00.
	aulaOcupada := []domain.GrupoDetalle{
		detalleDe("g2", "sur", "Historia – G1", ciclo, nil, func() domain.BloqueHorario {
			b := bloque(2, 480, 120, 0, 0)
			b.Modalidad = domain.ModalidadAula
			b.AulaID = &aula
			return b
		}()),
	}
	base := ContextoHorario{
		Ciclo:               ciclo,
		SedeID:              "sur",
		MaximoHoras:         30,
		MargenEntreSedesMin: 30,
		BloquesDelProfesor:  BloquesDeGrupos(yaTiene, &ciclo),
		Cargas:              CargasDeGrupos(yaTiene),
		BloquesDeAulas:      BloquesDeGrupos(aulaOcupada, &ciclo),
	}

	t.Run("un hueco entre clases no es conflicto", func(t *testing.T) {
		// Lunes de 9:00 a 10:00: empieza cuando termina la otra.
		revision := RevisarHorario([]domain.BloqueHorario{bloque(1, 540, 60, 0, 0)}, base)
		if revision.Bloquea() || len(revision.Conflictos) != 0 {
			t.Errorf("una clase pegada a otra no bloquea, dio %+v", revision)
		}
		if revision.Horas.ClaseMin != 60 {
			t.Errorf("Horas.ClaseMin = %d, se esperaba 60", revision.Horas.ClaseMin)
		}
	})

	t.Run("pisa una clase del profesor y dice cuál", func(t *testing.T) {
		revision := RevisarHorario([]domain.BloqueHorario{bloque(1, 480, 60, 0, 0)}, base)
		if !revision.Bloquea() || len(revision.Conflictos) != 1 {
			t.Fatalf("debe haber exactamente un conflicto que bloquee, dio %+v", revision)
		}
		c := revision.Conflictos[0]
		if c.IndiceBloque != 0 || c.DiaSemana != 1 || c.Inicio != 480 || c.Fin != 540 {
			t.Errorf("el conflicto no señala el bloque y el tramo: %+v", c)
		}
		// El mensaje de §7.1 nombra al grupo, la materia y la sede.
		if c.Con.GrupoNombre != "Matemáticas I – G1" || c.Con.MateriaNombre != "Materia de Matemáticas I – G1" || c.Con.SedeNombre != "Sede norte" {
			t.Errorf("el conflicto no explica contra quién es: %+v", c.Con)
		}
	})

	t.Run("dos bloques del mismo grupo se pisan", func(t *testing.T) {
		revision := RevisarHorario([]domain.BloqueHorario{
			bloque(2, 480, 120, 0, 0),
			bloque(2, 540, 60, 0, 0),
		}, base)
		if !revision.Bloquea() || len(revision.Conflictos) != 1 || revision.Conflictos[0].IndiceBloque != 1 {
			t.Errorf("el segundo bloque debe chocar con el primero, dio %+v", revision.Conflictos)
		}
	})

	t.Run("el aula ocupada solo avisa", func(t *testing.T) {
		bloques := []domain.BloqueHorario{bloque(2, 480, 60, 0, 0)}
		bloques[0].Modalidad = domain.ModalidadAula
		bloques[0].AulaID = &aula
		revision := RevisarHorario(bloques, base)
		if revision.Bloquea() {
			t.Errorf("el aviso de aula no debe bloquear, dio %+v", revision)
		}
		if len(revision.AvisosAula) != 1 || revision.AvisosAula[0].Con.GrupoNombre != "Historia – G1" {
			t.Errorf("debe avisar del aula ocupada, dio %+v", revision.AvisosAula)
		}
	})

	t.Run("clases pegadas en sedes distintas piden confirmar", func(t *testing.T) {
		// Lunes de 9:00 a 10:00 en otra sede: el profesor no tendría margen para trasladarse.
		revision := RevisarHorario([]domain.BloqueHorario{bloque(1, 540, 60, 0, 0)}, base)
		if len(revision.Traslados) != 1 || revision.Traslados[0].HolguraMin != 0 || revision.Traslados[0].IndiceBloque != 0 {
			t.Errorf("debe avisar del traslado sin holgura, dio %+v", revision.Traslados)
		}
		if revision.Bloquea() {
			t.Errorf("el traslado no bloquea: se confirma y se guarda, dio %+v", revision)
		}
		// Con una hora libre entre clase y clase no hay aviso.
		libre := RevisarHorario([]domain.BloqueHorario{bloque(1, 600, 60, 0, 0)}, base)
		if len(libre.Traslados) != 0 {
			t.Errorf("con 60 minutos de holgura no debe avisar, dio %+v", libre.Traslados)
		}
	})

	t.Run("sin profesor no hay conflictos ni traslados", func(t *testing.T) {
		sinProfesor := base
		sinProfesor.BloquesDelProfesor = nil
		sinProfesor.Cargas = nil
		revision := RevisarHorario([]domain.BloqueHorario{bloque(1, 420, 120, 0, 0)}, sinProfesor)
		if revision.Bloquea() || len(revision.Traslados) != 0 {
			t.Errorf("un grupo sin profesor no choca con nadie, dio %+v", revision)
		}
	})

	t.Run("el máximo de horas bloquea", func(t *testing.T) {
		// Ya tiene 4 h; con 30 h más, en tres días, se pasa de las 30.
		exigente := base
		exigente.MaximoHoras = 30
		revision := RevisarHorario([]domain.BloqueHorario{
			bloque(5, 420, 600, 0, 0), bloque(6, 420, 600, 0, 0), bloque(7, 420, 600, 0, 0),
		}, exigente)
		if !revision.Bloquea() || revision.ExcesoDeHoras == nil {
			t.Fatalf("debe bloquear por exceso de horas, dio %+v", revision)
		}
		if revision.ExcesoDeHoras.TotalMin != 240+1800 || revision.ExcesoDeHoras.MaximoMin != 1800 {
			t.Errorf("exceso = %+v", revision.ExcesoDeHoras)
		}
		// Justo en el límite sí se guarda.
		exigente.MaximoHoras = 34
		if alLimite := RevisarHorario([]domain.BloqueHorario{bloque(5, 420, 600, 0, 0), bloque(6, 420, 600, 0, 0), bloque(7, 420, 600, 0, 0)}, exigente); alLimite.ExcesoDeHoras != nil {
			t.Errorf("con 34 h de máximo, 34 h no es exceso, dio %+v", alLimite.ExcesoDeHoras)
		}
	})

	t.Run("un bloque inválido se señala por su posición", func(t *testing.T) {
		revision := RevisarHorario([]domain.BloqueHorario{bloque(1, 600, 60, 0, 0), bloque(2, 600, 120, 60, 100)}, base)
		if !revision.Bloquea() || len(revision.Errores) != 1 || revision.Errores[0].Campo != "bloques.1.descansoEnMin" {
			t.Errorf("el descanso muy tarde debe fallar en bloques.1, dio %+v", revision.Errores)
		}
	})

	t.Run("sin bloques no hay nada que revisar", func(t *testing.T) {
		if revision := RevisarHorario(nil, base); revision.Bloquea() {
			t.Errorf("sin bloques la revisión no bloquea (eso lo revisa el servicio), dio %+v", revision)
		}
	})
}
