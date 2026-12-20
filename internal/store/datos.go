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
	Sedes          []domain.Sede
	Aulas          []domain.Aula
	Profesores     []domain.Profesor
	Disponibilidad []domain.Disponibilidad
	Materias       []domain.Materia
	Ciclos         []domain.Ciclo
	Grupos         []domain.Grupo
	Bloques        []domain.BloqueHorario
}

// tablasDeDatos son las tablas con datos de la institución, en el orden en que
// se vacían: primero las que refieren a otras, para no violar las claves foráneas.
var tablasDeDatos = [...]string{"bloques_horario", "grupos", "disponibilidad", "ciclos", "materias", "profesores", "aulas", "sedes"}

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

// ConfirmacionDeVaciar es la palabra que exigen las herramientas que vacían la
// base (el comando cmd/vaciar y la API): que se borre todo no debe salir de un
// «sí» dado sin leer.
const ConfirmacionDeVaciar = "borrar"

// Conteo dice cuántas filas hay en cada tabla de datos, por nombre de tabla.
func (s *Store) Conteo(ctx context.Context) (map[string]int64, error) {
	conteo := make(map[string]int64, len(tablasDeDatos))
	for _, tabla := range tablasDeDatos {
		var filas int64
		if err := s.db.WithContext(ctx).Table(tabla).Count(&filas).Error; err != nil {
			return nil, traducir(err)
		}
		conteo[tabla] = filas
	}
	return conteo, nil
}

// Vaciar borra todos los datos de la base en una sola transacción y devuelve
// cuántas filas quitó de cada tabla. El esquema queda intacto: la base queda
// como recién migrada, lista para capturar datos reales. Los ajustes globales
// no se tocan: son configuración de la institución, no datos.
func (s *Store) Vaciar(ctx context.Context) (map[string]int64, error) {
	borrado := make(map[string]int64, len(tablasDeDatos))
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, tabla := range tablasDeDatos {
			filas, err := borrarTabla(tx, tabla)
			if err != nil {
				return err
			}
			borrado[tabla] = filas
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return borrado, nil
}

// borrarTabla quita todas las filas de una tabla y devuelve cuántas eran.
func borrarTabla(tx *gorm.DB, tabla string) (int64, error) {
	resultado := tx.Exec("DELETE FROM " + tabla)
	if resultado.Error != nil {
		return 0, traducir(resultado.Error)
	}
	return resultado.RowsAffected, nil
}

// CargarDatos borra los datos actuales y guarda estos, en una sola transacción:
// o entra todo o no entra nada. Los ajustes globales no se tocan. Las filas sin
// identificador reciben uno nuevo, así que las referencias entre ellas se
// resuelven antes de llamar a este método.
func (s *Store) CargarDatos(ctx context.Context, datos *Datos) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, tabla := range tablasDeDatos {
			if _, err := borrarTabla(tx, tabla); err != nil {
				return err
			}
		}
		for _, lista := range []any{
			&datos.Sedes, &datos.Aulas, &datos.Profesores, &datos.Disponibilidad, &datos.Materias,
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
