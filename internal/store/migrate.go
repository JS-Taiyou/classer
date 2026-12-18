package store

import (
	"time"

	"github.com/JS-Taiyou/classer/internal/domain"
	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

// migraciones lleva el esquema de una versión a la siguiente, en orden.
//
// Cada entrada es idempotente por su identificador: gormigrate anota en su
// propia tabla cuáles se aplicaron y no las repite. Para cambiar el esquema se
// añade una entrada nueva al final; no se editan las ya aplicadas.
//
// Se usa el API de migración de GORM (AutoMigrate, Migrator) y no SQL a mano
// para que el mismo código sirva en PostgreSQL y en SQLite.
var migraciones = []*gormigrate.Migration{
	{
		ID: "202612180001_esquema_inicial",
		// Crea las ocho tablas con sus claves foráneas, índices y
		// restricciones CHECK declaradas en los modelos.
		Migrate: func(tx *gorm.DB) error {
			if err := tx.AutoMigrate(domain.Modelos()...); err != nil {
				return err
			}
			// Los ajustes globales son una sola fila y existen desde el
			// principio, para que nadie tenga que crearlos a mano.
			cfg := domain.ConfiguracionPorDefecto()
			hoy := time.Now().UTC()
			cfg.CreatedAt, cfg.UpdatedAt = hoy, hoy
			return tx.Where("id = ?", domain.IDConfiguracion).FirstOrCreate(&cfg).Error
		},
		Rollback: func(tx *gorm.DB) error {
			// En orden inverso para no violar las claves foráneas.
			return tx.Migrator().DropTable(
				"bloques_horario", "grupos", "ciclos", "materias", "profesores", "aulas", "sedes", "configuracion",
			)
		},
	},
}

// migrar aplica las migraciones pendientes sobre una conexión.
func migrar(db *gorm.DB) error {
	opciones := gormigrate.DefaultOptions
	opciones.TableName = "migraciones_esquema"
	return gormigrate.New(db, opciones, migraciones).Migrate()
}
