// Package store es la capa de acceso a datos. Todo el código de este paquete
// debe funcionar igual en PostgreSQL y en SQLite: nada de SQL de un solo
// dialecto, fechas como domain.Date y horas como minutos.
package store

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/JS-Taiyou/classer/internal/domain"
	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Store envuelve la conexión a la base de datos.
type Store struct {
	db *gorm.DB
}

// Abrir conecta con PostgreSQL usando el DSN y comprueba que el servidor
// responda. No migra el esquema: para eso está Migrar.
func Abrir(dsn string) (*Store, error) {
	if dsn == "" {
		return nil, errors.New("no hay cadena de conexión configurada")
	}
	// PreferSimpleProtocol hace que pgx envíe las consultas sin sentencias
	// preparadas: así la conexión funciona igual por un pooler (Neon) que
	// contra un servidor directo.
	db, err := gorm.Open(postgres.New(postgres.Config{
		DSN:                  dsn,
		PreferSimpleProtocol: true,
	}), &gorm.Config{
		// TranslateError convierte las violaciones de clave única y de clave
		// foránea del driver en errores de GORM, iguales en cualquier dialecto.
		TranslateError: true,
		NowFunc:        func() time.Time { return time.Now().UTC() },
		Logger:         logSQL(),
	})
	if err != nil {
		return nil, fmt.Errorf("no se pudo conectar a la base de datos: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}
	// La base de datos puede estar en la red: se mantienen pocas conexiones
	// abiertas y se descartan las que llevan mucho tiempo inactivas.
	sqlDB.SetMaxOpenConns(4)
	sqlDB.SetMaxIdleConns(2)
	sqlDB.SetConnMaxIdleTime(5 * time.Minute)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := sqlDB.PingContext(ctx); err != nil {
		_ = sqlDB.Close()
		return nil, fmt.Errorf("el servidor de base de datos no responde: %w", err)
	}
	return &Store{db: db}, nil
}

// logSQL decide cuánto SQL se registra. Por defecto nada: los errores de
// consulta se devuelven al llamador y registrarlos duplicaría cada "no
// encontrado" esperado. Con CLASSER_LOG_SQL se activa el registro para depurar.
func logSQL() logger.Interface {
	if os.Getenv("CLASSER_LOG_SQL") != "" {
		return logger.Default.LogMode(logger.Warn)
	}
	return logger.Discard
}

// Migrar lleva el esquema a la última versión.
func (s *Store) Migrar() error {
	return migrar(s.db)
}

// Ping comprueba que la conexión siga viva.
func (s *Store) Ping(ctx context.Context) error {
	sqlDB, err := s.db.DB()
	if err != nil {
		return err
	}
	return sqlDB.PingContext(ctx)
}

// Cerrar libera las conexiones.
func (s *Store) Cerrar() error {
	sqlDB, err := s.db.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}

// VersionDelMotor devuelve la versión del servidor, para mostrarla en la
// pantalla de conexión.
func (s *Store) VersionDelMotor(ctx context.Context) (string, error) {
	var version string
	err := s.db.WithContext(ctx).Raw("SELECT version()").Scan(&version).Error
	return version, err
}

// eliminarSiLibre borra una fila de la que nada depende. Si algo la usa, no
// borra y devuelve ErrorEnUso con lo que la usa, que cuenta dependencias. Y si
// otra fila empieza a usarla entre el conteo y el borrado, la clave foránea
// impide borrarla y el error explica qué la usa ahora.
func (s *Store) eliminarSiLibre(ctx context.Context, modelo any, id, entidad string, dependencias func(context.Context, string) (map[string]int, error)) error {
	uso, err := dependencias(ctx, id)
	if err != nil {
		return err
	}
	if len(uso) > 0 {
		return &ErrorEnUso{Entidad: entidad, Uso: uso}
	}
	result := s.db.WithContext(ctx).Delete(modelo, "id = ?", id)
	err = errSegunFilas(result)
	if !errors.Is(err, ErrReferenciaInvalida) {
		return err
	}
	// Alguien empezó a usarla mientras tanto: la base no dejó borrarla.
	if uso, errConteo := dependencias(ctx, id); errConteo == nil && len(uso) > 0 {
		return &ErrorEnUso{Entidad: entidad, Uso: uso}
	}
	return err
}

// filasQueApuntanA cuenta las filas de modelo cuya columna apunta a id y las
// nombra como la dependencia. Un mapa vacío significa que nada depende de ella.
func (s *Store) filasQueApuntanA(ctx context.Context, modelo any, columna, dependencia, id string) (map[string]int, error) {
	var conteo int64
	if err := s.db.WithContext(ctx).Model(modelo).Where(columna+" = ?", id).Count(&conteo).Error; err != nil {
		return nil, traducir(err)
	}
	if conteo == 0 {
		return map[string]int{}, nil
	}
	return map[string]int{dependencia: int(conteo)}, nil
}

// errSegunFilas convierte un resultado sin filas afectadas en ErrNoEncontrado.
func errSegunFilas(result *gorm.DB) error {
	if result.Error != nil {
		return traducir(result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrNoEncontrado
	}
	return nil
}

// traducir deja los errores de base de datos en los errores tipados del paquete.
func traducir(err error) error {
	// PostgreSQL distingue la violación de una clave foránea con RESTRICT
	// (23001) de la de una sin acción (23503), y GORM solo reconoce la segunda.
	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok && pgErr.Code == "23001" {
		return ErrReferenciaInvalida
	}
	switch {
	case errors.Is(err, gorm.ErrDuplicatedKey):
		return &ErrorDuplicado{}
	case errors.Is(err, gorm.ErrForeignKeyViolated):
		return ErrReferenciaInvalida
	default:
		return err
	}
}

// ahora devuelve la marca de tiempo que se escribe en created_at y updated_at.
func ahora() time.Time {
	return time.Now().UTC()
}

// nuevoID y las marcas de tiempo se asignan antes de la primera inserción.
func prepararParaCrear(m *domain.Modelo) {
	m.ID = domain.NuevoID()
	m.CreatedAt = ahora()
	m.UpdatedAt = m.CreatedAt
}
