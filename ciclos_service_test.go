package main

import (
	"errors"
	"strings"
	"testing"

	"github.com/JS-Taiyou/classer/internal/domain"
	"github.com/JS-Taiyou/classer/internal/scheduling"
)

// TestCicloConFechasQuePisanClases recorre el flujo de las colisiones sin
// resolver: cambiar las fechas de un ciclo se bloquea cuando deja clases del
// mismo profesor pisándose, se guarda si el usuario acepta que lo resolverá
// después, y el aviso aparece hasta que se corrige.
func TestCicloConFechasQuePisanClases(t *testing.T) {
	conexion, datos := nuevaTiendaDeServicio(t)
	ciclos := &CiclosService{conexion: conexion}
	grupos := &GruposService{conexion: conexion}
	profesores := &ProfesoresService{conexion: conexion}

	var ana domain.Profesor
	for _, profesor := range datos.Profesores {
		if profesor.Apellidos == "Torres Rangel" {
			ana = profesor
		}
	}
	// Los ciclos de demostración se distinguen por su fecha de inicio, relativa a hoy.
	hoy := domain.Hoy()
	var proximo domain.Ciclo
	for _, ciclo := range datos.Ciclos {
		if ciclo.FechaInicio == hoy.AgregarDias(23) {
			proximo = ciclo
		}
	}
	// La entrada tal como está guardada: cambiar solo el nombre no pide nada.
	entradaDe := func(ciclo domain.Ciclo) CicloEntrada {
		return CicloEntrada{Nombre: ciclo.Nombre, Duracion: string(ciclo.Duracion),
			FechaInicio: ciclo.FechaInicio.String(), FechaFin: ciclo.FechaFin.String()}
	}
	// Con estas fechas, el ciclo próximo abarca al actual. Ana da clase los
	// lunes y miércoles de 10:00 a 12:00 en los dos.
	entrada := entradaDe(proximo)
	entrada.FechaInicio = hoy.String()

	todas := func() []scheduling.Colision {
		t.Helper()
		colisiones, err := grupos.ColisionesSinResolver(t.Context())
		if err != nil {
			t.Fatalf("ColisionesSinResolver() error = %v", err)
		}
		return colisiones
	}
	tipoDeError := func(err error) (string, *ErrorAPI) {
		t.Helper()
		var api *ErrorAPI
		if !errors.As(err, &api) {
			t.Fatalf("se esperaba un ErrorAPI, vino %v", err)
		}
		return api.Tipo, api
	}
	deAnaEnLaFicha := func() []scheduling.Colision {
		t.Helper()
		ficha, err := profesores.Ficha(t.Context(), ana.ID)
		if err != nil {
			t.Fatalf("Ficha() error = %v", err)
		}
		return ficha.Colisiones
	}

	if colisiones := todas(); len(colisiones) != 0 {
		t.Fatalf("los datos de demostración no deben traer colisiones, hay %d", len(colisiones))
	}

	t.Run("sin aceptar, no se guarda", func(t *testing.T) {
		_, err := ciclos.Actualizar(t.Context(), proximo.ID, entrada)
		tipo, api := tipoDeError(err)
		if tipo != tipoColisiones {
			t.Fatalf("Actualizar() error = %s (%v), se esperaba un bloqueo por colisiones", tipo, err)
		}
		if len(api.Colisiones) == 0 || !strings.Contains(api.Mensaje, "se pisan") {
			t.Fatalf("el bloqueo no explica el problema: %q, colisiones = %+v", api.Mensaje, api.Colisiones)
		}
		// Todas tienen una clase de un grupo del ciclo que se movió.
		for _, colision := range api.Colisiones {
			delCiclo := false
			for _, clase := range colision.Clases {
				delCiclo = delCiclo || clase.CicloID == proximo.ID
			}
			if !delCiclo {
				t.Errorf("hay una colisión que no viene del ciclo que se movió: %+v", colision)
			}
		}
		guardado, err := ciclos.Listar(t.Context())
		if err != nil {
			t.Fatalf("Listar() error = %v", err)
		}
		for _, ciclo := range guardado {
			if ciclo.Ciclo.ID == proximo.ID && ciclo.Ciclo.FechaInicio != proximo.FechaInicio {
				t.Error("el ciclo se guardó aunque el usuario no aceptó las colisiones")
			}
		}
		if colisiones := todas(); len(colisiones) != 0 {
			t.Errorf("al no guardarse no puede haber colisiones, hay %d", len(colisiones))
		}
	})

	t.Run("al aceptar se guarda y queda el aviso", func(t *testing.T) {
		aceptada := entrada
		aceptada.AceptarColisiones = true
		if _, err := ciclos.Actualizar(t.Context(), proximo.ID, aceptada); err != nil {
			t.Fatalf("Actualizar() aceptando las colisiones error = %v", err)
		}
		colisiones := todas()
		if len(colisiones) == 0 {
			t.Fatal("al aceptar, las colisiones deben quedar como sin resolver")
		}
		// Lo que avisa la consulta global es lo mismo que la ficha del profesor.
		var deAna []scheduling.Colision
		for _, colision := range colisiones {
			if colision.ProfesorID == ana.ID {
				deAna = append(deAna, colision)
			}
		}
		if len(deAna) != 2 {
			t.Fatalf("Ana debe tener dos colisiones (lunes y miércoles), tiene %d: %+v", len(deAna), deAna)
		}
		for _, colision := range deAna {
			if len(colision.Clases) != 2 {
				t.Fatalf("cada colisión de Ana tiene dos clases: %+v", colision)
			}
			if colision.DiaSemana != 1 && colision.DiaSemana != 3 {
				t.Errorf("la colisión de Ana cae en un día inesperado: %+v", colision)
			}
			nombres := colision.Clases[0].GrupoNombre + " + " + colision.Clases[1].GrupoNombre
			if nombres != "Inglés Básico – G1 + Inglés Intermedio – G1" {
				t.Errorf("la colisión de Ana no nombra las clases que se pisan: %s", nombres)
			}
		}
		if ficha := deAnaEnLaFicha(); len(ficha) != len(deAna) {
			t.Errorf("la ficha de Ana trae %d colisiones y el aviso general %d", len(ficha), len(deAna))
		}
	})

	t.Run("cambiar solo el nombre no vuelve a pedir aceptación", func(t *testing.T) {
		soloNombre := entrada
		soloNombre.Nombre = proximo.Nombre + " revisado"
		if _, err := ciclos.Actualizar(t.Context(), proximo.ID, soloNombre); err != nil {
			t.Fatalf("Actualizar() sin tocar las fechas error = %v", err)
		}
	})

	t.Run("al corregir las fechas el aviso desaparece", func(t *testing.T) {
		// Las fechas de antes no pisaban nada: se guarda sin pedir aceptación.
		if _, err := ciclos.Actualizar(t.Context(), proximo.ID, entradaDe(proximo)); err != nil {
			t.Fatalf("Actualizar() con las fechas originales error = %v", err)
		}
		if colisiones := todas(); len(colisiones) != 0 {
			t.Errorf("con las fechas corregidas no debe quedar ninguna colisión, hay %d", len(colisiones))
		}
		if ficha := deAnaEnLaFicha(); len(ficha) != 0 {
			t.Errorf("la ficha de Ana todavía trae colisiones: %+v", ficha)
		}
	})

	t.Run("un ciclo que ya no existe", func(t *testing.T) {
		_, err := ciclos.Actualizar(t.Context(), "no-existe", entrada)
		tipo, _ := tipoDeError(err)
		if tipo != tipoNoEncontrado {
			t.Errorf("Actualizar() de un ciclo inexistente error = %s (%v), se esperaba noEncontrado", tipo, err)
		}
	})
}

// TestCambiarFechasSinChoques comprueba que mover un ciclo que no deja nada
// pisado se guarda sin pedir aceptación, aunque el ciclo tenga grupos.
func TestCambiarFechasSinChoques(t *testing.T) {
	conexion, datos := nuevaTiendaDeServicio(t)
	ciclos := &CiclosService{conexion: conexion}
	hoy := domain.Hoy()
	var anterior domain.Ciclo
	for _, ciclo := range datos.Ciclos {
		if ciclo.FechaInicio == hoy.AgregarDias(-45) {
			anterior = ciclo
		}
	}
	// Un día más de duración, sin tocar ningún otro ciclo.
	entrada := CicloEntrada{Nombre: anterior.Nombre, Duracion: string(anterior.Duracion),
		FechaInicio: anterior.FechaInicio.String(), FechaFin: anterior.FechaFin.AgregarDias(1).String()}
	guardado, err := ciclos.Actualizar(t.Context(), anterior.ID, entrada)
	if err != nil {
		t.Fatalf("Actualizar() error = %v", err)
	}
	if guardado.FechaFin != anterior.FechaFin.AgregarDias(1) {
		t.Errorf("el ciclo no quedó con la fecha nueva: %+v", guardado)
	}
}
