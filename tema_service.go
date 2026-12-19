package main

import (
	"context"

	"github.com/JS-Taiyou/classer/internal/config"
	"github.com/wailsapp/wails/v3/pkg/application"
)

// Fondos de la ventana nativa: los mismos que el `--background` de cada tema
// (ver frontend/src/index.css). Se ven un instante al redimensionar.
var (
	fondoClaro  = application.NewRGB(255, 255, 255)
	fondoOscuro = application.NewRGB(10, 10, 10)
)

// TemaService expone el tema de la interfaz: claro, oscuro o el del sistema.
//
// Lo guarda Go en el archivo de configuración local —y no la interfaz en el
// navegador, ni la base de datos— por dos razones: es un gusto de quien usa
// esta instalación, no un dato de la institución; y la ventana nativa necesita
// el tema antes de que la interfaz arranque, porque su barra de título solo lo
// admite al crearse.
type TemaService struct{}

// Obtener devuelve el tema elegido.
func (s *TemaService) Obtener(ctx context.Context) config.Tema {
	cfg, err := config.Cargar()
	if err != nil {
		// Un archivo ilegible no impide abrir la aplicación: se usa el del sistema.
		return config.TemaSistema
	}
	return cfg.Tema
}

// Guardar guarda el tema elegido, lo aplica a la ventana desde la que se llamó
// y devuelve como quedó.
func (s *TemaService) Guardar(ctx context.Context, tema config.Tema) (config.Tema, error) {
	if !tema.Valida() {
		return "", &ErrorAPI{Tipo: tipoValidacion, Mensaje: "Ese tema no existe."}
	}
	cfg, err := config.Cargar()
	if err != nil {
		// Si el archivo no se puede leer, no se reemplaza por uno vacío: ahí
		// vive la conexión a la base de datos.
		return "", &ErrorAPI{Tipo: tipoInterno, Mensaje: "No se pudo leer la configuración local: " + err.Error()}
	}
	cfg.Tema = tema
	if err := config.Guardar(cfg); err != nil {
		return "", &ErrorAPI{Tipo: tipoInterno, Mensaje: "No se pudo guardar el tema: " + err.Error()}
	}
	aplicarALaVentana(tema)
	return tema, nil
}

// aplicarALaVentana actualiza la ventana desde la que se llama, que sigue
// abierta con el tema de antes: el fondo, en cualquier sistema, y la barra de
// título en Windows y en macOS (ver tema_barra_*.go).
func aplicarALaVentana(tema config.Tema) {
	app := application.Get()
	if app == nil {
		return
	}
	oscuro := tema.EsOscuro(app.Env.IsDarkMode())
	actual := app.Window.Current()
	if actual == nil {
		return
	}
	actual.SetBackgroundColour(fondoDeVentana(oscuro))
	if ventana, ok := actual.(*application.WebviewWindow); ok {
		cambiarTemaDeBarra(ventana, tema, oscuro)
	}
}

// fondoDeVentana es el color con el que nace la ventana para ese tema.
func fondoDeVentana(oscuro bool) application.RGBA {
	if oscuro {
		return fondoOscuro
	}
	return fondoClaro
}

// temaDeWindows y aparienciaDeMac traducen el tema a lo que pide la ventana
// nativa de cada sistema. Con el del sistema, la barra de título lo sigue
// aunque cambie mientras la aplicación está abierta.
func temaDeWindows(tema config.Tema) application.Theme {
	switch tema.Normalizada() {
	case config.TemaOscuro:
		return application.Dark
	case config.TemaClaro:
		return application.Light
	}
	return application.SystemDefault
}

func aparienciaDeMac(tema config.Tema) application.MacAppearanceType {
	switch tema.Normalizada() {
	case config.TemaOscuro:
		return application.NSAppearanceNameDarkAqua
	case config.TemaClaro:
		return application.NSAppearanceNameAqua
	}
	return application.DefaultAppearance
}
