package store

import (
	"context"
	"errors"
	"strings"

	"github.com/JS-Taiyou/classer/internal/domain"
	"gorm.io/gorm"
)

// FiltroAula limita el listado de aulas de una sede.
type FiltroAula struct {
	SedeID string
	Texto  string
}

// ListarAulas devuelve las aulas de una sede cuyo nombre contiene el texto.
func (s *Store) ListarAulas(ctx context.Context, filtro FiltroAula) ([]domain.Aula, error) {
	var aulas []domain.Aula
	consulta := s.db.WithContext(ctx).Model(&domain.Aula{}).Where("sede_id = ?", filtro.SedeID)
	if texto := strings.TrimSpace(filtro.Texto); texto != "" {
		consulta = consulta.Where(condicionDeBusqueda("nombre"), terminoDeBusqueda(texto))
	}
	if err := consulta.Find(&aulas).Error; err != nil {
		return nil, traducir(err)
	}
	return domain.Ordenar(aulas, func(x domain.Aula) string { return x.Nombre }), nil
}

// ObtenerAula devuelve un aula por su identificador.
func (s *Store) ObtenerAula(ctx context.Context, id string) (domain.Aula, error) {
	var aula domain.Aula
	err := s.db.WithContext(ctx).First(&aula, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return domain.Aula{}, ErrNoEncontrado
	}
	return aula, traducir(err)
}

// CrearAula guarda un aula nueva. El nombre debe ser único dentro de la sede.
func (s *Store) CrearAula(ctx context.Context, aula *domain.Aula) error {
	if err := s.requerirSede(ctx, aula.SedeID); err != nil {
		return err
	}
	ocupado, err := s.nombreAulaOcupado(ctx, aula, "")
	if err != nil {
		return err
	}
	if ocupado {
		return &ErrorDuplicado{Entidad: "un aula", Campo: "nombre en esta sede"}
	}
	prepararParaCrear(&aula.Modelo)
	return traducir(s.db.WithContext(ctx).Create(aula).Error)
}

// ActualizarAula guarda los campos editables de un aula existente.
func (s *Store) ActualizarAula(ctx context.Context, aula *domain.Aula) error {
	if err := s.requerirSede(ctx, aula.SedeID); err != nil {
		return err
	}
	ocupado, err := s.nombreAulaOcupado(ctx, aula, aula.ID)
	if err != nil {
		return err
	}
	if ocupado {
		return &ErrorDuplicado{Entidad: "un aula", Campo: "nombre en esta sede"}
	}
	result := s.db.WithContext(ctx).
		Model(&domain.Aula{}).
		Where("id = ?", aula.ID).
		Updates(map[string]any{
			"nombre":     aula.Nombre,
			"capacidad":  aula.Capacidad,
			"notas":      aula.Notas,
			"updated_at": ahora(),
		})
	return errSegunFilas(result)
}

// nombreAulaOcupado indica si la sede ya tiene un aula con ese nombre sin
// distinguir mayúsculas.
func (s *Store) nombreAulaOcupado(ctx context.Context, aula *domain.Aula, exceptoID string) (bool, error) {
	consulta := s.db.WithContext(ctx).Model(&domain.Aula{}).
		Where("sede_id = ? AND LOWER(nombre) = LOWER(?)", aula.SedeID, aula.Nombre)
	if exceptoID != "" {
		consulta = consulta.Where("id <> ?", exceptoID)
	}
	return hayFilas(consulta)
}

// EliminarAula borra un aula que ningún bloque de horario use.
func (s *Store) EliminarAula(ctx context.Context, id string) error {
	return s.eliminarSiLibre(ctx, &domain.Aula{}, id, "el aula", s.DependenciasAula)
}

// DependenciasAula cuenta cuántos bloques de horario usan el aula. El mapa
// queda vacío si se puede borrar.
func (s *Store) DependenciasAula(ctx context.Context, id string) (map[string]int, error) {
	return s.filasQueApuntanA(ctx, &domain.BloqueHorario{}, "aula_id", "bloques de horario", id)
}

// hayFilas indica si una consulta devuelve al menos una fila.
func hayFilas(consulta *gorm.DB) (bool, error) {
	var conteo int64
	err := consulta.Count(&conteo).Error
	return conteo > 0, traducir(err)
}

// requerirSede comprueba que la sede a la que se asigna un aula exista.
func (s *Store) requerirSede(ctx context.Context, sedeID string) error {
	hay, err := hayFilas(s.db.WithContext(ctx).Model(&domain.Sede{}).Where("id = ?", sedeID))
	if err != nil {
		return err
	}
	if !hay {
		return ErrReferenciaInvalida
	}
	return nil
}
