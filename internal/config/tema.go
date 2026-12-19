package config

import "slices"

// Tema es el aspecto de la interfaz que eligió el usuario.
//
// Sus constantes van todas en este archivo: el generador de bindings ordena los
// valores de un enum según el archivo en que se declara cada una.
type Tema string

const (
	// TemaSistema deja decidir al sistema operativo y lo sigue si cambia.
	TemaSistema Tema = "sistema"
	// TemaClaro y TemaOscuro son fijos: no cambian aunque el sistema haga otro.
	TemaClaro  Tema = "claro"
	TemaOscuro Tema = "oscuro"
)

// temas lista los temas en el orden en que se ofrecen en la interfaz.
var temas = [...]Tema{TemaClaro, TemaOscuro, TemaSistema}

// Valida indica si el tema es uno de los admitidos.
func (t Tema) Valida() bool {
	return slices.Contains(temas[:], t)
}

// Normalizada devuelve el tema, o el del sistema si está vacío o no se
// reconoce: por ejemplo, si el archivo de configuración se editó a mano o lo
// escribió una versión anterior de la aplicación.
func (t Tema) Normalizada() Tema {
	if t.Valida() {
		return t
	}
	return TemaSistema
}

// EsOscuro resuelve cómo se ve la interfaz con este tema: lo que pidió el
// usuario o, si deja decidir al sistema, el que el sistema usa en ese momento.
func (t Tema) EsOscuro(sistemaOscuro bool) bool {
	switch t.Normalizada() {
	case TemaOscuro:
		return true
	case TemaClaro:
		return false
	}
	return sistemaOscuro
}
