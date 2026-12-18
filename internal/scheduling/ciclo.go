package scheduling

import "github.com/JS-Taiyou/classer/internal/domain"

// EstadoCiclo deriva la situación de un ciclo a partir de sus fechas.
func EstadoCiclo(c domain.Ciclo, hoy domain.Date) domain.EstadoCiclo {
	switch {
	case hoy.AntesDe(c.FechaInicio):
		return domain.CicloProgramado
	case hoy.DespuesDe(c.FechaFin):
		return domain.CicloFinalizado
	default:
		return domain.CicloActivo
	}
}

// CiclosSeSolapan indica si dos ciclos comparten al menos un día. Dos grupos
// cuyos ciclos no se solapan nunca chocan entre sí, aunque repitan día y hora.
func CiclosSeSolapan(a, b domain.Ciclo) bool {
	return a.FechaInicio <= b.FechaFin && b.FechaInicio <= a.FechaFin
}

// RazonCicloDefecto explica por qué se preseleccionó un ciclo al abrir un grupo.
type RazonCicloDefecto string

const (
	// CicloDefectoActivo: hay un ciclo activo hoy.
	CicloDefectoActivo RazonCicloDefecto = "activo"
	// CicloDefectoProximo: no hay ciclo activo y se toma el próximo en empezar.
	CicloDefectoProximo RazonCicloDefecto = "proximo"
	// CicloDefectoNinguno: no hay ciclos en curso ni programados.
	CicloDefectoNinguno RazonCicloDefecto = "ninguno"
)

// CicloPorDefecto elige el ciclo que se muestra al abrir un grupo: el ciclo
// activo con el inicio más reciente y, si no lo hay, el próximo en empezar.
// Los ciclos son globales, así que el resultado es el mismo en todas las sedes.
// La segunda devuelta es la posición dentro de la lista, o -1.
func CicloPorDefecto(ciclos []domain.Ciclo, hoy domain.Date) (int, RazonCicloDefecto) {
	indice := -1
	for i, ciclo := range ciclos {
		if EstadoCiclo(ciclo, hoy) != domain.CicloActivo {
			continue
		}
		if indice == -1 || ciclos[indice].FechaInicio.AntesDe(ciclo.FechaInicio) {
			indice = i
		}
	}
	if indice != -1 {
		return indice, CicloDefectoActivo
	}
	for i, ciclo := range ciclos {
		if EstadoCiclo(ciclo, hoy) != domain.CicloProgramado {
			continue
		}
		if indice == -1 || ciclo.FechaInicio.AntesDe(ciclos[indice].FechaInicio) {
			indice = i
		}
	}
	if indice != -1 {
		return indice, CicloDefectoProximo
	}
	return -1, CicloDefectoNinguno
}

// FechaFinSugerida propone el último día de un ciclo: el mismo día de mes N
// meses después, menos un día. El usuario puede corregirla.
func FechaFinSugerida(inicio domain.Date, duracion domain.DuracionCiclo) domain.Date {
	return inicio.AgregarMeses(duracion.Meses()).UnDiaAntes()
}
