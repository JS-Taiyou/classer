package main

import (
	"context"
	"slices"

	"github.com/JS-Taiyou/classer/internal/domain"
	"github.com/JS-Taiyou/classer/internal/scheduling"
	"github.com/JS-Taiyou/classer/internal/store"
)

// CalendariosService expone el calendario semanal: las clases de un ciclo,
// acotadas por lo que se quiera ver.
type CalendariosService struct {
	conexion *conexion
}

// FiltroCalendario limita lo que muestra el calendario. Los campos vacíos no filtran.
type FiltroCalendario struct {
	// CicloID es el ciclo que se muestra. Si se deja vacío, se elige uno (ver
	// cicloDelCalendario).
	CicloID    string `json:"cicloId"`
	SedeID     string `json:"sedeId"`
	MateriaID  string `json:"materiaId"`
	ProfesorID string `json:"profesorId"`
	// GruposIDs deja solo esos grupos. Es como llega al calendario el resultado
	// de una búsqueda.
	GruposIDs []string `json:"gruposIds"`
}

// CalendarioSemanal es lo que se dibuja: el ciclo, su estado y la semana. Sin
// ciclos dados de alta, el ciclo viene vacío.
type CalendarioSemanal struct {
	Ciclo  domain.Ciclo       `json:"ciclo"`
	Estado domain.EstadoCiclo `json:"estado"`
	Semana scheduling.Semana  `json:"semana"`
}

// Ver devuelve el calendario de un ciclo. Las clases que están en una
// colisión sin resolver del profesor vienen marcadas, y con ellas la clase
// con que se pisan aunque sea de otro ciclo (ver scheduling.SemanaDe).
func (s *CalendariosService) Ver(ctx context.Context, filtro FiltroCalendario) (CalendarioSemanal, error) {
	st, err := s.conexion.tiendaOError()
	if err != nil {
		return CalendarioSemanal{}, err
	}
	ctx, cancel := contextoDeLlamada(ctx)
	defer cancel()

	ciclos, err := st.ListarCiclos(ctx)
	if err != nil {
		return CalendarioSemanal{}, errorAPI(err)
	}
	if len(ciclos) == 0 {
		// Sin ciclos no hay nada que dibujar; la interfaz invita a dar de alta el primero.
		return CalendarioSemanal{Semana: scheduling.SemanaDe(nil, nil, nil)}, nil
	}

	filtroGrupos := store.FiltroGrupo{
		SedeID:     filtro.SedeID,
		MateriaID:  filtro.MateriaID,
		ProfesorID: filtro.ProfesorID,
		CicloID:    filtro.CicloID,
		IDs:        filtro.GruposIDs,
	}
	var ciclo domain.Ciclo
	if filtro.CicloID != "" {
		i := slices.IndexFunc(ciclos, func(c domain.Ciclo) bool { return c.ID == filtro.CicloID })
		if i < 0 {
			return CalendarioSemanal{}, &ErrorAPI{Tipo: tipoNoEncontrado, Mensaje: "Este ciclo ya no existe. Puede que otro usuario lo haya borrado."}
		}
		ciclo = ciclos[i]
	} else if len(filtro.GruposIDs) == 0 {
		// Sin ciclo fijado se muestra el que se toma por defecto. Si se indicaron
		// grupos, se elige entre los ciclos donde hay alguno, y para eso hace
		// falta verlos primero.
		ciclo = cicloDelCalendario(ciclos, nil)
		filtroGrupos.CicloID = ciclo.ID
	}
	grupos, err := st.ListarGrupos(ctx, filtroGrupos)
	if err != nil {
		return CalendarioSemanal{}, errorAPI(err)
	}
	if filtro.CicloID == "" && len(filtro.GruposIDs) > 0 {
		ciclo = cicloDelCalendario(ciclos, ciclosConAlgunoDe(grupos))
		grupos = slices.DeleteFunc(grupos, func(g domain.GrupoDetalle) bool { return g.Grupo.CicloID != ciclo.ID })
	}

	// Las colisiones se buscan entre todos los grupos de los profesores que
	// salen, no solo entre los que pasa el filtro: un choque no desaparece
	// por acotar el calendario.
	colisiones, demas, err := colisionesDe(ctx, st, grupos)
	if err != nil {
		return CalendarioSemanal{}, errorAPI(err)
	}
	hoy := domain.Hoy()
	return CalendarioSemanal{
		Ciclo:  ciclo,
		Estado: scheduling.EstadoCiclo(ciclo, hoy),
		Semana: scheduling.SemanaDe(grupos, colisiones, demas),
	}, nil
}

// cicloDelCalendario elige el ciclo que se muestra cuando el filtro no fija
// uno: el que se toma por defecto (ver scheduling.CicloPorDefecto). Si se
// indican ciclos, solo se elige entre esos; y si no queda ninguno activo ni
// programado, el último que empezó, que es el primero de la lista.
func cicloDelCalendario(ciclos []domain.Ciclo, entre map[string]bool) domain.Ciclo {
	candidatos := make([]domain.Ciclo, 0, len(ciclos))
	for _, ciclo := range ciclos {
		if entre == nil || entre[ciclo.ID] {
			candidatos = append(candidatos, ciclo)
		}
	}
	if len(candidatos) == 0 {
		// Los grupos indicados ya no existen o no pasan el filtro: se sigue
		// con todos los ciclos.
		candidatos = ciclos
	}
	indice, _ := scheduling.CicloPorDefecto(candidatos, domain.Hoy())
	if indice < 0 {
		indice = 0
	}
	return candidatos[indice]
}

// ciclosConAlgunoDe reúne los ciclos donde hay al menos uno de esos grupos.
func ciclosConAlgunoDe(grupos []domain.GrupoDetalle) map[string]bool {
	ciclos := make(map[string]bool, len(grupos))
	for _, grupo := range grupos {
		ciclos[grupo.Grupo.CicloID] = true
	}
	return ciclos
}

// colisionesDe busca las colisiones sin resolver de los profesores de esos
// grupos. Devuelve las colisiones y todos los grupos de esos profesores: son
// los demás grupos con que una colisión puede cruzar de ciclo.
func colisionesDe(ctx context.Context, st *store.Store, grupos []domain.GrupoDetalle) ([]scheduling.Colision, []domain.GrupoDetalle, error) {
	ids := idsDeProfesores(grupos)
	if len(ids) == 0 {
		return nil, nil, nil
	}
	todos, err := st.GruposDeProfesores(ctx, ids)
	if err != nil {
		return nil, nil, err
	}
	return scheduling.ColisionesExistentes(todos, nil), todos, nil
}

// idsDeProfesores reúne, sin repetir, los profesores con grupo entre esos grupos.
func idsDeProfesores(grupos []domain.GrupoDetalle) []string {
	ids := []string{}
	vistos := map[string]bool{}
	for _, grupo := range grupos {
		if id := grupo.Grupo.ProfesorID; id != nil && *id != "" && !vistos[*id] {
			vistos[*id] = true
			ids = append(ids, *id)
		}
	}
	return ids
}
