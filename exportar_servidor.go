//go:build server

package main

import "encoding/base64"

// guardarExportacion, en modo servidor, no tiene ventana nativa en la que
// pedir una ruta: devuelve el archivo para que lo descargue el navegador.
func guardarExportacion(_, nombre string, contenido []byte) (Exportacion, error) {
	return Exportacion{
		NombreArchivo:   nombre,
		ContenidoBase64: base64.StdEncoding.EncodeToString(contenido),
	}, nil
}
