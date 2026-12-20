package seed

import (
	"fmt"
	"sort"
	"strings"

	"github.com/JS-Taiyou/classer/internal/domain"
	"github.com/JS-Taiyou/classer/internal/scheduling"
	"github.com/JS-Taiyou/classer/internal/store"
)

// Verificar comprueba que el conjunto cumpla las reglas que la aplicación
// aplica al guardar un grupo: campos obligatorios, bloques válidos, ningún
// profesor con dos clases a la misma hora en ciclos que se solapan, ninguna
// aula ocupada dos veces, nadie por encima del máximo de horas y, para quien
// tiene disponibilidad capturada, ninguna clase fuera de ella. Los avisos de
// traslado entre sedes no impiden guardar, así que solo se devuelven contados.
//
// Usa las mismas funciones del paquete scheduling, de modo que si una regla
// cambia y el seed deja de ser válido, el comando de carga se niega a escribir.
func Verificar(datos *store.Datos, hoy domain.Date, cfg domain.Configuracion) (avisosTraslado int, err error) {
	problemas := verificarCampos(datos)
	avisos, problemasDeHorario := verificarHorarios(datos, hoy, cfg)
	problemas = append(problemas, problemasDeHorario...)
	if len(problemas) > 0 {
		sort.Strings(problemas)
		return avisos, fmt.Errorf("los datos de demostración no cumplen las reglas:\n- %s", strings.Join(problemas, "\n- "))
	}
	return avisos, nil
}

// verificarCampos revisa cada fila con su propia validación y cada bloque con
// las reglas del horario.
func verificarCampos(datos *store.Datos) []string {
	var problemas []string
	revisar := func(que string, errs domain.ErroresValidacion) {
		for _, e := range errs {
			problemas = append(problemas, fmt.Sprintf("%s: %s (%s)", que, e.Mensaje, e.Campo))
		}
	}
	for _, sede := range datos.Sedes {
		revisar("la sede "+sede.Nombre, sede.Validar())
	}
	for _, aula := range datos.Aulas {
		revisar("el aula "+aula.Nombre, aula.Validar())
	}
	for _, p := range datos.Profesores {
		revisar("el profesor "+p.NombreCompleto(), p.Validar())
	}
	nombresDeProfesor := make(map[string]string, len(datos.Profesores))
	for _, p := range datos.Profesores {
		nombresDeProfesor[p.ID] = p.NombreCompleto()
	}
	vistas := map[domain.Disponibilidad]bool{}
	for _, d := range datos.Disponibilidad {
		// Sin el identificador ni las marcas: la misma franja dos veces se nota.
		franja := d
		franja.Modelo = domain.Modelo{}
		if vistas[franja] {
			problemas = append(problemas, fmt.Sprintf("la disponibilidad de %s repite una franja", nombresDeProfesor[d.ProfesorID]))
		}
		vistas[franja] = true
		revisar("una franja de disponibilidad de "+nombresDeProfesor[d.ProfesorID], d.Validar())
	}
	for _, m := range datos.Materias {
		revisar("la materia "+m.Nombre, m.Validar())
	}
	for _, c := range datos.Ciclos {
		revisar("el ciclo "+c.Nombre, c.Validar())
	}
	for _, g := range datos.Grupos {
		revisar("el grupo "+g.Nombre, g.Validar())
	}
	grupos := map[string]domain.Grupo{}
	for _, g := range datos.Grupos {
		grupos[g.ID] = g
	}
	for _, b := range datos.Bloques {
		revisar(fmt.Sprintf("un bloque del grupo %s", grupos[b.GrupoID].Nombre), scheduling.ValidarBloque(b))
	}
	return problemas
}

// verificarHorarios cruza los bloques entre sí: profesores, aulas, máximo de
// horas y avisos de traslado.
func verificarHorarios(datos *store.Datos, hoy domain.Date, cfg domain.Configuracion) (avisosTraslado int, problemas []string) {
	ciclos := make(map[string]domain.Ciclo, len(datos.Ciclos))
	for _, c := range datos.Ciclos {
		ciclos[c.ID] = c
	}
	nombres := make(map[string]string, len(datos.Profesores))
	for _, p := range datos.Profesores {
		nombres[p.ID] = p.NombreCompleto()
	}
	nombresDeAula := make(map[string]string, len(datos.Aulas))
	for _, a := range datos.Aulas {
		nombresDeAula[a.ID] = a.Nombre
	}
	nombresDeSede := make(map[string]string, len(datos.Sedes))
	for _, s := range datos.Sedes {
		nombresDeSede[s.ID] = s.Nombre
	}
	disponibilidadDe := make(map[string][]domain.Disponibilidad, len(datos.Profesores))
	for _, d := range datos.Disponibilidad {
		disponibilidadDe[d.ProfesorID] = append(disponibilidadDe[d.ProfesorID], d)
	}

	// clase es un bloque con su ciclo y su grupo, listo para compararse.
	type clase struct {
		scheduling.BloqueExistente
		ciclo domain.Ciclo
	}
	porProfesor := map[string][]clase{}
	porAula := map[string][]clase{}
	for _, g := range datos.Grupos {
		for _, b := range datos.Bloques {
			if b.GrupoID != g.ID {
				continue
			}
			c := clase{
				Bloque:      b,
				GrupoID:     g.ID,
				GrupoNombre: g.Nombre,
				SedeID:      g.SedeID,
				ProfesorID:  g.ProfesorID,
				AulaID:      b.AulaID,
				ciclo:       ciclos[g.CicloID],
			}
			if g.ProfesorID != nil {
				porProfesor[*g.ProfesorID] = append(porProfesor[*g.ProfesorID], c)
			}
			if b.AulaID != nil {
				porAula[*b.AulaID] = append(porAula[*b.AulaID], c)
			}
		}
	}

	// Dos clases a la misma hora en ciclos que se solapan, para el mismo
	// profesor o para la misma aula.
	dobleUso := func(recursos map[string][]clase, quien func(string) string) {
		for id, lista := range recursos {
			for i := range lista {
				for j := i + 1; j < len(lista); j++ {
					a, b := lista[i], lista[j]
					if scheduling.CiclosSeSolapan(a.ciclo, b.ciclo) && scheduling.SeSolapan(a.Bloque, b.Bloque) {
						problemas = append(problemas, fmt.Sprintf("%s tiene dos clases a la vez el %s: «%s» y «%s»",
							quien(id), strings.ToLower(scheduling.NombreDia(a.Bloque.DiaSemana)), a.GrupoNombre, b.GrupoNombre))
					}
				}
			}
		}
	}
	dobleUso(porProfesor, func(id string) string { return nombres[id] })
	dobleUso(porAula, func(id string) string { return "el aula " + nombresDeAula[id] })

	for id, lista := range porProfesor {
		// Lo que el profesor ya tiene en cada ciclo, sumando sus grupos.
		asignadas := map[string]scheduling.CargaAsignada{}
		for _, c := range lista {
			asignadas[c.ciclo.ID] = scheduling.CargaAsignada{Ciclo: c.ciclo, Minutos: asignadas[c.ciclo.ID].Minutos + c.Bloque.DuracionMin}
		}
		// Máximo de horas: en cada ciclo en curso o por empezar, ninguna semana
		// puede dejar al profesor por encima del tope.
		for _, ciclo := range datos.Ciclos {
			if scheduling.EstadoCiclo(ciclo, hoy) == domain.CicloFinalizado {
				continue
			}
			var cargas []scheduling.CargaAsignada
			for _, asignada := range asignadas {
				cargas = append(cargas, asignada)
			}
			if exceso, excede := scheduling.ExcesoDeHoras(ciclo, nil, cargas, cfg.MaximoHorasProfesor); excede {
				problemas = append(problemas, fmt.Sprintf("%s supera el máximo de horas en el ciclo %s: %s de clase por semana y el tope es de %d",
					nombres[id], ciclo.Nombre, domain.FormatearDuracion(exceso.TotalMin), cfg.MaximoHorasProfesor))
			}
		}

		// Avisos de traslado entre sedes. Cada par de clases se cuenta una vez.
		vistos := map[[2]string]bool{}
		for i := range lista {
			var existentes []scheduling.BloqueExistente
			for j, otra := range lista {
				if j != i && scheduling.CiclosSeSolapan(lista[i].ciclo, otra.ciclo) {
					existentes = append(existentes, otra.BloqueExistente)
				}
			}
			for _, aviso := range scheduling.AdvertenciasTraslado([]domain.BloqueHorario{lista[i].Bloque}, existentes, lista[i].SedeID, cfg.MargenEntreSedesMin) {
				a, b := lista[i].Bloque.ID, aviso.Con.Bloque.ID
				if a > b {
					a, b = b, a
				}
				vistos[[2]string{a, b}] = true
			}
		}
		avisosTraslado += len(vistos)

		// Con disponibilidad capturada, lo que tiene asignado en los ciclos que
		// siguen vigentes tiene que caber en ella, en la sede de cada grupo. La
		// de los ciclos terminados es historial: no se revisa.
		if disponibilidad := scheduling.NuevaDisponibilidad(disponibilidadDe[id]); len(disponibilidad) > 0 {
			for _, c := range lista {
				if scheduling.EstadoCiclo(c.ciclo, hoy) == domain.CicloFinalizado {
					continue
				}
				if disponibilidad.Cubre(c.SedeID, c.Bloque.DiaSemana, c.Bloque.InicioMin, scheduling.Fin(c.Bloque)) {
					continue
				}
				problemas = append(problemas, fmt.Sprintf("%s tiene una clase fuera de su disponibilidad en %s: «%s», %s de %s a %s",
					nombres[id], nombresDeSede[c.SedeID], c.GrupoNombre,
					strings.ToLower(scheduling.NombreDia(c.Bloque.DiaSemana)), domain.FormatearMinutos(c.Bloque.InicioMin), domain.FormatearMinutos(scheduling.Fin(c.Bloque))))
			}
		}
	}
	return avisosTraslado, problemas
}
