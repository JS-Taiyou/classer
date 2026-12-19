//go:build !windows && !(darwin && !ios && !server)

package main

import (
	"github.com/JS-Taiyou/classer/internal/config"
	"github.com/wailsapp/wails/v3/pkg/application"
)

// cambiarTemaDeBarra no hace nada fuera de Windows y de macOS. Allí la barra de
// título nativa solo admite el tema al crear la ventana, así que el nuevo se ve
// al volver a abrir la aplicación; el resto de la interfaz sí cambia al instante.
func cambiarTemaDeBarra(_ *application.WebviewWindow, _ config.Tema, _ bool) {}
