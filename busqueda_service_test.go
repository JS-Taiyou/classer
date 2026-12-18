package main

import (
	"errors"
	"slices"
	"testing"

	"github.com/JS-Taiyou/classer/internal/domain"
	"github.com/JS-Taiyou/classer/internal/scheduling"
)

func TestBusquedaAvanzada(t *testing.T) {
	conexion, datos := nuevaTiendaDeServicio(t)
	servicio := &BusquedaService{conexion: conexion}
	hoy := domain.Hoy()

	// Lo que se espera se saca de los datos de demostración con recorridos
	// propios, para no dar por bueno lo que se quiere comprobar.
	vigente := func(grupo domain.Grupo) bool {
		for _, ciclo := range datos.Ciclos {
			if ciclo.ID == grupo.CicloID {
				return ciclo.FechaFin >= hoy
			}
		}
		return false
	}
	// cumpleDeja los grupos de demostración vigentes que pasan un filtro.
	cumplen := func(filtro func(grupo domain.Grupo, bloques []domain.BloqueHorario) bool) []domain.Grupo {
		var salida []domain.Grupo
		for _, grupo := range datos.Grupos {
			if !vigente(grupo) {
				continue
			}
			var bloques []domain.BloqueHorario
			for _, bloque := range datos.Bloques {
				if bloque.GrupoID == grupo.ID {
					bloques = append(bloques, bloque)
				}
			}
			if filtro(grupo, bloques) {
				salida = append(salida, grupo)
			}
		}
		return salida
	}
	var centro domain.Sede
	var ana, bruno, erica domain.Profesor
	var inglesIntermedio domain.Materia
	for _, s := range datos.Sedes {
		if s.Nombre == "Centro" {
			centro = s
		}
	}
	for _, m := range datos.Materias {
		if m.Nombre == "Inglés Intermedio" {
			inglesIntermedio = m
		}
	}
	for _, p := range datos.Profesores {
		switch p.Apellidos {
		case "Torres Rangel":
			ana = p
		case "Medina Solís":
			bruno = p
		case "Villaseñor Núñez":
			erica = p
		}
	}
	tipoDeError := func(err error) (string, *ErrorAPI) {
		t.Helper()
		var api *ErrorAPI
		if !errors.As(err, &api) {
			t.Fatalf("se esperaba un ErrorAPI, vino %v", err)
		}
		return api.Tipo, api
	}

	t.Run("profesores que dan clase en una sede", func(t *testing.T) {
		got, err := servicio.Buscar(t.Context(), scheduling.BuscarProfesores, scheduling.CriteriosDeBusqueda{SedeID: centro.ID, Vigentes: true})
		if err != nil {
			t.Fatalf("Buscar() error = %v", err)
		}
		var esperados []string
		for _, grupo := range cumplen(func(g domain.Grupo, _ []domain.BloqueHorario) bool { return g.SedeID == centro.ID }) {
			if g := grupo.ProfesorID; g != nil && !slices.Contains(esperados, *g) {
				esperados = append(esperados, *g)
			}
		}
		slices.Sort(esperados)
		var obtenidos []string
		for _, p := range got.Profesores {
			obtenidos = append(obtenidos, p.Profesor.ID)
		}
		slices.Sort(obtenidos)
		if !slices.Equal(obtenidos, esperados) {
			t.Fatalf("los profesores de Centro son %v y salieron %v", esperados, obtenidos)
		}
		// En Centro dan clase Ana y Erica, no Bruno.
		i := slices.IndexFunc(got.Profesores, func(p scheduling.ProfesorEncontrado) bool { return p.Profesor.ID == ana.ID })
		if i < 0 || !slices.ContainsFunc(got.Profesores, func(p scheduling.ProfesorEncontrado) bool { return p.Profesor.ID == erica.ID }) ||
			slices.ContainsFunc(got.Profesores, func(p scheduling.ProfesorEncontrado) bool { return p.Profesor.ID == bruno.ID }) {
			t.Fatalf("se esperaba a Ana y Erica y no a Bruno: %+v", got.Profesores)
		}
		// Sus grupos de Centro son los dos de 4 h del ciclo actual y otro de 4 h
		// del próximo, que no se solapa: la semana con más clases es de 8 h.
		if got.Profesores[i].Grupos != 3 || got.Profesores[i].Minutos != 8*60 || !slices.Equal(got.Profesores[i].Sedes, []string{"Centro"}) {
			t.Errorf("Ana sale con %d grupos, %d min y sedes %v, se esperaba 3, 480 y solo Centro", got.Profesores[i].Grupos, got.Profesores[i].Minutos, got.Profesores[i].Sedes)
		}
	})

	t.Run("sedes donde se imparte una materia", func(t *testing.T) {
		got, err := servicio.Buscar(t.Context(), scheduling.BuscarSedes, scheduling.CriteriosDeBusqueda{MateriaID: inglesIntermedio.ID, Vigentes: true})
		if err != nil {
			t.Fatalf("Buscar() error = %v", err)
		}
		var esperadas []string
		for _, grupo := range cumplen(func(g domain.Grupo, _ []domain.BloqueHorario) bool { return g.MateriaID == inglesIntermedio.ID }) {
			if !slices.Contains(esperadas, grupo.SedeID) {
				esperadas = append(esperadas, grupo.SedeID)
			}
		}
		if len(got.Sedes) != len(esperadas) {
			t.Fatalf("el Inglés Intermedio se imparte en %d sedes y salieron %d: %+v", len(esperadas), len(got.Sedes), got.Sedes)
		}
		for _, sede := range got.Sedes {
			if !slices.Contains(esperadas, sede.Sede.ID) || sede.Grupos == 0 || sede.Minutos == 0 {
				t.Errorf("salió una sede que no era o sin grupos: %+v", sede)
			}
		}
		nombres := make([]string, len(got.Sedes))
		for i, sede := range got.Sedes {
			nombres[i] = sede.Sede.Nombre
		}
		if !slices.IsSorted(nombres) {
			t.Errorf("las sedes no van por nombre: %v", nombres)
		}
	})

	t.Run("grupos con clase los lunes", func(t *testing.T) {
		got, err := servicio.Buscar(t.Context(), scheduling.BuscarGrupos, scheduling.CriteriosDeBusqueda{Dia: 1, Vigentes: true})
		if err != nil {
			t.Fatalf("Buscar() error = %v", err)
		}
		esperados := cumplen(func(_ domain.Grupo, bloques []domain.BloqueHorario) bool {
			return slices.ContainsFunc(bloques, func(b domain.BloqueHorario) bool { return b.DiaSemana == 1 })
		})
		if len(got.Grupos) != len(esperados) {
			t.Fatalf("hay %d grupos vigentes con clase los lunes y salieron %d", len(esperados), len(got.Grupos))
		}
		for _, grupo := range got.Grupos {
			if !slices.ContainsFunc(esperados, func(g domain.Grupo) bool { return g.ID == grupo.Resumen.ID }) {
				t.Errorf("salió un grupo sin clase los lunes: %+v", grupo.Resumen)
			}
		}
		// Del ciclo que empieza más reciente al más antiguo.
		for i := 1; i < len(got.Grupos); i++ {
			if got.Grupos[i-1].CicloFechaInicio < got.Grupos[i].CicloFechaInicio {
				t.Fatalf("los grupos no van del ciclo más reciente al más antiguo: %+v antes de %+v", got.Grupos[i-1].Resumen, got.Grupos[i].Resumen)
			}
		}
	})

	t.Run("los filtros se combinan sobre la misma clase", func(t *testing.T) {
		// Los martes a partir de las 14:00: hace falta una clase que cumpla las dos.
		tarde := 14 * 60
		got, err := servicio.Buscar(t.Context(), scheduling.BuscarGrupos, scheduling.CriteriosDeBusqueda{Dia: 2, InicioDesdeMin: &tarde, Vigentes: true})
		if err != nil {
			t.Fatalf("Buscar() error = %v", err)
		}
		esperados := cumplen(func(_ domain.Grupo, bloques []domain.BloqueHorario) bool {
			return slices.ContainsFunc(bloques, func(b domain.BloqueHorario) bool { return b.DiaSemana == 2 && b.InicioMin >= tarde })
		})
		if len(got.Grupos) != len(esperados) {
			t.Fatalf("hay %d grupos con clase los martes a partir de las 14:00 y salieron %d", len(esperados), len(got.Grupos))
		}
	})

	t.Run("por horas por semana", func(t *testing.T) {
		// Bruno está en las 30 h; Ana, en 10.
		desde := 25 * 60
		got, err := servicio.Buscar(t.Context(), scheduling.BuscarProfesores, scheduling.CriteriosDeBusqueda{HorasDesdeMin: &desde, CicloID: cicloQueEmpieza(t, datos.Ciclos, hoy.AgregarDias(-8)).ID})
		if err != nil {
			t.Fatalf("Buscar() error = %v", err)
		}
		ids := []string{}
		for _, p := range got.Profesores {
			ids = append(ids, p.Profesor.ID)
		}
		if !slices.Contains(ids, bruno.ID) || slices.Contains(ids, ana.ID) {
			t.Errorf("con 25 h o más salieron %v, se esperaba a Bruno y no a Ana", ids)
		}
	})

	t.Run("aulas", func(t *testing.T) {
		got, err := servicio.Buscar(t.Context(), scheduling.BuscarAulas, scheduling.CriteriosDeBusqueda{SedeID: centro.ID, Vigentes: true})
		if err != nil {
			t.Fatalf("Buscar() error = %v", err)
		}
		if !slices.ContainsFunc(got.Aulas, func(a scheduling.AulaEncontrada) bool { return a.Aula.Nombre == "Aula 1" }) {
			t.Fatalf("se esperaba el Aula 1 de Centro entre las aulas: %+v", got.Aulas)
		}
		for _, aula := range got.Aulas {
			if aula.SedeNombre != "Centro" || aula.Grupos == 0 || aula.Minutos == 0 || aula.Aula.SedeID != centro.ID {
				t.Errorf("un aula salió mal: %+v", aula)
			}
		}
	})

	t.Run("errores", func(t *testing.T) {
		_, err := servicio.Buscar(t.Context(), scheduling.TipoDeResultado("clases"), scheduling.CriteriosDeBusqueda{})
		if tipo, api := tipoDeError(err); tipo != tipoValidacion || api.Mensaje == "" {
			t.Errorf("Buscar(clases) error = %s (%s), se esperaba validacion", tipo, api.Mensaje)
		}
		de, a := 20*60, 10*60
		_, err = servicio.Buscar(t.Context(), scheduling.BuscarGrupos, scheduling.CriteriosDeBusqueda{HorasDesdeMin: &de, HorasHastaMin: &a})
		if tipo, api := tipoDeError(err); tipo != tipoValidacion || len(api.Errores) != 1 || api.Errores[0].Campo != "horasDesdeMin" {
			t.Errorf("Buscar(rango al revés) error = %s %+v, se esperaba validacion en horasDesdeMin", tipo, api.Errores)
		}
	})

	t.Run("sin resultados las listas no son nulas", func(t *testing.T) {
		// Nadie da clase en domingo.
		got, err := servicio.Buscar(t.Context(), scheduling.BuscarGrupos, scheduling.CriteriosDeBusqueda{Dia: 7, Vigentes: true})
		if err != nil || got.Grupos == nil || len(got.Grupos) != 0 || got.Profesores == nil || got.Aulas == nil {
			t.Errorf("buscar grupos en domingo = %+v (err %v), se esperaba una lista vacía y las demás vacías", got, err)
		}
	})
}

// cicloQueEmpieza da el ciclo de demostración que empieza tal día.
func cicloQueEmpieza(t *testing.T, ciclos []domain.Ciclo, inicio domain.Date) domain.Ciclo {
	t.Helper()
	for _, ciclo := range ciclos {
		if ciclo.FechaInicio == inicio {
			return ciclo
		}
	}
	t.Fatalf("no hay ciclo que empiece el %s", inicio)
	return domain.Ciclo{}
}
