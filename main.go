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

	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            "Classer",
		Width:            1280,
		Height:           800,
		MinWidth:         1024,
		MinHeight:        680,
		BackgroundColour: application.NewRGB(250, 250, 250),
		URL:              "/",
	})

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
