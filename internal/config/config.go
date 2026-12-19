// Package config guarda la configuración local de la aplicación en un archivo
// fuera del repositorio. En Windows vive en %APPDATA%\classer y en macOS en
// ~/Library/Application Support/classer.
package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// EnvDSN es la variable de entorno que tiene prioridad sobre el archivo.
// Sirve para probar o para despliegues sin archivo de configuración.
const EnvDSN = "CLASSER_DB_DSN"

// Config es toda la configuración persistida de la aplicación.
type Config struct {
	Database struct {
		// DSN es la cadena de conexión a PostgreSQL.
		DSN string `json:"dsn"`
		// DSNPruebas es la cadena de conexión a una base de datos desechable
		// donde corren los tests de integración. Es opcional.
		DSNPruebas string `json:"dsnPruebas,omitempty"`
	} `json:"database"`
	// Tema es el aspecto de la interfaz. No es un dato de la institución sino
	// de quien usa esta instalación, igual que la conexión; y lo lee Go al
	// arrancar, para crear la ventana con ese tema.
	Tema Tema `json:"tema,omitempty"`
}

// Ruta devuelve la ruta del archivo de configuración.
func Ruta() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("no se pudo ubicar el directorio de configuración: %w", err)
	}
	return filepath.Join(dir, "classer", "config.json"), nil
}

// Cargar lee el archivo de configuración. Si no existe todavía, devuelve una
// configuración vacía sin error: la aplicación pedirá los datos de conexión.
func Cargar() (Config, error) {
	var cfg Config
	ruta, err := Ruta()
	if err != nil {
		return cfg, err
	}
	datos, err := os.ReadFile(ruta)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			cfg.Tema = cfg.Tema.Normalizada()
			return cfg, nil
		}
		return cfg, fmt.Errorf("no se pudo leer la configuración: %w", err)
	}
	if err := json.Unmarshal(datos, &cfg); err != nil {
		return Config{}, fmt.Errorf("la configuración no es un JSON válido: %w", err)
	}
	// Un archivo sin tema, o de una versión que lo escribía distinto, equivale
	// al tema del sistema.
	cfg.Tema = cfg.Tema.Normalizada()
	return cfg, nil
}

// DSNDeBaseDeDatos devuelve la cadena de conexión efectiva: primero la variable
// de entorno y, si no está definida, la del archivo.
func (c Config) DSNDeBaseDeDatos() string {
	if dsn := os.Getenv(EnvDSN); dsn != "" {
		return dsn
	}
	return c.Database.DSN
}

// Guardar escribe el archivo de configuración con permisos solo para el
// usuario actual, porque contiene la contraseña de la base de datos. Escribe en
// un archivo aparte y lo pone en su lugar: si algo falla a medias, la
// configuración anterior queda intacta.
func Guardar(c Config) error {
	ruta, err := Ruta()
	if err != nil {
		return err
	}
	directorio := filepath.Dir(ruta)
	if err := os.MkdirAll(directorio, 0o700); err != nil {
		return fmt.Errorf("no se pudo crear el directorio de configuración: %w", err)
	}
	datos, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}

	// El archivo temporal ya nace con permisos solo para el usuario.
	temporal, err := os.CreateTemp(directorio, ".config-*.tmp")
	if err != nil {
		return fmt.Errorf("no se pudo guardar la configuración: %w", err)
	}
	nombre := temporal.Name()
	defer os.Remove(nombre) // si llegó a su sitio, ya no existe y esto no hace nada
	if _, err := temporal.Write(datos); err != nil {
		_ = temporal.Close()
		return fmt.Errorf("no se pudo guardar la configuración: %w", err)
	}
	if err := temporal.Close(); err != nil {
		return fmt.Errorf("no se pudo guardar la configuración: %w", err)
	}
	if err := os.Rename(nombre, ruta); err != nil {
		return fmt.Errorf("no se pudo guardar la configuración: %w", err)
	}
	return nil
}
