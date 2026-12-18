package main

import (
	"context"

	"github.com/JS-Taiyou/classer/internal/domain"
	"github.com/JS-Taiyou/classer/internal/store"
)

// SedesService expone las operaciones sobre sedes a la interfaz. Es una capa
// fina: valida la entrada, delega en el almacén y traduce los errores.
type SedesService struct {
	conexion *conexion
}

// SedeEntrada son los campos editables de una sede.
type SedeEntrada struct {
	Nombre    string `json:"nombre"`
	Direccion string `json:"direccion"`
}

// aSede convierte la entrada en el modelo, ya normalizado.
func (e SedeEntrada) aSede() domain.Sede {
	sede := domain.Sede{
		Nombre:    e.Nombre,
		Direccion: e.Direccion,
	}
	sede.Normalizar()
	return sede
}

// Listar devuelve las sedes cuyo nombre contiene el texto de búsqueda.
func (s *SedesService) Listar(ctx context.Context, texto string) ([]domain.Sede, error) {
	st, err := s.conexion.tiendaOError()
	if err != nil {
		return nil, err
	}
	ctx, cancel := contextoDeLlamada(ctx)
	defer cancel()
	sedes, err := st.ListarSedes(ctx, store.FiltroSede{Texto: texto})
	return sedes, errorAPI(err)
}

// Obtener devuelve una sede por su identificador.
func (s *SedesService) Obtener(ctx context.Context, id string) (domain.Sede, error) {
	st, err := s.conexion.tiendaOError()
	if err != nil {
		return domain.Sede{}, err
	}
	ctx, cancel := contextoDeLlamada(ctx)
	defer cancel()
	sede, err := st.ObtenerSede(ctx, id)
	return sede, errorAPI(err)
}

// Crear guarda una sede nueva.
func (s *SedesService) Crear(ctx context.Context, entrada SedeEntrada) (domain.Sede, error) {
	st, err := s.conexion.tiendaOError()
	if err != nil {
		return domain.Sede{}, err
	}
	sede := entrada.aSede()
	if errs := sede.Validar(); !errs.Valida() {
		return domain.Sede{}, errorAPI(errs)
	}
	ctx, cancel := contextoDeLlamada(ctx)
	defer cancel()
	if err := st.CrearSede(ctx, &sede); err != nil {
		return domain.Sede{}, errorAPI(err)
	}
	return sede, nil
}

// Actualizar guarda los campos editables de una sede existente.
func (s *SedesService) Actualizar(ctx context.Context, id string, entrada SedeEntrada) (domain.Sede, error) {
	st, err := s.conexion.tiendaOError()
	if err != nil {
		return domain.Sede{}, err
	}
	sede := entrada.aSede()
	if errs := sede.Validar(); !errs.Valida() {
		return domain.Sede{}, errorAPI(errs)
	}
	sede.ID = id
	ctx, cancel := contextoDeLlamada(ctx)
	defer cancel()
	if err := st.ActualizarSede(ctx, &sede); err != nil {
		return domain.Sede{}, errorAPI(err)
	}
	guardada, err := st.ObtenerSede(ctx, id)
	return guardada, errorAPI(err)
}

// Eliminar borra una sede que ya no se usa.
func (s *SedesService) Eliminar(ctx context.Context, id string) error {
	st, err := s.conexion.tiendaOError()
	if err != nil {
		return err
	}
	ctx, cancel := contextoDeLlamada(ctx)
	defer cancel()
	return errorAPI(st.EliminarSede(ctx, id))
}

// Dependencias cuenta qué otras filas dependen de la sede. Solo incluye las
// que tienen elementos; un mapa vacío significa que se puede borrar.
func (s *SedesService) Dependencias(ctx context.Context, id string) (map[string]int, error) {
	st, err := s.conexion.tiendaOError()
	if err != nil {
		return nil, err
	}
	ctx, cancel := contextoDeLlamada(ctx)
	defer cancel()
	uso, err := st.DependenciasSede(ctx, id)
	return uso, errorAPI(err)
}
