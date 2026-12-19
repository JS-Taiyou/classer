//go:build darwin && !ios && !server

package main

import (
	"github.com/JS-Taiyou/classer/internal/config"
	"github.com/wailsapp/wails/v3/pkg/application"
)

// cambiarTemaDeBarra cambia al instante la apariencia de la ventana: con ella
// cambian la barra de título y el tema que WebKit reporta a la interfaz. Con
// el del sistema la ventana vuelve a heredarla, así que la sigue aunque cambie.
//
// Wails 3.1 solo permite fijar la apariencia al crear la ventana (opción
// Mac.Appearance); este cambio en caliente va directo a AppKit.
func cambiarTemaDeBarra(ventana *application.WebviewWindow, tema config.Tema, _ bool) {
	nsWindow := ventana.NativeWindow()
	if nsWindow == nil {
		return
	}
	nombre := ""
	switch tema.Normalizada() {
	case config.TemaOscuro:
		nombre = "NSAppearanceNameDarkAqua"
	case config.TemaClaro:
		nombre = "NSAppearanceNameAqua"
	}
	// AppKit se usa desde el hilo de la interfaz.
	application.InvokeAsync(func() { fijarAparienciaDeVentana(nsWindow, nombre) })
}
