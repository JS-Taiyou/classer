//go:build darwin && !cgo && !ios && !server

package main

import "unsafe"

// fijarAparienciaDeVentana no hace nada en una compilación de macOS sin cgo
// (con el indicador purego). Ahí la barra de título toma el tema elegido al
// reabrir la aplicación; el resto de la interfaz sí cambia al instante.
func fijarAparienciaDeVentana(_ unsafe.Pointer, _ string) {}
