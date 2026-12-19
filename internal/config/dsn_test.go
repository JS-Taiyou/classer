package config

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestDescripcionDeBase(t *testing.T) {
	pruebas := []struct {
		dsn         string
		descripcion string
		caso        string
	}{
		{"postgres://classer_app:secreto@localhost:5432/classer?sslmode=disable",
			"la base classer en localhost:5432 con el usuario classer_app", "una URL"},
		{"postgresql://usuario:secreto@db.escuela.edu:5432/classer_test?sslmode=require",
			"la base classer_test en db.escuela.edu:5432 con el usuario usuario", "una URL con otro esquema"},
		{"host=localhost port=5432 user=classer_app password=secreto dbname=classer sslmode=disable",
			"la base classer en localhost con el usuario classer_app", "pares clave=valor"},
		{"host=/var/run/postgresql dbname='classer_test' user=classer_app",
			"la base classer_test en /var/run/postgresql con el usuario classer_app", "un valor entre comillas"},
		{"postgres://localhost/classer", "la base classer en localhost", "una URL sin usuario"},
		{"", "la base configurada", "una cadena vacía"},
		{"cualquier cosa", "la base configurada", "una cadena que no se entiende"},
	}
	for _, p := range pruebas {
		t.Run(p.caso, func(t *testing.T) {
			got := DescripcionDeBase(p.dsn)
			if got != p.descripcion {
				t.Errorf("DescripcionDeBase(%q) = %q, se esperaba %q", p.dsn, got, p.descripcion)
			}
			// Nunca lleva la contraseña.
			if strings.Contains(got, "secreto") {
				t.Errorf("DescripcionDeBase(%q) reveló la contraseña: %q", p.dsn, got)
			}
		})
	}
}

func TestDSNDeAplicacion(t *testing.T) {
	// El directorio de configuración apunta a una carpeta temporal.
	if runtime.GOOS == "windows" {
		t.Setenv("APPDATA", t.TempDir())
	} else {
		t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	}
	t.Setenv(EnvDSN, "")

	// Sin archivo y sin -dsn, no hay base.
	dsn, err := DSNDeAplicacion("  ")
	if err != nil || dsn != "" {
		t.Fatalf("DSNDeAplicacion() sin configuración = (%q, %v), se esperaba vacío y sin error", dsn, err)
	}

	// La que recibe manda sobre la configurada.
	if dsn, err := DSNDeAplicacion("postgres://otro@localhost/otra"); err != nil || dsn != "postgres://otro@localhost/otra" {
		t.Fatalf("DSNDeAplicacion(-dsn) = (%q, %v)", dsn, err)
	}

	// Sin -dsn usa la del archivo, y la variable de entorno tiene prioridad.
	cfg := Config{}
	cfg.Database.DSN = "postgres://del-archivo@localhost/classer"
	if err := Guardar(cfg); err != nil {
		t.Fatalf("Guardar() error = %v", err)
	}
	if dsn, err := DSNDeAplicacion(""); err != nil || dsn != cfg.Database.DSN {
		t.Fatalf("DSNDeAplicacion() con archivo = (%q, %v)", dsn, err)
	}
	t.Setenv(EnvDSN, "postgres://del-entorno@localhost/classer")
	if dsn, err := DSNDeAplicacion(""); err != nil || dsn != "postgres://del-entorno@localhost/classer" {
		t.Fatalf("DSNDeAplicacion() con la variable de entorno = (%q, %v)", dsn, err)
	}

	// Un archivo corrupto se reporta, y no se inventa una conexión.
	ruta, err := Ruta()
	if err != nil {
		t.Fatalf("Ruta() error = %v", err)
	}
	if err := os.MkdirAll(filepath.Dir(ruta), 0o700); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}
	if err := os.WriteFile(ruta, []byte("{corrupto"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	if dsn, err := DSNDeAplicacion(""); err == nil || dsn != "" {
		t.Fatalf("DSNDeAplicacion() con el archivo corrupto = (%q, %v), se esperaba un error", dsn, err)
	}
}
