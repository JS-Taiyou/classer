package scheduling

import (
	"cmp"
	"slices"

	"github.com/JS-Taiyou/classer/internal/domain"
)

// La búsqueda avanzada (§10 del spec): unos criterios que se combinan con Y
// y, según lo que se busque, lo que sale de los grupos que los cumplen.

// TipoDeResultado es la entidad que se busca.
type TipoDeResultado string

const (
	BuscarProfesores TipoDeResultado = "profesores"
	BuscarSedes      TipoDeResultado = "sedes"
	BuscarMaterias   TipoDeResultado = "materias"
	BuscarGrupos     TipoDeResultado = "grupos"
	BuscarAulas      TipoDeResultado = "aulas"
)

// Valida dice si el tipo es uno de los que se pueden buscar.
func (t TipoDeResultado) Valida() bool {
	switch t {
	case BuscarProfesores, BuscarSedes, BuscarMaterias, BuscarGrupos, BuscarAulas:
		return true
	}
	return false
}

// CriteriosDeBusqueda son los filtros de la búsqueda avanzada. Los campos
// vacíos no filtran, y los que vienen se combinan con Y.
type CriteriosDeBusqueda struct {
	// CicloID es un ciclo concreto; si se deja vacío decide Vigentes.
	CicloID string `json:"cicloId"`
	// Vigentes limita a los ciclos que todavía no terminan.
	Vigentes bool   `json:"vigentes"`
	SedeID   string `json:"sedeId"`
	// MateriaID y ProfesorID dejan solo los grupos de esa materia o de ese profesor.
	MateriaID  string `json:"materiaId"`
	ProfesorID string `json:"profesorId"`
	// Dia es el día de la semana (1 = lunes) de alguna clase; con 0 no filtra.
	Dia int `json:"dia"`
	// AulaID exige alguna clase en esa aula.
	AulaID string `json:"aulaId"`
	// Modalidad exige alguna clase con esa modalidad; vacía, cualquiera.
	Modalidad domain.ModalidadBloque `json:"modalidad"`
	// InicioDesdeMin e InicioHastaMin acotan la hora de inicio de la clase, en
	// minutos desde medianoche. Nil deja ese lado libre.
	InicioDesdeMin *int `json:"inicioDesdeMin"`
	InicioHastaMin *int `json:"inicioHastaMin"`
	// HorasDesdeMin y HorasHastaMin acotan las horas por semana del resultado,
	// que son las de la semana con más clases entre los grupos que pasan los
	// filtros (ver semanaMasCargada). Nil deja ese lado libre.
	HorasDesdeMin *int `json:"horasDesdeMin"`
	HorasHastaMin *int `json:"horasHastaMin"`
}

// Validar revisa que los rangos tengan sentido.
func (c CriteriosDeBusqueda) Validar() domain.ErroresValidacion {
	var errs domain.ErroresValidacion
	if c.InicioDesdeMin != nil && c.InicioHastaMin != nil && *c.InicioDesdeMin > *c.InicioHastaMin {
		errs = append(errs, domain.ErrorCampo{Campo: "inicioDesdeMin", Mensaje: "La hora de inicio mínima no puede ser mayor que la máxima."})
	}
	if c.HorasDesdeMin != nil && c.HorasHastaMin != nil && *c.HorasDesdeMin > *c.HorasHastaMin {
		errs = append(errs, domain.ErrorCampo{Campo: "horasDesdeMin", Mensaje: "El mínimo de horas no puede ser mayor que el máximo."})
	}
	return errs
}

// admiteClase dice si la clase pasa los criterios de clase: día, aula,
// modalidad y hora de inicio. Van juntos porque pueden referirse a la misma
// clase: «los lunes a partir de las 15:00» pide una sola clase que cumpla las
// dos cosas.
func (c CriteriosDeBusqueda) admiteClase(b domain.BloqueHorario) bool {
	if c.Dia != 0 && b.DiaSemana != c.Dia {
		return false
	}
	if c.AulaID != "" && (b.AulaID == nil || *b.AulaID != c.AulaID) {
		return false
	}
	if c.Modalidad != "" && b.Modalidad != c.Modalidad {
		return false
	}
	if c.InicioDesdeMin != nil && b.InicioMin < *c.InicioDesdeMin {
		return false
	}
	return c.InicioHastaMin == nil || b.InicioMin <= *c.InicioHastaMin
}

// admiteHoras dice si unos minutos de clase por semana pasan el mínimo y el
// máximo pedidos.
func (c CriteriosDeBusqueda) admiteHoras(minutos int) bool {
	if c.HorasDesdeMin != nil && minutos < *c.HorasDesdeMin {
		return false
	}
	return c.HorasHastaMin == nil || minutos <= *c.HorasHastaMin
}

// minutosDeClase son los minutos de clase por semana del grupo, descansos aparte.
func minutosDeClase(grupo domain.GrupoDetalle) int {
	return HorasSemanales(grupo.Bloques).ClaseMin
}

// GruposQueCumplen deja, del ciclo más reciente al más antiguo y por sede,
// materia y nombre, los grupos que pasan los criterios: los propios del grupo
// (sede, materia y profesor) y tener al menos una clase que pase los de clase.
// El ciclo lo aplica la consulta que trajo los grupos, y las horas por semana
// se aplican a cada resultado (ver ResultadosDe), no al grupo.
func GruposQueCumplen(grupos []domain.GrupoDetalle, criterios CriteriosDeBusqueda) []domain.GrupoDetalle {
	cumplen := slices.DeleteFunc(slices.Clone(grupos), func(grupo domain.GrupoDetalle) bool {
		if criterios.SedeID != "" && grupo.Sede.ID != criterios.SedeID {
			return true
		}
		if criterios.MateriaID != "" && grupo.Materia.ID != criterios.MateriaID {
			return true
		}
		if criterios.ProfesorID != "" && idDeProfesor(grupo) != criterios.ProfesorID {
			return true
		}
		return !slices.ContainsFunc(grupo.Bloques, criterios.admiteClase)
	})
	// Del ciclo que empieza más recientemente al más antiguo (las fechas son
	// texto ISO, así que su orden es el cronológico) y, dentro de cada ciclo,
	// por sede, materia y nombre.
	comparar := domain.ComparadorDeTexto()
	slices.SortStableFunc(cumplen, func(a, b domain.GrupoDetalle) int {
		return cmp.Or(
			cmp.Compare(b.Ciclo.FechaInicio, a.Ciclo.FechaInicio),
			comparar(a.Sede.Nombre, b.Sede.Nombre),
			comparar(a.Materia.Nombre, b.Materia.Nombre),
			comparar(a.Grupo.Nombre, b.Grupo.Nombre),
		)
	})
	return cumplen
}

// agrupar reúne los grupos por la clave que les da claveDe, en el orden en que
// aparece cada clave por primera vez.
func agrupar(grupos []domain.GrupoDetalle, claveDe func(domain.GrupoDetalle) string) [][]domain.GrupoDetalle {
	var gruposPorClave [][]domain.GrupoDetalle
	indiceDe := map[string]int{}
	for _, grupo := range grupos {
		clave := claveDe(grupo)
		i, vista := indiceDe[clave]
		if !vista {
			i = len(gruposPorClave)
			indiceDe[clave] = i
			gruposPorClave = append(gruposPorClave, nil)
		}
		gruposPorClave[i] = append(gruposPorClave[i], grupo)
	}
	return gruposPorClave
}

// idDeProfesor da el identificador del profesor del grupo, o vacío si no tiene.
func idDeProfesor(grupo domain.GrupoDetalle) string {
	if grupo.Profesor == nil {
		return ""
	}
	return grupo.Profesor.ID
}

// cargasDe reúne, por ciclo, los minutos de clase de estos grupos.
func cargasDe(grupos []domain.GrupoDetalle) []CargaAsignada {
	porCiclo := map[string]*CargaAsignada{}
	for _, grupo := range grupos {
		if carga := porCiclo[grupo.Ciclo.ID]; carga == nil {
			porCiclo[grupo.Ciclo.ID] = &CargaAsignada{Ciclo: grupo.Ciclo, Minutos: minutosDeClase(grupo)}
		} else {
			carga.Minutos += minutosDeClase(grupo)
		}
	}
	return valores(porCiclo)
}

// semanaMasCargada da los minutos de la semana con más clases: los de cada
// ciclo cuentan con los de los ciclos que se le solapan, porque entonces
// coinciden en la misma semana. Dos ciclos que no se tocan no se suman.
func semanaMasCargada(cargas []CargaAsignada) int {
	maximo := 0
	for _, carga := range cargas {
		minutos := 0
		for _, otra := range cargas {
			if CiclosSeSolapan(carga.Ciclo, otra.Ciclo) {
				minutos += otra.Minutos
			}
		}
		maximo = max(maximo, minutos)
	}
	return maximo
}

// ProfesorEncontrado es un profesor de los resultados: cuántos grupos que
// pasaron los filtros tiene, sus horas de clase de la semana con más clases y
// en qué sedes.
type ProfesorEncontrado struct {
	Profesor domain.Profesor `json:"profesor"`
	Grupos   int             `json:"grupos"`
	Minutos  int             `json:"minutos"`
	Sedes    []string        `json:"sedes"`
}

// SedeEncontrada es una sede de los resultados, con los grupos que pasaron los
// filtros y las horas de su semana con más clases.
type SedeEncontrada struct {
	Sede    domain.Sede `json:"sede"`
	Grupos  int         `json:"grupos"`
	Minutos int         `json:"minutos"`
}

// MateriaEncontrada es una materia de los resultados, como las sedes.
type MateriaEncontrada struct {
	Materia domain.Materia `json:"materia"`
	Grupos  int            `json:"grupos"`
	Minutos int            `json:"minutos"`
}

// AulaEncontrada es un aula de los resultados: en qué sede está, cuántos
// grupos que pasaron los filtros la usan y cuánto se ocupa en su semana con
// más clases (descanso incluido: también ocupa el aula).
type AulaEncontrada struct {
	Aula       domain.Aula `json:"aula"`
	SedeNombre string      `json:"sedeNombre"`
	Grupos     int         `json:"grupos"`
	Minutos    int         `json:"minutos"`
}

// GrupoEncontrado es un grupo de los resultados: el resumen con el que se
// lista, lo que hace falta para enlazarlo y las aulas que usa.
type GrupoEncontrado struct {
	Resumen    ResumenDeGrupo `json:"resumen"`
	SedeID     string         `json:"sedeId"`
	MateriaID  string         `json:"materiaId"`
	ProfesorID string         `json:"profesorId"`
	// CicloFechaInicio y CicloFechaFin son las fechas del ciclo, AAAA-MM-DD.
	CicloFechaInicio domain.Date `json:"cicloFechaInicio"`
	CicloFechaFin    domain.Date `json:"cicloFechaFin"`
	// Aulas son los nombres de las aulas que usa.
	Aulas []string `json:"aulas"`
}

// ResultadoDeBusqueda trae la lista de lo que se buscó. Las demás van vacías.
type ResultadoDeBusqueda struct {
	Profesores []ProfesorEncontrado `json:"profesores"`
	Sedes      []SedeEncontrada     `json:"sedes"`
	Materias   []MateriaEncontrada  `json:"materias"`
	Grupos     []GrupoEncontrado    `json:"grupos"`
	Aulas      []AulaEncontrada     `json:"aulas"`
}

// ResultadosDe resume, como lo pedido, los grupos que pasaron los criterios.
// El filtro de horas por semana se aplica aquí, a cada resultado.
func ResultadosDe(tipo TipoDeResultado, grupos []domain.GrupoDetalle, criterios CriteriosDeBusqueda, hoy domain.Date) ResultadoDeBusqueda {
	resultado := ResultadoDeBusqueda{
		Profesores: []ProfesorEncontrado{},
		Sedes:      []SedeEncontrada{},
		Materias:   []MateriaEncontrada{},
		Grupos:     []GrupoEncontrado{},
		Aulas:      []AulaEncontrada{},
	}
	switch tipo {
	case BuscarProfesores:
		resultado.Profesores = profesoresDe(grupos, criterios)
	case BuscarSedes:
		resultado.Sedes = sedesDe(grupos)
	case BuscarMaterias:
		resultado.Materias = materiasDe(grupos)
	case BuscarGrupos:
		resultado.Grupos = gruposDe(grupos, criterios, hoy)
	case BuscarAulas:
		resultado.Aulas = aulasDe(grupos, criterios)
	}
	return resultado
}

// profesoresDe resume los grupos por profesor, en el orden en que se listan
// los profesores. Un grupo sin profesor no dice nada de ninguno.
func profesoresDe(grupos []domain.GrupoDetalle, criterios CriteriosDeBusqueda) []ProfesorEncontrado {
	conProfesor := slices.DeleteFunc(slices.Clone(grupos), func(g domain.GrupoDetalle) bool { return idDeProfesor(g) == "" })
	var encontrados []ProfesorEncontrado
	for _, suyos := range agrupar(conProfesor, idDeProfesor) {
		minutos := semanaMasCargada(cargasDe(suyos))
		if !criterios.admiteHoras(minutos) {
			continue
		}
		sedes := []string{}
		for _, grupo := range suyos {
			if !slices.Contains(sedes, grupo.Sede.Nombre) {
				sedes = append(sedes, grupo.Sede.Nombre)
			}
		}
		encontrados = append(encontrados, ProfesorEncontrado{
			Profesor: *suyos[0].Profesor,
			Grupos:   len(suyos),
			Minutos:  minutos,
			Sedes:    domain.Ordenar(sedes, func(s string) string { return s }),
		})
	}
	// Como en un padrón: por apellidos y, si coinciden, por nombres.
	return domain.Ordenar(encontrados, func(p ProfesorEncontrado) string { return p.Profesor.ClaveDeOrden() })
}

// sedesDe resume los grupos por sede, por nombre.
func sedesDe(grupos []domain.GrupoDetalle) []SedeEncontrada {
	var encontradas []SedeEncontrada
	for _, suyos := range agrupar(grupos, func(g domain.GrupoDetalle) string { return g.Sede.ID }) {
		encontradas = append(encontradas, SedeEncontrada{
			Sede:    suyos[0].Sede,
			Grupos:  len(suyos),
			Minutos: semanaMasCargada(cargasDe(suyos)),
		})
	}
	return domain.Ordenar(encontradas, func(s SedeEncontrada) string { return s.Sede.Nombre })
}

// materiasDe resume los grupos por materia, por nombre.
func materiasDe(grupos []domain.GrupoDetalle) []MateriaEncontrada {
	var encontradas []MateriaEncontrada
	for _, suyos := range agrupar(grupos, func(g domain.GrupoDetalle) string { return g.Materia.ID }) {
		encontradas = append(encontradas, MateriaEncontrada{
			Materia: suyos[0].Materia,
			Grupos:  len(suyos),
			Minutos: semanaMasCargada(cargasDe(suyos)),
		})
	}
	return domain.Ordenar(encontradas, func(m MateriaEncontrada) string { return m.Materia.Nombre })
}

// gruposDe lista los grupos que pasan el filtro de horas, en el orden en que
// ya vienen.
func gruposDe(grupos []domain.GrupoDetalle, criterios CriteriosDeBusqueda, hoy domain.Date) []GrupoEncontrado {
	encontrados := []GrupoEncontrado{}
	for _, grupo := range grupos {
		if !criterios.admiteHoras(minutosDeClase(grupo)) {
			continue
		}
		aulas := []string{}
		for _, aula := range grupo.Aulas {
			aulas = append(aulas, aula.Nombre)
		}
		encontrados = append(encontrados, GrupoEncontrado{
			Resumen:          ResumirGrupo(grupo, hoy),
			SedeID:           grupo.Sede.ID,
			MateriaID:        grupo.Materia.ID,
			ProfesorID:       idDeProfesor(grupo),
			CicloFechaInicio: grupo.Ciclo.FechaInicio,
			CicloFechaFin:    grupo.Ciclo.FechaFin,
			Aulas:            aulas,
		})
	}
	return encontrados
}

// aulasDe resume, por aula, las clases que pasan los criterios: cuántos
// grupos la usan y cuánto se ocupa en su semana con más clases. A distancia
// no ocupa ninguna. Van por sede y por nombre.
func aulasDe(grupos []domain.GrupoDetalle, criterios CriteriosDeBusqueda) []AulaEncontrada {
	// El uso de cada aula, grupo por grupo: el ciclo y lo que ocupa.
	uso := map[string][]CargaAsignada{}
	aulas := map[string]domain.Aula{}
	sedes := map[string]string{}
	for _, grupo := range grupos {
		// Lo que este grupo ocupa en cada aula con las clases que pasan.
		ocupado := map[string]int{}
		for _, bloque := range grupo.Bloques {
			if bloque.Aula != nil && criterios.admiteClase(bloque) {
				ocupado[bloque.Aula.ID] += Fin(bloque) - bloque.InicioMin
				aulas[bloque.Aula.ID] = *bloque.Aula
				sedes[bloque.Aula.ID] = grupo.Sede.Nombre
			}
		}
		for id, minutos := range ocupado {
			uso[id] = append(uso[id], CargaAsignada{Ciclo: grupo.Ciclo, Minutos: minutos})
		}
	}
	encontradas := []AulaEncontrada{}
	for id, cargas := range uso {
		encontradas = append(encontradas, AulaEncontrada{
			Aula:       aulas[id],
			SedeNombre: sedes[id],
			Grupos:     len(cargas),
			Minutos:    semanaMasCargada(cargas),
		})
	}
	comparar := domain.ComparadorDeTexto()
	slices.SortStableFunc(encontradas, func(a, b AulaEncontrada) int {
		return cmp.Or(comparar(a.SedeNombre, b.SedeNombre), comparar(a.Aula.Nombre, b.Aula.Nombre))
	})
	return encontradas
}
