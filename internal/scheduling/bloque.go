// Package scheduling contiene la lógica pura de horarios: los tramos de un
// bloque, los solapes, los conflictos de profesor y de aula, las horas
// semanales y el estado de los ciclos. No toca la base de datos.
package scheduling

import (
	"fmt"

	"github.com/JS-Taiyou/classer/internal/domain"
)

const (
	// MinClaseAntesDelDescanso es la clase mínima que debe darse antes del descanso.
	MinClaseAntesDelDescanso = 15
	// MinClaseDespuesDelDescanso es la clase mínima que debe quedar después del descanso.
	MinClaseDespuesDelDescanso = 15
	// MinDuracionClase es la duración de clase más corta que se admite.
	MinDuracionClase = 15
	// MaxDuracionClase es el tope de la duración de clase que se admite.
	MaxDuracionClase = 12 * 60
	// PasoMinutos es la granularidad de horas y duraciones en la interfaz.
	PasoMinutos = 5
)

// TipoTramo distingue clase de descanso dentro de un bloque.
type TipoTramo string

const (
	TramoClase    TipoTramo = "clase"
	TramoDescanso TipoTramo = "descanso"
)

// Tramo es un intervalo de minutos desde la medianoche.
type Tramo struct {
	Tipo   TipoTramo `json:"tipo"`
	Inicio int       `json:"inicio"`
	Fin    int       `json:"fin"`
}

// Fin devuelve el minuto en que termina el bloque, descanso incluido.
func Fin(b domain.BloqueHorario) int {
	return b.InicioMin + b.DuracionMin + b.DescansoMin
}

// Tramos descompone el bloque en sus partes, en orden cronológico.
// Un bloque sin descanso es un único tramo de clase.
func Tramos(b domain.BloqueHorario) []Tramo {
	if b.DescansoMin == 0 {
		return []Tramo{{TramoClase, b.InicioMin, b.InicioMin + b.DuracionMin}}
	}
	descansoInicio := b.InicioMin + b.DescansoEnMin
	return []Tramo{
		{TramoClase, b.InicioMin, descansoInicio},
		{TramoDescanso, descansoInicio, descansoInicio + b.DescansoMin},
		{TramoClase, descansoInicio + b.DescansoMin, Fin(b)},
	}
}

// DescansoEnSugerido propone en qué minuto de clase tomar el descanso: la
// mitad de la clase, redondeada al paso de la interfaz y dentro de lo permitido.
// Devuelve 0 si la duración no da para un descanso.
func DescansoEnSugerido(duracionMin, descansoMin int) int {
	minimo := MinClaseAntesDelDescanso
	maximo := duracionMin - MinClaseDespuesDelDescanso - descansoMin
	if descansoMin <= 0 || maximo < minimo {
		return 0
	}
	mitad := (duracionMin / 2 / PasoMinutos) * PasoMinutos
	switch {
	case mitad < minimo:
		return minimo
	case mitad > maximo:
		return maximo
	default:
		return mitad
	}
}

// ValidarBloque revisa las reglas de un bloque aislado.
func ValidarBloque(b domain.BloqueHorario) domain.ErroresValidacion {
	var errs domain.ErroresValidacion
	agregar := func(campo, mensaje string) {
		errs = append(errs, domain.ErrorCampo{Campo: campo, Mensaje: mensaje})
	}

	if b.GrupoID == "" {
		agregar("grupoId", "El bloque debe pertenecer a un grupo.")
	}
	if b.DiaSemana < 1 || b.DiaSemana > 7 {
		agregar("diaSemana", "El día debe estar entre 1 (lunes) y 7 (domingo).")
	}
	if b.InicioMin < 0 || b.InicioMin >= domain.MinutosPorDia {
		agregar("inicioMin", "La hora de inicio no es válida.")
	}
	switch {
	case b.DuracionMin < MinDuracionClase:
		agregar("duracionMin", fmt.Sprintf("La clase debe durar al menos %d minutos.", MinDuracionClase))
	case b.DuracionMin > MaxDuracionClase:
		agregar("duracionMin", fmt.Sprintf("La clase no puede durar más de %d horas.", MaxDuracionClase/60))
	}
	if b.DescansoMin < 0 {
		agregar("descansoMin", "La duración del descanso no puede ser negativa.")
	}

	switch {
	case b.DescansoMin == 0 && b.DescansoEnMin != 0:
		agregar("descansoEnMin", "Sin descanso no hay posición que indicar.")
	case b.DescansoMin > 0 && b.DescansoEnMin < MinClaseAntesDelDescanso:
		agregar("descansoEnMin", fmt.Sprintf("El descanso se toma al menos %d minutos después de empezar la clase.", MinClaseAntesDelDescanso))
	case b.DescansoMin > 0 && b.DescansoEnMin+b.DescansoMin > b.DuracionMin-MinClaseDespuesDelDescanso:
		agregar("descansoEnMin", fmt.Sprintf("Deben quedar al menos %d minutos de clase después del descanso.", MinClaseDespuesDelDescanso))
	}

	if b.InicioMin >= 0 && b.DuracionMin > 0 && Fin(b) > domain.MinutosPorDia {
		agregar("duracionMin", "La clase termina después de medianoche.")
	}

	if !b.Modalidad.Valida() {
		agregar("modalidad", "La modalidad debe ser en aula o a distancia.")
	} else if b.Modalidad == domain.ModalidadDistancia && b.AulaID != nil {
		agregar("aulaId", "Un bloque a distancia no puede tener aula asignada.")
	}
	return errs
}

// ValidarBloques revisa cada bloque y antepone su posición al nombre del campo,
// para que la interfaz pueda señalar la fila concreta del editor de horario.
func ValidarBloques(bloques []domain.BloqueHorario) domain.ErroresValidacion {
	var errs domain.ErroresValidacion
	for i, bloque := range bloques {
		for _, err := range ValidarBloque(bloque) {
			errs = append(errs, domain.ErrorCampo{
				Campo:   fmt.Sprintf("bloques.%d.%s", i, err.Campo),
				Mensaje: err.Mensaje,
			})
		}
	}
	return errs
}

// ResumenHoras totaliza los minutos de un conjunto de bloques.
type ResumenHoras struct {
	ClaseMin    int `json:"claseMin"`
	DescansoMin int `json:"descansoMin"`
}

// ClaseHoras devuelve las horas de clase con dos decimales.
func (r ResumenHoras) ClaseHoras() float64 {
	return float64(r.ClaseMin) / 60
}

// HorasSemanales suma clase y descanso de los bloques de un horario semanal.
// Los descansos no cuentan como hora de clase.
func HorasSemanales(bloques []domain.BloqueHorario) ResumenHoras {
	var resumen ResumenHoras
	for _, bloque := range bloques {
		resumen.ClaseMin += bloque.DuracionMin
		resumen.DescansoMin += bloque.DescansoMin
	}
	return resumen
}

// nombresDias sigue la numeración ISO: 1 es lunes y 7 es domingo.
var nombresDias = []string{"", "Lunes", "Martes", "Miércoles", "Jueves", "Viernes", "Sábado", "Domingo"}

// NombreDias devuelve el nombre de un día de la semana (1 = lunes).
func NombreDia(diaSemana int) string {
	if diaSemana >= 1 && diaSemana <= 7 {
		return nombresDias[diaSemana]
	}
	return ""
}

// NombresDiasAbreviados devuelve las abreviaturas de lunes a domingo.
func NombresDiasAbreviados() []string {
	return []string{"Lun", "Mar", "Mié", "Jue", "Vie", "Sáb", "Dom"}
}
