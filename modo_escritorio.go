//go:build !server

package main

// modoServidor dice si esta compilación sirve la interfaz por HTTP. Esta es la
// de escritorio: la ventana carga la interfaz por su propio esquema y no hay
// API local (ver modo_servidor.go).
const modoServidor = false
