package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// carpetaDePrueba apunta el directorio de configuración del usuario a una
// carpeta temporal, que es de donde sale la ruta del archivo.
func carpetaDePrueba(t *testing.T) {
	t.Helper()
	// os.UserConfigDir mira APPDATA en Windows, XDG_CONFIG_HOME o HOME en Unix.
	if runtime.GOOS == "windows" {
		t.Setenv("APPDATA", t.TempDir())
		return
	}
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
}

func TestGuardarYCargar(t *testing.T) {
	carpetaDePrueba(t)

	guardada := Config{}
	guardada.Database.DSN = "postgres://usuario:secreto@localhost/classer"
	guardada.Database.DSNPruebas = "postgres://usuario:secreto@localhost/classer_test"
	if err := Guardar(guardada); err != nil {
		t.Fatalf("Guardar() error = %v", err)
	}

	leida, err := Cargar()
	if err != nil {
		t.Fatalf("Cargar() error = %v", err)
	}
	if leida.Database.DSN != guardada.Database.DSN || leida.Database.DSNPruebas != guardada.Database.DSNPruebas {
		t.Errorf("Cargar() leyó %+v, se esperaba %+v", leida.Database, guardada.Database)
	}

	ruta, err := Ruta()
	if err != nil {
		t.Fatalf("Ruta() error = %v", err)
	}
	// Solo el usuario puede leerlo: lleva la contraseña.
	info, err := os.Stat(ruta)
	if err != nil {
		t.Fatalf("Stat() error = %v", err)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
		t.Errorf("el archivo de configuración tiene permisos %v, se esperaban -rw-------", info.Mode().Perm())
	}

	// Guardar de nuevo reemplaza el archivo y no deja temporales a medias.
	otra := Config{}
	otra.Database.DSN = "postgres://otro@localhost/classer"
	if err := Guardar(otra); err != nil {
		t.Fatalf("Guardar() por segunda vez error = %v", err)
	}
	entradas, err := os.ReadDir(filepath.Dir(ruta))
	if err != nil {
		t.Fatalf("ReadDir() error = %v", err)
	}
	if len(entradas) != 1 || entradas[0].Name() != filepath.Base(ruta) {
		nombres := make([]string, len(entradas))
		for i, entrada := range entradas {
			nombres[i] = entrada.Name()
		}
		t.Errorf("quedaron archivos en el directorio de configuración: %v", nombres)
	}
	leida, err = Cargar()
	if err != nil || leida.Database.DSN != otra.Database.DSN {
		t.Errorf("Cargar() después de reemplazar = (%+v, %v)", leida.Database, err)
	}

	// Lo guardado es el JSON esperado, con la contraseña tal cual.
	datos, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	var plano struct {
		Database struct {
			DSN string `json:"dsn"`
		} `json:"database"`
	}
	if err := json.Unmarshal(datos, &plano); err != nil || plano.Database.DSN != otra.Database.DSN {
		t.Errorf("el archivo guarda %q, se esperaba el DSN %q (error %v)", datos, otra.Database.DSN, err)
	}
}

func TestCargarSinArchivo(t *testing.T) {
	carpetaDePrueba(t)
	cfg, err := Cargar()
	if err != nil {
		t.Fatalf("Cargar() sin archivo error = %v", err)
	}
	if cfg.DSNDeBaseDeDatos() != "" {
		t.Errorf("sin archivo ni variable de entorno el DSN es %q, se esperaba vacío", cfg.DSNDeBaseDeDatos())
	}
	// La variable de entorno manda sobre el archivo.
	t.Setenv(EnvDSN, "postgres://del-entorno@localhost/classer")
	cfg, err = Cargar()
	if err != nil || cfg.DSNDeBaseDeDatos() != "postgres://del-entorno@localhost/classer" {
		t.Errorf("DSNDeBaseDeDatos() con la variable de entorno = %q (error %v)", cfg.DSNDeBaseDeDatos(), err)
	}
}
