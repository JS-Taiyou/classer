package store

import (
	"context"
	"errors"

	"github.com/JS-Taiyou/classer/internal/domain"
	"gorm.io/gorm"
)

// ListarCiclos devuelve todos los ciclos, del que empieza más recientemente al
// más antiguo. Los ciclos son globales: aquí no filtra por sede.
func (s *Store) ListarCiclos(ctx context.Context) ([]domain.Ciclo, error) {
	var ciclos []domain.Ciclo
	// Las fechas son texto ISO, así que este orden es igual en cualquier dialecto.
	err := s.db.WithContext(ctx).Order("fecha_inicio DESC, nombre").Find(&ciclos).Error
	return ciclos, traducir(err)
}

// ObtenerCiclo devuelve un ciclo por su identificador.
func (s *Store) ObtenerCiclo(ctx context.Context, id string) (domain.Ciclo, error) {
	var ciclo domain.Ciclo
	err := s.db.WithContext(ctx).First(&ciclo, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return domain.Ciclo{}, ErrNoEncontrado
	}
	return ciclo, traducir(err)
}

// GruposDeCiclo devuelve los grupos de un ciclo con su sede, su materia, su
// profesor y sus bloques con su aula. Hace tres consultas en total, no una por
// grupo: con la base en la red, cada consulta es un viaje.
func (s *Store) GruposDeCiclo(ctx context.Context, cicloID string) ([]domain.GrupoDetalle, error) {
	var grupos []domain.Grupo
	err := s.db.WithContext(ctx).
		Preload("Sede").Preload("Materia").Preload("Profesor").
		Where("ciclo_id = ?", cicloID).
		Find(&grupos).Error
	if err != nil {
		return nil, traducir(err)
	}

	ids := make([]string, 0, len(grupos))
	for _, grupo := range grupos {
		ids = append(ids, grupo.ID)
	}
	var bloques []domain.BloqueHorario
	if len(ids) > 0 {
		err = s.db.WithContext(ctx).
			Preload("Aula").
			Where("grupo_id IN ?", ids).
			Order("dia_semana, inicio_min").
			Find(&bloques).Error
		if err != nil {
			return nil, traducir(err)
		}
	}

	porGrupo := make(map[string][]domain.BloqueHorario, len(grupos))
	for _, bloque := range bloques {
		porGrupo[bloque.GrupoID] = append(porGrupo[bloque.GrupoID], bloque)
	}

	detalles := make([]domain.GrupoDetalle, 0, len(grupos))
	for _, grupo := range grupos {
		detalle := domain.GrupoDetalle{Grupo: grupo, Profesor: grupo.Profesor, Bloques: porGrupo[grupo.ID]}
		if grupo.Sede != nil {
			detalle.Sede = *grupo.Sede
		}
		if grupo.Materia != nil {
			detalle.Materia = *grupo.Materia
		}
		for _, bloque := range detalle.Bloques {
			if bloque.Aula != nil {
				detalle.Aulas = append(detalle.Aulas, *bloque.Aula)
			}
		}
		detalles = append(detalles, detalle)
	}
	return detalles, nil
}

// ListarProfesores devuelve todos los profesores, ordenados por apellidos.
func (s *Store) ListarProfesores(ctx context.Context) ([]domain.Profesor, error) {
	var profesores []domain.Profesor
	if err := s.db.WithContext(ctx).Find(&profesores).Error; err != nil {
		return nil, traducir(err)
	}
	return domain.Ordenar(profesores, func(p domain.Profesor) string { return p.ClaveDeOrden() }), nil
}
