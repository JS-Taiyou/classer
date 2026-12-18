package scheduling

import (
	"slices"

	"github.com/JS-Taiyou/classer/internal/domain"
)

// BloqueExistente es un bloque ya guardado, acompañado de los datos de su
// grupo para poder explicar un conflicto en la interfaz.
type BloqueExistente struct {
	Bloque        domain.BloqueHorario `json:"bloque"`
	GrupoID       string               `json:"grupoId"`
	GrupoNombre   string               `json:"grupoNombre"`
	MateriaNombre string               `json:"materiaNombre"`
	SedeID        string               `json:"sedeId"`
	SedeNombre    string               `json:"sedeNombre"`
	ProfesorID    *string              `json:"profesorId"`
	AulaID        *string              `json:"aulaId"`
}

// Conflicto describe el solape entre un bloque candidato y uno existente.
type Conflicto struct {
	// IndiceBloque es la posición del bloque candidato dentro de la lista recibida.
	IndiceBloque int             `json:"indiceBloque"`
	DiaSemana    int             `json:"diaSemana"`
	Inicio       int             `json:"inicio"`
	Fin          int             `json:"fin"`
	Con          BloqueExistente `json:"con"`
}

// SeSolapan indica si dos bloques del mismo día se pisan en el tiempo.
// Se compara el tramo completo, descanso incluido: durante el descanso el
// profesor sigue ocupado y el aula sigue reservada.
func SeSolapan(a, b domain.BloqueHorario) bool {
	if a.DiaSemana != b.DiaSemana {
		return false
	}
	return a.InicioMin < Fin(b) && b.InicioMin < Fin(a)
}

// Conflictos compara los bloques candidatos con los ya guardados y devuelve
// cada solape. El llamador decide qué representa "existente": los bloques del
// mismo profesor, o los del mismo aula.
func Conflictos(candidatos []domain.BloqueHorario, existentes []BloqueExistente) []Conflicto {
	var conflictos []Conflicto
	for i, candidato := range candidatos {
		for _, existente := range existentes {
			if !SeSolapan(candidato, existente.Bloque) {
				continue
			}
			inicio := max(candidato.InicioMin, existente.Bloque.InicioMin)
			conflictos = append(conflictos, Conflicto{
				IndiceBloque: i,
				DiaSemana:    candidato.DiaSemana,
				Inicio:       inicio,
				Fin:          min(Fin(candidato), Fin(existente.Bloque)),
				Con:          existente,
			})
		}
	}
	return conflictos
}

// ConflictosInternos detecta bloques candidatos que se pisan entre sí.
// Devuelve, para cada bloque que se solapa con otro anterior, el conflicto
// contra ese otro.
func ConflictosInternos(candidatos []domain.BloqueHorario) []Conflicto {
	var conflictos []Conflicto
	for i, candidato := range candidatos {
		for otro := range slices.Values(candidatos[:i]) {
			if !SeSolapan(candidato, otro) {
				continue
			}
			conflictos = append(conflictos, Conflicto{
				IndiceBloque: i,
				DiaSemana:    candidato.DiaSemana,
				Inicio:       max(candidato.InicioMin, otro.InicioMin),
				Fin:          min(Fin(candidato), Fin(otro)),
				Con:          BloqueExistente{Bloque: otro},
			})
		}
	}
	return conflictos
}
