package scheduling

import (
	"sort"
	"strings"

	"github.com/JS-Taiyou/classer/internal/domain"
)

// ClaseEnColision es una clase ya guardada que compite por su horario con otra
// del mismo profesor.
type ClaseEnColision struct {
	BloqueID      string `json:"bloqueId"`
	GrupoID       string `json:"grupoId"`
	GrupoNombre   string `json:"grupoNombre"`
	MateriaNombre string `json:"materiaNombre"`
	MateriaColor  string `json:"materiaColor"`
	CicloID       string `json:"cicloId"`
	CicloNombre   string `json:"cicloNombre"`
	SedeID        string `json:"sedeId"`
	SedeNombre    string `json:"sedeNombre"`
	// Inicio y Fin son el tramo ocupado, descanso incluido.
	Inicio int `json:"inicio"`
	Fin    int `json:"fin"`
}

// Colision es un choque ya guardado: dos o más clases del mismo profesor que
// se pisan el mismo día y cuyos ciclos se solapan.
type Colision struct {
	ProfesorID        string `json:"profesorId"`
	ProfesorNombres   string `json:"profesorNombres"`
	ProfesorApellidos string `json:"profesorApellidos"`
	DiaSemana         int    `json:"diaSemana"`
	// Inicio y Fin abarcan todas las clases que compiten.
	Inicio int               `json:"inicio"`
	Fin    int               `json:"fin"`
	Clases []ClaseEnColision `json:"clases"`
}

// clave identifica una colisión por las clases que la forman.
func (c Colision) clave() string {
	ids := make([]string, 0, len(c.Clases))
	for _, clase := range c.Clases {
		ids = append(ids, clase.BloqueID)
	}
	sort.Strings(ids)
	return strings.Join(ids, "|")
}

// claseGuardada es un bloque con su grupo, para recorrerlos por profesor y día.
type claseGuardada struct {
	grupo  domain.GrupoDetalle
	bloque domain.BloqueHorario
}

// sePisa dice si dos clases guardadas del mismo profesor chocan: mismo día,
// tramos ocupados solapados y ciclos que comparten al menos un día.
func (a claseGuardada) sePisa(b claseGuardada) bool {
	return SeSolapan(a.bloque, b.bloque) && CiclosSeSolapan(a.grupo.Ciclo, b.grupo.Ciclo)
}

func (c claseGuardada) enColision() ClaseEnColision {
	return ClaseEnColision{
		BloqueID:      c.bloque.ID,
		GrupoID:       c.grupo.Grupo.ID,
		GrupoNombre:   c.grupo.Grupo.Nombre,
		MateriaNombre: c.grupo.Materia.Nombre,
		MateriaColor:  c.grupo.Materia.Color,
		CicloID:       c.grupo.Ciclo.ID,
		CicloNombre:   c.grupo.Ciclo.Nombre,
		SedeID:        c.grupo.Sede.ID,
		SedeNombre:    c.grupo.Sede.Nombre,
		Inicio:        c.bloque.InicioMin,
		Fin:           Fin(c.bloque),
	}
}

// ColisionesExistentes busca los choques entre las clases ya guardadas de un
// mismo profesor. Solo cuenta las colisiones con al menos una clase de un
// grupo que deje pasar involucra; con nil, todas.
//
// Una colisión reúne las clases que se pisan en cadena: si A pisa a B y B pisa
// a C, las tres compiten por el mismo horario y cuentan como una sola. Va
// ordenada por profesor, día y hora. Devuelve nil si no hay ninguna.
func ColisionesExistentes(grupos []domain.GrupoDetalle, involucra func(domain.GrupoDetalle) bool) []Colision {
	porProfesor := map[string][]claseGuardada{}
	var profesores []domain.Profesor
	vistos := map[string]bool{}
	for _, grupo := range grupos {
		if grupo.Profesor == nil || grupo.Profesor.ID == "" || len(grupo.Bloques) == 0 {
			continue
		}
		id := grupo.Profesor.ID
		if !vistos[id] {
			vistos[id] = true
			profesores = append(profesores, *grupo.Profesor)
		}
		for _, bloque := range grupo.Bloques {
			porProfesor[id] = append(porProfesor[id], claseGuardada{grupo: grupo, bloque: bloque})
		}
	}

	var colisiones []Colision
	for _, profesor := range domain.Ordenar(profesores, func(p domain.Profesor) string { return p.Apellidos + ", " + p.Nombres }) {
		porDia := map[int][]claseGuardada{}
		for _, clase := range porProfesor[profesor.ID] {
			porDia[clase.bloque.DiaSemana] = append(porDia[clase.bloque.DiaSemana], clase)
		}
		for dia := 1; dia <= 7; dia++ {
			clases := porDia[dia]
			// Por hora de inicio y, a la misma hora, por nombre del grupo: el
			// orden no depende de lo que devuelva la base.
			sort.SliceStable(clases, func(i, j int) bool {
				a, b := clases[i], clases[j]
				if a.bloque.InicioMin != b.bloque.InicioMin {
					return a.bloque.InicioMin < b.bloque.InicioMin
				}
				return a.grupo.Grupo.Nombre < b.grupo.Grupo.Nombre
			})
			// Cada clase se visita una sola vez: la primera de un conjunto de
			// clases enlazadas abre su colisión y arrastra a las demás.
			visitada := make([]bool, len(clases))
			for i := range clases {
				if visitada[i] {
					continue
				}
				visitada[i] = true
				enlazadas := []int{i}
				for k := 0; k < len(enlazadas); k++ {
					for j := range clases {
						if !visitada[j] && clases[enlazadas[k]].sePisa(clases[j]) {
							visitada[j] = true
							enlazadas = append(enlazadas, j)
						}
					}
				}
				if len(enlazadas) < 2 {
					continue
				}
				cuenta := involucra == nil
				for _, j := range enlazadas {
					if involucra != nil && involucra(clases[j].grupo) {
						cuenta = true
					}
				}
				if !cuenta {
					continue
				}
				colision := Colision{
					ProfesorID:        profesor.ID,
					ProfesorNombres:   profesor.Nombres,
					ProfesorApellidos: profesor.Apellidos,
					DiaSemana:         dia,
					Inicio:            clases[enlazadas[0]].bloque.InicioMin,
					Fin:               Fin(clases[enlazadas[0]].bloque),
				}
				for _, j := range enlazadas {
					clase := clases[j]
					colision.Inicio = min(colision.Inicio, clase.bloque.InicioMin)
					colision.Fin = max(colision.Fin, Fin(clase.bloque))
					colision.Clases = append(colision.Clases, clase.enColision())
				}
				colisiones = append(colisiones, colision)
			}
		}
	}
	return colisiones
}

// ColisionesNuevas devuelve las colisiones de despues que no estaban en
// antes. Una colisión se reconoce por las clases que la forman: si un cambio
// junta a una clase nueva con un choque que ya existía, cuenta como nueva.
func ColisionesNuevas(antes, despues []Colision) []Colision {
	conocidas := make(map[string]bool, len(antes))
	for _, colision := range antes {
		conocidas[colision.clave()] = true
	}
	var nuevas []Colision
	for _, colision := range despues {
		if !conocidas[colision.clave()] {
			nuevas = append(nuevas, colision)
		}
	}
	return nuevas
}

// CuentaClases cuenta las clases distintas que salen en unas colisiones.
func CuentaClases(colisiones []Colision) int {
	vistas := map[string]bool{}
	for _, colision := range colisiones {
		for _, clase := range colision.Clases {
			vistas[clase.BloqueID] = true
		}
	}
	return len(vistas)
}
