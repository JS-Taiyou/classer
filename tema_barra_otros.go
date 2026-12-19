//go:build !windows

package main

import "github.com/wailsapp/wails/v3/pkg/application"

// cambiarTemaDeBarra no hace nada fuera de Windows. Allí la barra de título
// nativa solo admite el tema al crear la ventana, así que el nuevo se ve al
// volver a abrir la aplicación; el resto de la interfaz sí cambia al instante.
func cambiarTemaDeBarra(_ *application.WebviewWindow, _ bool) {}
