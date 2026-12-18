package domain

import "strings"

// IDConfiguracion identifica la única fila de la tabla de configuración.
const IDConfiguracion = "global"

// Valores iniciales y límites de los ajustes globales.
const (
	// DefaultDuracionCiclo es la duración que se propone al crear un ciclo.
	DefaultDuracionCiclo DuracionCiclo = CicloMensual
	// DefaultMaximoHorasProfesor es el tope semanal con el que arranca la aplicación.
	DefaultMaximoHorasProfesor = 30
	// MaximoHorasAdmisible es el tope más alto que acepta el ajuste.
	MaximoHorasAdmisible = 80
	// DefaultMargenEntreSedesMin es el margen con el que arranca la aplicación.
	DefaultMargenEntreSedesMin = 30
	// MaximoMargenAdmisible es el margen más alto que acepta el ajuste.
	MaximoMargenAdmisible = 240
)

// Configuracion guarda los ajustes globales de la institución: aplican a todas
// las sedes. Es una tabla de una sola fila, que crea la migración inicial.
type Configuracion struct {
	Modelo
	// DuracionCicloPorDefecto es la duración que se propone al crear un ciclo.
	DuracionCicloPorDefecto DuracionCiclo `gorm:"size:20;not null" json:"duracionCicloPorDefecto"`
	// MaximoHorasProfesor es el tope de horas de clase por semana de cada
	// profesor, sumando todas sus sedes. Los descansos no cuentan.
	MaximoHorasProfesor int `gorm:"not null;check:chk_configuracion_horas,maximo_horas_profesor BETWEEN 1 AND 80" json:"maximoHorasProfesor"`
	// MargenEntreSedesMin es el mínimo de minutos libres que se espera entre dos
	// clases del mismo profesor en sedes distintas. Con 0 el aviso se apaga.
	MargenEntreSedesMin int `gorm:"not null;check:chk_configuracion_margen,margen_entre_sedes_min BETWEEN 0 AND 240" json:"margenEntreSedesMin"`
}

func (Configuracion) TableName() string { return "configuracion" }

// ConfiguracionPorDefecto devuelve los ajustes con sus valores iniciales.
func ConfiguracionPorDefecto() Configuracion {
	return Configuracion{
		Modelo:                  Modelo{ID: IDConfiguracion},
		DuracionCicloPorDefecto: DefaultDuracionCiclo,
		MaximoHorasProfesor:     DefaultMaximoHorasProfesor,
		MargenEntreSedesMin:     DefaultMargenEntreSedesMin,
	}
}

// Normalizar limpia los valores editables antes de guardarlos.
func (c *Configuracion) Normalizar() {
	c.DuracionCicloPorDefecto = DuracionCiclo(strings.TrimSpace(string(c.DuracionCicloPorDefecto)))
}

// Validar revisa los ajustes.
func (c Configuracion) Validar() ErroresValidacion {
	v := &validador{}
	if !c.DuracionCicloPorDefecto.Valida() {
		v.errores = append(v.errores, ErrorCampo{"duracionCicloPorDefecto", "La duración de ciclo no es válida."})
	}
	v.rango("maximoHorasProfesor", c.MaximoHorasProfesor, 1, MaximoHorasAdmisible)
	v.rango("margenEntreSedesMin", c.MargenEntreSedesMin, 0, MaximoMargenAdmisible)
	return v.errores
}
