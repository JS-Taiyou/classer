package store

import (
	"context"
	"fmt"
	"strings"

	"github.com/JS-Taiyou/classer/internal/domain"
	"gorm.io/gorm"
)

// FiltroGrupo limita el listado de grupos. Los campos vacíos no filtran.
type FiltroGrupo struct {
	// Texto busca en el nombre del grupo y en los de su materia, su sede y su
	// profesor, para que "inglés" encuentre sus grupos aunque se llamen "G1".
	Texto      string
	SedeID     string
	MateriaID  string
	ProfesorID string
	CicloID    string
	// Vigentes deja solo los grupos de los ciclos que todavía no terminan
	// (activos y programados). No aplica si se indicó un ciclo concreto.
	Vigentes bool
	// Dia es un día de la semana (1 = lunes); con 0 no filtra.
	Dia int
	// IDs deja solo esos grupos. Sirve para ver en el calendario el resultado
	// de una búsqueda.
	IDs []string
}

// ListarGrupos devuelve los grupos que pasan el filtro, completos (ver
// cargarGrupos).
func (s *Store) ListarGrupos(ctx context.Context, filtro FiltroGrupo) ([]domain.GrupoDetalle, error) {
	return s.cargarGrupos(ctx, func(consulta *gorm.DB) *gorm.DB {
		if texto := strings.TrimSpace(filtro.Texto); texto != "" {
			patron := terminoDeBusqueda(texto)
			consulta = consulta.Where(
				"("+condicionDeBusqueda("nombre")+" OR materia_id IN (?) OR sede_id IN (?) OR profesor_id IN (?))",
				patron,
				s.db.Model(&domain.Materia{}).Select("id").Where(condicionDeBusqueda("nombre"), patron),
				s.db.Model(&domain.Sede{}).Select("id").Where(condicionDeBusqueda("nombre"), patron),
				s.db.Model(&domain.Profesor{}).Select("id").
					Where(condicionDeBusqueda("nombres")+" OR "+condicionDeBusqueda("apellidos"), patron, patron),
			)
		}
		if filtro.SedeID != "" {
			consulta = consulta.Where("sede_id = ?", filtro.SedeID)
		}
		if filtro.MateriaID != "" {
			consulta = consulta.Where("materia_id = ?", filtro.MateriaID)
		}
		if filtro.ProfesorID != "" {
			consulta = consulta.Where("profesor_id = ?", filtro.ProfesorID)
		}
		if filtro.CicloID != "" {
			consulta = consulta.Where("ciclo_id = ?", filtro.CicloID)
		} else if filtro.Vigentes {
			// Las fechas son texto ISO: la comparación vale en cualquier dialecto.
			consulta = consulta.Where("ciclo_id IN (?)",
				s.db.Model(&domain.Ciclo{}).Select("id").Where("fecha_fin >= ?", domain.Hoy()))
		}
		if filtro.Dia > 0 {
			consulta = consulta.Where("id IN (?)",
				s.db.Model(&domain.BloqueHorario{}).Select("grupo_id").Where("dia_semana = ?", filtro.Dia))
		}
		if len(filtro.IDs) > 0 {
			consulta = consulta.Where("id IN ?", filtro.IDs)
		}
		return consulta
	})
}

// ObtenerGrupo devuelve un grupo por su identificador, completo.
func (s *Store) ObtenerGrupo(ctx context.Context, id string) (domain.GrupoDetalle, error) {
	detalles, err := s.cargarGrupos(ctx, func(consulta *gorm.DB) *gorm.DB {
		return consulta.Where("id = ?", id)
	})
	if err != nil {
		return domain.GrupoDetalle{}, err
	}
	if len(detalles) == 0 {
		return domain.GrupoDetalle{}, ErrNoEncontrado
	}
	return detalles[0], nil
}

// GruposDeProfesor devuelve los grupos de un profesor en todas las sedes,
// completos. exceptoGrupoID excluye un grupo, para no compararlo consigo
// mismo al editarlo.
func (s *Store) GruposDeProfesor(ctx context.Context, profesorID, exceptoGrupoID string) ([]domain.GrupoDetalle, error) {
	return s.cargarGrupos(ctx, func(consulta *gorm.DB) *gorm.DB {
		consulta = consulta.Where("profesor_id = ?", profesorID)
		if exceptoGrupoID != "" {
			consulta = consulta.Where("id <> ?", exceptoGrupoID)
		}
		return consulta
	})
}

// GruposQueUsanAulas devuelve los grupos cuyos bloques usan alguna de las
// aulas, completos. exceptoGrupoID excluye un grupo.
func (s *Store) GruposQueUsanAulas(ctx context.Context, aulaIDs []string, exceptoGrupoID string) ([]domain.GrupoDetalle, error) {
	if len(aulaIDs) == 0 {
		return nil, nil
	}
	return s.cargarGrupos(ctx, func(consulta *gorm.DB) *gorm.DB {
		consulta = consulta.Where("id IN (?)",
			s.db.Model(&domain.BloqueHorario{}).Select("grupo_id").Where("aula_id IN ?", aulaIDs))
		if exceptoGrupoID != "" {
			consulta = consulta.Where("id <> ?", exceptoGrupoID)
		}
		return consulta
	})
}

// GruposConProfesor devuelve todos los grupos que tienen profesor asignado,
// completos. Son los que hacen falta para buscar colisiones: un grupo sin
// profesor no choca con nadie.
func (s *Store) GruposConProfesor(ctx context.Context) ([]domain.GrupoDetalle, error) {
	return s.cargarGrupos(ctx, func(consulta *gorm.DB) *gorm.DB {
		return consulta.Where("profesor_id IS NOT NULL")
	})
}

// SiguienteNumeroDeGrupo dice qué número le toca al siguiente grupo de una
// materia en una sede y un ciclo: es la cantidad que ya hay, más uno. Los
// nombres se sugieren como «Materia – G n».
func (s *Store) SiguienteNumeroDeGrupo(ctx context.Context, sedeID, materiaID, cicloID string) (int, error) {
	var conteo int64
	err := s.db.WithContext(ctx).Model(&domain.Grupo{}).
		Where("sede_id = ? AND materia_id = ? AND ciclo_id = ?", sedeID, materiaID, cicloID).
		Count(&conteo).Error
	return int(conteo) + 1, traducir(err)
}

// CrearGrupo guarda un grupo nuevo con sus bloques de horario, en una sola
// transacción: o entra todo o no entra nada. Su nombre es único dentro de su
// ciclo y su sede.
func (s *Store) CrearGrupo(ctx context.Context, grupo *domain.Grupo, bloques []domain.BloqueHorario) error {
	if err := s.revisarReferenciasDeGrupo(ctx, grupo, bloques); err != nil {
		return err
	}
	if err := s.revisarNombreDeGrupo(ctx, grupo, ""); err != nil {
		return err
	}
	prepararParaCrear(&grupo.Modelo)
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(grupo).Error; err != nil {
			return traducir(err)
		}
		return insertarBloques(tx, grupo.ID, bloques)
	})
}

// ActualizarGrupo guarda los campos editables de un grupo y reemplaza su
// horario completo, en una sola transacción. El grupo no cambia de sede.
func (s *Store) ActualizarGrupo(ctx context.Context, grupo *domain.Grupo, bloques []domain.BloqueHorario) error {
	if err := s.revisarReferenciasDeGrupo(ctx, grupo, bloques); err != nil {
		return err
	}
	if err := s.revisarNombreDeGrupo(ctx, grupo, grupo.ID); err != nil {
		return err
	}
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		result := tx.Model(&domain.Grupo{}).
			Where("id = ?", grupo.ID).
			Updates(map[string]any{
				"nombre":      grupo.Nombre,
				"ciclo_id":    grupo.CicloID,
				"materia_id":  grupo.MateriaID,
				"profesor_id": grupo.ProfesorID,
				"notas":       grupo.Notas,
				"updated_at":  ahora(),
			})
		if err := errSegunFilas(result); err != nil {
			return err
		}
		// El horario se reemplaza en bloque: los bloques viejos se borran y
		// entran los nuevos con su propio identificador.
		if err := tx.Where("grupo_id = ?", grupo.ID).Delete(&domain.BloqueHorario{}).Error; err != nil {
			return traducir(err)
		}
		return insertarBloques(tx, grupo.ID, bloques)
	})
}

// EliminarGrupo borra un grupo. Sus bloques de horario se van con él: la base
// los borra en cascada.
func (s *Store) EliminarGrupo(ctx context.Context, id string) error {
	result := s.db.WithContext(ctx).Delete(&domain.Grupo{}, "id = ?", id)
	return errSegunFilas(result)
}

// insertarBloques asigna los bloques al grupo y los guarda.
func insertarBloques(tx *gorm.DB, grupoID string, bloques []domain.BloqueHorario) error {
	for i := range bloques {
		bloques[i].GrupoID = grupoID
		prepararParaCrear(&bloques[i].Modelo)
	}
	if len(bloques) == 0 {
		return nil
	}
	return traducir(tx.Create(&bloques).Error)
}

// revisarNombreDeGrupo rechaza un nombre que otro grupo del mismo ciclo y la
// misma sede ya tenga.
func (s *Store) revisarNombreDeGrupo(ctx context.Context, grupo *domain.Grupo, exceptoID string) error {
	libre, err := s.NombreGrupoLibre(ctx, grupo, exceptoID)
	if err != nil {
		return err
	}
	if !libre {
		return &ErrorDuplicado{Entidad: "un grupo", Campo: "nombre en ese ciclo"}
	}
	return nil
}

// NombreGrupoLibre indica si ningún otro grupo del mismo ciclo y la misma sede
// tiene ese nombre, sin distinguir mayúsculas. exceptoID excluye al grupo que se
// está editando.
func (s *Store) NombreGrupoLibre(ctx context.Context, grupo *domain.Grupo, exceptoID string) (bool, error) {
	consulta := s.db.WithContext(ctx).Model(&domain.Grupo{}).
		Where("ciclo_id = ? AND sede_id = ? AND LOWER(nombre) = LOWER(?)", grupo.CicloID, grupo.SedeID, grupo.Nombre)
	if exceptoID != "" {
		consulta = consulta.Where("id <> ?", exceptoID)
	}
	ocupado, err := hayFilas(consulta)
	return !ocupado, err
}

// revisarReferenciasDeGrupo comprueba que el grupo apunte a filas que existen
// y que sus bloques solo usen aulas de la sede del grupo.
func (s *Store) revisarReferenciasDeGrupo(ctx context.Context, grupo *domain.Grupo, bloques []domain.BloqueHorario) error {
	for _, referencia := range []struct {
		modelo any
		id     string
	}{
		{&domain.Sede{}, grupo.SedeID},
		{&domain.Ciclo{}, grupo.CicloID},
		{&domain.Materia{}, grupo.MateriaID},
	} {
		var conteo int64
		err := s.db.WithContext(ctx).Model(referencia.modelo).Where("id = ?", referencia.id).Count(&conteo).Error
		if err != nil {
			return traducir(err)
		}
		if conteo == 0 {
			return ErrReferenciaInvalida
		}
	}
	if grupo.ProfesorID != nil {
		var conteo int64
		err := s.db.WithContext(ctx).Model(&domain.Profesor{}).Where("id = ?", *grupo.ProfesorID).Count(&conteo).Error
		if err != nil {
			return traducir(err)
		}
		if conteo == 0 {
			return ErrReferenciaInvalida
		}
	}

	aulasIDs := make([]string, 0, len(bloques))
	for _, bloque := range bloques {
		if bloque.AulaID != nil {
			aulasIDs = append(aulasIDs, *bloque.AulaID)
		}
	}
	if len(aulasIDs) == 0 {
		return nil
	}
	var aulas []domain.Aula
	if err := s.db.WithContext(ctx).Where("id IN ?", aulasIDs).Find(&aulas).Error; err != nil {
		return traducir(err)
	}
	deLaSede := make(map[string]bool, len(aulas))
	for _, aula := range aulas {
		deLaSede[aula.ID] = aula.SedeID == grupo.SedeID
	}
	var errs domain.ErroresValidacion
	for i, bloque := range bloques {
		if bloque.AulaID != nil && !deLaSede[*bloque.AulaID] {
			errs = append(errs, domain.ErrorCampo{
				Campo:   fmt.Sprintf("bloques.%d.aulaId", i),
				Mensaje: "El aula no pertenece a esta sede.",
			})
		}
	}
	// Sin errores se devuelve nil y no la lista vacía: una lista tipada vacía
	// cuenta como error.
	if len(errs) == 0 {
		return nil
	}
	return errs
}

// EnTransaccion ejecuta la función con una tienda ligada a una transacción:
// todo lo que lea o escriba dentro ve la misma vista y, si devuelve un error,
// no queda nada a medio hacer.
func (s *Store) EnTransaccion(ctx context.Context, fn func(tx *Store) error) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return fn(&Store{db: tx})
	})
}
