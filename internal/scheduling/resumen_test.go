package scheduling

import (
	"reflect"
	"strings"
	"testing"

	"github.com/JS-Taiyou/classer/internal/domain"
)

// reunionDe construye un bloque de un día y hora dados, sin descanso.
func reunionDe(dia, inicio, duracion int) domain.BloqueHorario {
	return domain.BloqueHorario{DiaSemana: dia, InicioMin: inicio, DuracionMin: duracion}
}

func TestDescribirHorario(t *testing.T) {
	casos := []struct {
		nombre  string
		bloques []domain.BloqueHorario
		quiero  string
	}{
		{"sin bloques", nil, ""},
		{
			"lunes y miércoles a la misma hora",
			[]domain.BloqueHorario{reunionDe(1, 600, 120), reunionDe(3, 600, 120)},
			"Lun y Mié 10:00–12:00",
		},
		{
			// Van antes las que empiezan más temprano, aunque se declaren después.
			"varios horarios, ordenados por hora de inicio",
			[]domain.BloqueHorario{reunionDe(5, 900, 120), reunionDe(1, 600, 120), reunionDe(3, 600, 120)},
			"Lun y Mié 10:00–12:00 · Vie 15:00–17:00",
		},
		{
			"de lunes a viernes",
			[]domain.BloqueHorario{reunionDe(4, 480, 300), reunionDe(2, 480, 300), reunionDe(1, 480, 300), reunionDe(5, 480, 300), reunionDe(3, 480, 300)},
			"Lun, Mar, Mié, Jue y Vie 8:00–13:00",
		},
		{
			"dos reuniones el mismo día",
			[]domain.BloqueHorario{reunionDe(6, 600, 60), reunionDe(6, 960, 120)},
			"Sáb 10:00–11:00 · Sáb 16:00–18:00",
		},
		{
			// El fin incluye el descanso: es el tramo que el grupo ocupa.
			"el fin incluye el descanso",
			[]domain.BloqueHorario{{DiaSemana: 6, InicioMin: 540, DuracionMin: 180, DescansoMin: 20, DescansoEnMin: 90}},
			"Sáb 9:00–12:20",
		},
		{
			"mismo día y hora pero distinta duración no se agrupan",
			[]domain.BloqueHorario{reunionDe(2, 600, 90), reunionDe(4, 600, 150)},
			"Mar 10:00–11:30 · Jue 10:00–12:30",
		},
	}
	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			if got := DescribirHorario(caso.bloques); got != caso.quiero {
				t.Errorf("DescribirHorario() = %q, se esperaba %q", got, caso.quiero)
			}
		})
	}
}

// grupoDe arma un grupo con su materia, su sede, su profesor y su ciclo.
func grupoDe(materia, sede string, ciclo domain.Ciclo, profesor *domain.Profesor, bloques ...domain.BloqueHorario) domain.GrupoDetalle {
	g := domain.GrupoDetalle{
		Grupo:    domain.Grupo{Modelo: domain.Modelo{ID: "g-" + materia + sede + ciclo.ID}, Nombre: materia + " – " + sede},
		Materia:  domain.Materia{Modelo: domain.Modelo{ID: "m-" + materia}, Nombre: materia, Color: "#123456"},
		Sede:     domain.Sede{Modelo: domain.Modelo{ID: "s-" + sede}, Nombre: sede},
		Ciclo:    ciclo,
		Profesor: profesor,
		Bloques:  bloques,
	}
	return g
}

func TestResumirGrupo(t *testing.T) {
	hoy := domain.Date("2027-01-15")
	ciclo := domain.Ciclo{Modelo: domain.Modelo{ID: "c1"}, Nombre: "Enero", FechaInicio: "2027-01-04", FechaFin: "2027-01-29"}
	ana := &domain.Profesor{Nombres: "Ana", Apellidos: "Torres"}

	got := ResumirGrupo(grupoDe("Inglés", "Centro", ciclo, ana, reunionDe(1, 600, 120), reunionDe(3, 600, 120)), hoy)
	quiero := ResumenDeGrupo{
		ID: "g-InglésCentroc1", Nombre: "Inglés – Centro", Materia: "Inglés", MateriaColor: "#123456",
		Profesor: "Ana Torres", Sede: "Centro", Ciclo: "Enero", CicloID: "c1", Estado: domain.CicloActivo,
		Horario: "Lun y Mié 10:00–12:00", Minutos: 240,
	}
	if !reflect.DeepEqual(got, quiero) {
		t.Errorf("ResumirGrupo() = %+v, se esperaba %+v", got, quiero)
	}

	// Sin profesor queda vacío, y un ciclo pasado se marca como finalizado.
	pasado := domain.Ciclo{Modelo: domain.Modelo{ID: "c0"}, Nombre: "Anterior", FechaInicio: "2026-11-02", FechaFin: "2026-11-27"}
	got = ResumirGrupo(grupoDe("Inglés", "Centro", pasado, nil, reunionDe(2, 480, 60)), hoy)
	if got.Profesor != "" || got.Estado != domain.CicloFinalizado || !strings.HasPrefix(got.Horario, "Mar ") {
		t.Errorf("ResumirGrupo(sin profesor, ciclo pasado) = %+v", got)
	}
}

func TestCargaDelProfesor(t *testing.T) {
	hoy := domain.Date("2027-01-15")
	enero := domain.Ciclo{Modelo: domain.Modelo{ID: "enero"}, Nombre: "Enero", FechaInicio: "2027-01-04", FechaFin: "2027-01-29"}
	semestre := domain.Ciclo{Modelo: domain.Modelo{ID: "sem"}, Nombre: "Semestre", FechaInicio: "2026-10-01", FechaFin: "2027-03-31"}
	noviembre := domain.Ciclo{Modelo: domain.Modelo{ID: "nov"}, Nombre: "Noviembre", FechaInicio: "2026-11-02", FechaFin: "2026-11-27"}
	diciembre := domain.Ciclo{Modelo: domain.Modelo{ID: "dic"}, Nombre: "Diciembre", FechaInicio: "2026-11-30", FechaFin: "2026-12-19"}
	febrero := domain.Ciclo{Modelo: domain.Modelo{ID: "feb"}, Nombre: "Febrero", FechaInicio: "2027-02-01", FechaFin: "2027-02-26"}
	ana := &domain.Profesor{Nombres: "Ana", Apellidos: "Torres"}

	t.Run("suma los grupos de los ciclos activos hoy, por materia y por sede", func(t *testing.T) {
		grupos := []domain.GrupoDetalle{
			grupoDe("Inglés", "Centro", enero, ana, reunionDe(1, 600, 120), reunionDe(3, 600, 120)),
			grupoDe("Conversación", "Del Valle", enero, ana, reunionDe(1, 720, 60)),
			// El semestre también está activo hoy: cuenta.
			grupoDe("Inglés", "Centro", semestre, ana, reunionDe(6, 540, 180)),
			// Febrero todavía no empieza y noviembre ya terminó: no cuentan.
			grupoDe("Francés", "Centro", febrero, ana, reunionDe(2, 480, 90)),
			grupoDe("Francés", "Centro", noviembre, ana, reunionDe(2, 480, 90)),
		}
		got := CargaDelProfesor(grupos, hoy)
		if got.Minutos != 480 || got.DeUltimoCiclo {
			t.Errorf("carga = %+v, se esperaban 480 minutos (4 + 1 + 3 h) del ciclo activo", got)
		}
		if len(got.PorMateria) != 2 || got.PorMateria[0].Materia.Nombre != "Conversación" || got.PorMateria[0].Minutos != 60 ||
			got.PorMateria[1].Materia.Nombre != "Inglés" || got.PorMateria[1].Minutos != 420 {
			t.Errorf("por materia = %+v, se esperaba Conversación 60 e Inglés 420", got.PorMateria)
		}
		if strings.Join(got.Sedes, "|") != "Centro|Del Valle" {
			t.Errorf("sedes = %v", got.Sedes)
		}
	})

	t.Run("sin ciclos activos toma el último ciclo terminado y lo señala", func(t *testing.T) {
		grupos := []domain.GrupoDetalle{
			grupoDe("Inglés", "Centro", noviembre, ana, reunionDe(1, 600, 60)),
			// Diciembre terminó después: es el último ciclo.
			grupoDe("Inglés", "Centro", diciembre, ana, reunionDe(1, 600, 90), reunionDe(2, 600, 90)),
			grupoDe("Francés", "Centro", febrero, ana, reunionDe(2, 480, 90)),
		}
		got := CargaDelProfesor(grupos, hoy)
		if got.Minutos != 180 || !got.DeUltimoCiclo || len(got.PorMateria) != 1 || got.PorMateria[0].Minutos != 180 {
			t.Errorf("carga = %+v, se esperaban 180 minutos del último ciclo terminado", got)
		}
	})

	t.Run("sin grupos la carga es cero", func(t *testing.T) {
		got := CargaDelProfesor(nil, hoy)
		if got.Minutos != 0 || got.DeUltimoCiclo || len(got.PorMateria) != 0 || len(got.Sedes) != 0 {
			t.Errorf("carga sin grupos = %+v", got)
		}
	})

	t.Run("solo con grupos de ciclos por empezar, la carga es cero y no hay último ciclo", func(t *testing.T) {
		got := CargaDelProfesor([]domain.GrupoDetalle{grupoDe("Inglés", "Centro", febrero, ana, reunionDe(2, 480, 90))}, hoy)
		if got.Minutos != 0 || got.DeUltimoCiclo {
			t.Errorf("carga con solo ciclos futuros = %+v", got)
		}
	})
}
