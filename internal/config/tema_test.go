package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestTemaEsOscuro(t *testing.T) {
	pruebas := []struct {
		tema          Tema
		sistemaOscuro bool
		oscuro        bool
		descripcion   string
	}{
		{TemaOscuro, false, true, "oscuro con el sistema en claro"},
		{TemaOscuro, true, true, "oscuro con el sistema en oscuro"},
		{TemaClaro, true, false, "claro con el sistema en oscuro"},
		{TemaClaro, false, false, "claro con el sistema en claro"},
		{TemaSistema, true, true, "el del sistema cuando está en oscuro"},
		{TemaSistema, false, false, "el del sistema cuando está en claro"},
		{"", true, true, "sin tema vale el del sistema"},
		{"neon", false, false, "un tema desconocido vale el del sistema"},
	}
	for _, p := range pruebas {
		t.Run(p.descripcion, func(t *testing.T) {
			if oscuro := p.tema.EsOscuro(p.sistemaOscuro); oscuro != p.oscuro {
				t.Errorf("Tema(%q).EsOscuro(%v) = %v, se esperaba %v", p.tema, p.sistemaOscuro, oscuro, p.oscuro)
			}
		})
	}
}

func TestCargarNormalizaElTema(t *testing.T) {
	carpetaDePrueba(t)
	ruta, err := Ruta()
	if err != nil {
		t.Fatalf("Ruta() error = %v", err)
	}
	if err := os.MkdirAll(filepath.Dir(ruta), 0o700); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}
	const dsn = "postgres://usuario:secreto@localhost/classer"

	pruebas := []struct {
		archivo     string
		tema        Tema
		descripcion string
	}{
		{`{"database":{"dsn":"` + dsn + `"},"tema":"oscuro"}`, TemaOscuro, "el tema guardado"},
		{`{"database":{"dsn":"` + dsn + `"}}`, TemaSistema, "un archivo sin tema"},
		{`{"database":{"dsn":"` + dsn + `"},"tema":"neon"}`, TemaSistema, "un tema que no se reconoce"},
		{`{"database":{"dsn":"` + dsn + `"},"tema":null}`, TemaSistema, "un tema nulo"},
	}
	for _, p := range pruebas {
		t.Run(p.descripcion, func(t *testing.T) {
			if err := os.WriteFile(ruta, []byte(p.archivo), 0o600); err != nil {
				t.Fatalf("WriteFile() error = %v", err)
			}
			cfg, err := Cargar()
			if err != nil {
				t.Fatalf("Cargar() error = %v", err)
			}
			if cfg.Tema != p.tema {
				t.Errorf("Cargar() leyó el tema %q, se esperaba %q", cfg.Tema, p.tema)
			}
			if cfg.Database.DSN != dsn {
				t.Errorf("Cargar() perdió la conexión: leyó %q", cfg.Database.DSN)
			}
		})
	}
}
