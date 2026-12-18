package scheduling

import (
	"testing"

	"github.com/JS-Taiyou/classer/internal/domain"
)

// horas construye un bloque que empieza a las h:m y dura duracion minutos.
func horas(dia, h, m, duracion int) domain.BloqueHorario {
	return domain.BloqueHorario{DiaSemana: dia, InicioMin: h*60 + m, DuracionMin: duracion}
}

// cicloDe construye un ciclo que va del primero al segundo día indicados.
func cicloDe(inicio, fin string) domain.Ciclo {
	return domain.Ciclo{FechaInicio: domain.Date(inicio), FechaFin: domain.Date(fin)}
}

func TestExcesoDeHoras(t *testing.T) {
	candidatos := []domain.BloqueHorario{horas(1, 8, 0, 120), horas(3, 8, 0, 120)}
	semestre := cicloDe("2027-01-01", "2027-06-30")
	enEnero := CargaAsignada{Ciclo: cicloDe("2027-01-01", "2027-01-31"), Minutos: 600}
	enMarzo := CargaAsignada{Ciclo: cicloDe("2027-03-01", "2027-03-31"), Minutos: 600}

	casos := []struct {
		nombre      string
		asignadas   []CargaAsignada
		maximoHoras int
		quieroTotal int
		quiero      bool
	}{
		{"sin carga previa", nil, 4, 240, false},
		// Los descansos nunca cuentan como hora de clase: 240 + 240 = 8 h justas.
		{"justo en el máximo", []CargaAsignada{{Ciclo: semestre, Minutos: 240}}, 8, 480, false},
		{"por encima del máximo", []CargaAsignada{{Ciclo: semestre, Minutos: 241}}, 8, 481, true},
		// Un ciclo que no coincide con el del grupo no cuenta, aunque sea largo.
		{"un ciclo que no se solapa no cuenta", []CargaAsignada{{Ciclo: cicloDe("2027-08-01", "2027-12-31"), Minutos: 900}}, 8, 240, false},
		// Enero y marzo conviven con el semestre, pero no entre sí: nunca se suman.
		// Si se sumaran darían 1440 minutos.
		{"dos ciclos que no coinciden entre sí no se suman", []CargaAsignada{enEnero, enMarzo}, 14, 840, false},
		// En enero coinciden el semestre y el ciclo de enero: 240 + 300 + 600.
		{"los ciclos que sí coinciden se suman", []CargaAsignada{{Ciclo: semestre, Minutos: 300}, enEnero}, 12, 1140, true},
		{"lo asignado después del ciclo no cuenta", []CargaAsignada{{Ciclo: cicloDe("2027-07-01", "2027-08-31"), Minutos: 900}}, 8, 240, false},
	}
	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			got, excede := ExcesoDeHoras(semestre, candidatos, caso.asignadas, caso.maximoHoras)
			if got.TotalMin != caso.quieroTotal || got.MaximoMin != caso.maximoHoras*60 || excede != caso.quiero {
				t.Errorf("ExcesoDeHoras() = (%+v, %v), se esperaba (total %d, %v)", got, excede, caso.quieroTotal, caso.quiero)
			}
		})
	}

	t.Run("la carga se mide a lo largo del ciclo, no solo el día de hoy", func(t *testing.T) {
		// El grupo nuevo es de todo el semestre; lo ya asignado empieza en marzo.
		got, excede := ExcesoDeHoras(semestre, candidatos, []CargaAsignada{enMarzo}, 10)
		if !excede || got.TotalMin != 840 {
			t.Errorf("ExcesoDeHoras() = (%+v, %v), se esperaba 840 minutos (240 + 600) y exceso", got, excede)
		}
		if got, excede := ExcesoDeHoras(cicloDe("2027-01-01", "2027-02-28"), candidatos, []CargaAsignada{enMarzo}, 4); excede || got.TotalMin != 240 {
			t.Errorf("en un ciclo que termina antes de marzo no hay exceso, dio (%+v, %v)", got, excede)
		}
	})
}

func TestAdvertenciasTraslado(t *testing.T) {
	const centro, delValle = "id-centro", "id-del-valle"

	// Las clases que el profesor ya tiene: 10:00 a 12:00 en Centro, el lunes.
	enCentro := BloqueExistente{
		SedeID: centro,
		Bloque: horas(1, 10, 0, 120),
	}

	casos := []struct {
		nombre     string
		candidato  domain.BloqueHorario
		sede       string
		margen     int
		quieroAvis bool
		quieroHol  int
	}{
		{"de 10 a 12 en una sede y de 12 a 1 en otra", horas(1, 12, 0, 60), delValle, 30, true, 0},
		{"al revés: primero en la otra sede", horas(1, 8, 0, 120), delValle, 30, true, 0},
		{"en la misma sede no avisa", horas(1, 12, 0, 60), centro, 30, false, 0},
		{"otro día no avisa", horas(2, 12, 0, 60), delValle, 30, false, 0},
		{"con 29 minutos de holgura avisa", horas(1, 12, 29, 60), delValle, 30, true, 29},
		{"con 30 minutos de holgura ya no avisa", horas(1, 12, 30, 60), delValle, 30, false, 0},
		{"con margen 0 el aviso se apaga", horas(1, 12, 0, 60), delValle, 0, false, 0},
		{"una clase que se pisa es un conflicto, no un traslado", horas(1, 11, 0, 60), delValle, 30, false, 0},
	}
	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			avisos := AdvertenciasTraslado([]domain.BloqueHorario{caso.candidato}, []BloqueExistente{enCentro}, caso.sede, caso.margen)
			if !caso.quieroAvis {
				if len(avisos) != 0 {
					t.Fatalf("no se esperaba aviso, dio %+v", avisos)
				}
				return
			}
			if len(avisos) != 1 {
				t.Fatalf("se esperaba 1 aviso, dio %d: %+v", len(avisos), avisos)
			}
			a := avisos[0]
			if a.HolguraMin != caso.quieroHol || a.DiaSemana != 1 || a.IndiceBloque != 0 || a.Con.SedeID != centro {
				t.Errorf("aviso = %+v, se esperaba holgura %d", a, caso.quieroHol)
			}
		})
	}

	t.Run("el descanso cuenta como tiempo ocupado", func(t *testing.T) {
		// 10:00 + 120 min de clase + 30 de descanso termina a las 12:30.
		conDescanso := BloqueExistente{SedeID: centro, Bloque: horas(1, 10, 0, 120)}
		conDescanso.Bloque.DescansoMin = 30
		avisos := AdvertenciasTraslado([]domain.BloqueHorario{horas(1, 12, 30, 60)}, []BloqueExistente{conDescanso}, delValle, 30)
		if len(avisos) != 1 || avisos[0].HolguraMin != 0 {
			t.Errorf("se esperaba aviso sin holgura a las 12:30, dio %+v", avisos)
		}
	})

	t.Run("sin datos de sede no avisa", func(t *testing.T) {
		sinSede := BloqueExistente{Bloque: horas(1, 10, 0, 120)}
		if avisos := AdvertenciasTraslado([]domain.BloqueHorario{horas(1, 12, 0, 60)}, []BloqueExistente{sinSede}, delValle, 30); len(avisos) != 0 {
			t.Errorf("un bloque existente sin sede no debe generar avisos, dio %+v", avisos)
		}
	})
}
