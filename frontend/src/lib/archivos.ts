// decodificarBase64 convierte un texto en base64 en bytes.
function decodificarBase64(texto: string): Uint8Array<ArrayBuffer> {
  const binario = atob(texto)
  const bytes = new Uint8Array(new ArrayBuffer(binario.length))
  for (let i = 0; i < binario.length; i++) bytes[i] = binario.charCodeAt(i)
  return bytes
}

// descargarArchivo guarda un archivo desde el navegador. Solo se usa cuando
// Classer corre sin ventana nativa (modo servidor): en la aplicación de
// escritorio el archivo se guarda con el diálogo del sistema.
export function descargarArchivo(nombre: string, contenidoBase64: string, tipo: string): void {
  const url = URL.createObjectURL(new Blob([decodificarBase64(contenidoBase64)], { type: tipo }))
  const enlace = document.createElement("a")
  enlace.href = url
  enlace.download = nombre
  document.body.appendChild(enlace)
  enlace.click()
  enlace.remove()
  // Se libera en el siguiente turno: el navegador aún no ha leído el enlace.
  setTimeout(() => URL.revokeObjectURL(url), 1000)
}

// TIPO_XLSX es el tipo MIME de un libro de Excel.
export const TIPO_XLSX =
  "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
