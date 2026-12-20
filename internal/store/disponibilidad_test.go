package store

import (
	"context"
	"errors"
	"reflect"
	"strconv"
	"testing"

	"github.com/JS-Taiyou/classer/internal/domain"
)

// franja arma una franja de disponibilidad sin identificador, como la que
// guarda GuardarDisponibilidad.
func franja(sedeID string, diaSemana, inicioMin, finMin int) domain.Disponibilidad {
	return domain.Disponibilidad{SedeID: sedeID, DiaSemana: diaSemana, InicioMin: inicioMin, FinMin: finMin}
}

// tramosDe nombra las franjas leídas como "día:inicio-fin", en el orden en que
// se leen, para compararlas.
func tramosDe(filas []domain.Disponibilidad) string {
	tramos := ""
	for _, fila := range filas {
		if tramos != "" {
			tramos += "|"
		}
		tramos += strconv.Itoa(fila.DiaSemana) + ":" + strconv.Itoa(fila.InicioMin) + "-" + strconv.Itoa(fila.FinMin)
	}
	return tramos
}

func TestDisponibilidad(t *testing.T) {
	st := tiendaDePrueba(t)
	ctx := context.Background()

	datos := datosDePrueba()
	if err := st.CargarDatos(ctx, &datos); err != nil {
		t.Fatalf("CargarDatos() error = %v", err)
	}
	ana, felipe := datos.Profesores[0], datos.Profesores[1]
	centro, valle := datos.Sedes[0], datos.Sedes[1]

	t.Run("lo que viene en los datos se lee por día y por hora de inicio", func(t *testing.T) {
		filas, err := st.DisponibilidadDeProfesor(ctx, ana.ID)
		if err != nil || tramosDe(filas) != "1:600-720|3:600-720" {
			t.Errorf("DisponibilidadDeProfesor(ana) = (%v, %v)", tramosDe(filas), err)
		}
	})

	t.Run("sin disponibilidad capturada, la lista viene vacía", func(t *testing.T) {
		filas, err := st.DisponibilidadDeProfesor(ctx, felipe.ID)
		if err != nil || len(filas) != 0 {
			t.Errorf("DisponibilidadDeProfesor(felipe) = (%+v, %v), se esperaba vacía", filas, err)
		}
	})

	t.Run("guardar reemplaza toda la del profesor", func(t *testing.T) {
		nuevas := []domain.Disponibilidad{
			// Desordenadas y pisándose en otra sede: se guardan tal cual.
			franja(valle.ID, 2, 480, 600), franja(centro.ID, 2, 480, 600), franja(centro.ID, 1, 420, 600),
		}
		if err := st.GuardarDisponibilidad(ctx, ana.ID, nuevas); err != nil {
			t.Fatalf("GuardarDisponibilidad() error = %v", err)
		}
		filas, err := st.DisponibilidadDeProfesor(ctx, ana.ID)
		// Se listan por día y por hora: la de la otra sede, entremedio.
		if err != nil || tramosDe(filas) != "1:420-600|2:480-600|2:480-600" {
			t.Errorf("tras guardar = (%v, %v)", tramosDe(filas), err)
		}
		if filas[0].ProfesorID != ana.ID || filas[0].ID == "" {
			t.Errorf("las filas no traen profesor ni identificador: %+v", filas[0])
		}

		// Guardar sin franjas la quita toda: el profesor vuelve a no tener restricciones.
		if err := st.GuardarDisponibilidad(ctx, ana.ID, nil); err != nil {
			t.Fatalf("GuardarDisponibilidad(sin franjas) error = %v", err)
		}
		if filas, err := st.DisponibilidadDeProfesor(ctx, ana.ID); err != nil || len(filas) != 0 {
			t.Errorf("tras guardar sin franjas quedan %+v (err %v)", filas, err)
		}
	})

	t.Run("no se guarda contra una sede o un profesor que no existen", func(t *testing.T) {
		if err := st.GuardarDisponibilidad(ctx, ana.ID, []domain.Disponibilidad{franja("no-existe", 1, 420, 600)}); !errors.Is(err, ErrReferenciaInvalida) {
			t.Errorf("con una sede que no existe dio %v, se esperaba ErrReferenciaInvalida", err)
		}
		if err := st.GuardarDisponibilidad(ctx, "no-existe", []domain.Disponibilidad{franja(centro.ID, 1, 420, 600)}); !errors.Is(err, ErrNoEncontrado) {
			t.Errorf("con un profesor que no existe dio %v, se esperaba ErrNoEncontrado", err)
		}
		// Y en ninguno de los dos casos se tocó lo que había.
		if filas, err := st.DisponibilidadDeProfesor(ctx, ana.ID); err != nil || len(filas) != 0 {
			t.Errorf("un guardado fallido dejó franjas: %+v (err %v)", filas, err)
		}
	})

	t.Run("la base es la última línea de defensa", func(t *testing.T) {
		igual := []domain.Disponibilidad{franja(centro.ID, 1, 420, 600), franja(centro.ID, 1, 420, 600)}
		if err := st.GuardarDisponibilidad(ctx, felipe.ID, igual); err == nil {
			t.Error("la base aceptó dos franjas iguales")
		}
		if err := st.GuardarDisponibilidad(ctx, felipe.ID, []domain.Disponibilidad{franja(centro.ID, 1, 600, 420)}); err == nil {
			t.Error("la base aceptó una franja que termina antes de empezar")
		}
		if err := st.GuardarDisponibilidad(ctx, felipe.ID, []domain.Disponibilidad{franja(centro.ID, 8, 420, 600)}); err == nil {
			t.Error("la base aceptó una franja del día 8")
		}
	})

	t.Run("las sedes con disponibilidad, por profesor", func(t *testing.T) {
		paraFelipe := []domain.Disponibilidad{franja(centro.ID, 5, 480, 720), franja(valle.ID, 6, 480, 720), franja(valle.ID, 7, 480, 600)}
		if err := st.GuardarDisponibilidad(ctx, felipe.ID, paraFelipe); err != nil {
			t.Fatalf("GuardarDisponibilidad(felipe) error = %v", err)
		}
		sedes, err := st.SedesConDisponibilidad(ctx, []string{ana.ID, felipe.ID})
		if err != nil {
			t.Fatalf("SedesConDisponibilidad() error = %v", err)
		}
		// Ana no aparece: no tiene capturada ninguna. De Felipe, cada sede una vez.
		esperado := map[string][]string{felipe.ID: {centro.ID, valle.ID}}
		if !reflect.DeepEqual(sedes, esperado) {
			t.Errorf("SedesConDisponibilidad() = %v, se esperaba %v", sedes, esperado)
		}
		if vacio, err := st.SedesConDisponibilidad(ctx, nil); err != nil || len(vacio) != 0 {
			t.Errorf("SedesConDisponibilidad(sin profesores) = (%v, %v)", vacio, err)
		}
	})

	t.Run("borrar al profesor o a la sede se lleva su disponibilidad", func(t *testing.T) {
		if err := st.GuardarDisponibilidad(ctx, felipe.ID, []domain.Disponibilidad{franja(centro.ID, 1, 420, 600)}); err != nil {
			t.Fatalf("GuardarDisponibilidad() error = %v", err)
		}
		// Felipe no tiene grupos: se puede borrar, y su disponibilidad va con él.
		if err := st.EliminarProfesor(ctx, felipe.ID); err != nil {
			t.Fatalf("EliminarProfesor() error = %v", err)
		}
		var filas int64
		if err := st.db.Model(&domain.Disponibilidad{}).Count(&filas).Error; err != nil || filas != 0 {
			t.Errorf("tras borrar al profesor quedan %d franjas (err %v)", filas, err)
		}

		// Una sede sin nada más: su disponibilidad también desaparece con ella.
		sur := nuevaSede(t, st, "Sede Sur")
		if err := st.GuardarDisponibilidad(ctx, ana.ID, []domain.Disponibilidad{franja(sur.ID, 1, 420, 600)}); err != nil {
			t.Fatalf("GuardarDisponibilidad() error = %v", err)
		}
		if err := st.EliminarSede(ctx, sur.ID); err != nil {
			t.Fatalf("EliminarSede() error = %v", err)
		}
		if err := st.db.Model(&domain.Disponibilidad{}).Count(&filas).Error; err != nil || filas != 0 {
			t.Errorf("tras borrar la sede quedan %d franjas (err %v)", filas, err)
		}
	})
}
