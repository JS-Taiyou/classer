package scheduling

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/JS-Taiyou/classer/internal/domain"
)

// FranjaHoraria es un tramo de minutos desde la medianoche en el que un
// profesor puede dar clase.
type FranjaHoraria struct {
	Inicio int `json:"inicio"`
	Fin    int `json:"fin"`
}

// DisponibilidadDeSede es lo que un profesor puede dar clase en una sede: de
// cada día de la semana (1 es lunes), sus tramos, ya unidos y en orden.
type DisponibilidadDeSede map[int][]FranjaHoraria

// Disponibilidad es lo que un profesor dijo que puede dar clase, por sede. La
// vacía significa que no lo capturó: entonces puede en cualquier sede y a
// cualquier hora, y no restringe nada.
//
// Lo de una sede no tiene nada que ver con lo de otra: puede dar clase a la
// misma hora en dos sedes, y lo decide el grupo que se le asigne. Por eso una
// clase solo cuenta con la disponibilidad de la sede de su grupo.
type Disponibilidad map[string]DisponibilidadDeSede

// NuevaDisponibilidad agrupa las franjas guardadas de un profesor por sede y
// por día, y une las que se tocan o se pisan: lo que importa es el tiempo
// disponible, no cómo se capturó. Así una clase puede abarcar dos franjas
// pegadas en un registro.
func NuevaDisponibilidad(filas []domain.Disponibilidad) Disponibilidad {
	d := Disponibilidad{}
	for _, fila := range filas {
		if d[fila.SedeID] == nil {
			d[fila.SedeID] = DisponibilidadDeSede{}
		}
		d[fila.SedeID][fila.DiaSemana] = append(d[fila.SedeID][fila.DiaSemana], FranjaHoraria{fila.InicioMin, fila.FinMin})
	}
	for _, deLaSede := range d {
		for dia, tramos := range deLaSede {
			deLaSede[dia] = unirTramos(tramos)
		}
	}
	return d
}

// unirTramos ordena los tramos por inicio y funde los que se solapan o quedan
// pegados en uno solo que los cubre.
func unirTramos(tramos []FranjaHoraria) []FranjaHoraria {
	slices.SortFunc(tramos, func(a, b FranjaHoraria) int { return cmp.Compare(a.Inicio, b.Inicio) })
	unidos := make([]FranjaHoraria, 0, len(tramos))
	for _, tramo := range tramos {
		if ultimo := len(unidos) - 1; ultimo >= 0 && tramo.Inicio <= unidos[ultimo].Fin {
			unidos[ultimo].Fin = max(unidos[ultimo].Fin, tramo.Fin)
			continue
		}
		unidos = append(unidos, tramo)
	}
	return unidos
}

// FranjaSemanal es una franja con su día, tal como viaja a la interfaz para
// sombrear en la vista previa lo que el profesor puede.
type FranjaSemanal struct {
	DiaSemana int `json:"diaSemana"`
	Inicio    int `json:"inicio"`
	Fin       int `json:"fin"`
}

// EnSede devuelve la disponibilidad del profesor en una sede, como franjas por
// día y en orden. Vacía si no tiene ninguna ahí.
func (d Disponibilidad) EnSede(sedeID string) []FranjaSemanal {
	deLaSede := d[sedeID]
	dias := slices.Sorted(maps.Keys(deLaSede))
	franjas := make([]FranjaSemanal, 0)
	for _, dia := range dias {
		for _, tramo := range deLaSede[dia] {
			franjas = append(franjas, FranjaSemanal{DiaSemana: dia, Inicio: tramo.Inicio, Fin: tramo.Fin})
		}
	}
	return franjas
}

// Cubre indica si un tramo de un día cabe entero en la disponibilidad de una
// sede.
func (d Disponibilidad) Cubre(sedeID string, diaSemana, inicio, fin int) bool {
	for _, tramo := range d[sedeID][diaSemana] {
		if tramo.Inicio <= inicio && fin <= tramo.Fin {
			return true
		}
	}
	return false
}

// FueraDeDisponibilidad revisa los bloques de un grupo contra lo que su
// profesor puede dar clase en la sede del grupo: cada clase tiene que caber
// entera, descanso incluido, en la disponibilidad de ese día en esa sede.
// Devuelve un error por clase que no cabe. Con disponibilidad vacía no hay
// restricción y no devuelve nada; los bloques que ya no pasan su propia
// validación no se revisan, porque ya tienen su error.
//
// Si el profesor no tiene ninguna franja en la sede del grupo, el error es del
// grupo y no de cada clase: se le asignó una sede en la que no puede dar clase.
func FueraDeDisponibilidad(candidatos []domain.BloqueHorario, sedeID string, disponibilidad Disponibilidad) domain.ErroresValidacion {
	if len(disponibilidad) == 0 {
		return nil
	}
	if _, puedeEnLaSede := disponibilidad[sedeID]; !puedeEnLaSede {
		return domain.ErroresValidacion{{Campo: "profesorId", Mensaje: "El profesor no tiene disponibilidad en esta sede."}}
	}
	var errs domain.ErroresValidacion
	for i, bloque := range candidatos {
		if len(ValidarBloque(bloque)) > 0 || disponibilidad.Cubre(sedeID, bloque.DiaSemana, bloque.InicioMin, Fin(bloque)) {
			continue
		}
		errs = append(errs, domain.ErrorCampo{Campo: fmt.Sprintf("bloques.%d.diaSemana", i), Mensaje: sinDisponibilidadEl(bloque.DiaSemana)})
		// Ese día sí puede, pero no a esa hora: se le dice cuándo.
		if tramos := disponibilidad[sedeID][bloque.DiaSemana]; len(tramos) > 0 {
			errs[len(errs)-1] = domain.ErrorCampo{
				Campo:   fmt.Sprintf("bloques.%d.inicioMin", i),
				Mensaje: fmt.Sprintf("Este profesor no puede a esta hora: el %s puede %s en esta sede.", diaEnMinuscula(bloque.DiaSemana), DescribirTramos(tramos)),
			}
		}
	}
	return errs
}

// sinDisponibilidadEl explica que el profesor no puede dar clase un día en la
// sede del grupo.
func sinDisponibilidadEl(diaSemana int) string {
	return fmt.Sprintf("Este profesor no puede dar clase el %s en esta sede.", diaEnMinuscula(diaSemana))
}

func diaEnMinuscula(diaSemana int) string {
	return strings.ToLower(NombreDia(diaSemana))
}

// DescribirTramos nombra varios tramos: "de 7:00 a 10:00 y de 16:00 a 20:00".
func DescribirTramos(tramos []FranjaHoraria) string {
	partes := make([]string, len(tramos))
	for i, tramo := range tramos {
		partes[i] = "de " + domain.FormatearMinutos(tramo.Inicio) + " a " + domain.FormatearMinutos(tramo.Fin)
	}
	return unirConY(partes)
}

// unirConY une una lista en español: "a y b", "a, b y c".
func unirConY(partes []string) string {
	switch len(partes) {
	case 0:
		return ""
	case 1:
		return partes[0]
	}
	return strings.Join(partes[:len(partes)-1], ", ") + " y " + partes[len(partes)-1]
}

// ClaseFuera es una clase que no cabe en la disponibilidad de su profesor.
type ClaseFuera struct {
	DiaSemana int `json:"diaSemana"`
	Inicio    int `json:"inicio"`
	Fin       int `json:"fin"`
	// Disponible es lo que el profesor puede ese día en esa sede. Vacío si ese
	// día no puede ninguno, o si no puede en toda la sede.
	Disponible []FranjaHoraria `json:"disponible"`
}

// GrupoFueraDeDisponibilidad es un grupo con clases fuera de la disponibilidad
// de su profesor en la sede del grupo.
type GrupoFueraDeDisponibilidad struct {
	GrupoID     string `json:"grupoId"`
	GrupoNombre string `json:"grupoNombre"`
	SedeID      string `json:"sedeId"`
	SedeNombre  string `json:"sedeNombre"`
	CicloNombre string `json:"cicloNombre"`
	// SinDisponibleEnLaSede dice si el profesor no tiene ninguna franja en la
	// sede del grupo: entonces todas sus clases quedan fuera.
	SinDisponibilidadEnLaSede bool         `json:"sinDisponibilidadEnLaSede"`
	Clases                    []ClaseFuera `json:"clases"`
}

// Descripcion nombra el grupo y las clases que quedan fuera, en una línea:
// "«Inglés – G1» en Centro: lunes de 10:00 a 12:00 y miércoles de 10:00 a 12:00".
func (g GrupoFueraDeDisponibilidad) Descripcion() string {
	if g.SinDisponibilidadEnLaSede {
		return fmt.Sprintf("«%s» en %s: el profesor no tiene disponibilidad en esa sede.", g.GrupoNombre, g.SedeNombre)
	}
	clases := make([]string, len(g.Clases))
	for i, clase := range g.Clases {
		clases[i] = fmt.Sprintf("%s de %s a %s", diaEnMinuscula(clase.DiaSemana), domain.FormatearMinutos(clase.Inicio), domain.FormatearMinutos(clase.Fin))
	}
	return fmt.Sprintf("«%s» en %s: %s.", g.GrupoNombre, g.SedeNombre, unirConY(clases))
}

// GruposFueraDeDisponibilidad devuelve, de los grupos dados, los que tienen
// alguna clase fuera de la disponibilidad de su profesor en la sede del grupo.
// Se usa al cambiar la disponibilidad de un profesor: lo que ya tiene asignado
// en los ciclos que siguen vigentes tiene que seguir cabiendo. Los grupos sin
// profesor no cuentan, y sin disponibilidad ninguno queda fuera.
func GruposFueraDeDisponibilidad(grupos []domain.GrupoDetalle, disponibilidad Disponibilidad) []GrupoFueraDeDisponibilidad {
	if len(disponibilidad) == 0 {
		return nil
	}
	var fuera []GrupoFueraDeDisponibilidad
	for _, grupo := range grupos {
		if grupo.Profesor == nil {
			continue
		}
		f := GrupoFueraDeDisponibilidad{
			GrupoID:                   grupo.Grupo.ID,
			GrupoNombre:               grupo.Grupo.Nombre,
			SedeID:                    grupo.Grupo.SedeID,
			SedeNombre:                grupo.Sede.Nombre,
			CicloNombre:               grupo.Ciclo.Nombre,
			SinDisponibilidadEnLaSede: false,
		}
		if _, puedeEnLaSede := disponibilidad[grupo.Grupo.SedeID]; !puedeEnLaSede {
			f.SinDisponibilidadEnLaSede = true
		}
		for _, bloque := range grupo.Bloques {
			if !f.SinDisponibilidadEnLaSede && disponibilidad.Cubre(grupo.Grupo.SedeID, bloque.DiaSemana, bloque.InicioMin, Fin(bloque)) {
				continue
			}
			f.Clases = append(f.Clases, ClaseFuera{
				DiaSemana: bloque.DiaSemana, Inicio: bloque.InicioMin, Fin: Fin(bloque),
				Disponible: disponibilidad[grupo.Grupo.SedeID][bloque.DiaSemana],
			})
		}
		if len(f.Clases) > 0 {
			fuera = append(fuera, f)
		}
	}
	return fuera
}
