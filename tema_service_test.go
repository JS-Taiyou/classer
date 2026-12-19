package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/JS-Taiyou/classer/internal/config"
)

// configuracionDePrueba apunta el archivo de configuración a una carpeta
// temporal, para que los tests no toquen el del usuario.
func configuracionDePrueba(t *testing.T) {
	t.Helper()
	// os.UserConfigDir mira APPDATA en Windows, XDG_CONFIG_HOME o HOME en Unix.
	if runtime.GOOS == "windows" {
		t.Setenv("APPDATA", t.TempDir())
		return
	}
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
}

func TestTemaSeGuardaSinPerderLaConexion(t *testing.T) {
	configuracionDePrueba(t)
	s := &TemaService{}
	ctx := context.Background()

	// Sin archivo todavía manda el tema del sistema.
	if tema := s.Obtener(ctx); tema != config.TemaSistema {
		t.Fatalf("sin archivo el tema es %q, se esperaba el del sistema", tema)
	}

	const dsn = "postgres://usuario:secreto@localhost/classer"
	guardada := config.Config{}
	guardada.Database.DSN = dsn
	if err := config.Guardar(guardada); err != nil {
		t.Fatalf("config.Guardar() error = %v", err)
	}

	tema, err := s.Guardar(ctx, config.TemaOscuro)
	if err != nil {
		t.Fatalf("Guardar() error = %v", err)
	}
	if tema != config.TemaOscuro {
		t.Errorf("Guardar() devolvió %q, se esperaba oscuro", tema)
	}
	cfg, err := config.Cargar()
	if err != nil {
		t.Fatalf("config.Cargar() error = %v", err)
	}
	if cfg.Tema != config.TemaOscuro {
		t.Errorf("el archivo quedó con el tema %q, se esperaba oscuro", cfg.Tema)
	}
	if cfg.Database.DSN != dsn {
		t.Errorf("cambiar el tema perdió la conexión: el archivo quedó con %q", cfg.Database.DSN)
	}
	if tema := s.Obtener(ctx); tema != config.TemaOscuro {
		t.Errorf("después de guardar, Obtener() devolvió %q, se esperaba oscuro", tema)
	}

	// Un tema que no existe no se guarda, y el que había sigue ahí.
	_, err = s.Guardar(ctx, "neon")
	api, ok := errors.AsType[*ErrorAPI](err)
	if !ok || api.Tipo != tipoValidacion {
		t.Fatalf("Guardar() con un tema que no existe devolvió %v, se esperaba un error de validación", err)
	}
	if tema := s.Obtener(ctx); tema != config.TemaOscuro {
		t.Errorf("tras el intento fallido el tema es %q, se esperaba que siguiera oscuro", tema)
	}
}

func TestTemaNoReemplazaUnaConfiguracionIlegible(t *testing.T) {
	configuracionDePrueba(t)
	ruta, err := config.Ruta()
	if err != nil {
		t.Fatalf("config.Ruta() error = %v", err)
	}
	if err := os.MkdirAll(filepath.Dir(ruta), 0o700); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}
	const corrupto = `{"database": {"dsn": "postgres://usuario:secreto@localhost/classer"`
	if err := os.WriteFile(ruta, []byte(corrupto), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	// Ahí puede estar la única copia de la conexión: guardar el tema no puede
	// reemplazar el archivo por uno limpio.
	if _, err := (&TemaService{}).Guardar(context.Background(), config.TemaClaro); err == nil {
		t.Fatal("Guardar() con la configuración ilegible no dio error")
	} else if api, ok := errors.AsType[*ErrorAPI](err); !ok || api.Tipo != tipoInterno {
		t.Fatalf("Guardar() con la configuración ilegible devolvió %v, se esperaba un error interno", err)
	}
	datos, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	if string(datos) != corrupto {
		t.Errorf("Guardar() cambió el archivo ilegible: ahora dice %q", datos)
	}

	// Tampoco impide abrir la aplicación: se sigue con el tema del sistema.
	if tema := (&TemaService{}).Obtener(context.Background()); tema != config.TemaSistema {
		t.Errorf("con la configuración ilegible el tema es %q, se esperaba el del sistema", tema)
	}
}
