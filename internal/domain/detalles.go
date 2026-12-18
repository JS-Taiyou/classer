package domain

// GrupoDetalle es un grupo con sus bloques y las filas a las que apunta, ya
// cargadas. Lo usan las fichas, los reportes y, más adelante, el editor de horario.
type GrupoDetalle struct {
	Grupo    Grupo           `json:"grupo"`
	Sede     Sede            `json:"sede"`
	Ciclo    Ciclo           `json:"ciclo"`
	Materia  Materia         `json:"materia"`
	Profesor *Profesor       `json:"profesor"`
	Bloques  []BloqueHorario `json:"bloques"`
	// Aulas son las que usan sus bloques impartidos en aula.
	Aulas []Aula `json:"aulas"`
}
