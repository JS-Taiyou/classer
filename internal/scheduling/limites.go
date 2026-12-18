package scheduling

import "github.com/JS-Taiyou/classer/internal/domain"

// CargaAsignada son los minutos de clase por semana que un profesor ya tiene
// en un ciclo, sumando todos sus grupos de ese ciclo.
type CargaAsignada struct {
	Ciclo   domain.Ciclo `json:"ciclo"`
	Minutos int          `json:"minutos"`
}

// CargaMaxima devuelve la mayor cantidad de minutos de clase por semana que
// tendría un profesor a lo largo del ciclo indicado: los minutosNuevos del
// grupo que se está guardando, más lo que ya tiene cada semana.
//
// Cada semana solo cuentan los ciclos que la contienen. Dos ciclos cortos que
// conviven con uno largo no se suman entre sí si nunca coinciden en el calendario.
func CargaMaxima(ciclo domain.Ciclo, minutosNuevos int, asignadas []CargaAsignada) int {
	if !ciclo.FechaInicio.Valida() || !ciclo.FechaFin.Valida() {
		return minutosNuevos
	}
	// La carga solo cambia el día en que un ciclo empieza o termina: se evalúa
	// en cada uno de esos días que caiga dentro del ciclo.
	var dias []domain.Date
	evaluar := func(dia domain.Date) {
		if dia.Valida() && dia.Entre(ciclo.FechaInicio, ciclo.FechaFin) {
			dias = append(dias, dia)
		}
	}
	evaluar(ciclo.FechaInicio)
	for _, asignada := range asignadas {
		evaluar(asignada.Ciclo.FechaInicio)
		evaluar(asignada.Ciclo.FechaFin.AgregarDias(1))
	}

	maximo := minutosNuevos
	for _, dia := range dias {
		total := minutosNuevos
		for _, asignada := range asignadas {
			if dia.Entre(asignada.Ciclo.FechaInicio, asignada.Ciclo.FechaFin) {
				total += asignada.Minutos
			}
		}
		maximo = max(maximo, total)
	}
	return maximo
}

// ExcesoHoras describe el caso en que un horario deja a un profesor por encima
// de su máximo de horas de clase por semana.
type ExcesoHoras struct {
	// TotalMin es la mayor carga semanal que le quedaría en el ciclo, descansos
	// aparte, sumando todas las sedes.
	TotalMin int `json:"totalMin"`
	// MaximoMin es el tope configurado, en minutos.
	MaximoMin int `json:"maximoMin"`
}

// ExcesoDeHoras comprueba si, al guardar en ciclo los bloques candidatos, el
// profesor queda alguna semana por encima del máximo. asignadas es lo que el
// profesor ya tiene en cada ciclo; maximoHoras es el tope en horas. La segunda
// devuelta indica si se superó.
func ExcesoDeHoras(ciclo domain.Ciclo, candidatos []domain.BloqueHorario, asignadas []CargaAsignada, maximoHoras int) (ExcesoHoras, bool) {
	exceso := ExcesoHoras{
		TotalMin:  CargaMaxima(ciclo, HorasSemanales(candidatos).ClaseMin, asignadas),
		MaximoMin: maximoHoras * 60,
	}
	return exceso, maximoHoras > 0 && exceso.TotalMin > exceso.MaximoMin
}

// AdvertenciaTraslado señala dos clases del mismo profesor, el mismo día, en
// sedes distintas y tan seguidas que no daría tiempo a trasladarse de una a la
// otra. No impide guardar: el usuario decide si continúa.
type AdvertenciaTraslado struct {
	// IndiceBloque es la posición del bloque candidato dentro de la lista recibida.
	IndiceBloque int `json:"indiceBloque"`
	DiaSemana    int `json:"diaSemana"`
	// HolguraMin son los minutos libres entre una clase y la otra.
	HolguraMin int             `json:"holguraMin"`
	Con        BloqueExistente `json:"con"`
}

// AdvertenciasTraslado compara los bloques candidatos, que pertenecen a un
// grupo de sedeCandidata, con los bloques que el profesor ya tiene. Avisa cuando
// la holgura entre dos clases en sedes distintas queda por debajo de margenMin;
// con margenMin en 0 no avisa.
//
// Dos clases que se pisan no se avisan aquí: eso es un conflicto de horario.
// El tiempo de traslado no se descuenta de ninguna parte; solo se advierte.
func AdvertenciasTraslado(candidatos []domain.BloqueHorario, existentes []BloqueExistente, sedeCandidata string, margenMin int) []AdvertenciaTraslado {
	var avisos []AdvertenciaTraslado
	if margenMin <= 0 {
		return avisos
	}
	for i, candidato := range candidatos {
		for _, existente := range existentes {
			bloque := existente.Bloque
			if existente.SedeID == "" || existente.SedeID == sedeCandidata || candidato.DiaSemana != bloque.DiaSemana {
				continue
			}
			if SeSolapan(candidato, bloque) {
				continue
			}
			holgura := bloque.InicioMin - Fin(candidato)
			if candidato.InicioMin >= Fin(bloque) {
				holgura = candidato.InicioMin - Fin(bloque)
			}
			if holgura < margenMin {
				avisos = append(avisos, AdvertenciaTraslado{
					IndiceBloque: i,
					DiaSemana:    candidato.DiaSemana,
					HolguraMin:   holgura,
					Con:          existente,
				})
			}
		}
	}
	return avisos
}
