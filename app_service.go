package main

import (
	"context"
	"log/slog"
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
func (a *AppService) Estado(ctx context.Context) EstadoConexion {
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
		estado.Detalle = "Todavía no se ha configurado la base de datos."
		if estado.Configurada {
			estado.Detalle = "No se pudo conectar con la base de datos configurada."
			if motivo := a.conexion.motivoDeFallo(); motivo != "" {
				estado.Detalle += ": " + motivo
			}
		}
		return estado
	}

	ctx, cancel := contextoDeLlamada(ctx)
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
func (a *AppService) ProbarConexion(ctx context.Context, dsn string) EstadoConexion {
	estado := EstadoConexion{}
	if cfg, err := config.Cargar(); err == nil {
		estado.Dsn = cfg.DSNDeBaseDeDatos()
		estado.Configurada = strings.TrimSpace(estado.Dsn) != ""
	}
	version, err := probar(ctx, dsn)
	estado.Conectada = err == nil
	estado.Detalle = version
	if err != nil {
		estado.Detalle = err.Error()
	}
	return estado
}

// probar abre una tienda temporal y devuelve la versión del servidor, o el
// motivo del fallo.
func probar(ctx context.Context, dsn string) (string, error) {
	if strings.TrimSpace(dsn) == "" {
		return "", &ErrorAPI{Tipo: tipoValidacion, Mensaje: "Escribe la cadena de conexión."}
	}
	st, err := store.Abrir(dsn)
	if err != nil {
		return "", &ErrorAPI{Tipo: tipoSinConexion, Mensaje: err.Error()}
	}
	defer st.Cerrar()

	ctx, cancel := contextoDeLlamada(ctx)
	defer cancel()
	version, err := st.VersionDelMotor(ctx)
	if err != nil {
		return "", &ErrorAPI{Tipo: tipoSinConexion, Mensaje: "El servidor respondió, pero no se pudo leer su versión: " + err.Error()}
	}
	return version, nil
}

// VaciarDatos borra todos los datos de la base y devuelve cuántas filas quitó
// de cada tabla. Exige la palabra de confirmación, igual que cmd/vaciar.
func (a *AppService) VaciarDatos(ctx context.Context, confirmacion string) (map[string]int64, error) {
	if strings.TrimSpace(confirmacion) != store.ConfirmacionDeVaciar {
		return nil, &ErrorAPI{
			Tipo:    tipoValidacion,
			Mensaje: "Para vaciar la base envía {\"confirmacion\": \"" + store.ConfirmacionDeVaciar + "\"}.",
		}
	}
	st, err := a.conexion.tiendaOError()
	if err != nil {
		return nil, err
	}
	ctx, cancel := contextoDeLlamada(ctx)
	defer cancel()
	borrado, err := st.Vaciar(ctx)
	return borrado, errorAPI(err)
}

// GuardarConexion guarda la cadena de conexión, se conecta con ella, prepara el
// esquema y la deja como activa.
func (a *AppService) GuardarConexion(ctx context.Context, dsn string) (EstadoConexion, error) {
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
		slog.Warn("no se pudo guardar la configuración", "error", err)
	}
	return a.Estado(ctx), nil
}
