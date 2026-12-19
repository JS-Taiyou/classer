//go:build windows

package main

import (
	"syscall"
	"unsafe"

	"github.com/JS-Taiyou/classer/internal/config"
	"github.com/wailsapp/wails/v3/pkg/application"
)

var (
	procDwmSetWindowAttribute = syscall.NewLazyDLL("dwmapi.dll").NewProc("DwmSetWindowAttribute")
	procSetWindowPos          = syscall.NewLazyDLL("user32.dll").NewProc("SetWindowPos")
)

const (
	// dwmAtributoTemaOscuro es el atributo con el que DWM pinta la barra de
	// título en oscuro. El 20 es el vigente, desde Windows 10 20H1; antes de
	// ahí valía el 19.
	dwmAtributoTemaOscuro      = 20
	dwmAtributoTemaOscuroViejo = 19

	swpFrameChanged = 0x0020
	swpNoSize       = 0x0001
	swpNoMove       = 0x0002
	swpNoZOrder     = 0x0004
	swpNoActivate   = 0x0010
)

// cambiarTemaDeBarra pinta en el tema indicado la barra de título de una
// ventana que ya está abierta. Wails 3.1 solo permite fijarlo al crearla (la
// opción Windows.Theme), así que el cambio en caliente va directo a DWM, con
// la misma llamada que Wails usa por dentro. Con el del sistema se pinta el
// que el sistema usa en ese momento.
func cambiarTemaDeBarra(ventana *application.WebviewWindow, _ config.Tema, oscuro bool) {
	hwnd := ventana.NativeWindow()
	if hwnd == nil {
		return
	}
	habilitado := int32(0)
	if oscuro {
		habilitado = 1
	}
	// Igual que Wails, en el hilo de la interfaz.
	application.InvokeAsync(func() {
		for _, atributo := range [...]uintptr{dwmAtributoTemaOscuro, dwmAtributoTemaOscuroViejo} {
			// El resultado es 0 (S_OK) cuando el atributo se aplicó; en una
			// versión vieja de Windows hay que probar con el número anterior.
			resultado, _, _ := procDwmSetWindowAttribute.Call(uintptr(hwnd), atributo, uintptr(unsafe.Pointer(&habilitado)), unsafe.Sizeof(habilitado))
			if resultado == 0 {
				break
			}
		}
		// DWM no repinta el marco si no se le avisa que cambió.
		procSetWindowPos.Call(uintptr(hwnd), 0, 0, 0, 0, 0, swpFrameChanged|swpNoSize|swpNoMove|swpNoZOrder|swpNoActivate)
	})
}
