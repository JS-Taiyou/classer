package main

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/JS-Taiyou/classer/internal/config"
	"github.com/JS-Taiyou/classer/internal/domain"
	"github.com/JS-Taiyou/classer/internal/store"
)

// AppService expone el estado general de la aplicación a la interfaz: sobre
// todo la conexión a la base de datos.
type AppService struct {
	conexion *conexion
}

// EstadoConexion describe cómo está la base de datos desde el punto de vista
// del usuario.
type EstadoConexion struct {
	// Configurada indica si hay una cadena de conexión guardada.
	Configurada bool `json:"configurada"`
	// Conectada indica si la tienda está abierta y responde.
	Conectada bool `json:"conectada"`
	// Detalle es la versión del servidor cuando todo va bien, o el motivo del fallo.
	Detalle string `json:"detalle"`
	// Dsn es la cadena de conexión guardada, para que la pantalla de conexión
	// la muestre y el usuario solo tenga que corregirla.
	Dsn string `json:"dsn,omitempty"`
	// RutaConfig es dónde vive el archivo de configuración local.
	RutaConfig string `json:"rutaConfig"`
}

// Estado informa la situación actual de la conexión.
func (a *AppService) Estado() EstadoConexion {
	estado := EstadoConexion{}
	if ruta, err := config.Ruta(); err == nil {
		estado.RutaConfig = ruta
	}
	cfg, err := config.Cargar()
	if err != nil {
		estado.Detalle = err.Error()
		return estado
	}
	estado.Configurada = strings.TrimSpace(cfg.DSNDeBaseDeDatos()) != ""
	estado.Dsn = cfg.DSNDeBaseDeDatos()

	st := a.conexion.obtener()
	if st == nil {
		if estado.Configurada {
			estado.Detalle = "No se pudo conectar con la base de datos configurada."
		} else {
			estado.Detalle = "Todavía no se ha configurado la base de datos."
		}
		return estado
	}

	ctx, cancel := contextoDeLlamada()
	defer cancel()
	version, err := st.VersionDelMotor(ctx)
	if err != nil {
		estado.Detalle = "La conexión no responde: " + err.Error()
		return estado
	}
	estado.Conectada = true
	estado.Detalle = version
	return estado
}

// ProbarConexion intenta abrir una tienda con la cadena indicada. No la guarda
// ni reemplaza la conexión activa: solo dice si funciona.
func (a *AppService) ProbarConexion(dsn string) EstadoConexion {
	estado := EstadoConexion{}
	if cfg, err := config.Cargar(); err == nil {
		estado.Dsn = cfg.DSNDeBaseDeDatos()
		estado.Configurada = strings.TrimSpace(estado.Dsn) != ""
	}
	version, err := probar(dsn)
	estado.Conectada = err == nil
	estado.Detalle = version
	if err != nil {
		estado.Detalle = mensajeDe(err)
	}
	return estado
}

// mensajeDe devuelve el texto para mostrar de un error: el mensaje de un
// ErrorAPI (cuyo Error() es JSON, no pensado para leerse) o el error tal cual.
func mensajeDe(err error) string {
	var api *ErrorAPI
	if errors.As(err, &api) {
		return api.Mensaje
	}
	return err.Error()
}

// probar abre una tienda temporal y devuelve la versión del servidor, o el
// motivo del fallo.
func probar(dsn string) (string, error) {
	if strings.TrimSpace(dsn) == "" {
		return "", &ErrorAPI{Tipo: tipoValidacion, Mensaje: "Escribe la cadena de conexión."}
	}
	st, err := store.Abrir(dsn)
	if err != nil {
		return "", &ErrorAPI{Tipo: tipoSinConexion, Mensaje: err.Error()}
	}
	defer st.Cerrar()

	ctx, cancel := contextoDeLlamada()
	defer cancel()
	version, err := st.VersionDelMotor(ctx)
	if err != nil {
		return "", &ErrorAPI{Tipo: tipoSinConexion, Mensaje: "El servidor respondió, pero no se pudo leer su versión: " + err.Error()}
	}
	return version, nil
}

// GuardarConexion guarda la cadena de conexión, se conecta con ella, prepara el
// esquema y la deja como activa.
func (a *AppService) GuardarConexion(dsn string) (EstadoConexion, error) {
	dsn = strings.TrimSpace(dsn)
	if dsn == "" {
		return EstadoConexion{}, &ErrorAPI{
			Tipo:    tipoValidacion,
			Mensaje: "Escribe la cadena de conexión.",
			Errores: []domain.ErrorCampo{{Campo: "dsn", Mensaje: "Este campo es obligatorio."}},
		}
	}
	if _, err := a.conexion.conectar(dsn); err != nil {
		return EstadoConexion{}, &ErrorAPI{Tipo: tipoSinConexion, Mensaje: err.Error()}
	}

	cfg, err := config.Cargar()
	if err != nil {
		// La configuración local no se pudo leer (quizá está corrupta): se
		// reemplaza por una nueva en vez de quedarse sin guardar la conexión.
		cfg = config.Config{}
	}
	cfg.Database.DSN = dsn
	if err := config.Guardar(cfg); err != nil {
		// La conexión ya funciona; no poder recordar el dato no es motivo para fallar.
		fmt.Fprintln(os.Stderr, "no se pudo guardar la configuración:", err)
	}
	return a.Estado(), nil
}
