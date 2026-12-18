package store

import (
	"context"
	"errors"
	"strings"

	"github.com/JS-Taiyou/classer/internal/domain"
	"gorm.io/gorm"
)

// FiltroMateria limita el listado de materias.
type FiltroMateria struct {
	Texto string
}

// ListarMaterias devuelve las materias cuyo nombre, código o descripción
// contiene el texto de búsqueda.
func (s *Store) ListarMaterias(ctx context.Context, filtro FiltroMateria) ([]domain.Materia, error) {
	var materias []domain.Materia
	consulta := s.db.WithContext(ctx).Model(&domain.Materia{})
	if texto := strings.TrimSpace(filtro.Texto); texto != "" {
		patron := terminoDeBusqueda(texto)
		consulta = consulta.Where(
			condicionDeBusqueda("nombre")+" OR "+condicionDeBusqueda("codigo")+" OR "+condicionDeBusqueda("descripcion"),
			patron, patron, patron,
		)
	}
	if err := consulta.Find(&materias).Error; err != nil {
		return nil, traducir(err)
	}
	return domain.Ordenar(materias, func(m domain.Materia) string { return m.Nombre }), nil
}

// ObtenerMateria devuelve una materia por su identificador.
func (s *Store) ObtenerMateria(ctx context.Context, id string) (domain.Materia, error) {
	var materia domain.Materia
	err := s.db.WithContext(ctx).First(&materia, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return domain.Materia{}, ErrNoEncontrado
	}
	return materia, traducir(err)
}

// CrearMateria guarda una materia nueva. Su nombre es único, y también su
// código si lo tiene.
func (s *Store) CrearMateria(ctx context.Context, materia *domain.Materia) error {
	if err := s.camposLibresDeMateria(ctx, materia, ""); err != nil {
		return err
	}
	prepararParaCrear(&materia.Modelo)
	return traducir(s.db.WithContext(ctx).Create(materia).Error)
}

// ActualizarMateria guarda los campos editables de una materia existente.
func (s *Store) ActualizarMateria(ctx context.Context, materia *domain.Materia) error {
	if err := s.camposLibresDeMateria(ctx, materia, materia.ID); err != nil {
		return err
	}
	result := s.db.WithContext(ctx).
		Model(&domain.Materia{}).
		Where("id = ?", materia.ID).
		Updates(map[string]any{
			"nombre":      materia.Nombre,
			"codigo":      materia.Codigo,
			"descripcion": materia.Descripcion,
			"color":       materia.Color,
			"updated_at":  ahora(),
		})
	return errSegunFilas(result)
}

// camposLibresDeMateria comprueba que el nombre no esté tomado por otra
// materia, y el código también, si lo tiene.
func (s *Store) camposLibresDeMateria(ctx context.Context, materia *domain.Materia, exceptoID string) error {
	ocupado, err := s.valorOcupado(ctx, &domain.Materia{}, "nombre", materia.Nombre, exceptoID)
	if err != nil {
		return err
	}
	if ocupado {
		return &ErrorDuplicado{Entidad: "una materia", Campo: "nombre"}
	}
	if materia.Codigo == nil {
		return nil
	}
	ocupado, err = s.valorOcupado(ctx, &domain.Materia{}, "codigo", *materia.Codigo, exceptoID)
	if err != nil {
		return err
	}
	if ocupado {
		return &ErrorDuplicado{Entidad: "una materia", Campo: "código"}
	}
	return nil
}

// EliminarMateria borra una materia que ya no tiene grupos.
func (s *Store) EliminarMateria(ctx context.Context, id string) error {
	uso, err := s.DependenciasMateria(ctx, id)
	if err != nil {
		return err
	}
	if len(uso) > 0 {
		return &ErrorEnUso{Entidad: "la materia", Uso: uso}
	}
	result := s.db.WithContext(ctx).Delete(&domain.Materia{}, "id = ?", id)
	return errSegunFilas(result)
}

// DependenciasMateria cuenta cuántos grupos dependen de la materia. El mapa
// queda vacío si se puede borrar.
func (s *Store) DependenciasMateria(ctx context.Context, id string) (map[string]int, error) {
	var conteo int64
	if err := s.db.WithContext(ctx).Model(&domain.Grupo{}).Where("materia_id = ?", id).Count(&conteo).Error; err != nil {
		return nil, traducir(err)
	}
	if conteo == 0 {
		return map[string]int{}, nil
	}
	return map[string]int{"grupos": int(conteo)}, nil
}

// GruposPorMateriaEnCiclosVigentes cuenta, para cada materia, sus grupos de los
// ciclos que todavía no terminan. Es una sola consulta para todas las materias.
func (s *Store) GruposPorMateriaEnCiclosVigentes(ctx context.Context, hoy domain.Date) (map[string]int, error) {
	var filas []struct {
		MateriaID string
		Total     int
	}
	// Las fechas son texto ISO: la comparación vale en cualquier dialecto.
	err := s.db.WithContext(ctx).
		Model(&domain.Grupo{}).
		Select("materia_id, COUNT(*) AS total").
		Where("ciclo_id IN (?)", s.db.Model(&domain.Ciclo{}).Select("id").Where("fecha_fin >= ?", hoy)).
		Group("materia_id").
		Scan(&filas).Error
	if err != nil {
		return nil, traducir(err)
	}
	conteos := make(map[string]int, len(filas))
	for _, fila := range filas {
		conteos[fila.MateriaID] = fila.Total
	}
	return conteos, nil
}
