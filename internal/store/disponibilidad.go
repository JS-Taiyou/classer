package store

import (
	"context"
	"maps"
	"slices"

	"github.com/JS-Taiyou/classer/internal/domain"
	"gorm.io/gorm"
)

// DisponibilidadDeProfesor devuelve las franjas semanales de un profesor, por
// día y por hora de inicio. Vacías si no las tiene capturadas: entonces puede
// dar clase en cualquier sede y a cualquier hora.
func (s *Store) DisponibilidadDeProfesor(ctx context.Context, profesorID string) ([]domain.Disponibilidad, error) {
	var filas []domain.Disponibilidad
	// Son números: el orden vale en cualquier dialecto.
	err := s.db.WithContext(ctx).Where("profesor_id = ?", profesorID).Order("dia_semana, inicio_min").Find(&filas).Error
	return filas, traducir(err)
}

// SedesConDisponibilidad dice, de cada profesor de la lista, en qué sedes tiene
// disponibilidad capturada. Los que no aparecen no tienen ninguna: pueden en
// cualquier sede. Es lo que la interfaz usa para avisar, al elegir profesor,
// de quien no puede dar clase en la sede del grupo.
func (s *Store) SedesConDisponibilidad(ctx context.Context, profesorIDs []string) (map[string][]string, error) {
	porProfesor := make(map[string][]string, len(profesorIDs))
	if len(profesorIDs) == 0 {
		return porProfesor, nil
	}
	var filas []domain.Disponibilidad
	// Ordenadas para que el resultado no dependa del motor: son identificadores.
	err := s.db.WithContext(ctx).Model(&domain.Disponibilidad{}).
		Distinct("profesor_id", "sede_id").
		Where("profesor_id IN ?", profesorIDs).
		Order("profesor_id, sede_id").
		Find(&filas).Error
	if err != nil {
		return nil, traducir(err)
	}
	for _, fila := range filas {
		porProfesor[fila.ProfesorID] = append(porProfesor[fila.ProfesorID], fila.SedeID)
	}
	return porProfesor, nil
}

// SedesExisten dice si hay una sede con cada uno de estos identificadores. Sin
// identificadores, sí.
func (s *Store) SedesExisten(ctx context.Context, ids []string) (bool, error) {
	if len(ids) == 0 {
		return true, nil
	}
	var cuantos int64
	err := s.db.WithContext(ctx).Model(&domain.Sede{}).Where("id IN ?", ids).Distinct("id").Count(&cuantos).Error
	return cuantos == int64(len(ids)), traducir(err)
}

// GuardarDisponibilidad reemplaza en una sola transacción toda la
// disponibilidad de un profesor con estas franjas: se borran las que tenía y
// entran estas, o nada si alguna no se puede guardar. Sin franjas, el profesor
// queda sin restricciones.
//
// El profesor tiene que existir y cada franja tiene que apuntar a una sede que
// exista: se revisa antes de tocar nada.
func (s *Store) GuardarDisponibilidad(ctx context.Context, profesorID string, filas []domain.Disponibilidad) error {
	if _, err := s.ObtenerProfesor(ctx, profesorID); err != nil {
		return err
	}
	sedes := map[string]bool{}
	for _, fila := range filas {
		sedes[fila.SedeID] = true
	}
	existen, err := s.SedesExisten(ctx, slices.Sorted(maps.Keys(sedes)))
	if err != nil {
		return err
	}
	if !existen {
		return ErrReferenciaInvalida
	}
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("profesor_id = ?", profesorID).Delete(&domain.Disponibilidad{}).Error; err != nil {
			return traducir(err)
		}
		if len(filas) == 0 {
			return nil
		}
		for i := range filas {
			filas[i].ProfesorID = profesorID
			prepararParaCrear(&filas[i].Modelo)
		}
		return traducir(tx.Create(&filas).Error)
	})
}
