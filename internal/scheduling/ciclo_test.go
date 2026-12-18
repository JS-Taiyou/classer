package scheduling

import (
	"testing"

	"github.com/JS-Taiyou/classer/internal/domain"
)

func ciclo(inicio, fin string) domain.Ciclo {
	return domain.Ciclo{FechaInicio: domain.Date(inicio), FechaFin: domain.Date(fin)}
}

func TestEstadoCiclo(t *testing.T) {
	casos := []struct {
		hoy    string
		quiero domain.EstadoCiclo
	}{
		{"2026-08-31", domain.CicloProgramado},
		{"2026-09-01", domain.CicloActivo},
		{"2026-10-15", domain.CicloActivo},
		{"2026-11-30", domain.CicloActivo},
		{"2026-12-01", domain.CicloFinalizado},
	}
	c := ciclo("2026-09-01", "2026-11-30")
	for _, caso := range casos {
		t.Run(caso.hoy, func(t *testing.T) {
			if got := EstadoCiclo(c, domain.Date(caso.hoy)); got != caso.quiero {
				t.Errorf("EstadoCiclo(%s) = %s, se esperaba %s", caso.hoy, got, caso.quiero)
			}
		})
	}
}

func TestCiclosSeSolapan(t *testing.T) {
	casos := []struct {
		nombre string
		a, b   domain.Ciclo
		quiero bool
	}{
		{"uno dentro del otro", ciclo("2026-01-01", "2026-12-31"), ciclo("2026-03-01", "2026-05-31"), true},
		{"consecutivos que comparten el día", ciclo("2026-01-01", "2026-03-31"), ciclo("2026-03-31", "2026-06-30"), true},
		{"consecutivos sin compartir día", ciclo("2026-01-01", "2026-03-31"), ciclo("2026-04-01", "2026-06-30"), false},
		{"muy separados", ciclo("2025-01-01", "2025-06-30"), ciclo("2026-01-01", "2026-06-30"), false},
	}
	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			if got := CiclosSeSolapan(caso.a, caso.b); got != caso.quiero {
				t.Errorf("CiclosSeSolapan() = %v, se esperaba %v", got, caso.quiero)
			}
		})
	}
}

func TestCicloPorDefecto(t *testing.T) {
	hoy := domain.Date("2026-10-15")

	t.Run("prefiere el ciclo activo con el inicio más reciente", func(t *testing.T) {
		ciclos := []domain.Ciclo{
			{Nombre: "Anual 2026", FechaInicio: "2026-01-01", FechaFin: "2026-12-31"},
			{Nombre: "Trimestre 1", FechaInicio: "2026-08-01", FechaFin: "2026-10-31"},
			{Nombre: "Anterior", FechaInicio: "2026-04-01", FechaFin: "2026-07-31"},
			{Nombre: "Trimestre 2", FechaInicio: "2026-11-01", FechaFin: "2027-01-31"},
		}
		indice, razon := CicloPorDefecto(ciclos, hoy)
		if indice != 1 || razon != CicloDefectoActivo {
			t.Errorf("CicloPorDefecto() = (%d, %s), se esperaba (1, activo)", indice, razon)
		}
	})

	t.Run("sin activos toma el próximo en empezar", func(t *testing.T) {
		ciclos := []domain.Ciclo{
			{Nombre: "Anterior", FechaInicio: "2026-04-01", FechaFin: "2026-07-31"},
			{Nombre: "Lejano", FechaInicio: "2027-02-01", FechaFin: "2027-04-30"},
			{Nombre: "Próximo", FechaInicio: "2026-11-01", FechaFin: "2027-01-31"},
		}
		indice, razon := CicloPorDefecto(ciclos, hoy)
		if indice != 2 || razon != CicloDefectoProximo {
			t.Errorf("CicloPorDefecto() = (%d, %s), se esperaba (2, proximo)", indice, razon)
		}
	})

	t.Run("solo con ciclos terminados no hay candidato", func(t *testing.T) {
		ciclos := []domain.Ciclo{{Nombre: "Anterior", FechaInicio: "2026-04-01", FechaFin: "2026-07-31"}}
		indice, razon := CicloPorDefecto(ciclos, hoy)
		if indice != -1 || razon != CicloDefectoNinguno {
			t.Errorf("CicloPorDefecto() = (%d, %s), se esperaba (-1, ninguno)", indice, razon)
		}
	})

	t.Run("sin ciclos no hay candidato", func(t *testing.T) {
		if indice, razon := CicloPorDefecto(nil, hoy); indice != -1 || razon != CicloDefectoNinguno {
			t.Errorf("CicloPorDefecto(nil) = (%d, %s), se esperaba (-1, ninguno)", indice, razon)
		}
	})
}

func TestFechaFinSugerida(t *testing.T) {
	casos := []struct {
		nombre   string
		inicio   string
		duracion domain.DuracionCiclo
		quiero   string
	}{
		{"trimestre", "2026-09-01", domain.CicloTrimestral, "2026-11-30"},
		{"mensual", "2026-01-01", domain.CicloMensual, "2026-01-31"},
		{"semestre", "2026-02-01", domain.CicloSemestral, "2026-07-31"},
		{"año", "2026-09-01", domain.CicloAnual, "2027-08-31"},
	}
	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			got := FechaFinSugerida(domain.Date(caso.inicio), caso.duracion)
			if got != domain.Date(caso.quiero) {
				t.Errorf("FechaFinSugerida(%s, %s) = %s, se esperaba %s", caso.inicio, caso.duracion, got, caso.quiero)
			}
		})
	}
}
