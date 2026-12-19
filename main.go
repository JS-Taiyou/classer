package main

import (
	"embed"
	"log"
	"log/slog"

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

	app := application.New(application.Options{
		Name:        "classer",
		Description: "Asistencia en la asignación de horarios de profesores",
		Services: []application.Service{
			application.NewService(&AppService{conexion: conexion}),
			application.NewService(&SedesService{conexion: conexion}),
			application.NewService(&AulasService{conexion: conexion}),
			application.NewService(&CiclosService{conexion: conexion}),
			application.NewService(&ConfiguracionService{conexion: conexion}),
			application.NewService(&ProfesoresService{conexion: conexion}),
			application.NewService(&MateriasService{conexion: conexion}),
			application.NewService(&GruposService{conexion: conexion}),
			application.NewService(&CalendariosService{conexion: conexion}),
			application.NewService(&BusquedaService{conexion: conexion}),
			application.NewService(&TemaService{}),
		},
		// El detalle de un error de un servicio (ver ErrorAPI) llega a la
		// interfaz en la propiedad `cause` de la excepción; Error() es solo el
		// mensaje que se lee.
		MarshalError: marshalingDeError,
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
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
