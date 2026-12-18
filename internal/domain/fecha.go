// Package domain contiene los modelos persistidos y los tipos de valor del
// dominio. No depende de la base de datos ni de Wails: es Go puro más las
// etiquetas de GORM, que son texto.
package domain

import (
	"database/sql/driver"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// formatoFecha es el único formato en que se escriben las fechas, tanto en la
// base de datos como en la API.
const formatoFecha = "2006-01-02"

// ErrFechaInvalida se devuelve al parsear una fecha que no tiene el formato AAAA-MM-DD.
var ErrFechaInvalida = errors.New("la fecha debe tener el formato AAAA-MM-DD")

// Date es una fecha de calendario sin hora ni zona horaria.
//
// Se guarda como texto ISO en cualquier dialecto, de modo que el orden
// lexicográfico coincide con el cronológico y las comparaciones por rango
// funcionan igual en PostgreSQL y en SQLite.
type Date string

// NuevaFecha construye la fecha del día indicado.
func NuevaFecha(anio int, mes time.Month, dia int) Date {
	return Date(time.Date(anio, mes, dia, 0, 0, 0, 0, time.UTC).Format(formatoFecha))
}

// ParsearFecha interpreta una fecha en formato AAAA-MM-DD.
func ParsearFecha(texto string) (Date, error) {
	t, err := time.Parse(formatoFecha, strings.TrimSpace(texto))
	if err != nil {
		return "", ErrFechaInvalida
	}
	return Date(t.Format(formatoFecha)), nil
}

// Hoy devuelve la fecha local actual.
func Hoy() Date {
	return Date(time.Now().Format(formatoFecha))
}

// String devuelve la fecha en formato AAAA-MM-DD.
func (d Date) String() string {
	return string(d)
}

// EsCero indica si la fecha quedó sin valor.
func (d Date) EsCero() bool {
	return d == ""
}

// Valida indica si la fecha tiene un valor de calendario real.
func (d Date) Valida() bool {
	_, err := time.Parse(formatoFecha, string(d))
	return err == nil
}

// Time devuelve la fecha como medianoche UTC.
func (d Date) Time() time.Time {
	t, _ := time.Parse(formatoFecha, string(d))
	return t
}

// Anio, Mes y Dia descomponen la fecha.
func (d Date) Anio() int       { return d.Time().Year() }
func (d Date) Mes() time.Month { return d.Time().Month() }
func (d Date) Dia() int        { return d.Time().Day() }

// AntesDe indica si la fecha es estrictamente anterior a otra.
func (d Date) AntesDe(otra Date) bool { return d < otra }

// DespuesDe indica si la fecha es estrictamente posterior a otra.
func (d Date) DespuesDe(otra Date) bool { return d > otra }

// Entre indica si la fecha cae dentro del rango inclusivo [inicio, fin].
func (d Date) Entre(inicio, fin Date) bool {
	return !d.AntesDe(inicio) && !d.DespuesDe(fin)
}

// AgregarMeses devuelve la fecha del mismo día de mes N meses después. Si el
// día no existe en el mes destino (30 de febrero), se toma el último día del mes.
func (d Date) AgregarMeses(n int) Date {
	t := d.Time()
	primerDiaMesDestino := time.Date(t.Year(), t.Month()+time.Month(n), 1, 0, 0, 0, 0, time.UTC)
	ultimoDia := primerDiaMesDestino.AddDate(0, 1, -1).Day()
	dia := t.Day()
	if dia > ultimoDia {
		dia = ultimoDia
	}
	return Date(primerDiaMesDestino.AddDate(0, 0, dia-1).Format(formatoFecha))
}

// UnDiaAntes devuelve la fecha del día anterior.
func (d Date) UnDiaAntes() Date {
	return Date(d.Time().AddDate(0, 0, -1).Format(formatoFecha))
}

// AgregarDias devuelve la fecha N días después (o antes, si n es negativo).
func (d Date) AgregarDias(n int) Date {
	return Date(d.Time().AddDate(0, 0, n).Format(formatoFecha))
}

// Scan lee la fecha desde la base de datos. Acepta texto ISO y el time.Time
// que devuelven los drivers para columnas de tipo date.
func (d *Date) Scan(value any) error {
	if value == nil {
		*d = ""
		return nil
	}
	switch v := value.(type) {
	case time.Time:
		*d = Date(v.UTC().Format(formatoFecha))
	case string:
		*d = Date(v)
	case []byte:
		*d = Date(v)
	default:
		return fmt.Errorf("no se puede leer la fecha desde %T", value)
	}
	return nil
}

// Value escribe la fecha como texto ISO.
func (d Date) Value() (driver.Value, error) {
	if d == "" {
		return nil, nil
	}
	if !d.Valida() {
		return nil, ErrFechaInvalida
	}
	return string(d), nil
}

// MinutosPorDia es la cantidad de minutos de un día civil.
const MinutosPorDia = 24 * 60

// FormatearMinutos devuelve "H:MM" o "HH:MM" para una cantidad de minutos
// desde la medianoche. Es la forma en que se muestran las horas en la API.
func FormatearMinutos(minutos int) string {
	minutos = ((minutos % MinutosPorDia) + MinutosPorDia) % MinutosPorDia
	return fmt.Sprintf("%d:%02d", minutos/60, minutos%60)
}

// FormatearDuracion describe una cantidad de minutos en horas y minutos
// legibles: "1 h 30 min", "2 h", "45 min".
func FormatearDuracion(minutos int) string {
	h, m := minutos/60, minutos%60
	switch {
	case h == 0:
		return strconv.Itoa(m) + " min"
	case m == 0:
		return strconv.Itoa(h) + " h"
	default:
		return fmt.Sprintf("%d h %d min", h, m)
	}
}
