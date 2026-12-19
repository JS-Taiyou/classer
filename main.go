package main

import (
	"embed"
	"log"
	"log/slog"
	"net/http"

	"github.com/JS-Taiyou/classer/internal/config"
	"github.com/wailsapp/wails/v3/pkg/application"
)

// Wails uses Go's `embed` package to embed the frontend files into the binary.
// Any files in the frontend/dist folder will be embedded into the binary and
// made available to the frontend.
// See https://pkg.go.dev/embed for more information.

//go:embed all:frontend/dist
var assets embed.FS

// main arranca la aplicación: lee la configuración local, intenta conectar con
// la base de datos, registra los servicios que usará la interfaz y abre la
// ventana principal.
func main() {
	cfg, err := config.Cargar()
	if err != nil {
		// Una configuración ilegible no impide arrancar: la interfaz pedirá
		// los datos de conexión.
		slog.Warn("no se pudo leer la configuración", "error", err)
	}
	conexion := nuevaConexion(cfg.DSNDeBaseDeDatos())

	// Los mismos servicios atienden a la interfaz (por los bindings) y a la
	// API local, que en el modo servidor cuelga del servidor de archivos en
	// /api/v1.
	servicios := struct {
		app           *AppService
		sedes         *SedesService
		aulas         *AulasService
		ciclos        *CiclosService
		configuracion *ConfiguracionService
		profesores    *ProfesoresService
		materias      *MateriasService
		grupos        *GruposService
		calendarios   *CalendariosService
		busqueda      *BusquedaService
	}{
		&AppService{conexion: conexion},
		&SedesService{conexion: conexion},
		&AulasService{conexion: conexion},
		&CiclosService{conexion: conexion},
		&ConfiguracionService{conexion: conexion},
		&ProfesoresService{conexion: conexion},
		&MateriasService{conexion: conexion},
		&GruposService{conexion: conexion},
		&CalendariosService{conexion: conexion},
		&BusquedaService{conexion: conexion},
	}
	apiLocal := nuevaAPI(servicios.app, servicios.sedes, servicios.aulas, servicios.ciclos,
		servicios.configuracion, servicios.profesores, servicios.materias, servicios.grupos,
		servicios.calendarios, servicios.busqueda)

	app := application.New(application.Options{
		Name:        "classer",
		Description: "Asistencia en la asignación de horarios de profesores",
		Services: []application.Service{
			application.NewService(servicios.app),
			application.NewService(servicios.sedes),
			application.NewService(servicios.aulas),
			application.NewService(servicios.ciclos),
			application.NewService(servicios.configuracion),
			application.NewService(servicios.profesores),
			application.NewService(servicios.materias),
			application.NewService(servicios.grupos),
			application.NewService(servicios.calendarios),
			application.NewService(servicios.busqueda),
			application.NewService(&TemaService{}),
		},
		// El detalle de un error de un servicio (ver ErrorAPI) llega a la
		// interfaz en la propiedad `cause` de la excepción; Error() es solo el
		// mensaje que se lee.
		MarshalError: marshalingDeError,
		Assets: application.AssetOptions{
			Handler: manejadorDeActivos(apiLocal, application.AssetFileServerFS(assets)),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
		OnShutdown: conexion.cerrar,
	})

	// La ventana nace ya con el tema guardado: así el fondo no desentona al
	// redimensionar y la barra de título nativa, que solo lo admite al crearse,
	// va a juego con la interfaz desde el primer momento.
	tema := cfg.Tema.Normalizada()

	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            "Classer",
		Width:            1280,
		Height:           800,
		MinWidth:         1024,
		MinHeight:        680,
		BackgroundColour: fondoDeVentana(tema.EsOscuro(app.Env.IsDarkMode())),
		Windows:          application.WindowsWindow{Theme: temaDeWindows(tema)},
		Mac:              application.MacWindow{Appearance: aparienciaDeMac(tema)},
		URL:              "/",
	})

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}

// manejadorDeActivos sirve los archivos de la interfaz y, en el modo servidor,
// monta encima la API local, que responde en /api/v1. La aplicación de
// escritorio no la tiene.
func manejadorDeActivos(apiLocal *api, archivos http.Handler) http.Handler {
	if !modoServidor {
		return archivos
	}
	return apiLocal.conAPI(archivos)
}
