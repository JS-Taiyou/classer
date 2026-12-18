package scheduling

import (
	"sort"
	"strings"

	"github.com/JS-Taiyou/classer/internal/domain"
)

// ResumenDeGrupo describe un grupo para listarlo, sin su calendario completo.
type ResumenDeGrupo struct {
	ID           string `json:"id"`
	Nombre       string `json:"nombre"`
	Materia      string `json:"materia"`
	MateriaColor string `json:"materiaColor"`
	// Profesor es el nombre completo, o vacío si el grupo aún no tiene.
	Profesor string             `json:"profesor"`
	Sede     string             `json:"sede"`
	Ciclo    string             `json:"ciclo"`
	CicloID  string             `json:"cicloId"`
	Estado   domain.EstadoCiclo `json:"estado"`
	// Horario es una línea que resume las reuniones de la semana.
	Horario string `json:"horario"`
	// Minutos son los de clase por semana, descansos aparte.
	Minutos int `json:"minutos"`
}

// ResumirGrupo condensa un grupo en lo que hace falta para listarlo.
func ResumirGrupo(grupo domain.GrupoDetalle, hoy domain.Date) ResumenDeGrupo {
	resumen := ResumenDeGrupo{
		ID:           grupo.Grupo.ID,
		Nombre:       grupo.Grupo.Nombre,
		Materia:      grupo.Materia.Nombre,
		MateriaColor: grupo.Materia.Color,
		Sede:         grupo.Sede.Nombre,
		Ciclo:        grupo.Ciclo.Nombre,
		CicloID:      grupo.Ciclo.ID,
		Estado:       EstadoCiclo(grupo.Ciclo, hoy),
		Horario:      DescribirHorario(grupo.Bloques),
		Minutos:      HorasSemanales(grupo.Bloques).ClaseMin,
	}
	if grupo.Profesor != nil {
		resumen.Profesor = grupo.Profesor.NombreCompleto()
	}
	return resumen
}

// DescribirHorario resume las reuniones semanales de un grupo en una línea:
// "Lun y Mié 10:00–12:00 · Sáb 9:00–12:20". Las reuniones con el mismo horario
// se agrupan y van antes las que empiezan más temprano. El fin incluye el
// descanso, igual que el tramo que reserva el bloque.
func DescribirHorario(bloques []domain.BloqueHorario) string {
	type horario struct{ inicio, fin int }
	diasDe := map[horario][]int{}
	var orden []horario
	for _, bloque := range bloques {
		clave := horario{bloque.InicioMin, Fin(bloque)}
		if _, visto := diasDe[clave]; !visto {
			orden = append(orden, clave)
		}
		diasDe[clave] = append(diasDe[clave], bloque.DiaSemana)
	}
	sort.Slice(orden, func(i, j int) bool {
		if orden[i].inicio != orden[j].inicio {
			return orden[i].inicio < orden[j].inicio
		}
		return orden[i].fin < orden[j].fin
	})

	partes := make([]string, 0, len(orden))
	for _, clave := range orden {
		partes = append(partes, unirDias(diasDe[clave])+" "+domain.FormatearMinutos(clave.inicio)+"–"+domain.FormatearMinutos(clave.fin))
	}
	return strings.Join(partes, " · ")
}

// unirDias nombra los días de una reunión en orden: "Lun", "Lun y Mié",
// "Lun, Mié y Vie".
func unirDias(dias []int) string {
	dias = append([]int(nil), dias...)
	sort.Ints(dias)
	abreviados := NombresDiasAbreviados()
	nombres := make([]string, 0, len(dias))
	for _, dia := range dias {
		if dia >= 1 && dia <= len(abreviados) {
			nombres = append(nombres, abreviados[dia-1])
		}
	}
	switch len(nombres) {
	case 0:
		return ""
	case 1:
		return nombres[0]
	default:
		return strings.Join(nombres[:len(nombres)-1], ", ") + " y " + nombres[len(nombres)-1]
	}
}

// HorasPorMateria son los minutos de clase semanales de un profesor en una materia.
type HorasPorMateria struct {
	Materia domain.Materia `json:"materia"`
	Minutos int            `json:"minutos"`
}

// CargaSemanal es lo que un profesor tiene asignado cada semana.
type CargaSemanal struct {
	// Minutos de clase por semana, descansos aparte.
	Minutos int `json:"minutos"`
	// DeUltimoCiclo es true cuando hoy no hay ningún ciclo activo con grupos
	// suyos y las horas son las del último ciclo terminado.
	DeUltimoCiclo bool `json:"deUltimoCiclo"`
	// PorMateria desglosa los minutos por materia.
	PorMateria []HorasPorMateria `json:"porMateria"`
	// Sedes son los nombres de las sedes donde imparte.
	Sedes []string `json:"sedes"`
}

// CargaDelProfesor resume lo que un profesor tiene asignado: la suma de sus
// grupos de los ciclos activos hoy, en todas las sedes. Si ninguno de sus
// grupos cae en un ciclo activo, toma los del último ciclo terminado y lo
// señala, para no dejar la ficha en cero por cambio de ciclo.
func CargaDelProfesor(grupos []domain.GrupoDetalle, hoy domain.Date) CargaSemanal {
	var activos, terminados []domain.GrupoDetalle
	for _, grupo := range grupos {
		switch EstadoCiclo(grupo.Ciclo, hoy) {
		case domain.CicloActivo:
			activos = append(activos, grupo)
		case domain.CicloFinalizado:
			terminados = append(terminados, grupo)
		}
	}

	cuenta := activos
	var carga CargaSemanal
	if len(cuenta) == 0 {
		// El ciclo terminado que terminó más recientemente.
		var ultimo domain.Date
		for _, grupo := range terminados {
			if grupo.Ciclo.FechaFin.DespuesDe(ultimo) {
				ultimo = grupo.Ciclo.FechaFin
			}
		}
		for _, grupo := range terminados {
			if grupo.Ciclo.FechaFin == ultimo {
				cuenta = append(cuenta, grupo)
			}
		}
		carga.DeUltimoCiclo = len(cuenta) > 0
	}

	porMateria := map[string]*HorasPorMateria{}
	sedes := map[string]string{}
	for _, grupo := range cuenta {
		minutos := HorasSemanales(grupo.Bloques).ClaseMin
		carga.Minutos += minutos
		horas := porMateria[grupo.Materia.ID]
		if horas == nil {
			horas = &HorasPorMateria{Materia: grupo.Materia}
			porMateria[grupo.Materia.ID] = horas
		}
		horas.Minutos += minutos
		sedes[grupo.Sede.Nombre] = grupo.Sede.Nombre
	}
	for _, horas := range porMateria {
		carga.PorMateria = append(carga.PorMateria, *horas)
	}
	carga.PorMateria = domain.Ordenar(carga.PorMateria, func(h HorasPorMateria) string { return h.Materia.Nombre })
	for _, sede := range sedes {
		carga.Sedes = append(carga.Sedes, sede)
	}
	carga.Sedes = domain.Ordenar(carga.Sedes, func(s string) string { return s })
	return carga
}
