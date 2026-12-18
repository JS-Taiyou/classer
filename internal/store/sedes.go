package store

import (
	"context"
	"errors"
	"strings"

	"github.com/JS-Taiyou/classer/internal/domain"
	"gorm.io/gorm"
)

var (
	// ErrNoEncontrado se devuelve cuando la fila pedida no existe.
	ErrNoEncontrado = errors.New("no existe el elemento solicitado")
	// ErrReferenciaInvalida se devuelve cuando se referencia una fila que no existe.
	ErrReferenciaInvalida = errors.New("se referencia un elemento que no existe")
)

// ErrorEnUso indica que no se puede borrar algo porque otras filas dependen de él.
type ErrorEnUso struct {
	Entidad string         `json:"entidad"`
	Uso     map[string]int `json:"uso"`
}

func (e *ErrorEnUso) Error() string {
	partes := make([]string, 0, len(e.Uso))
	for entidad, conteo := range e.Uso {
		if conteo > 0 {
			partes = append(partes, entidad)
		}
	}
	return "no se puede eliminar " + e.Entidad + " porque se usa en: " + strings.Join(partes, ", ")
}

// ErrorDuplicado indica que ya existe otra fila con el mismo valor en un campo único.
type ErrorDuplicado struct {
	Entidad string `json:"entidad"`
	Campo   string `json:"campo"`
}

func (e *ErrorDuplicado) Error() string {
	return "ya existe " + e.Entidad + " con ese " + e.Campo
}

// terminoDeBusqueda prepara un texto para buscar con LIKE sin que los
// comodines del usuario cambien el significado del patrón.
func terminoDeBusqueda(texto string) string {
	texto = strings.ReplaceAll(texto, `\`, `\\`)
	texto = strings.ReplaceAll(texto, `%`, `\%`)
	texto = strings.ReplaceAll(texto, `_`, `\_`)
	return "%" + strings.ToLower(texto) + "%"
}

// condicionDeBusqueda es el fragmento portable que filtra una columna por
// texto, sin distinguir mayúsculas. La comparación de acentos la hace la
// interfaz; aquí basta con encontrar la subcadena.
func condicionDeBusqueda(columna string) string {
	return "LOWER(" + columna + ") LIKE ? ESCAPE '\\'"
}

// FiltroSede limita y ordena el listado de sedes.
type FiltroSede struct {
	Texto string
}

// ListarSedes devuelve las sedes cuyo nombre contiene el texto de búsqueda.
func (s *Store) ListarSedes(ctx context.Context, filtro FiltroSede) ([]domain.Sede, error) {
	var sedes []domain.Sede
	consulta := s.db.WithContext(ctx).Model(&domain.Sede{})
	if texto := strings.TrimSpace(filtro.Texto); texto != "" {
		consulta = consulta.Where(condicionDeBusqueda("nombre"), terminoDeBusqueda(texto))
	}
	if err := consulta.Find(&sedes).Error; err != nil {
		return nil, traducir(err)
	}
	return domain.Ordenar(sedes, func(x domain.Sede) string { return x.Nombre }), nil
}

// ObtenerSede devuelve una sede por su identificador.
func (s *Store) ObtenerSede(ctx context.Context, id string) (domain.Sede, error) {
	var sede domain.Sede
	err := s.db.WithContext(ctx).First(&sede, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return domain.Sede{}, ErrNoEncontrado
	}
	return sede, traducir(err)
}

// CrearSede guarda una sede nueva.
func (s *Store) CrearSede(ctx context.Context, sede *domain.Sede) error {
	ocupado, err := s.nombreSedeOcupado(ctx, sede.Nombre, "")
	if err != nil {
		return err
	}
	if ocupado {
		return &ErrorDuplicado{Entidad: "una sede", Campo: "nombre"}
	}
	prepararParaCrear(&sede.Modelo)
	return traducir(s.db.WithContext(ctx).Create(sede).Error)
}

// ActualizarSede guarda los campos editables de una sede existente.
func (s *Store) ActualizarSede(ctx context.Context, sede *domain.Sede) error {
	ocupado, err := s.nombreSedeOcupado(ctx, sede.Nombre, sede.ID)
	if err != nil {
		return err
	}
	if ocupado {
		return &ErrorDuplicado{Entidad: "una sede", Campo: "nombre"}
	}
	result := s.db.WithContext(ctx).
		Model(&domain.Sede{}).
		Where("id = ?", sede.ID).
		Updates(map[string]any{
			"nombre":     sede.Nombre,
			"direccion":  sede.Direccion,
			"updated_at": ahora(),
		})
	return errSegunFilas(result)
}

// EliminarSede borra una sede que ya no se usa.
func (s *Store) EliminarSede(ctx context.Context, id string) error {
	uso, err := s.DependenciasSede(ctx, id)
	if err != nil {
		return err
	}
	if len(uso) > 0 {
		return &ErrorEnUso{Entidad: "la sede", Uso: uso}
	}
	result := s.db.WithContext(ctx).Delete(&domain.Sede{}, "id = ?", id)
	return errSegunFilas(result)
}

// nombreSedeOcupado indica si ya hay una sede con ese nombre sin distinguir
// mayúsculas. El índice único de la base sí las distingue; esta revisión evita
// que queden "Sede Sur" y "sede sur" como si fueran sedes distintas.
func (s *Store) nombreSedeOcupado(ctx context.Context, nombre, exceptoID string) (bool, error) {
	consulta := s.db.WithContext(ctx).Model(&domain.Sede{}).Where("LOWER(nombre) = LOWER(?)", nombre)
	if exceptoID != "" {
		consulta = consulta.Where("id <> ?", exceptoID)
	}
	return hayFilas(consulta)
}

// DependenciasSede cuenta cuántas filas de otras tablas dependen de la sede.
// Solo incluye las que tienen elementos. Los ciclos son globales y no cuentan.
func (s *Store) DependenciasSede(ctx context.Context, id string) (map[string]int, error) {
	uso := map[string]int{}
	for nombre, modelo := range map[string]any{
		"aulas":  &domain.Aula{},
		"grupos": &domain.Grupo{},
	} {
		var conteo int64
		if err := s.db.WithContext(ctx).Model(modelo).Where("sede_id = ?", id).Count(&conteo).Error; err != nil {
			return nil, traducir(err)
		}
		if conteo > 0 {
			uso[nombre] = int(conteo)
		}
	}
	return uso, nil
}
