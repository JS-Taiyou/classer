package scheduling

import (
	"slices"
	"testing"

	"github.com/JS-Taiyou/classer/internal/domain"
)

// gruposDePrueba arma tres grupos: dos de Ana en enero (uno en Centro a
// distancia, con clase los lunes y miércoles a las 8:00; otro en Norte, en el
// Aula 1, los lunes a las 15:00) y uno de Bruno en febrero, en Centro.
func gruposDePrueba() []domain.GrupoDetalle {
	enero := cicloDe("2027-01-10", "2027-02-08")
	enero.ID = "enero"
	febrero := cicloDe("2027-02-10", "2027-03-09")
	febrero.ID = "febrero"
	g1 := de("g1", "Inglés – G1", enero, ana, clase("b1", 1, 8*60, 90), clase("b2", 3, 8*60, 90))
	g1.Sede.ID = "centro"
	g1.Materia.ID = "m1"
	g2 := de("g2", "Francés – G1", enero, ana, clase("b3", 1, 15*60, 60))
	g2.Materia.ID = "m2"
	g2.Sede.ID = "norte"
	g2.Sede.Nombre = "Sede norte"
	idAula := "aula1"
	g2.Bloques[0].Modalidad = domain.ModalidadAula
	g2.Bloques[0].AulaID = &idAula
	g2.Bloques[0].Aula = &domain.Aula{Nombre: "Aula 1"}
	g2.Aulas = []domain.Aula{*g2.Bloques[0].Aula}
	g3 := de("g3", "Inglés – G2", febrero, bruno, clase("b4", 2, 8*60, 120))
	g3.Sede.ID = "centro"
	g3.Materia.ID = "m3"
	// Ya en el orden de la búsqueda: del ciclo más reciente al más antiguo.
	return []domain.GrupoDetalle{g3, g1, g2}
}

func idsDe(grupos []domain.GrupoDetalle) []string {
	ids := []string{}
	for _, grupo := range grupos {
		ids = append(ids, grupo.Grupo.ID)
	}
	return ids
}

func TestGruposQueCumplen(t *testing.T) {
	tarde := 15 * 60
	temprano := 9 * 60
	casos := []struct {
		nombre    string
		criterios CriteriosDeBusqueda
		quiere    []string
	}{
		{"sin criterios pasa todo", CriteriosDeBusqueda{}, []string{"g3", "g1", "g2"}},
		{"por sede", CriteriosDeBusqueda{SedeID: "norte"}, []string{"g2"}},
		{"por profesor", CriteriosDeBusqueda{ProfesorID: ana.ID}, []string{"g1", "g2"}},
		{"por materia", CriteriosDeBusqueda{MateriaID: "m3"}, []string{"g3"}},
		{"con clase los lunes", CriteriosDeBusqueda{Dia: 1}, []string{"g1", "g2"}},
		{"con clase los martes", CriteriosDeBusqueda{Dia: 2}, []string{"g3"}},
		{"en un aula", CriteriosDeBusqueda{AulaID: "aula1"}, []string{"g2"}},
		{"a distancia", CriteriosDeBusqueda{Modalidad: domain.ModalidadDistancia}, []string{"g3", "g1"}},
		{"en aula", CriteriosDeBusqueda{Modalidad: domain.ModalidadAula}, []string{"g2"}},
		{"que empiezan a las 8:00", CriteriosDeBusqueda{InicioDesdeMin: &temprano, InicioHastaMin: &temprano}, []string{}},
		{"que empiezan antes de las 9:00", CriteriosDeBusqueda{InicioHastaMin: &temprano}, []string{"g3", "g1"}},
		{"que empiezan a partir de las 15:00", CriteriosDeBusqueda{InicioDesdeMin: &tarde}, []string{"g2"}},
		// El día y la hora se refieren a la misma clase: el lunes de g1 es a las 8:00.
		{"los lunes a partir de las 15:00", CriteriosDeBusqueda{Dia: 1, InicioDesdeMin: &tarde}, []string{"g2"}},
		{"de Ana en Norte", CriteriosDeBusqueda{ProfesorID: ana.ID, SedeID: "norte"}, []string{"g2"}},
	}
	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			got := idsDe(GruposQueCumplen(gruposDePrueba(), caso.criterios))
			if !slices.Equal(got, caso.quiere) {
				t.Errorf("GruposQueCumplen() = %v, se esperaba %v", got, caso.quiere)
			}
		})
	}

	// Y no reordena la lista que recibe.
	recibida := gruposDePrueba()
	slices.Reverse(recibida)
	GruposQueCumplen(recibida, CriteriosDeBusqueda{})
	if got := idsDe(recibida); !slices.Equal(got, []string{"g2", "g1", "g3"}) {
		t.Errorf("GruposQueCumplen() reordenó la lista que recibió: %v", got)
	}
}

func TestResultadosDe(t *testing.T) {
	grupos := gruposDePrueba()
	hoy := domain.Date("2027-01-15")

	t.Run("profesores", func(t *testing.T) {
		got := ResultadosDe(BuscarProfesores, grupos, CriteriosDeBusqueda{}, hoy).Profesores
		// Por apellidos: Medina va antes que Torres.
		if len(got) != 2 || got[0].Profesor.ID != bruno.ID || got[1].Profesor.ID != ana.ID {
			t.Fatalf("se esperaba Bruno y Ana, en ese orden: %+v", got)
		}
		// Las dos de Ana son del mismo ciclo: se suman en la misma semana.
		ana_ := got[1]
		if ana_.Grupos != 2 || ana_.Minutos != 240 || !slices.Equal(ana_.Sedes, []string{"Sede centro", "Sede norte"}) {
			t.Errorf("Ana sale con %d grupos, %d min y sedes %v, se esperaba 2, 240 y sus dos sedes", ana_.Grupos, ana_.Minutos, ana_.Sedes)
		}
		if got[0].Grupos != 1 || got[0].Minutos != 120 {
			t.Errorf("Bruno sale con %d grupos y %d min, se esperaba 1 y 120", got[0].Grupos, got[0].Minutos)
		}
		// El filtro de horas se aplica a cada resultado.
		desde := 150
		if got := ResultadosDe(BuscarProfesores, grupos, CriteriosDeBusqueda{HorasDesdeMin: &desde}, hoy).Profesores; len(got) != 1 || got[0].Profesor.ID != ana.ID {
			t.Errorf("con un mínimo de 150 min sale %+v, se esperaba solo Ana", got)
		}
	})

	t.Run("las horas no se suman entre ciclos que no se tocan", func(t *testing.T) {
		// Bruno tiene otro grupo en un ciclo que solapa con el suyo, y otro en
		// junio, cuando no da clase: su semana con más clases es la de 5 h.
		intensivo := cicloDe("2027-02-20", "2027-03-20")
		intensivo.ID = "intensivo"
		junio := cicloDe("2027-06-01", "2027-06-30")
		junio.ID = "junio"
		bruno2 := de("g4", "Inglés – G3", intensivo, bruno, clase("b5", 5, 8*60, 60))
		bruno3 := de("g5", "Inglés – G4", junio, bruno, clase("b6", 5, 8*60, 300))
		got := ResultadosDe(BuscarProfesores, append(slices.Clone(grupos), bruno2, bruno3), CriteriosDeBusqueda{}, hoy).Profesores
		if got[0].Profesor.ID != bruno.ID || got[0].Grupos != 3 || got[0].Minutos != 300 {
			t.Errorf("Bruno sale con %d grupos y %d min, se esperaba 3 grupos y la semana de 300 min: %+v", got[0].Grupos, got[0].Minutos, got[0])
		}
	})

	t.Run("sedes y materias", func(t *testing.T) {
		sedes := ResultadosDe(BuscarSedes, grupos, CriteriosDeBusqueda{}, hoy).Sedes
		if len(sedes) != 2 || sedes[0].Sede.Nombre != "Sede centro" || sedes[1].Sede.Nombre != "Sede norte" {
			t.Fatalf("se esperaban las dos sedes por nombre: %+v", sedes)
		}
		// En Centro hay un grupo de enero y otro de febrero: no coinciden en
		// ninguna semana, así que cuenta el que más tiene.
		if sedes[0].Grupos != 2 || sedes[0].Minutos != 180 {
			t.Errorf("Centro sale con %d grupos y %d min, se esperaba 2 y 180", sedes[0].Grupos, sedes[0].Minutos)
		}
		materias := ResultadosDe(BuscarMaterias, grupos, CriteriosDeBusqueda{}, hoy).Materias
		if len(materias) != 3 || materias[0].Materia.Nombre != "Materia de Francés – G1" {
			t.Errorf("se esperaban tres materias, primero Francés: %+v", materias)
		}
	})

	t.Run("grupos", func(t *testing.T) {
		got := ResultadosDe(BuscarGrupos, grupos, CriteriosDeBusqueda{}, hoy).Grupos
		if len(got) != 3 || got[0].Resumen.Nombre != "Inglés – G2" {
			t.Fatalf("se esperaban tres grupos, primero el de febrero: %+v", got)
		}
		frances := got[2]
		if frances.Resumen.Nombre != "Francés – G1" || frances.SedeID != "norte" || frances.ProfesorID != ana.ID ||
			!slices.Equal(frances.Aulas, []string{"Aula 1"}) || frances.CicloFechaInicio != "2027-01-10" {
			t.Errorf("el grupo no trae lo que hace falta para enlazarlo: %+v", frances)
		}
		if got[0].Aulas == nil || len(got[0].Aulas) != 0 {
			t.Errorf("un grupo a distancia trae una lista vacía de aulas: %+v", got[0].Aulas)
		}
	})

	t.Run("aulas", func(t *testing.T) {
		got := ResultadosDe(BuscarAulas, grupos, CriteriosDeBusqueda{}, hoy).Aulas
		if len(got) != 1 || got[0].Aula.Nombre != "Aula 1" || got[0].SedeNombre != "Sede norte" || got[0].Grupos != 1 || got[0].Minutos != 60 {
			t.Fatalf("se esperaba solo el Aula 1 de Norte, con un grupo y 60 min: %+v", got)
		}
		// Los lunes antes de las 9:00 no hay nadie en el Aula 1.
		temprano := 9 * 60
		if got := ResultadosDe(BuscarAulas, grupos, CriteriosDeBusqueda{Dia: 1, InicioHastaMin: &temprano}, hoy).Aulas; len(got) != 0 {
			t.Errorf("el Aula 1 no debería salir: %+v", got)
		}
	})

	t.Run("sin resultados las listas no son nulas", func(t *testing.T) {
		for _, tipo := range []TipoDeResultado{BuscarProfesores, BuscarSedes, BuscarMaterias, BuscarGrupos, BuscarAulas} {
			got := ResultadosDe(tipo, nil, CriteriosDeBusqueda{}, hoy)
			if got.Profesores == nil || got.Sedes == nil || got.Materias == nil || got.Grupos == nil || got.Aulas == nil {
				t.Errorf("buscando %s con nada que cumpla salió una lista nula: %+v", tipo, got)
			}
		}
	})
}

func TestCriteriosDeBusquedaValidar(t *testing.T) {
	de := 20 * 60
	a := 10 * 60
	casos := []struct {
		nombre    string
		criterios CriteriosDeBusqueda
		campo     string
	}{
		{"mínimo de horas mayor que el máximo", CriteriosDeBusqueda{HorasDesdeMin: &de, HorasHastaMin: &a}, "horasDesdeMin"},
		{"hora mínima mayor que la máxima", CriteriosDeBusqueda{InicioDesdeMin: &de, InicioHastaMin: &a}, "inicioDesdeMin"},
	}
	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			errs := caso.criterios.Validar()
			if len(errs) != 1 || errs[0].Campo != caso.campo {
				t.Errorf("Validar() = %+v, se esperaba un error en %s", errs, caso.campo)
			}
		})
	}
	if errs := (CriteriosDeBusqueda{HorasDesdeMin: &a, HorasHastaMin: &de}).Validar(); !errs.Valida() {
		t.Errorf("un rango correcto no debe dar errores: %+v", errs)
	}
	for _, tipo := range []TipoDeResultado{BuscarProfesores, BuscarSedes, BuscarMaterias, BuscarGrupos, BuscarAulas} {
		if !tipo.Valida() {
			t.Errorf("%s debería ser un tipo válido", tipo)
		}
	}
	if TipoDeResultado("clases").Valida() {
		t.Error("un tipo que no existe no puede ser válido")
	}
}
