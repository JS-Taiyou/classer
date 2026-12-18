package main

import (
	"cmp"
	"context"
	"slices"

	"github.com/JS-Taiyou/classer/internal/domain"
	"github.com/JS-Taiyou/classer/internal/scheduling"
	"github.com/JS-Taiyou/classer/internal/store"
)

// MateriasService expone las operaciones sobre materias a la interfaz.
type MateriasService struct {
	conexion *conexion
}

// MateriaEntrada son los campos editables de una materia.
type MateriaEntrada struct {
	Nombre      string  `json:"nombre"`
	Codigo      *string `json:"codigo"`
	Descripcion string  `json:"descripcion"`
	Color       string  `json:"color"`
}

// aMateria convierte la entrada en el modelo, ya normalizado.
func (e MateriaEntrada) aMateria() domain.Materia {
	m := domain.Materia{
		Nombre:      e.Nombre,
		Codigo:      e.Codigo,
		Descripcion: e.Descripcion,
		Color:       e.Color,
	}
	m.Normalizar()
	return m
}

// MateriaEnLista es una materia con cuántos grupos tiene en ciclos que no han terminado.
type MateriaEnLista struct {
	Materia domain.Materia `json:"materia"`
	Grupos  int            `json:"grupos"`
}

// Listar devuelve las materias que coinciden con el texto de búsqueda.
func (s *MateriasService) Listar(ctx context.Context, texto string) ([]MateriaEnLista, error) {
	st, err := s.conexion.tiendaOError()
	if err != nil {
		return nil, err
	}
	ctx, cancel := contextoDeLlamada(ctx)
	defer cancel()
	materias, err := st.ListarMaterias(ctx, store.FiltroMateria{Texto: texto})
	if err != nil {
		return nil, errorAPI(err)
	}
	conteos, err := st.GruposPorMateriaEnCiclosVigentes(ctx, domain.Hoy())
	if err != nil {
		return nil, errorAPI(err)
	}
	lista := make([]MateriaEnLista, 0, len(materias))
	for _, materia := range materias {
		lista = append(lista, MateriaEnLista{Materia: materia, Grupos: conteos[materia.ID]})
	}
	return lista, nil
}

// Obtener devuelve una materia por su identificador.
func (s *MateriasService) Obtener(ctx context.Context, id string) (domain.Materia, error) {
	st, err := s.conexion.tiendaOError()
	if err != nil {
		return domain.Materia{}, err
	}
	ctx, cancel := contextoDeLlamada(ctx)
	defer cancel()
	materia, err := st.ObtenerMateria(ctx, id)
	return materia, errorAPI(err)
}

// Grupos devuelve los grupos de una materia en un ciclo, para listarlos por sede.
func (s *MateriasService) Grupos(ctx context.Context, id, cicloID string) ([]scheduling.ResumenDeGrupo, error) {
	st, err := s.conexion.tiendaOError()
	if err != nil {
		return nil, err
	}
	ctx, cancel := contextoDeLlamada(ctx)
	defer cancel()
	grupos, err := st.GruposDeMateriaEnCiclo(ctx, id, cicloID)
	if err != nil {
		return nil, errorAPI(err)
	}
	hoy := domain.Hoy()
	lista := make([]scheduling.ResumenDeGrupo, 0, len(grupos))
	for _, grupo := range grupos {
		lista = append(lista, scheduling.ResumirGrupo(grupo, hoy))
	}
	// Por sede y, dentro de ella, por nombre del grupo.
	comparar := domain.ComparadorDeTexto()
	slices.SortStableFunc(lista, func(a, b scheduling.ResumenDeGrupo) int {
		return cmp.Or(comparar(a.Sede, b.Sede), comparar(a.Nombre, b.Nombre))
	})
	return lista, nil
}

// Crear guarda una materia nueva.
func (s *MateriasService) Crear(ctx context.Context, entrada MateriaEntrada) (domain.Materia, error) {
	st, err := s.conexion.tiendaOError()
	if err != nil {
		return domain.Materia{}, err
	}
	materia := entrada.aMateria()
	if errs := materia.Validar(); !errs.Valida() {
		return domain.Materia{}, errorAPI(errs)
	}
	ctx, cancel := contextoDeLlamada(ctx)
	defer cancel()
	if err := st.CrearMateria(ctx, &materia); err != nil {
		return domain.Materia{}, errorAPI(err)
	}
	return materia, nil
}

// Actualizar guarda los campos editables de una materia existente.
func (s *MateriasService) Actualizar(ctx context.Context, id string, entrada MateriaEntrada) (domain.Materia, error) {
	st, err := s.conexion.tiendaOError()
	if err != nil {
		return domain.Materia{}, err
	}
	materia := entrada.aMateria()
	if errs := materia.Validar(); !errs.Valida() {
		return domain.Materia{}, errorAPI(errs)
	}
	materia.ID = id
	ctx, cancel := contextoDeLlamada(ctx)
	defer cancel()
	if err := st.ActualizarMateria(ctx, &materia); err != nil {
		return domain.Materia{}, errorAPI(err)
	}
	guardada, err := st.ObtenerMateria(ctx, id)
	return guardada, errorAPI(err)
}

// Eliminar borra una materia que ya no tiene grupos.
func (s *MateriasService) Eliminar(ctx context.Context, id string) error {
	st, err := s.conexion.tiendaOError()
	if err != nil {
		return err
	}
	ctx, cancel := contextoDeLlamada(ctx)
	defer cancel()
	return errorAPI(st.EliminarMateria(ctx, id))
}

// Dependencias cuenta qué otras filas dependen de la materia. Solo incluye las
// que tienen elementos; un mapa vacío significa que se puede borrar.
func (s *MateriasService) Dependencias(ctx context.Context, id string) (map[string]int, error) {
	st, err := s.conexion.tiendaOError()
	if err != nil {
		return nil, err
	}
	ctx, cancel := contextoDeLlamada(ctx)
	defer cancel()
	uso, err := st.DependenciasMateria(ctx, id)
	return uso, errorAPI(err)
}
