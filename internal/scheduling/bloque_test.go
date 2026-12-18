package scheduling

import (
	"testing"

	"github.com/JS-Taiyou/classer/internal/domain"
)

func bloque(dia, inicio, duracion, descanso, descansoEn int) domain.BloqueHorario {
	return domain.BloqueHorario{
		GrupoID:       "g1",
		DiaSemana:     dia,
		InicioMin:     inicio,
		DuracionMin:   duracion,
		DescansoMin:   descanso,
		DescansoEnMin: descansoEn,
		Modalidad:     domain.ModalidadDistancia,
	}
}

func TestFinIncluyeElDescanso(t *testing.T) {
	// 1.5 h de clase con 30 min de descanso ocupan dos horas en total.
	caso := bloque(1, 7*60, 90, 30, 45)
	if got := Fin(caso); got != 9*60 {
		t.Errorf("Fin() = %d, se esperaba %d", got, 9*60)
	}
}

func TestTramos(t *testing.T) {
	t.Run("sin descanso es un solo tramo de clase", func(t *testing.T) {
		got := Tramos(bloque(1, 480, 60, 0, 0))
		quiero := []Tramo{{TramoClase, 480, 540}}
		if len(got) != 1 || got[0] != quiero[0] {
			t.Errorf("Tramos() = %+v, se esperaba %+v", got, quiero)
		}
	})

	t.Run("con descanso son tres tramos en orden", func(t *testing.T) {
		got := Tramos(bloque(6, 7*60, 300, 30, 150))
		quiero := []Tramo{
			{TramoClase, 420, 570},
			{TramoDescanso, 570, 600},
			{TramoClase, 600, 750},
		}
		if len(got) != len(quiero) {
			t.Fatalf("Tramos() devolvió %d tramos, se esperaban %d", len(got), len(quiero))
		}
		for i := range quiero {
			if got[i] != quiero[i] {
				t.Errorf("tramo %d = %+v, se esperaba %+v", i, got[i], quiero[i])
			}
		}
	})
}

func TestValidarBloque(t *testing.T) {
	casos := []struct {
		nombre       string
		bloque       domain.BloqueHorario
		campoErroneo string
	}{
		{"válido sin descanso", bloque(1, 420, 90, 0, 0), ""},
		{"válido con descanso", bloque(6, 420, 300, 30, 150), ""},
		{"válido con descanso en el límite temprano", bloque(2, 420, 60, 30, 15), ""},
		{"válido con descanso en el límite tardío", bloque(2, 420, 120, 30, 75), ""},
		{"termina justo a medianoche", bloque(5, 23*60, 60, 0, 0), ""},
		{"descanso antes de 15 minutos de clase", bloque(1, 420, 90, 30, 10), "descansoEnMin"},
		{"quedan menos de 15 minutos tras el descanso", bloque(1, 420, 90, 30, 50), "descansoEnMin"},
		{"posición indicada sin descanso", bloque(1, 420, 90, 0, 30), "descansoEnMin"},
		{"día 0", bloque(0, 420, 90, 0, 0), "diaSemana"},
		{"día 8", bloque(8, 420, 90, 0, 0), "diaSemana"},
		{"clase de 10 minutos", bloque(1, 420, 10, 0, 0), "duracionMin"},
		{"cruza la medianoche", bloque(1, 23*60+30, 60, 30, 30), "duracionMin"},
		{"hora de inicio negativa", bloque(1, -5, 60, 0, 0), "inicioMin"},
		{"modalidad vacía", func() domain.BloqueHorario {
			b := bloque(1, 420, 60, 0, 0)
			b.Modalidad = ""
			return b
		}(), "modalidad"},
		{"a distancia con aula", func() domain.BloqueHorario {
			b := bloque(1, 420, 60, 0, 0)
			aula := "aula-1"
			b.AulaID = &aula
			return b
		}(), "aulaId"},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			errs := ValidarBloque(caso.bloque)
			if caso.campoErroneo == "" {
				if !errs.Valida() {
					t.Fatalf("se esperaba un bloque válido, hubo errores: %v", errs)
				}
				return
			}
			encontrado := false
			for _, err := range errs {
				if err.Campo == caso.campoErroneo {
					encontrado = true
				}
			}
			if !encontrado {
				t.Errorf("se esperaba un error en %q, errores: %v", caso.campoErroneo, errs)
			}
		})
	}
}

func TestValidarBloquesAnteponeLaPosicion(t *testing.T) {
	errs := ValidarBloques([]domain.BloqueHorario{
		bloque(1, 420, 60, 0, 0),
		bloque(9, 420, 60, 0, 0),
	})
	if len(errs) != 1 || errs[0].Campo != "bloques.1.diaSemana" {
		t.Errorf("ValidarBloques() = %v, se esperaba un solo error en bloques.1.diaSemana", errs)
	}
}

func TestDescansoEnSugerido(t *testing.T) {
	casos := []struct {
		nombre             string
		duracion, descanso int
		quiero             int
	}{
		{"mitad de la clase", 300, 30, 150},
		{"redondea al paso de 5", 61, 10, 30},
		{"respeto el mínimo de 15", 60, 30, 15},
		{"no supera lo que deja 15 al final", 60, 20, 25},
		{"sin descanso no hay posición", 90, 0, 0},
		{"clase demasiado corta para el descanso", 40, 30, 0},
	}
	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			if got := DescansoEnSugerido(caso.duracion, caso.descanso); got != caso.quiero {
				t.Errorf("DescansoEnSugerido(%d, %d) = %d, se esperaba %d", caso.duracion, caso.descanso, got, caso.quiero)
			}
		})
	}
}

func TestHorasSemanales(t *testing.T) {
	// 5 h los sábados con 1 h de almuerzo, 1 h los lunes y 2 h los miércoles.
	got := HorasSemanales([]domain.BloqueHorario{
		bloque(6, 8*60, 300, 60, 120),
		bloque(1, 7*60, 60, 0, 0),
		bloque(3, 16*60, 120, 0, 0),
	})
	quiero := ResumenHoras{ClaseMin: 480, DescansoMin: 60}
	if got != quiero {
		t.Errorf("HorasSemanales() = %+v, se esperaba %+v", got, quiero)
	}
	if got.ClaseHoras() != 8 {
		t.Errorf("ClaseHoras() = %v, se esperaba 8", got.ClaseHoras())
	}
}
