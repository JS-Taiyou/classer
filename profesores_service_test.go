package main

import (
	"errors"
	"testing"

	"github.com/JS-Taiyou/classer/internal/domain"
	"github.com/JS-Taiyou/classer/internal/scheduling"
	"github.com/JS-Taiyou/classer/internal/store"
)

// profesorConVariosCiclos devuelve, de los datos de demostración, el primer
// profesor que tiene grupos en más de un ciclo, y sus ciclos.
func profesorConVariosCiclos(t *testing.T, datos store.Datos) (string, []domain.Ciclo) {
	t.Helper()
	porProfesor := map[string]map[string]bool{}
	for _, grupo := range datos.Grupos {
		if grupo.ProfesorID == nil {
			continue
		}
		if porProfesor[*grupo.ProfesorID] == nil {
			porProfesor[*grupo.ProfesorID] = map[string]bool{}
		}
		porProfesor[*grupo.ProfesorID][grupo.CicloID] = true
	}
	for _, profesor := range datos.Profesores {
		ciclos := make([]domain.Ciclo, 0, 2)
		for _, ciclo := range datos.Ciclos {
			if porProfesor[profesor.ID][ciclo.ID] {
				ciclos = append(ciclos, ciclo)
			}
		}
		if len(ciclos) > 1 {
			return profesor.ID, ciclos
		}
	}
	t.Fatalf("los datos de demostración no tienen ningún profesor con grupos en más de un ciclo")
	return "", nil
}

func TestCiclosDelProfesor(t *testing.T) {
	conexion, datos := nuevaTiendaDeServicio(t)
	s := &ProfesoresService{conexion: conexion}
	id, ciclos := profesorConVariosCiclos(t, datos)
	hoy := domain.Hoy()

	got, err := s.CiclosDelProfesor(t.Context(), id)
	if err != nil {
		t.Fatalf("CiclosDelProfesor() error = %v", err)
	}
	if len(got) != len(ciclos) {
		t.Fatalf("devolvió %d ciclos, se esperaban %d: %+v", len(got), len(ciclos), got)
	}
	ordenarCiclos(ciclos)
	for i, ciclo := range got {
		if ciclo.Ciclo.ID != ciclos[i].ID {
			t.Errorf("el ciclo %d es %q, se esperaba %q (del más antiguo al más reciente)", i, ciclo.Ciclo.Nombre, ciclos[i].Nombre)
		}
		if ciclo.Estado != scheduling.EstadoCiclo(ciclos[i], hoy) {
			t.Errorf("el estado de %q es %q, se esperaba %q", ciclo.Ciclo.Nombre, ciclo.Estado, scheduling.EstadoCiclo(ciclos[i], hoy))
		}
		quiero := 0
		for _, grupo := range datos.Grupos {
			if grupo.ProfesorID != nil && *grupo.ProfesorID == id && grupo.CicloID == ciclos[i].ID {
				quiero++
			}
		}
		if ciclo.Grupos != quiero {
			t.Errorf("%q tiene %d grupos, se esperaban %d", ciclo.Ciclo.Nombre, ciclo.Grupos, quiero)
		}
	}

	t.Run("un profesor que no existe", func(t *testing.T) {
		_, err := s.CiclosDelProfesor(t.Context(), "no-existe")
		api, ok := errors.AsType[*ErrorAPI](err)
		if !ok || api.Tipo != tipoNoEncontrado {
			t.Errorf("error = %v, se esperaba uno de tipo noEncontrado", err)
		}
	})
}

func TestHorarioDelProfesor(t *testing.T) {
	conexion, datos := nuevaTiendaDeServicio(t)
	st, err := conexion.tiendaOError()
	if err != nil {
		t.Fatalf("tiendaOError() error = %v", err)
	}
	id, ciclos := profesorConVariosCiclos(t, datos)
	ordenarCiclos(ciclos)
	primero, ultimo := ciclos[0], ciclos[len(ciclos)-1]

	t.Run("sin ciclos, es un error de validación", func(t *testing.T) {
		_, err := horarioDelProfesor(t.Context(), st, id, []string{"", "  "})
		api, ok := errors.AsType[*ErrorAPI](err)
		if !ok || api.Tipo != tipoValidacion {
			t.Errorf("error = %v, se esperaba uno de tipo validacion", err)
		}
	})

	t.Run("un ciclo que no existe", func(t *testing.T) {
		_, err := horarioDelProfesor(t.Context(), st, id, []string{primero.ID, "no-existe"})
		api, ok := errors.AsType[*ErrorAPI](errorAPI(err))
		if !ok || api.Tipo != tipoNoEncontrado {
			t.Errorf("error = %v, se esperaba uno de tipo noEncontrado", err)
		}
	})

	// Se piden al revés y uno repetido: no debe cambiar lo que sale.
	got, err := horarioDelProfesor(t.Context(), st, id, []string{ultimo.ID, " " + ultimo.ID, primero.ID})
	if err != nil {
		t.Fatalf("horarioDelProfesor() error = %v", err)
	}
	if got.Profesor.ID != id {
		t.Errorf("el profesor es %q, se esperaba %q", got.Profesor.ID, id)
	}
	if len(got.Ciclos) != 2 || got.Ciclos[0].ID != primero.ID || got.Ciclos[1].ID != ultimo.ID {
		t.Errorf("los ciclos son %v, se esperaban %q y luego %q", got.Ciclos, primero.Nombre, ultimo.Nombre)
	}
	quiero := 0
	for _, grupo := range datos.Grupos {
		if grupo.ProfesorID != nil && *grupo.ProfesorID == id && (grupo.CicloID == primero.ID || grupo.CicloID == ultimo.ID) {
			quiero++
		}
	}
	if len(got.Grupos) != quiero {
		t.Fatalf("devolvió %d grupos, se esperaban %d", len(got.Grupos), quiero)
	}
	for _, grupo := range got.Grupos {
		if grupo.Profesor == nil || grupo.Profesor.ID != id {
			t.Errorf("el grupo %q no es de este profesor", grupo.Grupo.Nombre)
		}
		if grupo.Ciclo.ID != primero.ID && grupo.Ciclo.ID != ultimo.ID {
			t.Errorf("el grupo %q es del ciclo %q, que no se pidió", grupo.Grupo.Nombre, grupo.Ciclo.Nombre)
		}
	}
}
