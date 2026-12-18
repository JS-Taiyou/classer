package main

import (
	"cmp"
	"context"
	"slices"

	"github.com/JS-Taiyou/classer/internal/domain"
	"github.com/JS-Taiyou/classer/internal/scheduling"
	"github.com/JS-Taiyou/classer/internal/store"
)

// ProfesoresService expone las operaciones sobre profesores a la interfaz.
type ProfesoresService struct {
	conexion *conexion
}

// ProfesorEntrada son los campos editables de un profesor. Todos son
// obligatorios salvo los teléfonos.
type ProfesorEntrada struct {
	Nombres   string   `json:"nombres"`
	Apellidos string   `json:"apellidos"`
	RFC       string   `json:"rfc"`
	Email     string   `json:"email"`
	Telefonos []string `json:"telefonos"`
}

// aProfesor convierte la entrada en el modelo, ya normalizado.
func (e ProfesorEntrada) aProfesor() domain.Profesor {
	p := domain.Profesor{
		Nombres:   e.Nombres,
		Apellidos: e.Apellidos,
		RFC:       e.RFC,
		Email:     e.Email,
		Telefonos: e.Telefonos,
	}
	p.Normalizar()
	return p
}

// ProfesorEnLista es un profesor con lo que muestra su tarjeta.
type ProfesorEnLista struct {
	Profesor domain.Profesor `json:"profesor"`
	// HorasMin son sus minutos de clase por semana en los ciclos activos hoy.
	HorasMin int `json:"horasMin"`
	// DeUltimoCiclo es true si hoy no hay ciclo activo con grupos suyos y las
	// horas son las del último ciclo terminado.
	DeUltimoCiclo bool     `json:"deUltimoCiclo"`
	Sedes         []string `json:"sedes"`
}

// FichaDeProfesor es el detalle de un profesor: sus datos, su carga semanal,
// sus grupos de los ciclos que no han terminado y las colisiones sin resolver
// que tenga (clases suyas que se pisan).
type FichaDeProfesor struct {
	Profesor   domain.Profesor             `json:"profesor"`
	Carga      scheduling.CargaSemanal     `json:"carga"`
	Grupos     []scheduling.ResumenDeGrupo `json:"grupos"`
	Colisiones []scheduling.Colision       `json:"colisiones"`
}

// Listar devuelve los profesores que coinciden con el texto de búsqueda, cada
// uno con sus horas por semana y sus sedes.
func (s *ProfesoresService) Listar(ctx context.Context, texto string) ([]ProfesorEnLista, error) {
	st, err := s.conexion.tiendaOError()
	if err != nil {
		return nil, err
	}
	ctx, cancel := contextoDeLlamada(ctx)
	defer cancel()
	profesores, err := st.ListarProfesores(ctx, store.FiltroProfesor{Texto: texto})
	if err != nil {
		return nil, errorAPI(err)
	}
	ids := make([]string, 0, len(profesores))
	for _, profesor := range profesores {
		ids = append(ids, profesor.ID)
	}
	grupos, err := st.GruposDeProfesores(ctx, ids)
	if err != nil {
		return nil, errorAPI(err)
	}

	// Una sola consulta trajo todos los grupos; aquí se reparten por profesor.
	porProfesor := make(map[string][]domain.GrupoDetalle, len(profesores))
	for _, grupo := range grupos {
		if grupo.Profesor != nil {
			porProfesor[grupo.Profesor.ID] = append(porProfesor[grupo.Profesor.ID], grupo)
		}
	}
	hoy := domain.Hoy()
	lista := make([]ProfesorEnLista, 0, len(profesores))
	for _, profesor := range profesores {
		carga := scheduling.CargaDelProfesor(porProfesor[profesor.ID], hoy)
		lista = append(lista, ProfesorEnLista{
			Profesor:      profesor,
			HorasMin:      carga.Minutos,
			DeUltimoCiclo: carga.DeUltimoCiclo,
			Sedes:         carga.Sedes,
		})
	}
	return lista, nil
}

// Ficha devuelve un profesor con su carga semanal y sus grupos.
func (s *ProfesoresService) Ficha(ctx context.Context, id string) (FichaDeProfesor, error) {
	st, err := s.conexion.tiendaOError()
	if err != nil {
		return FichaDeProfesor{}, err
	}
	ctx, cancel := contextoDeLlamada(ctx)
	defer cancel()
	profesor, err := st.ObtenerProfesor(ctx, id)
	if err != nil {
		return FichaDeProfesor{}, errorAPI(err)
	}
	grupos, err := st.GruposDeProfesores(ctx, []string{id})
	if err != nil {
		return FichaDeProfesor{}, errorAPI(err)
	}

	hoy := domain.Hoy()
	ficha := FichaDeProfesor{
		Profesor: profesor,
		Carga:    scheduling.CargaDelProfesor(grupos, hoy),
		Grupos:   make([]scheduling.ResumenDeGrupo, 0, len(grupos)),
	}
	// Los choques entre sus clases ya guardadas, de cualquier ciclo: son los
	// mismos que cuenta el aviso de colisiones sin resolver.
	ficha.Colisiones = scheduling.ColisionesExistentes(grupos, nil)
	for _, grupo := range grupos {
		// Los grupos de ciclos terminados son historial: no se listan.
		if scheduling.EstadoCiclo(grupo.Ciclo, hoy) == domain.CicloFinalizado {
			continue
		}
		ficha.Grupos = append(ficha.Grupos, scheduling.ResumirGrupo(grupo, hoy))
	}
	// Por ciclo (los más antiguos primero) y, dentro de cada uno, por materia
	// y por grupo.
	inicioDe := make(map[string]domain.Date, len(grupos))
	for _, grupo := range grupos {
		inicioDe[grupo.Ciclo.ID] = grupo.Ciclo.FechaInicio
	}
	comparar := domain.ComparadorDeTexto()
	slices.SortStableFunc(ficha.Grupos, func(a, b scheduling.ResumenDeGrupo) int {
		return cmp.Or(
			cmp.Compare(inicioDe[a.CicloID], inicioDe[b.CicloID]),
			comparar(a.Materia, b.Materia),
			comparar(a.Nombre, b.Nombre),
		)
	})
	return ficha, nil
}

// Crear guarda un profesor nuevo.
func (s *ProfesoresService) Crear(ctx context.Context, entrada ProfesorEntrada) (domain.Profesor, error) {
	st, err := s.conexion.tiendaOError()
	if err != nil {
		return domain.Profesor{}, err
	}
	profesor := entrada.aProfesor()
	if errs := profesor.Validar(); !errs.Valida() {
		return domain.Profesor{}, errorAPI(errs)
	}
	ctx, cancel := contextoDeLlamada(ctx)
	defer cancel()
	if err := st.CrearProfesor(ctx, &profesor); err != nil {
		return domain.Profesor{}, errorAPI(err)
	}
	return profesor, nil
}

// Actualizar guarda los campos editables de un profesor existente.
func (s *ProfesoresService) Actualizar(ctx context.Context, id string, entrada ProfesorEntrada) (domain.Profesor, error) {
	st, err := s.conexion.tiendaOError()
	if err != nil {
		return domain.Profesor{}, err
	}
	profesor := entrada.aProfesor()
	if errs := profesor.Validar(); !errs.Valida() {
		return domain.Profesor{}, errorAPI(errs)
	}
	profesor.ID = id
	ctx, cancel := contextoDeLlamada(ctx)
	defer cancel()
	if err := st.ActualizarProfesor(ctx, &profesor); err != nil {
		return domain.Profesor{}, errorAPI(err)
	}
	guardado, err := st.ObtenerProfesor(ctx, id)
	return guardado, errorAPI(err)
}

// Eliminar borra un profesor que ya no tiene grupos.
func (s *ProfesoresService) Eliminar(ctx context.Context, id string) error {
	st, err := s.conexion.tiendaOError()
	if err != nil {
		return err
	}
	ctx, cancel := contextoDeLlamada(ctx)
	defer cancel()
	return errorAPI(st.EliminarProfesor(ctx, id))
}

// Dependencias cuenta qué otras filas dependen del profesor. Solo incluye las
// que tienen elementos; un mapa vacío significa que se puede borrar.
func (s *ProfesoresService) Dependencias(ctx context.Context, id string) (map[string]int, error) {
	st, err := s.conexion.tiendaOError()
	if err != nil {
		return nil, err
	}
	ctx, cancel := contextoDeLlamada(ctx)
	defer cancel()
	uso, err := st.DependenciasProfesor(ctx, id)
	return uso, errorAPI(err)
}
