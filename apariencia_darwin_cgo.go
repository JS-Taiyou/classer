//go:build darwin && cgo && !ios && !server

package main

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Cocoa

#include <stdlib.h>
#include "Cocoa/Cocoa.h"

// fijarApariencia cambia la apariencia de una ventana que ya está abierta.
// nombre es un NSAppearanceName; si es NULL, la ventana vuelve a heredar la
// del sistema. (Los comentarios de este preámbulo van con //: los de bloque
// no se anidan y el preámbulo entero es uno solo.)
static void fijarApariencia(void* nsWindow, const char* nombre) {
	NSAppearance* apariencia = nil;
	if (nombre != NULL) {
		apariencia = [NSAppearance appearanceNamed:[NSString stringWithUTF8String:nombre]];
	}
	[(NSWindow*)nsWindow setAppearance:apariencia];
}
*/
import "C"

import "unsafe"

// fijarAparienciaDeVentana es la implementación de macOS con cgo. Debe llamarse
// en el hilo de la interfaz.
func fijarAparienciaDeVentana(nsWindow unsafe.Pointer, nombre string) {
	var cnombre *C.char
	if nombre != "" {
		cnombre = C.CString(nombre)
		defer C.free(unsafe.Pointer(cnombre))
	}
	C.fijarApariencia(nsWindow, cnombre)
}
