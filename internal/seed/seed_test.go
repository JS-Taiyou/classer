package seed

import (
	"strings"
	"testing"

	"github.com/JS-Taiyou/classer/internal/domain"
	"github.com/JS-Taiyou/classer/internal/scheduling"
)

// Dias distintos, incluidos fin y comienzo de año y un año bisiesto: el seed
// debe ser válido cualquier día que se cargue.
var diasDePrueba = []domain.Date{"2026-12-18", "2027-01-09", "2027-01-01", "2027-02-28", "2028-02-29", "2028-07-15", domain.Hoy()}

func TestDatosCumplenLasReglasCualquierDia(t *testing.T) {
	for _, hoy := range diasDePrueba {
		datos := Datos(hoy)
		avisos, err := Verificar(&datos, hoy, domain.ConfiguracionPorDefecto())
		if err != nil {
			t.Errorf("hoy %s: %v", hoy, err)
			continue
		}
		if avisos != 2 {
			t.Errorf("hoy %s: avisos de traslado = %d, se esperaban 2 (lunes y miércoles de Ana)", hoy, avisos)
		}
	}
}

func TestDatosContenido(t *testing.T) {
	hoy := domain.Date("2026-12-18")
	datos := Datos(hoy)

	if n := len(datos.Sedes); n != 3 {
		t.Errorf("sedes = %d, se esperaban 3", n)
	}
	if n := len(datos.Profesores); n != 7 {
		t.Errorf("profesores = %d, se esperaban 7", n)
	}
	if n := len(datos.Materias); n != 5 {
		t.Errorf("materias = %d, se esperaban 5", n)
	}
	if n := len(datos.Ciclos); n != 5 {
		t.Errorf("ciclos = %d, se esperaban 5", n)
	}
	if n := len(datos.Grupos); n != 20 {
		t.Errorf("grupos = %d, se esperaban 20", n)
	}

	t.Run("hay un ciclo finalizado, tres activos y uno programado", func(t *testing.T) {
		estados := map[domain.EstadoCiclo]int{}
		nombres := map[string]domain.Ciclo{}
		for _, c := range datos.Ciclos {
			estados[scheduling.EstadoCiclo(c, hoy)]++
			nombres[c.Nombre] = c
		}
		if estados[domain.CicloFinalizado] != 1 || estados[domain.CicloActivo] != 3 || estados[domain.CicloProgramado] != 1 {
			t.Errorf("estados = %v", estados)
		}
		if len(nombres) != len(datos.Ciclos) {
			t.Errorf("hay nombres de ciclo repetidos: %v", nombres)
		}
		// El ciclo que se preselecciona al abrir grupo es el actual.
		indice, razon := scheduling.CicloPorDefecto(datos.Ciclos, hoy)
		if razon != scheduling.CicloDefectoActivo || datos.Ciclos[indice].Nombre != "Diciembre 2026" {
			t.Errorf("ciclo por defecto = %s (%v), se esperaba Diciembre 2026 (activo)", datos.Ciclos[indice].Nombre, razon)
		}
	})

	t.Run("el nombre de cada grupo es único en su ciclo y su sede", func(t *testing.T) {
		vistos := map[string]bool{}
		for _, g := range datos.Grupos {
			clave := g.CicloID + "|" + g.SedeID + "|" + strings.ToLower(g.Nombre)
			if vistos[clave] {
				t.Errorf("el grupo %s está repetido en el mismo ciclo y sede", g.Nombre)
			}
			vistos[clave] = true
		}
	})

	t.Run("las aulas de cada bloque son de la misma sede que el grupo", func(t *testing.T) {
		sedeDeAula := map[string]string{}
		for _, a := range datos.Aulas {
			sedeDeAula[a.ID] = a.SedeID
		}
		for _, g := range datos.Grupos {
			for _, b := range datos.Bloques {
				if b.GrupoID != g.ID || b.AulaID == nil {
					continue
				}
				if sedeDeAula[*b.AulaID] != g.SedeID {
					t.Errorf("el grupo %s usa un aula de otra sede", g.Nombre)
				}
			}
		}
	})

	t.Run("profesores: RFC y correos únicos, y todos los campos obligatorios", func(t *testing.T) {
		rfcs, correos := map[string]bool{}, map[string]bool{}
		for _, p := range datos.Profesores {
			if rfcs[p.RFC] {
				t.Errorf("RFC repetido: %s", p.RFC)
			}
			if correos[p.Email] {
				t.Errorf("correo repetido: %s", p.Email)
			}
			rfcs[p.RFC], correos[p.Email] = true, true
			if p.Nombres == "" || p.Apellidos == "" {
				t.Errorf("el profesor %+v no tiene nombres o apellidos", p)
			}
		}
	})

	t.Run("situaciones que el seed debe traer", func(t *testing.T) {
		grupos := map[string]domain.Grupo{}
		for _, g := range datos.Grupos {
			grupos[g.ID] = g
		}
		bloquesDe := map[string][]domain.BloqueHorario{}
		for _, b := range datos.Bloques {
			bloquesDe[b.GrupoID] = append(bloquesDe[b.GrupoID], b)
		}

		mixto, conDescanso, dosEnUnDia, sinProfesor, duracionPorDia := false, false, false, false, false
		for id, g := range grupos {
			bloques := bloquesDe[id]
			modalidades := map[domain.ModalidadBloque]bool{}
			porDia := map[int]int{}
			duraciones := map[int]bool{}
			for _, b := range bloques {
				modalidades[b.Modalidad] = true
				porDia[b.DiaSemana]++
				duraciones[b.DuracionMin] = true
				if b.DescansoMin > 0 {
					conDescanso = true
				}
			}
			mixto = mixto || (modalidades[domain.ModalidadAula] && modalidades[domain.ModalidadDistancia])
			for _, n := range porDia {
				if n > 1 {
					dosEnUnDia = true
				}
			}
			if len(duraciones) > 1 {
				duracionPorDia = true
			}
			sinProfesor = sinProfesor || g.ProfesorID == nil
		}
		for nombre, está := range map[string]bool{
			"un grupo mixto (aula y distancia)":       mixto,
			"una clase con descanso":                  conDescanso,
			"un grupo con dos reuniones el mismo día": dosEnUnDia,
			"un grupo sin profesor":                   sinProfesor,
			"un grupo con duración distinta por día":  duracionPorDia,
		} {
			if !está {
				t.Errorf("falta %s", nombre)
			}
		}
	})
}

func TestVerificarDetectaProblemas(t *testing.T) {
	hoy := domain.Date("2026-12-18")
	cfg := domain.ConfiguracionPorDefecto()

	t.Run("un profesor con dos clases a la vez", func(t *testing.T) {
		datos := Datos(hoy)
		// La clase del martes de Bruno a las 14:00 se mueve a las 8:00, donde ya
		// está su matutino.
		for i, b := range datos.Bloques {
			if b.InicioMin == 14*60 && b.DiaSemana == 2 {
				datos.Bloques[i].InicioMin = 8 * 60
				break
			}
		}
		_, err := Verificar(&datos, hoy, cfg)
		if err == nil || !strings.Contains(err.Error(), "Bruno Medina Solís tiene dos clases a la vez el martes") {
			t.Errorf("Verificar() no detectó el solape, dio %v", err)
		}
	})

	t.Run("un profesor por encima del máximo de horas", func(t *testing.T) {
		datos := Datos(hoy)
		cfg := cfg
		cfg.MaximoHorasProfesor = 29
		_, err := Verificar(&datos, hoy, cfg)
		if err == nil || !strings.Contains(err.Error(), "supera el máximo de horas en el ciclo Diciembre 2026") {
			t.Errorf("Verificar() no detectó el exceso de horas, dio %v", err)
		}
	})

	t.Run("un bloque que rompe la regla del descanso", func(t *testing.T) {
		datos := Datos(hoy)
		for i, b := range datos.Bloques {
			if b.DescansoMin > 0 {
				datos.Bloques[i].DescansoEnMin = 10
				break
			}
		}
		_, err := Verificar(&datos, hoy, cfg)
		if err == nil || !strings.Contains(err.Error(), "descanso") {
			t.Errorf("Verificar() no detectó el descanso mal puesto, dio %v", err)
		}
	})

	t.Run("con margen 0 no hay avisos de traslado", func(t *testing.T) {
		datos := Datos(hoy)
		cfg := cfg
		cfg.MargenEntreSedesMin = 0
		avisos, err := Verificar(&datos, hoy, cfg)
		if err != nil || avisos != 0 {
			t.Errorf("Verificar() = (%d, %v), se esperaba (0, nil)", avisos, err)
		}
	})
}
