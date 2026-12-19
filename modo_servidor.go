//go:build server

package main

// modoServidor dice si esta compilación sirve la interfaz por HTTP, como en
// `wails3 task run:server`. Solo ahí existe la API local (ver main.go).
const modoServidor = true
