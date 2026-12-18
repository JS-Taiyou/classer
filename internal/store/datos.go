package store

import (
	"context"
	"fmt"
	"reflect"
	"time"

	"github.com/JS-Taiyou/classer/internal/domain"
	"gorm.io/gorm"
)

// Datos reúne todas las filas de una base. Sirve para cargar datos de
// demostración de una sola vez.
type Datos struct {
	Sedes      []domain.Sede
	Aulas      []domain.Aula
	Profesores []domain.Profesor
	Materias   []domain.Materia
	Ciclos     []domain.Ciclo
	Grupos     []domain.Grupo
	Bloques    []domain.BloqueHorario
}

// HayDatos indica si la base ya tiene sedes, profesores, materias o ciclos.
func (s *Store) HayDatos(ctx context.Context) (bool, error) {
	for _, modelo := range []any{&domain.Sede{}, &domain.Profesor{}, &domain.Materia{}, &domain.Ciclo{}} {
		var conteo int64
		if err := s.db.WithContext(ctx).Model(modelo).Count(&conteo).Error; err != nil {
			return false, traducir(err)
		}
		if conteo > 0 {
			return true, nil
		}
	}
	return false, nil
}

// CargarDatos borra los datos actuales y guarda estos, en una sola transacción:
// o entra todo o no entra nada. Los ajustes globales no se tocan. Las filas sin
// identificador reciben uno nuevo, así que las referencias entre ellas se
// resuelven antes de llamar a este método.
func (s *Store) CargarDatos(ctx context.Context, datos *Datos) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// En orden inverso para no violar las claves foráneas.
		for _, tabla := range []string{"bloques_horario", "grupos", "ciclos", "materias", "profesores", "aulas", "sedes"} {
			if err := tx.Exec("DELETE FROM " + tabla).Error; err != nil {
				return traducir(err)
			}
		}
		for _, lista := range []any{
			&datos.Sedes, &datos.Aulas, &datos.Profesores, &datos.Materias,
			&datos.Ciclos, &datos.Grupos, &datos.Bloques,
		} {
			if err := insertar(tx, lista); err != nil {
				return err
			}
		}
		return nil
	})
}

// insertar guarda en orden una lista de modelos que incrustan domain.Modelo,
// asignando identificador y marcas de tiempo a las filas que no los tienen.
func insertar(tx *gorm.DB, lista any) error {
	v := reflect.ValueOf(lista).Elem()
	for i := 0; i < v.Len(); i++ {
		fila := v.Index(i)
		modelo := fila.FieldByName("Modelo")
		if !modelo.IsValid() || modelo.Kind() != reflect.Struct {
			return fmt.Errorf("la fila %d de %T no incrusta domain.Modelo", i, lista)
		}
		if modelo.FieldByName("ID").String() == "" {
			modelo.FieldByName("ID").SetString(domain.NuevoID())
		}
		if modelo.FieldByName("CreatedAt").IsZero() {
			hoy := reflect.ValueOf(time.Now().UTC())
			modelo.FieldByName("CreatedAt").Set(hoy)
			modelo.FieldByName("UpdatedAt").Set(hoy)
		}
		if err := tx.Create(fila.Addr().Interface()).Error; err != nil {
			return traducir(err)
		}
	}
	return nil
}
