package scheduling

import (
	"sort"
	"strings"

	"github.com/JS-Taiyou/classer/internal/domain"
)

// PALETA son los colores con que se distingue lo que no trae color propio:
// profesores, sedes y las materias que no tengan color. Ninguno es rojo:
// el rojo se reserva para las colisiones.
var PALETA = []string{
	"#2563eb", "#16a34a", "#9333ea", "#0891b2", "#d97706", "#db2777",
	"#4f46e5", "#0d9488", "#b45309", "#7c3aed", "#65a30d", "#c026d3",
	"#1d4ed8", "#15803d", "#0e7490", "#a16207",
}

// repartirColores da un color distinto a cada id: el propio si lo trae y, si
// no, el primero de la paleta que no lleve otro. Los ids van en el orden de la
// leyenda, así que a una misma lista le tocan siempre los mismos.
func repartirColores(ids []string, propios map[string]string) map[string]string {
	colores := make(map[string]string, len(ids))
	usados := map[string]bool{}
	for _, id := range ids {
		if color := propios[id]; color != "" {
			colores[id] = color
			usados[color] = true
		}
	}
	siguiente := 0
	for _, id := range ids {
		if colores[id] != "" {
			continue
		}
		// Se deja de buscar al dar la vuelta completa: con más ids sin color
		// que colores, los últimos comparten.
		for vueltas := 0; vueltas < len(PALETA) && usados[PALETA[siguiente]]; vueltas++ {
			siguiente = (siguiente + 1) % len(PALETA)
		}
		colores[id] = PALETA[siguiente]
		usados[PALETA[siguiente]] = true
		siguiente = (siguiente + 1) % len(PALETA)
	}
	return colores
}

// ClaseDelCalendario es una clase que se dibuja en el calendario semanal.
type ClaseDelCalendario struct {
	GrupoID       string `json:"grupoId"`
	GrupoNombre   string `json:"grupoNombre"`
	MateriaID     string `json:"materiaId"`
	MateriaNombre string `json:"materiaNombre"`
	// MateriaColor es el color de la materia; si no tiene, uno de la paleta
	// que no lleve otra materia de este calendario.
	MateriaColor   string  `json:"materiaColor"`
	ProfesorID     *string `json:"profesorId"`
	ProfesorNombre string  `json:"profesorNombre"`
	SedeID         string  `json:"sedeId"`
	SedeNombre     string  `json:"sedeNombre"`
	// AulaNombre es la del bloque; vacía si es a distancia o está por asignar.
	AulaNombre  string               `json:"aulaNombre"`
	CicloNombre string               `json:"cicloNombre"`
	Bloque      domain.BloqueHorario `json:"bloque"`
	// EnColision dice si la clase forma parte de una colisión sin resolver.
	EnColision bool `json:"enColision"`
	// SoloPorColision dice si la clase no pasa el filtro del calendario y solo
	// se dibuja porque se pisa con una que sí: es la otra parte de una
	// colisión que cruza ciclos, o el grupo con que choca un resultado de una
	// búsqueda. Siempre viene con EnColision.
	SoloPorColision bool `json:"soloPorColision"`
}

// HorasDeProfesor son los minutos de clase semanales de un profesor entre los
// grupos que muestra el calendario, con el color con que se dibuja al
// colorear por profesor.
type HorasDeProfesor struct {
	ProfesorID string `json:"profesorId"`
	Nombre     string `json:"nombre"`
	Minutos    int    `json:"minutos"`
	Color      string `json:"color"`
}

// SedeDelCalendario es una sede del calendario: su color al colorear por sede
// y sus minutos de clase semanales, que sirven de leyenda.
type SedeDelCalendario struct {
	SedeID  string `json:"sedeId"`
	Nombre  string `json:"nombre"`
	Color   string `json:"color"`
	Minutos int    `json:"minutos"`
}

// Semana es lo que hace falta para dibujar una semana: las clases, y las
// horas de clase por materia y por profesor que sirven de leyenda.
type Semana struct {
	Clases      []ClaseDelCalendario `json:"clases"`
	PorMateria  []HorasPorMateria    `json:"porMateria"`
	PorProfesor []HorasDeProfesor    `json:"porProfesor"`
	Sedes       []SedeDelCalendario  `json:"sedes"`
}

// nombreDeProfesor da el nombre completo; vacío si el grupo no tiene.
func nombreDeProfesor(profesor *domain.Profesor) string {
	if profesor == nil {
		return ""
	}
	return strings.TrimSpace(profesor.NombreCompleto())
}

// claseDe convierte un bloque de un grupo en la clase que se dibuja.
func claseDe(grupo domain.GrupoDetalle, bloque domain.BloqueHorario, color string, enColision, soloPorColision bool) ClaseDelCalendario {
	clase := ClaseDelCalendario{
		GrupoID:         grupo.Grupo.ID,
		GrupoNombre:     grupo.Grupo.Nombre,
		MateriaID:       grupo.Materia.ID,
		MateriaNombre:   grupo.Materia.Nombre,
		MateriaColor:    color,
		ProfesorNombre:  nombreDeProfesor(grupo.Profesor),
		SedeID:          grupo.Sede.ID,
		SedeNombre:      grupo.Sede.Nombre,
		CicloNombre:     grupo.Ciclo.Nombre,
		Bloque:          bloque,
		EnColision:      enColision,
		SoloPorColision: soloPorColision,
	}
	if grupo.Profesor != nil {
		id := grupo.Profesor.ID
		clase.ProfesorID = &id
	}
	if bloque.Aula != nil {
		clase.AulaNombre = bloque.Aula.Nombre
	}
	return clase
}

// bloquesEnColisionDe marca las clases de las colisiones que tocan al menos un
// grupo del calendario. Las colisiones ajenas no se dibujan.
func bloquesEnColisionDe(colisiones []Colision, delCalendario map[string]bool) map[string]bool {
	enColision := map[string]bool{}
	for _, colision := range colisiones {
		tocaElCalendario := false
		for _, clase := range colision.Clases {
			tocaElCalendario = tocaElCalendario || delCalendario[clase.GrupoID]
		}
		if tocaElCalendario {
			for _, clase := range colision.Clases {
				enColision[clase.BloqueID] = true
			}
		}
	}
	return enColision
}

// SemanaDe reúne las clases de unos grupos y resume sus horas. Van por día,
// hora y grupo.
//
// colisiones son las colisiones sin resolver de los profesores de esos grupos
// (ver ColisionesExistentes) y demas los demás grupos de esos profesores, que
// pueden quedar fuera del calendario por ser de otro ciclo. Una colisión que
// toca una clase del calendario marca en rojo todas sus clases, y las que
// vienen de demas se dibujan también (ver SoloPorColision): así se ven juntas
// las clases que compiten por el horario. Las horas de la leyenda solo cuentan
// los grupos que pasa el filtro, no las que se dibujan por una colisión.
func SemanaDe(grupos []domain.GrupoDetalle, colisiones []Colision, demas []domain.GrupoDetalle) Semana {
	semana := Semana{
		Clases:      []ClaseDelCalendario{},
		PorMateria:  []HorasPorMateria{},
		PorProfesor: []HorasDeProfesor{},
		Sedes:       []SedeDelCalendario{},
	}
	porMateria := map[string]*HorasPorMateria{}
	porProfesor := map[string]*HorasDeProfesor{}
	sedes := map[string]*SedeDelCalendario{}
	delCalendario := make(map[string]bool, len(grupos))
	for _, grupo := range grupos {
		delCalendario[grupo.Grupo.ID] = true
	}
	enColision := bloquesEnColisionDe(colisiones, delCalendario)

	// La leyenda: horas de clase por materia, profesor y sede.
	for _, grupo := range grupos {
		minutos := HorasSemanales(grupo.Bloques).ClaseMin
		if horas := porMateria[grupo.Materia.ID]; horas == nil {
			porMateria[grupo.Materia.ID] = &HorasPorMateria{Materia: grupo.Materia, Minutos: minutos}
		} else {
			horas.Minutos += minutos
		}
		if sede := sedes[grupo.Sede.ID]; sede == nil {
			sedes[grupo.Sede.ID] = &SedeDelCalendario{SedeID: grupo.Sede.ID, Nombre: grupo.Sede.Nombre, Minutos: minutos}
		} else {
			sede.Minutos += minutos
		}
		if profesor := grupo.Profesor; profesor != nil && profesor.ID != "" {
			if horas := porProfesor[profesor.ID]; horas == nil {
				porProfesor[profesor.ID] = &HorasDeProfesor{ProfesorID: profesor.ID, Nombre: nombreDeProfesor(profesor), Minutos: minutos}
			} else {
				horas.Minutos += minutos
			}
		}
	}

	// Las listas ya nacen vacías (no nulas): solo se cambian cuando hay algo,
	// porque Ordenar devuelve nil con una lista vacía.
	if len(porMateria) > 0 {
		semana.PorMateria = domain.Ordenar(valores(porMateria), func(h HorasPorMateria) string { return h.Materia.Nombre })
	}
	if len(porProfesor) > 0 {
		semana.PorProfesor = domain.Ordenar(valores(porProfesor), func(h HorasDeProfesor) string { return h.Nombre })
	}
	if len(sedes) > 0 {
		semana.Sedes = domain.Ordenar(valores(sedes), func(s SedeDelCalendario) string { return s.Nombre })
	}

	// Cada materia usa su color; lo demás, un color de la paleta por entrada
	// de la leyenda, para que no se confundan dos profesores o dos sedes.
	idsDeMaterias := make([]string, len(semana.PorMateria))
	propios := map[string]string{}
	for i, horas := range semana.PorMateria {
		idsDeMaterias[i] = horas.Materia.ID
		propios[horas.Materia.ID] = horas.Materia.Color
	}
	coloresDeMateria := repartirColores(idsDeMaterias, propios)
	idsDeProfesores := make([]string, len(semana.PorProfesor))
	for i, horas := range semana.PorProfesor {
		idsDeProfesores[i] = horas.ProfesorID
	}
	coloresDeProfesor := repartirColores(idsDeProfesores, nil)
	for i := range semana.PorProfesor {
		semana.PorProfesor[i].Color = coloresDeProfesor[semana.PorProfesor[i].ProfesorID]
	}
	idsDeSedes := make([]string, len(semana.Sedes))
	for i, sede := range semana.Sedes {
		idsDeSedes[i] = sede.SedeID
	}
	coloresDeSede := repartirColores(idsDeSedes, nil)
	for i := range semana.Sedes {
		semana.Sedes[i].Color = coloresDeSede[semana.Sedes[i].SedeID]
	}

	for _, grupo := range grupos {
		for _, bloque := range grupo.Bloques {
			semana.Clases = append(semana.Clases, claseDe(grupo, bloque, coloresDeMateria[grupo.Materia.ID], enColision[bloque.ID], false))
		}
	}
	for _, grupo := range demas {
		// Solo tienen algo que dibujar los grupos que el calendario no muestra.
		if delCalendario[grupo.Grupo.ID] {
			continue
		}
		for _, bloque := range grupo.Bloques {
			if enColision[bloque.ID] {
				semana.Clases = append(semana.Clases, claseDe(grupo, bloque, coloresDeMateria[grupo.Materia.ID], true, true))
			}
		}
	}

	sort.SliceStable(semana.Clases, func(i, j int) bool {
		a, b := semana.Clases[i], semana.Clases[j]
		if a.Bloque.DiaSemana != b.Bloque.DiaSemana {
			return a.Bloque.DiaSemana < b.Bloque.DiaSemana
		}
		if a.Bloque.InicioMin != b.Bloque.InicioMin {
			return a.Bloque.InicioMin < b.Bloque.InicioMin
		}
		return a.GrupoNombre < b.GrupoNombre
	})
	return semana
}

// valores devuelve las entradas de un mapa que se estaba juntando.
func valores[T any](junto map[string]*T) []T {
	lista := make([]T, 0, len(junto))
	for _, entrada := range junto {
		lista = append(lista, *entrada)
	}
	return lista
}
