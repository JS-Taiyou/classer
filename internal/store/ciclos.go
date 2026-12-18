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

// CrearCiclo guarda un ciclo nuevo. Su nombre es único en toda la institución.
func (s *Store) CrearCiclo(ctx context.Context, ciclo *domain.Ciclo) error {
	ocupado, err := s.valorOcupado(ctx, &domain.Ciclo{}, "nombre", ciclo.Nombre, "")
	if err != nil {
		return err
	}
	if ocupado {
		return &ErrorDuplicado{Entidad: "un ciclo", Campo: "nombre"}
	}
	prepararParaCrear(&ciclo.Modelo)
	return traducir(s.db.WithContext(ctx).Create(ciclo).Error)
}

// ActualizarCiclo guarda los campos editables de un ciclo existente.
func (s *Store) ActualizarCiclo(ctx context.Context, ciclo *domain.Ciclo) error {
	ocupado, err := s.valorOcupado(ctx, &domain.Ciclo{}, "nombre", ciclo.Nombre, ciclo.ID)
	if err != nil {
		return err
	}
	if ocupado {
		return &ErrorDuplicado{Entidad: "un ciclo", Campo: "nombre"}
	}
	result := s.db.WithContext(ctx).
		Model(&domain.Ciclo{}).
		Where("id = ?", ciclo.ID).
		Updates(map[string]any{
			"nombre":       ciclo.Nombre,
			"duracion":     ciclo.Duracion,
			"fecha_inicio": ciclo.FechaInicio,
			"fecha_fin":    ciclo.FechaFin,
			"updated_at":   ahora(),
		})
	return errSegunFilas(result)
}

// EliminarCiclo borra un ciclo que ya no tiene grupos.
func (s *Store) EliminarCiclo(ctx context.Context, id string) error {
	uso, err := s.DependenciasCiclo(ctx, id)
	if err != nil {
		return err
	}
	if len(uso) > 0 {
		return &ErrorEnUso{Entidad: "el ciclo", Uso: uso}
	}
	result := s.db.WithContext(ctx).Delete(&domain.Ciclo{}, "id = ?", id)
	return errSegunFilas(result)
}

// DependenciasCiclo cuenta cuántos grupos dependen del ciclo. El mapa queda
// vacío si se puede borrar.
func (s *Store) DependenciasCiclo(ctx context.Context, id string) (map[string]int, error) {
	var conteo int64
	if err := s.db.WithContext(ctx).Model(&domain.Grupo{}).Where("ciclo_id = ?", id).Count(&conteo).Error; err != nil {
		return nil, traducir(err)
	}
	if conteo == 0 {
		return map[string]int{}, nil
	}
	return map[string]int{"grupos": int(conteo)}, nil
}

// GruposDeCiclo devuelve los grupos de un ciclo, completos (ver cargarGrupos).
func (s *Store) GruposDeCiclo(ctx context.Context, cicloID string) ([]domain.GrupoDetalle, error) {
	return s.cargarGrupos(ctx, func(consulta *gorm.DB) *gorm.DB {
		return consulta.Where("ciclo_id = ?", cicloID)
	})
}

// GruposDeProfesores devuelve los grupos de varios profesores, completos.
func (s *Store) GruposDeProfesores(ctx context.Context, profesorIDs []string) ([]domain.GrupoDetalle, error) {
	if len(profesorIDs) == 0 {
		return nil, nil
	}
	return s.cargarGrupos(ctx, func(consulta *gorm.DB) *gorm.DB {
		return consulta.Where("profesor_id IN ?", profesorIDs)
	})
}

// GruposDeMateriaEnCiclo devuelve los grupos de una materia en un ciclo, completos.
func (s *Store) GruposDeMateriaEnCiclo(ctx context.Context, materiaID, cicloID string) ([]domain.GrupoDetalle, error) {
	return s.cargarGrupos(ctx, func(consulta *gorm.DB) *gorm.DB {
		return consulta.Where("materia_id = ?", materiaID).Where("ciclo_id = ?", cicloID)
	})
}

// cargarGrupos consulta los grupos que deje pasar el filtro, cada uno con su
// ciclo, su sede, su materia, su profesor y sus bloques con su aula. Son tres
// consultas en total, no una por grupo: con la base en la red, cada consulta
// es un viaje.
func (s *Store) cargarGrupos(ctx context.Context, filtro func(*gorm.DB) *gorm.DB) ([]domain.GrupoDetalle, error) {
	var grupos []domain.Grupo
	err := filtro(s.db.WithContext(ctx)).
		Preload("Sede").Preload("Ciclo").Preload("Materia").Preload("Profesor").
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
		// Un grupo sin bloques lleva una lista vacía, no nula: quien lo lee
		// no tiene que distinguir los dos casos.
		bloques := porGrupo[grupo.ID]
		if bloques == nil {
			bloques = []domain.BloqueHorario{}
		}
		detalle := domain.GrupoDetalle{Grupo: grupo, Profesor: grupo.Profesor, Bloques: bloques}
		if grupo.Sede != nil {
			detalle.Sede = *grupo.Sede
		}
		if grupo.Ciclo != nil {
			detalle.Ciclo = *grupo.Ciclo
		}
		if grupo.Materia != nil {
			detalle.Materia = *grupo.Materia
		}
		// Cada aula sale una sola vez, aunque varios bloques usen la misma.
		vistas := map[string]bool{}
		for _, bloque := range detalle.Bloques {
			if bloque.Aula != nil && !vistas[bloque.Aula.ID] {
				vistas[bloque.Aula.ID] = true
				detalle.Aulas = append(detalle.Aulas, *bloque.Aula)
			}
		}
		detalles = append(detalles, detalle)
	}
	return detalles, nil
}

// valorOcupado indica si ya hay una fila de ese modelo con el valor en la
// columna, sin distinguir mayúsculas. exceptoID excluye a la fila que se está
// editando. La base también tiene índices únicos, pero sí distinguen mayúsculas.
func (s *Store) valorOcupado(ctx context.Context, modelo any, columna, valor, exceptoID string) (bool, error) {
	consulta := s.db.WithContext(ctx).Model(modelo).Where("LOWER("+columna+") = LOWER(?)", valor)
	if exceptoID != "" {
		consulta = consulta.Where("id <> ?", exceptoID)
	}
	return hayFilas(consulta)
}
