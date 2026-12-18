package main

import (
	"context"

	"github.com/JS-Taiyou/classer/internal/domain"
	"github.com/JS-Taiyou/classer/internal/store"
)

// AulasService expone las operaciones sobre aulas a la interfaz.
type AulasService struct {
	conexion *conexion
}

// AulaEntrada son los campos editables de un aula.
type AulaEntrada struct {
	SedeID    string `json:"sedeId"`
	Nombre    string `json:"nombre"`
	Capacidad *int   `json:"capacidad"`
	Notas     string `json:"notas"`
}

// aAula convierte la entrada en el modelo, ya normalizado.
func (e AulaEntrada) aAula() domain.Aula {
	aula := domain.Aula{
		SedeID:    e.SedeID,
		Nombre:    e.Nombre,
		Capacidad: e.Capacidad,
		Notas:     e.Notas,
	}
	aula.Normalizar()
	return aula
}

// Listar devuelve las aulas de una sede cuyo nombre contiene el texto.
func (s *AulasService) Listar(ctx context.Context, sedeID string, texto string) ([]domain.Aula, error) {
	st, err := s.conexion.tiendaOError()
	if err != nil {
		return nil, err
	}
	ctx, cancel := contextoDeLlamada(ctx)
	defer cancel()
	aulas, err := st.ListarAulas(ctx, store.FiltroAula{SedeID: sedeID, Texto: texto})
	return aulas, errorAPI(err)
}

// Obtener devuelve un aula por su identificador.
func (s *AulasService) Obtener(ctx context.Context, id string) (domain.Aula, error) {
	st, err := s.conexion.tiendaOError()
	if err != nil {
		return domain.Aula{}, err
	}
	ctx, cancel := contextoDeLlamada(ctx)
	defer cancel()
	aula, err := st.ObtenerAula(ctx, id)
	return aula, errorAPI(err)
}

// Crear guarda un aula nueva.
func (s *AulasService) Crear(ctx context.Context, entrada AulaEntrada) (domain.Aula, error) {
	st, err := s.conexion.tiendaOError()
	if err != nil {
		return domain.Aula{}, err
	}
	aula := entrada.aAula()
	if errs := aula.Validar(); !errs.Valida() {
		return domain.Aula{}, errorAPI(errs)
	}
	ctx, cancel := contextoDeLlamada(ctx)
	defer cancel()
	if err := st.CrearAula(ctx, &aula); err != nil {
		return domain.Aula{}, errorAPI(err)
	}
	return aula, nil
}

// Actualizar guarda los campos editables de un aula existente.
func (s *AulasService) Actualizar(ctx context.Context, id string, entrada AulaEntrada) (domain.Aula, error) {
	st, err := s.conexion.tiendaOError()
	if err != nil {
		return domain.Aula{}, err
	}
	aula := entrada.aAula()
	if errs := aula.Validar(); !errs.Valida() {
		return domain.Aula{}, errorAPI(errs)
	}
	aula.ID = id
	ctx, cancel := contextoDeLlamada(ctx)
	defer cancel()
	if err := st.ActualizarAula(ctx, &aula); err != nil {
		return domain.Aula{}, errorAPI(err)
	}
	guardada, err := st.ObtenerAula(ctx, id)
	return guardada, errorAPI(err)
}

// Eliminar borra un aula que ningún bloque de horario use.
func (s *AulasService) Eliminar(ctx context.Context, id string) error {
	st, err := s.conexion.tiendaOError()
	if err != nil {
		return err
	}
	ctx, cancel := contextoDeLlamada(ctx)
	defer cancel()
	return errorAPI(st.EliminarAula(ctx, id))
}
