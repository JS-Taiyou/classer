package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/JS-Taiyou/classer/internal/domain"
	"github.com/JS-Taiyou/classer/internal/scheduling"
	"github.com/JS-Taiyou/classer/internal/store"
)

// conexion mantiene la tienda activa. Arranca con la configuración guardada y
// puede reemplazarse en caliente cuando el usuario cambia los datos de
// conexión, sin reiniciar la aplicación.
type conexion struct {
	mu     sync.RWMutex
	tienda *store.Store
}

// nuevaConexion intenta abrir la tienda con la configuración dada. Si no puede,
// la aplicación arranca igual: la interfaz pedirá los datos de conexión.
func nuevaConexion(dsn string) *conexion {
	c := &conexion{}
	if dsn == "" {
		return c
	}
	_, _ = c.conectar(dsn)
	return c
}

// obtener devuelve la tienda activa, o nil si no hay conexión.
func (c *conexion) obtener() *store.Store {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.tienda
}

// conectar abre una tienda con el DSN indicado, prepara su esquema y la deja
// como activa, cerrando la anterior.
func (c *conexion) conectar(dsn string) (*store.Store, error) {
	st, err := store.Abrir(dsn)
	if err != nil {
		return nil, err
	}
	if err := st.Migrar(); err != nil {
		_ = st.Cerrar()
		return nil, fmt.Errorf("no se pudo preparar el esquema de la base de datos: %w", err)
	}

	c.mu.Lock()
	anterior := c.tienda
	c.tienda = st
	c.mu.Unlock()
	if anterior != nil {
		_ = anterior.Cerrar()
	}
	return st, nil
}

// cerrar libera la conexión activa.
func (c *conexion) cerrar() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.tienda != nil {
		_ = c.tienda.Cerrar()
		c.tienda = nil
	}
}

// tiempoDeLlamada es el máximo que puede tardar una llamada de la interfaz.
// La base de datos puede estar en la red: conviene fallar con un mensaje antes
// que dejar la ventana esperando indefinidamente.
const tiempoDeLlamada = 30 * time.Second

// contextoDeLlamada crea el contexto con el plazo de una llamada.
func contextoDeLlamada() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), tiempoDeLlamada)
}

// Tipos de error que viajan a la interfaz.
const (
	tipoValidacion   = "validacion"
	tipoEnUso        = "enUso"
	tipoDuplicado    = "duplicado"
	tipoNoEncontrado = "noEncontrado"
	tipoSinConexion  = "sinConexion"
	tipoInterno      = "interno"
	// tipoConflicto impide guardar un horario: el profesor ya tiene clase a esa
	// hora o se pasa de su máximo de horas.
	tipoConflicto = "conflicto"
	// tipoConfirmacion pide al usuario confirmar antes de guardar: hoy, las
	// clases en sedes distintas demasiado seguidas.
	tipoConfirmacion = "confirmacion"
	// tipoColisiones impide guardar el cambio de fechas de un ciclo mientras
	// deje clases del mismo profesor pisándose, hasta que el usuario declare
	// que lo resolverá después.
	tipoColisiones = "colisiones"
)

// ErrorAPI es el error que llega a la interfaz. Su mensaje es JSON con el tipo
// y los detalles, para que el frontend pueda mostrar cada cosa en su sitio:
// los errores de campo junto a su input, el "está en uso" en el diálogo de
// borrado, y el resto como aviso general.
type ErrorAPI struct {
	Tipo    string              `json:"tipo"`
	Mensaje string              `json:"mensaje"`
	Errores []domain.ErrorCampo `json:"errores,omitempty"`
	Uso     map[string]int      `json:"uso,omitempty"`
	// Revision detalla un horario que no se pudo guardar: qué días chocan y
	// contra qué clases. Solo viene con los tipos conflicto y confirmacion.
	Revision *scheduling.Revision `json:"revision,omitempty"`
	// Colisiones detalla las clases del mismo profesor que se pisarían con las
	// fechas nuevas de un ciclo. Solo viene con el tipo colisiones.
	Colisiones []scheduling.Colision `json:"colisiones,omitempty"`
}

// ErrorAPI cumple la interfaz error.
var _ error = (*ErrorAPI)(nil)

func (e *ErrorAPI) Error() string {
	datos, err := json.Marshal(e)
	if err != nil {
		return `{"tipo":"interno","mensaje":"error sin descripción"}`
	}
	return string(datos)
}

// errorAPI convierte cualquier error del backend en un ErrorAPI.
func errorAPI(err error) error {
	if err == nil {
		return nil
	}
	var api *ErrorAPI
	if errors.As(err, &api) {
		return err
	}

	var validacion domain.ErroresValidacion
	var enUso *store.ErrorEnUso
	var duplicado *store.ErrorDuplicado

	switch {
	case errors.As(err, &validacion):
		return &ErrorAPI{Tipo: tipoValidacion, Mensaje: "Revisa los campos marcados.", Errores: validacion}
	case errors.As(err, &enUso):
		return &ErrorAPI{Tipo: tipoEnUso, Mensaje: enUso.Error(), Uso: enUso.Uso}
	case errors.As(err, &duplicado):
		return &ErrorAPI{Tipo: tipoDuplicado, Mensaje: "Ya existe " + duplicado.Entidad + " con ese " + duplicado.Campo + "."}
	case errors.Is(err, store.ErrNoEncontrado):
		return &ErrorAPI{Tipo: tipoNoEncontrado, Mensaje: "El elemento ya no existe. Puede que otro usuario lo haya borrado."}
	case errors.Is(err, store.ErrReferenciaInvalida):
		return &ErrorAPI{Tipo: tipoReferenciaInvalida, Mensaje: "Se hace referencia a un elemento que no existe."}
	default:
		return &ErrorAPI{Tipo: tipoInterno, Mensaje: err.Error()}
	}
}

// tipoReferenciaInvalida se usa poco, pero distingue el caso de asignar algo a
// una fila que no existe (por ejemplo un aula a una sede borrada).
const tipoReferenciaInvalida = "referenciaInvalida"

// sinConexion es el error que devuelven los servicios cuando no hay tienda.
func (c *conexion) sinConexion() error {
	return &ErrorAPI{
		Tipo:    tipoSinConexion,
		Mensaje: "No hay conexión a la base de datos. Configura la conexión para continuar.",
	}
}

// tiendaOError devuelve la tienda activa o el error de "sin conexión".
func (c *conexion) tiendaOError() (*store.Store, error) {
	if st := c.obtener(); st != nil {
		return st, nil
	}
	return nil, c.sinConexion()
}
