package main

import (
	"bytes"
	"context"
	"fmt"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/JS-Taiyou/classer/internal/config"
	"github.com/JS-Taiyou/classer/internal/domain"
	"github.com/JS-Taiyou/classer/internal/seed"
	"github.com/JS-Taiyou/classer/internal/store"
	"github.com/JS-Taiyou/classer/internal/store/storetest"
)

func TestResumen(t *testing.T) {
	pruebas := []struct {
		conteo      map[string]int64
		esperado    string
		descripcion string
	}{
		{map[string]int64{"sedes": 1}, "1 sede", "una sola fila, en singular"},
		{map[string]int64{"sedes": 3, "aulas": 6, "grupos": 20}, "3 sedes, 6 aulas y 20 grupos", "varias tablas, en el orden de la lista"},
		{map[string]int64{"sedes": 2, "grupos": 0, "bloques_horario": 5}, "2 sedes y 5 bloques de horario", "las tablas vacías no se mencionan"},
		{map[string]int64{"nueva_tabla": 4, "sedes": 1}, "1 sede y 4 nueva_tabla", "una tabla sin nombre propio se muestra con su nombre"},
		{map[string]int64{}, "nada", "sin filas"},
	}
	for _, p := range pruebas {
		t.Run(p.descripcion, func(t *testing.T) {
			if got := resumen(p.conteo); got != p.esperado {
				t.Errorf("resumen(%v) = %q, se esperaba %q", p.conteo, got, p.esperado)
			}
		})
	}
}

func TestConfirmar(t *testing.T) {
	pruebas := []struct {
		entrada     string
		confirma    bool
		descripcion string
	}{
		{"borrar\n", true, "la palabra exacta"},
		{"  BORRAR  \n", true, "la palabra con espacios y mayúsculas"},
		{"borrar", true, "la palabra sin salto de línea al final"},
		{"si\n", false, "un sí"},
		{"borrar todo\n", false, "cualquier otra cosa"},
		{"", false, "un fin de archivo"},
		{"\n", false, "una línea vacía"},
	}
	for _, p := range pruebas {
		t.Run(p.descripcion, func(t *testing.T) {
			var salida bytes.Buffer
			if got := confirmar(strings.NewReader(p.entrada), &salida); got != p.confirma {
				t.Errorf("confirmar(%q) = %v, se esperaba %v", p.entrada, got, p.confirma)
			}
			if !strings.Contains(salida.String(), "«borrar»") {
				t.Errorf("confirmar() no dijo qué escribir: %q", salida.String())
			}
		})
	}
}

// cargarDemo deja la institución de demostración en la base de pruebas y
// devuelve su tienda y su cadena de conexión.
func cargarDemo(t *testing.T) (*store.Store, string, store.Datos) {
	t.Helper()
	dsn := storetest.DSNDePruebas(t)
	// Cinturón de seguridad: el comando borra todo, así que la base debe
	// declarar que es de pruebas.
	if !storetest.EsBaseDePruebas(dsn) {
		t.Fatalf("la base de datos de pruebas debe terminar en \"test\"")
	}
	storetest.Reservar(t, dsn)

	st, err := store.Abrir(dsn)
	if err != nil {
		t.Fatalf("Abrir() error = %v", err)
	}
	t.Cleanup(func() { _ = st.Cerrar() })
	if err := st.Migrar(); err != nil {
		t.Fatalf("Migrar() error = %v", err)
	}
	demo := seed.Datos(domain.Hoy())
	if err := st.CargarDatos(context.Background(), &demo); err != nil {
		t.Fatalf("CargarDatos() error = %v", err)
	}
	return st, dsn, demo
}

func TestEjecutar(t *testing.T) {
	st, dsn, demo := cargarDemo(t)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	// El comando dice contra qué base va, pero nunca con la contraseña.
	donde := config.DescripcionDeBase(dsn)
	u, err := url.Parse(dsn)
	if err != nil {
		t.Fatalf("url.Parse() error = %v", err)
	}
	contraseña, _ := u.User.Password()

	var salida, errores bytes.Buffer
	filas := func() int64 {
		t.Helper()
		conteo, err := st.Conteo(ctx)
		if err != nil {
			t.Fatalf("Conteo() error = %v", err)
		}
		return total(conteo)
	}
	revisarSalida := func() string {
		t.Helper()
		if contraseña != "" && (strings.Contains(salida.String(), contraseña) || strings.Contains(errores.String(), contraseña)) {
			t.Fatalf("el comando reveló la contraseña:\n%s%s", salida.String(), errores.String())
		}
		return salida.String()
	}

	t.Run("sin la palabra de confirmación no borra nada", func(t *testing.T) {
		salida.Reset()
		errores.Reset()
		if codigo := ejecutar(dsn, false, strings.NewReader("si\n"), &salida, &errores); codigo != 1 {
			t.Fatalf("ejecutar() sin confirmar devolvió %d, se esperaba 1", codigo)
		}
		texto := revisarSalida()
		if !strings.Contains(texto, "Se borrará TODO de "+donde) {
			t.Errorf("el aviso no dice contra qué base va: %q", texto)
		}
		if !strings.Contains(texto, fmt.Sprintf("%d sedes", len(demo.Sedes))) {
			t.Errorf("el aviso no dice cuánto va a borrar: %q", texto)
		}
		if !strings.Contains(texto, "No se borró nada") || errores.Len() > 0 {
			t.Errorf("salida = %q, errores = %q", texto, errores.String())
		}
		if quedan := filas(); quedan == 0 {
			t.Error("borró la base sin la confirmación")
		}
	})

	t.Run("con -si vacía la base y dice qué borró", func(t *testing.T) {
		salida.Reset()
		errores.Reset()
		if codigo := ejecutar(dsn, true, strings.NewReader(""), &salida, &errores); codigo != 0 {
			t.Fatalf("ejecutar(-si) devolvió %d: %s", codigo, errores.String())
		}
		texto := revisarSalida()
		if !strings.Contains(texto, fmt.Sprintf("Base vacía: se borraron %d sedes", len(demo.Sedes))) {
			t.Errorf("salida = %q, se esperaba el recuento de lo borrado", texto)
		}
		if quedan := filas(); quedan != 0 {
			t.Errorf("tras vaciar quedan %d filas", quedan)
		}
	})

	t.Run("con la palabra escrita también vacía", func(t *testing.T) {
		otra := seed.Datos(domain.Hoy())
		if err := st.CargarDatos(ctx, &otra); err != nil {
			t.Fatalf("CargarDatos() error = %v", err)
		}
		salida.Reset()
		errores.Reset()
		if codigo := ejecutar(dsn, false, strings.NewReader("borrar\n"), &salida, &errores); codigo != 0 {
			t.Fatalf("ejecutar(confirmado) devolvió %d: %s", codigo, errores.String())
		}
		revisarSalida()
		if quedan := filas(); quedan != 0 {
			t.Errorf("tras confirmar quedan %d filas", quedan)
		}
	})

	t.Run("en una base vacía no hay nada que preguntar", func(t *testing.T) {
		salida.Reset()
		errores.Reset()
		if codigo := ejecutar(dsn, false, strings.NewReader(""), &salida, &errores); codigo != 0 || errores.Len() > 0 {
			t.Fatalf("ejecutar() en base vacía devolvió %d: %s", codigo, errores.String())
		}
		texto := revisarSalida()
		if !strings.Contains(texto, "ya está vacía") || strings.Contains(texto, "confirmar") {
			t.Errorf("salida = %q: no debe preguntar si no hay nada que borrar", texto)
		}
	})
}
