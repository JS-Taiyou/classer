package main

import (
	"context"

	"github.com/JS-Taiyou/classer/internal/domain"
	"github.com/JS-Taiyou/classer/internal/scheduling"
	"github.com/JS-Taiyou/classer/internal/store"
)

// BusquedaService expone la búsqueda avanzada: unos criterios que se
// combinan, y como resultado la entidad que se pida.
type BusquedaService struct {
	conexion *conexion
}

// Buscar devuelve lo que cumple los criterios (ver
// scheduling.CriteriosDeBusqueda). Solo la lista de lo pedido trae resultados;
// las demás van vacías.
func (s *BusquedaService) Buscar(ctx context.Context, tipo scheduling.TipoDeResultado, criterios scheduling.CriteriosDeBusqueda) (scheduling.ResultadoDeBusqueda, error) {
	if !tipo.Valida() {
		return scheduling.ResultadoDeBusqueda{}, &ErrorAPI{
			Tipo:    tipoValidacion,
			Mensaje: "No sé qué buscar: «" + string(tipo) + "» no es un tipo de resultado.",
		}
	}
	if errs := criterios.Validar(); !errs.Valida() {
		return scheduling.ResultadoDeBusqueda{}, errorAPI(errs)
	}
	st, err := s.conexion.tiendaOError()
	if err != nil {
		return scheduling.ResultadoDeBusqueda{}, err
	}
	ctx, cancel := contextoDeLlamada(ctx)
	defer cancel()
	// Lo que es propio del grupo lo filtra la consulta; lo que es de sus
	// clases y las horas de cada resultado, scheduling.
	grupos, err := st.ListarGrupos(ctx, store.FiltroGrupo{
		SedeID:     criterios.SedeID,
		MateriaID:  criterios.MateriaID,
		ProfesorID: criterios.ProfesorID,
		CicloID:    criterios.CicloID,
		Vigentes:   criterios.Vigentes,
	})
	if err != nil {
		return scheduling.ResultadoDeBusqueda{}, errorAPI(err)
	}
	cumplen := scheduling.GruposQueCumplen(grupos, criterios)
	return scheduling.ResultadosDe(tipo, cumplen, criterios, domain.Hoy()), nil
}
