//go:build !server

package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// guardarExportacion pide al usuario dónde guardar el archivo, con el título
// dado en el diálogo, y lo escribe ahí. Devuelve la ruta vacía si cancela.
func guardarExportacion(titulo, nombre string, contenido []byte) (Exportacion, error) {
	app := application.Get()
	if app == nil {
		return Exportacion{}, fmt.Errorf("la aplicación no está arrancada: no se puede guardar el archivo")
	}
	ruta, err := app.Dialog.SaveFileWithOptions(&application.SaveFileDialogOptions{
		Title:                titulo,
		Filename:             nombre,
		Filters:              []application.FileFilter{{DisplayName: "Libro de Excel", Pattern: "*.xlsx"}},
		CanCreateDirectories: true,
	}).PromptForSingleSelection()
	if err != nil {
		return Exportacion{}, fmt.Errorf("no se pudo abrir el diálogo para guardar: %w", err)
	}
	if ruta == "" {
		return Exportacion{NombreArchivo: nombre}, nil
	}
	// Si el usuario escribe el nombre sin extensión, se la añade.
	if filepath.Ext(ruta) == "" {
		ruta += ".xlsx"
	}
	if err := os.WriteFile(ruta, contenido, 0o644); err != nil {
		return Exportacion{}, fmt.Errorf("no se pudo escribir el archivo: %w", err)
	}
	return Exportacion{Ruta: ruta, NombreArchivo: nombre}, nil
}
