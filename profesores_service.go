package main

import (
	"cmp"
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/JS-Taiyou/classer/internal/domain"
	"github.com/JS-Taiyou/classer/internal/reports"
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
	// SedesDisponibles son las sedes en las que tiene disponibilidad capturada,
	// por identificador. Vacía si no la tiene: entonces puede en cualquiera.
	SedesDisponibles []string `json:"sedesDisponibles"`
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
	disponibles, err := st.SedesConDisponibilidad(ctx, ids)
	if err != nil {
		return nil, errorAPI(err)
	}
	hoy := domain.Hoy()
	lista := make([]ProfesorEnLista, 0, len(profesores))
	for _, profesor := range profesores {
		carga := scheduling.CargaDelProfesor(porProfesor[profesor.ID], hoy)
		sedesDisponibles := disponibles[profesor.ID]
		if sedesDisponibles == nil {
			sedesDisponibles = []string{}
		}
		lista = append(lista, ProfesorEnLista{
			Profesor:         profesor,
			HorasMin:         carga.Minutos,
			DeUltimoCiclo:    carga.DeUltimoCiclo,
			Sedes:            carga.Sedes,
			SedesDisponibles: sedesDisponibles,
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

// CicloConClases es un ciclo en el que el profesor tiene grupos: los que se le
// ofrecen al exportar su horario.
type CicloConClases struct {
	Ciclo  domain.Ciclo       `json:"ciclo"`
	Estado domain.EstadoCiclo `json:"estado"`
	// Grupos son los del profesor en ese ciclo.
	Grupos int `json:"grupos"`
}

// CiclosDelProfesor son los ciclos en los que el profesor tiene grupos, con su
// situación respecto a hoy, del más antiguo al más reciente.
func (s *ProfesoresService) CiclosDelProfesor(ctx context.Context, id string) ([]CicloConClases, error) {
	st, err := s.conexion.tiendaOError()
	if err != nil {
		return nil, err
	}
	ctx, cancel := contextoDeLlamada(ctx)
	defer cancel()
	if _, err := st.ObtenerProfesor(ctx, id); err != nil {
		return nil, errorAPI(err)
	}
	grupos, err := st.GruposDeProfesores(ctx, []string{id})
	if err != nil {
		return nil, errorAPI(err)
	}
	return ciclosConClases(grupos, domain.Hoy()), nil
}

// ExportarExcel genera el libro del horario del profesor en los ciclos que se
// pidan, por lo menos uno (ver reports.ProfesorExcel).
func (s *ProfesoresService) ExportarExcel(ctx context.Context, id string, ciclosIDs []string) (Exportacion, error) {
	st, err := s.conexion.tiendaOError()
	if err != nil {
		return Exportacion{}, err
	}
	ctx, cancel := contextoDeLlamada(ctx)
	defer cancel()

	datos, err := horarioDelProfesor(ctx, st, id, ciclosIDs)
	if err != nil {
		return Exportacion{}, errorAPI(err)
	}
	// El diálogo de guardar puede tardar lo que el usuario quiera: el libro se
	// genera antes de que venza el plazo de la llamada.
	contenido, err := reports.ProfesorExcel(datos)
	if err != nil {
		return Exportacion{}, errorAPI(fmt.Errorf("no se pudo generar el archivo: %w", err))
	}
	resultado, err := guardarExportacion("Exportar horario a Excel", reports.NombreArchivoProfesor(datos.Profesor), contenido.Bytes())
	return resultado, errorAPI(err)
}

// horarioDelProfesor reúne lo que va al libro del horario de un profesor: él y
// sus grupos de los ciclos pedidos, que van del más antiguo al más reciente.
func horarioDelProfesor(ctx context.Context, st *store.Store, profesorID string, ciclosIDs []string) (reports.DatosProfesor, error) {
	ids := make([]string, 0, len(ciclosIDs))
	pedidos := make(map[string]bool, len(ciclosIDs))
	for _, id := range ciclosIDs {
		id = strings.TrimSpace(id)
		if id != "" && !pedidos[id] {
			pedidos[id] = true
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		return reports.DatosProfesor{}, &ErrorAPI{Tipo: tipoValidacion, Mensaje: "Elige al menos un ciclo para exportar."}
	}
	profesor, err := st.ObtenerProfesor(ctx, profesorID)
	if err != nil {
		return reports.DatosProfesor{}, err
	}
	ciclos := make([]domain.Ciclo, 0, len(ids))
	for _, id := range ids {
		ciclo, err := st.ObtenerCiclo(ctx, id)
		if err != nil {
			return reports.DatosProfesor{}, err
		}
		ciclos = append(ciclos, ciclo)
	}
	ordenarCiclos(ciclos)

	grupos, err := st.GruposDeProfesores(ctx, []string{profesorID})
	if err != nil {
		return reports.DatosProfesor{}, err
	}
	suyos := make([]domain.GrupoDetalle, 0, len(grupos))
	for _, grupo := range grupos {
		if pedidos[grupo.Ciclo.ID] {
			suyos = append(suyos, grupo)
		}
	}
	return reports.DatosProfesor{Profesor: profesor, Ciclos: ciclos, Grupos: suyos}, nil
}

// ciclosConClases reúne, del más antiguo al más reciente, los ciclos de unos
// grupos con cuántos hay de cada uno.
func ciclosConClases(grupos []domain.GrupoDetalle, hoy domain.Date) []CicloConClases {
	porID := make(map[string]domain.Ciclo, len(grupos))
	conteo := make(map[string]int, len(grupos))
	for _, grupo := range grupos {
		porID[grupo.Ciclo.ID] = grupo.Ciclo
		conteo[grupo.Ciclo.ID]++
	}
	ciclos := slices.Collect(maps.Values(porID))
	ordenarCiclos(ciclos)
	conClases := make([]CicloConClases, 0, len(ciclos))
	for _, ciclo := range ciclos {
		conClases = append(conClases, CicloConClases{Ciclo: ciclo, Estado: scheduling.EstadoCiclo(ciclo, hoy), Grupos: conteo[ciclo.ID]})
	}
	return conClases
}

// ordenarCiclos deja los ciclos del más antiguo al más reciente; si dos
// empiezan el mismo día, por nombre, con el orden del español.
func ordenarCiclos(ciclos []domain.Ciclo) {
	comparar := domain.ComparadorDeTexto()
	slices.SortStableFunc(ciclos, func(a, b domain.Ciclo) int {
		return cmp.Or(cmp.Compare(a.FechaInicio, b.FechaInicio), comparar(a.Nombre, b.Nombre))
	})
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
