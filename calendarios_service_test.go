package main

import (
	"errors"
	"testing"

	"github.com/JS-Taiyou/classer/internal/domain"
	"github.com/JS-Taiyou/classer/internal/scheduling"
)

// minutosDeClase suma los minutos de clase de unas clases del calendario.
func minutosDeClase(clases []scheduling.ClaseDelCalendario) int {
	total := 0
	for _, clase := range clases {
		total += clase.Bloque.DuracionMin
	}
	return total
}

func TestCalendarioSemanal(t *testing.T) {
	conexion, datos := nuevaTiendaDeServicio(t)
	servicio := &CalendariosService{conexion: conexion}
	ciclos := &CiclosService{conexion: conexion}

	var ana domain.Profesor
	var centro domain.Sede
	for _, p := range datos.Profesores {
		if p.Apellidos == "Torres Rangel" {
			ana = p
		}
	}
	for _, s := range datos.Sedes {
		if s.Nombre == "Centro" {
			centro = s
		}
	}
	hoy := domain.Hoy()
	var actual, proximo domain.Ciclo
	for _, c := range datos.Ciclos {
		switch c.FechaInicio {
		case hoy.AgregarDias(-8):
			actual = c
		case hoy.AgregarDias(23):
			proximo = c
		}
	}
	if actual.ID == "" || proximo.ID == "" {
		t.Fatalf("no se reconocieron los ciclos de demostración: %+v", datos.Ciclos)
	}
	// bloquesDe cuenta las clases de un ciclo en los datos de demostración.
	bloquesDe := func(ciclo domain.Ciclo) int {
		delCiclo := map[string]bool{}
		for _, g := range datos.Grupos {
			delCiclo[g.ID] = g.CicloID == ciclo.ID
		}
		total := 0
		for _, b := range datos.Bloques {
			if delCiclo[b.GrupoID] {
				total++
			}
		}
		return total
	}
	bloquesDelActual, bloquesDeProximo := bloquesDe(actual), bloquesDe(proximo)
	var gruposDeProximo []string
	for _, g := range datos.Grupos {
		if g.CicloID == proximo.ID {
			gruposDeProximo = append(gruposDeProximo, g.ID)
		}
	}

	t.Run("sin filtro muestra el ciclo activo", func(t *testing.T) {
		calendario, err := servicio.Ver(t.Context(), FiltroCalendario{})
		if err != nil {
			t.Fatalf("Ver() error = %v", err)
		}
		semana := calendario.Semana
		if calendario.Ciclo.ID != actual.ID || calendario.Estado != domain.CicloActivo {
			t.Errorf("Ver() muestra %s (%s), se esperaba el ciclo activo %s", calendario.Ciclo.Nombre, calendario.Estado, actual.Nombre)
		}
		if len(semana.Clases) != bloquesDelActual {
			t.Errorf("Ver() trae %d clases, el ciclo tiene %d", len(semana.Clases), bloquesDelActual)
		}
		if semana.PorMateria == nil || semana.PorProfesor == nil || semana.Sedes == nil {
			t.Fatalf("las listas de la semana no deben ser nulas: %+v", semana)
		}
		// Las clases van por día y por hora.
		for i := 1; i < len(semana.Clases); i++ {
			a, b := semana.Clases[i-1], semana.Clases[i]
			if a.Bloque.DiaSemana > b.Bloque.DiaSemana || (a.Bloque.DiaSemana == b.Bloque.DiaSemana && a.Bloque.InicioMin > b.Bloque.InicioMin) {
				t.Fatalf("las clases no van por día y hora: %+v antes de %+v", a.Bloque, b.Bloque)
			}
		}
		// La leyenda cuadra con las clases, y los descansos no cuentan como clase.
		porMateria := map[string]int{}
		porProfesor := map[string]int{}
		for _, clase := range semana.Clases {
			porMateria[clase.MateriaID] += clase.Bloque.DuracionMin
			if clase.ProfesorID != nil {
				porProfesor[*clase.ProfesorID] += clase.Bloque.DuracionMin
			}
			if clase.EnColision || clase.SoloPorColision {
				t.Errorf("sin colisiones sin resolver no debe haber nada marcado: %+v", clase)
			}
		}
		if len(semana.PorMateria) != len(porMateria) || len(semana.PorProfesor) != len(porProfesor) {
			t.Errorf("la leyenda trae %d materias y %d profesores, las clases tienen %d y %d",
				len(semana.PorMateria), len(semana.PorProfesor), len(porMateria), len(porProfesor))
		}
		for _, horas := range semana.PorMateria {
			if horas.Minutos != porMateria[horas.Materia.ID] {
				t.Errorf("%s figura con %d min y sus clases suman %d", horas.Materia.Nombre, horas.Minutos, porMateria[horas.Materia.ID])
			}
		}
		for _, horas := range semana.PorProfesor {
			if horas.Minutos != porProfesor[horas.ProfesorID] || horas.Color == "" {
				t.Errorf("%s figura con %d min, sus clases suman %d y su color es %q", horas.Nombre, horas.Minutos, porProfesor[horas.ProfesorID], horas.Color)
			}
		}
	})

	t.Run("por sede y por profesor", func(t *testing.T) {
		deCentro, err := servicio.Ver(t.Context(), FiltroCalendario{SedeID: centro.ID})
		if err != nil {
			t.Fatalf("Ver(centro) error = %v", err)
		}
		if len(deCentro.Semana.Sedes) != 1 || deCentro.Semana.Sedes[0].Nombre != "Centro" {
			t.Errorf("Ver(centro) no acota a la sede: %+v", deCentro.Semana.Sedes)
		}
		if len(deCentro.Semana.Clases) == 0 || deCentro.Semana.Sedes[0].Minutos != minutosDeClase(deCentro.Semana.Clases) {
			t.Errorf("las horas de la sede (%d) no cuadran con sus clases: %+v", deCentro.Semana.Sedes[0].Minutos, deCentro.Semana.Clases)
		}
		for _, clase := range deCentro.Semana.Clases {
			if clase.SedeID != centro.ID {
				t.Fatalf("Ver(centro) trae una clase de %s: %+v", clase.SedeNombre, clase)
			}
		}

		deAna, err := servicio.Ver(t.Context(), FiltroCalendario{ProfesorID: ana.ID, CicloID: proximo.ID})
		if err != nil {
			t.Fatalf("Ver(Ana, próximo) error = %v", err)
		}
		if len(deAna.Semana.PorProfesor) != 1 || deAna.Semana.PorProfesor[0].ProfesorID != ana.ID {
			t.Fatalf("Ver(Ana) trae a otros profesores: %+v", deAna.Semana.PorProfesor)
		}
		if len(deAna.Semana.Clases) == 0 || minutosDeClase(deAna.Semana.Clases) != deAna.Semana.PorProfesor[0].Minutos {
			t.Errorf("las horas de Ana (%d) no cuadran con sus clases: %+v", deAna.Semana.PorProfesor[0].Minutos, deAna.Semana.Clases)
		}
	})

	t.Run("unos grupos dados se muestran en su ciclo", func(t *testing.T) {
		calendario, err := servicio.Ver(t.Context(), FiltroCalendario{GruposIDs: gruposDeProximo})
		if err != nil {
			t.Fatalf("Ver(grupos) error = %v", err)
		}
		// Sin ciclo indicado se elige el ciclo donde están esos grupos.
		if calendario.Ciclo.ID != proximo.ID || len(calendario.Semana.Clases) != bloquesDeProximo {
			t.Errorf("Ver(grupos) muestra %s con %d clases, se esperaba %s con %d",
				calendario.Ciclo.Nombre, len(calendario.Semana.Clases), proximo.Nombre, bloquesDeProximo)
		}
		// Los mismos grupos, pidiendo un ciclo donde no hay ninguno: no hay clases, y la leyenda vacía no es nula.
		enActual, err := servicio.Ver(t.Context(), FiltroCalendario{GruposIDs: gruposDeProximo, CicloID: actual.ID})
		if err != nil || len(enActual.Semana.Clases) != 0 || enActual.Semana.PorMateria == nil {
			t.Errorf("Ver(grupos de otro ciclo, ciclo actual) = %+v (err %v), se esperaba sin clases", enActual.Semana, err)
		}
	})

	t.Run("un ciclo que no existe", func(t *testing.T) {
		_, err := servicio.Ver(t.Context(), FiltroCalendario{CicloID: "no-existe"})
		var api *ErrorAPI
		if !errors.As(err, &api) || api.Tipo != tipoNoEncontrado {
			t.Errorf("Ver(ciclo borrado) error = %v, se esperaba noEncontrado", err)
		}
	})

	t.Run("las clases que se pisan se ven juntas y en colisión", func(t *testing.T) {
		// Enero 2027 se adelanta un día: se solapa con Diciembre 2026 y Ana queda
		// con dos clases pisándose (lunes y miércoles a las 10:00).
		entradas := CicloEntrada{
			Nombre:            proximo.Nombre,
			Duracion:          string(proximo.Duracion),
			FechaInicio:       hoy.AgregarDias(1).String(),
			FechaFin:          hoy.AgregarDias(30).String(),
			AceptarColisiones: true,
		}
		if _, err := ciclos.Actualizar(t.Context(), proximo.ID, entradas); err != nil {
			t.Fatalf("Actualizar() del ciclo error = %v", err)
		}
		defer func() {
			// Al corregir las fechas, las marcas desaparecen.
			restaurar := CicloEntrada{Nombre: proximo.Nombre, Duracion: string(proximo.Duracion),
				FechaInicio: proximo.FechaInicio.String(), FechaFin: proximo.FechaFin.String()}
			if _, err := ciclos.Actualizar(t.Context(), proximo.ID, restaurar); err != nil {
				t.Errorf("Actualizar() al restaurar el ciclo error = %v", err)
			}
			calendario, err := servicio.Ver(t.Context(), FiltroCalendario{})
			if err != nil || hayMarcadas(calendario.Semana.Clases) {
				t.Errorf("al restaurar el ciclo siguen las marcas: %+v (err %v)", calendario.Semana.Clases, err)
			}
		}()

		calendario, err := servicio.Ver(t.Context(), FiltroCalendario{CicloID: actual.ID, ProfesorID: ana.ID})
		if err != nil {
			t.Fatalf("Ver(Ana) error = %v", err)
		}
		var marcadas, añadidas []scheduling.ClaseDelCalendario
		for _, clase := range calendario.Semana.Clases {
			switch {
			case clase.SoloPorColision:
				añadidas = append(añadidas, clase)
			case clase.EnColision:
				marcadas = append(marcadas, clase)
			}
		}
		// Las dos clases de Ana en diciembre (lunes y miércoles) se marcan, y
		// las dos de enero con que se pisan se dibujan a su lado.
		if len(marcadas) != 2 || len(añadidas) != 2 {
			t.Fatalf("se esperaban 2 clases marcadas y 2 añadidas, hay %d y %d: %+v", len(marcadas), len(añadidas), calendario.Semana.Clases)
		}
		for _, clase := range añadidas {
			if !clase.EnColision || clase.CicloNombre != proximo.Nombre || clase.Bloque.DiaSemana < 1 || clase.Bloque.DiaSemana > 7 {
				t.Errorf("la clase añadida debe venir en colisión y con su ciclo: %+v", clase)
			}
		}
		// Las horas de la leyenda no cuentan las clases añadidas.
		var propias []scheduling.ClaseDelCalendario
		for _, clase := range calendario.Semana.Clases {
			if !clase.SoloPorColision {
				propias = append(propias, clase)
			}
		}
		if minutosDeClase(propias) != calendario.Semana.PorProfesor[0].Minutos {
			t.Errorf("la leyenda cuenta %d min y las clases de Ana suman %d: %+v", calendario.Semana.PorProfesor[0].Minutos, minutosDeClase(propias), calendario.Semana.Clases)
		}

		// Sin acotar por profesor, el ciclo actual también muestra las clases de
		// enero con que se pisan las suyas, y ninguna más.
		todo, err := servicio.Ver(t.Context(), FiltroCalendario{CicloID: actual.ID})
		if err != nil {
			t.Fatalf("Ver(actual) error = %v", err)
		}
		delCiclo, porColision := 0, 0
		for _, clase := range todo.Semana.Clases {
			if clase.SoloPorColision {
				porColision++
			} else {
				delCiclo++
			}
		}
		if delCiclo != bloquesDelActual || porColision == 0 {
			t.Errorf("Ver(actual) trae %d clases del ciclo y %d añadidas, se esperaban %d y algunas",
				delCiclo, porColision, bloquesDelActual)
		}
	})
}

// hayMarcadas dice si alguna clase está en colisión.
func hayMarcadas(clases []scheduling.ClaseDelCalendario) bool {
	for _, clase := range clases {
		if clase.EnColision {
			return true
		}
	}
	return false
}
