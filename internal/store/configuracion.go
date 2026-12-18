package store

import (
	"context"
	"errors"

	"github.com/JS-Taiyou/classer/internal/domain"
	"gorm.io/gorm"
)

// Configuracion devuelve los ajustes globales. Si por lo que sea la fila no
// existiera, devuelve los valores por defecto sin escribir nada.
func (s *Store) Configuracion(ctx context.Context) (domain.Configuracion, error) {
	var cfg domain.Configuracion
	err := s.db.WithContext(ctx).First(&cfg, "id = ?", domain.IDConfiguracion).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return domain.ConfiguracionPorDefecto(), nil
	}
	return cfg, traducir(err)
}

// GuardarConfiguracion guarda los ajustes globales.
func (s *Store) GuardarConfiguracion(ctx context.Context, cfg *domain.Configuracion) error {
	cfg.ID = domain.IDConfiguracion
	result := s.db.WithContext(ctx).
		Model(&domain.Configuracion{}).
		Where("id = ?", cfg.ID).
		Updates(map[string]any{
			"duracion_ciclo_por_defecto": cfg.DuracionCicloPorDefecto,
			"maximo_horas_profesor":      cfg.MaximoHorasProfesor,
			"margen_entre_sedes_min":     cfg.MargenEntreSedesMin,
			"updated_at":                 ahora(),
		})
	if result.Error != nil {
		return traducir(result.Error)
	}
	if result.RowsAffected > 0 {
		return nil
	}
	// La fila debería existir desde la migración; si no, se crea aquí.
	prepararParaCrear(&cfg.Modelo)
	cfg.ID = domain.IDConfiguracion
	return traducir(s.db.WithContext(ctx).Create(cfg).Error)
}
