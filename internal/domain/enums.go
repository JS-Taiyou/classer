package domain

import "slices"

// DuracionCiclo es la duración nominal de un ciclo académico.
type DuracionCiclo string

const (
	CicloMensual       DuracionCiclo = "mensual"
	CicloBimestral     DuracionCiclo = "bimestral"
	CicloTrimestral    DuracionCiclo = "trimestral"
	CicloCuatrimestral DuracionCiclo = "cuatrimestral"
	CicloSemestral     DuracionCiclo = "semestral"
	CicloAnual         DuracionCiclo = "anual"
)

// DefaultDuracionCiclo es la duración que se propone al crear un ciclo. Vive
// aquí y no con los demás valores iniciales a propósito: el generador de
// bindings ordena los valores de un enum según el archivo en que se declaran,
// y con esta constante en otro archivo el orden cambiaba entre
// `wails3 task build` y `wails3 task common:generate:bindings`. Las constantes
// de un enum van todas en el mismo archivo.
const DefaultDuracionCiclo DuracionCiclo = CicloMensual

// duracionesCiclo lista las duraciones en orden creciente.
var duracionesCiclo = [...]DuracionCiclo{
	CicloMensual,
	CicloBimestral,
	CicloTrimestral,
	CicloCuatrimestral,
	CicloSemestral,
	CicloAnual,
}

// DuracionesCiclo lista las duraciones en orden creciente.
func DuracionesCiclo() []DuracionCiclo {
	return duracionesCiclo[:]
}

// Valida indica si la duración es una de las admitidas.
func (d DuracionCiclo) Valida() bool {
	return slices.Contains(duracionesCiclo[:], d)
}

// Meses devuelve cuántos meses abarca la duración.
func (d DuracionCiclo) Meses() int {
	switch d {
	case CicloMensual:
		return 1
	case CicloBimestral:
		return 2
	case CicloTrimestral:
		return 3
	case CicloCuatrimestral:
		return 4
	case CicloSemestral:
		return 6
	case CicloAnual:
		return 12
	}
	return 0
}

// Etiqueta es el nombre de la duración para mostrar en la interfaz.
func (d DuracionCiclo) Etiqueta() string {
	switch d {
	case CicloMensual:
		return "Mensual"
	case CicloBimestral:
		return "Bimestral"
	case CicloTrimestral:
		return "Trimestral"
	case CicloCuatrimestral:
		return "Cuatrimestral"
	case CicloSemestral:
		return "Semestral"
	case CicloAnual:
		return "Anual"
	}
	return string(d)
}

// ModalidadBloque indica si un bloque de horario se imparte en un aula o a distancia.
type ModalidadBloque string

const (
	ModalidadAula      ModalidadBloque = "aula"
	ModalidadDistancia ModalidadBloque = "distancia"
)

// ModalidadesBloque lista las modalidades admitidas.
func ModalidadesBloque() []ModalidadBloque {
	return []ModalidadBloque{ModalidadAula, ModalidadDistancia}
}

// Valida indica si la modalidad es una de las admitidas.
func (m ModalidadBloque) Valida() bool {
	return m == ModalidadAula || m == ModalidadDistancia
}

// Etiqueta es el nombre de la modalidad para mostrar en la interfaz.
func (m ModalidadBloque) Etiqueta() string {
	if m == ModalidadDistancia {
		return "A distancia"
	}
	return "En aula"
}

// EstadoCiclo es la situación de un ciclo respecto a la fecha de hoy.
// No se guarda: siempre se deriva de sus fechas.
type EstadoCiclo string

const (
	CicloProgramado EstadoCiclo = "programado"
	CicloActivo     EstadoCiclo = "activo"
	CicloFinalizado EstadoCiclo = "finalizado"
)

// Etiqueta es el nombre del estado para mostrar en la interfaz.
func (e EstadoCiclo) Etiqueta() string {
	switch e {
	case CicloProgramado:
		return "Programado"
	case CicloActivo:
		return "Activo"
	case CicloFinalizado:
		return "Finalizado"
	}
	return string(e)
}
