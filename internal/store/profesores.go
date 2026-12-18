package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/JS-Taiyou/classer/internal/domain"
	"gorm.io/gorm"
)

// FiltroProfesor limita el listado de profesores.
type FiltroProfesor struct {
	Texto string
}

// ListarProfesores devuelve los profesores ordenados por apellidos. Con texto
// de búsqueda, solo aquellos que lo contienen en sus nombres, apellidos, RFC o
// correo. Los teléfonos no se buscan.
func (s *Store) ListarProfesores(ctx context.Context, filtro FiltroProfesor) ([]domain.Profesor, error) {
	var profesores []domain.Profesor
	consulta := s.db.WithContext(ctx).Model(&domain.Profesor{})
	if texto := strings.TrimSpace(filtro.Texto); texto != "" {
		patron := terminoDeBusqueda(texto)
		consulta = consulta.Where(
			condicionDeBusqueda("nombres")+" OR "+condicionDeBusqueda("apellidos")+" OR "+
				condicionDeBusqueda("rfc")+" OR "+condicionDeBusqueda("email"),
			patron, patron, patron, patron,
		)
	}
	if err := consulta.Find(&profesores).Error; err != nil {
		return nil, traducir(err)
	}
	return domain.Ordenar(profesores, func(p domain.Profesor) string { return p.ClaveDeOrden() }), nil
}

// ObtenerProfesor devuelve un profesor por su identificador.
func (s *Store) ObtenerProfesor(ctx context.Context, id string) (domain.Profesor, error) {
	var profesor domain.Profesor
	err := s.db.WithContext(ctx).First(&profesor, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return domain.Profesor{}, ErrNoEncontrado
	}
	return profesor, traducir(err)
}

// CrearProfesor guarda un profesor nuevo. Su RFC y su correo no deben estar
// tomados por otro profesor.
func (s *Store) CrearProfesor(ctx context.Context, profesor *domain.Profesor) error {
	if err := s.camposLibresDeProfesor(ctx, profesor, ""); err != nil {
		return err
	}
	prepararParaCrear(&profesor.Modelo)
	return traducir(s.db.WithContext(ctx).Create(profesor).Error)
}

// ActualizarProfesor guarda los campos editables de un profesor existente.
func (s *Store) ActualizarProfesor(ctx context.Context, profesor *domain.Profesor) error {
	if err := s.camposLibresDeProfesor(ctx, profesor, profesor.ID); err != nil {
		return err
	}
	// La lista de teléfonos va en una sola columna de texto, como JSON.
	telefonos, err := json.Marshal(profesor.Telefonos)
	if err != nil {
		return fmt.Errorf("no se pudieron guardar los teléfonos: %w", err)
	}
	result := s.db.WithContext(ctx).
		Model(&domain.Profesor{}).
		Where("id = ?", profesor.ID).
		Updates(map[string]any{
			"nombres":    profesor.Nombres,
			"apellidos":  profesor.Apellidos,
			"rfc":        profesor.RFC,
			"email":      profesor.Email,
			"telefonos":  string(telefonos),
			"updated_at": ahora(),
		})
	return errSegunFilas(result)
}

// camposLibresDeProfesor comprueba que el RFC y el correo no estén tomados por
// otro profesor. Se comparan tal como se guardan: el RFC en mayúsculas y el
// correo en minúsculas.
func (s *Store) camposLibresDeProfesor(ctx context.Context, profesor *domain.Profesor, exceptoID string) error {
	for _, campo := range []struct{ columna, etiqueta, valor string }{
		{"rfc", "RFC", profesor.RFC},
		{"email", "correo", profesor.Email},
	} {
		ocupado, err := s.valorOcupado(ctx, &domain.Profesor{}, campo.columna, campo.valor, exceptoID)
		if err != nil {
			return err
		}
		if ocupado {
			return &ErrorDuplicado{Entidad: "un profesor", Campo: campo.etiqueta}
		}
	}
	return nil
}

// EliminarProfesor borra un profesor que ya no tiene grupos.
func (s *Store) EliminarProfesor(ctx context.Context, id string) error {
	uso, err := s.DependenciasProfesor(ctx, id)
	if err != nil {
		return err
	}
	if len(uso) > 0 {
		return &ErrorEnUso{Entidad: "el profesor", Uso: uso}
	}
	result := s.db.WithContext(ctx).Delete(&domain.Profesor{}, "id = ?", id)
	return errSegunFilas(result)
}

// DependenciasProfesor cuenta cuántos grupos dependen del profesor. El mapa
// queda vacío si se puede borrar.
func (s *Store) DependenciasProfesor(ctx context.Context, id string) (map[string]int, error) {
	var conteo int64
	if err := s.db.WithContext(ctx).Model(&domain.Grupo{}).Where("profesor_id = ?", id).Count(&conteo).Error; err != nil {
		return nil, traducir(err)
	}
	if conteo == 0 {
		return map[string]int{}, nil
	}
	return map[string]int{"grupos": int(conteo)}, nil
}
