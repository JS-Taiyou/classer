package main

import (
	"slices"
	"strings"
	"testing"

	"github.com/JS-Taiyou/classer/internal/domain"
	"github.com/JS-Taiyou/classer/internal/scheduling"
	"github.com/JS-Taiyou/classer/internal/store"
)

// demoDeDisponibilidad reúne, ya localizados, los datos de demostración que
// usan las pruebas de la disponibilidad: Ana, que puede en dos sedes pero no
// los mismos días en cada una; Carolina, que puede a la misma hora en dos
// sedes; Felipe, que no la tiene capturada; las sedes, una materia y dos ciclos.
type demoDeDisponibilidad struct {
	ana, carolina, felipe      *domain.Profesor
	centro, delValle, satelite domain.Sede
	materia                    domain.Materia
	actual, anterior           domain.Ciclo
}

func demoDeDisponibilidadDe(t *testing.T, datos store.Datos) demoDeDisponibilidad {
	t.Helper()
	d := demoDeDisponibilidad{}
	for i := range datos.Profesores {
		switch datos.Profesores[i].Apellidos {
		case "Torres Rangel":
			d.ana = &datos.Profesores[i]
		case "Pérez Laguna":
			d.carolina = &datos.Profesores[i]
		case "Ríos Duarte":
			d.felipe = &datos.Profesores[i]
		}
	}
	for _, sede := range datos.Sedes {
		switch sede.Nombre {
		case "Centro":
			d.centro = sede
		case "Del Valle":
			d.delValle = sede
		case "Satélite":
			d.satelite = sede
		}
	}
	// Los ciclos de demostración se distinguen por su fecha de inicio, relativa a hoy.
	hoy := domain.Hoy()
	for _, ciclo := range datos.Ciclos {
		switch ciclo.FechaInicio {
		case hoy.AgregarDias(-8):
			d.actual = ciclo
		case hoy.AgregarDias(-45):
			d.anterior = ciclo
		}
	}
	for _, materia := range datos.Materias {
		if materia.Nombre == "Inglés Básico" {
			d.materia = materia
		}
	}
	if d.ana == nil || d.carolina == nil || d.felipe == nil || d.centro.ID == "" || d.delValle.ID == "" || d.satelite.ID == "" ||
		d.materia.ID == "" || d.actual.ID == "" || d.anterior.ID == "" {
		t.Fatalf("no se reconocieron los datos de demostración: %+v", d)
	}
	return d
}

func TestGruposConDisponibilidadDelProfesor(t *testing.T) {
	conexion, datos := nuevaTiendaDeServicio(t)
	demo := demoDeDisponibilidadDe(t, datos)
	grupos := &GruposService{conexion: conexion}
	ctx := t.Context()
	st := conexion.obtener()

	// enLinea arma un grupo de prueba a distancia, con una clase.
	enLinea := func(profesor *domain.Profesor, sede domain.Sede, ciclo domain.Ciclo, nombre string, dia, inicio, duracion int) GrupoEntrada {
		return grupoEnLinea(demo.materia.ID, profesor, sede.ID, ciclo, nombre, dia, inicio, duracion)
	}
	// revisar devuelve los errores de la revisión en vivo, o corta si no se pudo revisar.
	revisar := func(t *testing.T, e GrupoEntrada) RevisionEnVivo {
		t.Helper()
		revisado, err := grupos.Revisar(ctx, "", e)
		if err != nil {
			t.Fatalf("Revisar() error = %v", err)
		}
		return revisado
	}

	t.Run("una sede en la que el profesor no puede dar clase", func(t *testing.T) {
		// Ana solo puede en Centro y en Del Valle. El error es del grupo, no de cada clase.
		e := enLinea(demo.ana, demo.satelite, demo.actual, "Prueba – D1", 2, 11*60, 60)
		if r := revisar(t, e); !r.Revision.Bloquea() || len(r.Revision.Errores) != 1 || r.Revision.Errores[0].Campo != "profesorId" {
			t.Fatalf("Revisar() = %+v, se esperaba un solo error en profesorId", r.Revision)
		}
		_, err := grupos.Crear(ctx, e)
		tipo, api := tipoDeError(t, err)
		if tipo != tipoValidacion || len(api.Errores) != 1 || api.Errores[0].Campo != "profesorId" {
			t.Errorf("Crear() error = %s %+v, se esperaba validacion en profesorId", tipo, api.Errores)
		}
		if cuantosGrupos(t, st, "Prueba – D1") != 0 {
			t.Error("el grupo en una sede donde el profesor no puede quedó guardado")
		}
	})

	t.Run("un día en el que sí puede, pero no en esa sede", func(t *testing.T) {
		// El martes Ana sí puede dar clase: en Centro, de 16:00 a 19:00. En Del Valle
		// solo los lunes y miércoles. Que pueda el martes, y que pueda en Del Valle, no
		// quiere decir que pueda el martes en Del Valle.
		e := enLinea(demo.ana, demo.delValle, demo.actual, "Prueba – D2", 2, 12*60, 60)
		r := revisar(t, e)
		if !r.Revision.Bloquea() || len(r.Revision.Errores) != 1 || r.Revision.Errores[0].Campo != "bloques.0.diaSemana" ||
			!strings.Contains(r.Revision.Errores[0].Mensaje, "martes") {
			t.Fatalf("Revisar() = %+v, se esperaba un error de día en el bloque", r.Revision)
		}
		_, err := grupos.Crear(ctx, e)
		if tipo, api := tipoDeError(t, err); tipo != tipoValidacion || api.Errores[0].Campo != "bloques.0.diaSemana" {
			t.Errorf("Crear() error = %s %+v, se esperaba validacion en bloques.0.diaSemana", tipo, api.Errores)
		}
	})

	t.Run("una hora a la que no puede", func(t *testing.T) {
		// Los jueves Ana puede en Centro de 16:00 a 19:00: a las 19:00 ya no, y se le dice cuándo.
		e := enLinea(demo.ana, demo.centro, demo.actual, "Prueba – D3", 4, 19*60, 60)
		r := revisar(t, e)
		if !r.Revision.Bloquea() || len(r.Revision.Errores) != 1 || r.Revision.Errores[0].Campo != "bloques.0.inicioMin" ||
			!strings.Contains(r.Revision.Errores[0].Mensaje, "de 16:00 a 19:00") {
			t.Fatalf("Revisar() = %+v, se esperaba un error de hora en el bloque que dijera cuándo sí puede", r.Revision)
		}
	})

	t.Run("lo que cabe en la disponibilidad se guarda", func(t *testing.T) {
		// De 18:00 a 19:00 del martes, en Centro, Ana tiene hueco y puede.
		e := enLinea(demo.ana, demo.centro, demo.actual, "Prueba – D4", 2, 18*60, 60)
		if r := revisar(t, e); r.Revision.Bloquea() {
			t.Fatalf("Revisar() bloquea: %+v", r.Revision)
		}
		if _, err := grupos.Crear(ctx, e); err != nil {
			t.Fatalf("Crear() error = %v", err)
		}
	})

	t.Run("las colisiones siguen bloqueando igual", func(t *testing.T) {
		// Los martes Carolina puede en Del Valle de 8:00 a 10:00, y ahí da clase de 8:00 a 10:00.
		e := enLinea(demo.carolina, demo.delValle, demo.actual, "Prueba – D5", 2, 8*60+30, 60)
		_, err := grupos.Crear(ctx, e)
		tipo, api := tipoDeError(t, err)
		if tipo != tipoConflicto || len(api.Errores) != 0 || api.Revision == nil || len(api.Revision.Conflictos) != 1 {
			t.Errorf("Crear() error = %s %+v, se esperaba un conflicto con su revisión", tipo, api)
		}
	})

	t.Run("quien no la tiene capturada puede en cualquier sede y a cualquier hora", func(t *testing.T) {
		e := enLinea(demo.felipe, demo.satelite, demo.actual, "Prueba – D6", 6, 20*60, 90)
		if r := revisar(t, e); r.Revision.Bloquea() || len(r.Disponibilidad) != 0 {
			t.Errorf("Revisar() = %+v, disponibilidad %+v, se esperaba que no restringiera nada", r.Revision, r.Disponibilidad)
		}
		if _, err := grupos.Crear(ctx, e); err != nil {
			t.Errorf("Crear() error = %v", err)
		}
	})

	t.Run("un ciclo terminado es historial y no exige disponibilidad", func(t *testing.T) {
		// El martes, para que no quede pegado a su clase del lunes de ese mismo ciclo.
		e := enLinea(demo.ana, demo.satelite, demo.anterior, "Prueba – D7", 2, 10*60, 120)
		if r := revisar(t, e); r.Revision.Bloquea() || len(r.Disponibilidad) != 0 {
			t.Errorf("Revisar() = %+v, disponibilidad %+v, un ciclo terminado no debe exigir disponibilidad", r.Revision, r.Disponibilidad)
		}
		if _, err := grupos.Crear(ctx, e); err != nil {
			t.Errorf("Crear() en un ciclo terminado error = %v", err)
		}
	})

	t.Run("cambiar el profesor de un grupo a alguien que no puede en su sede", func(t *testing.T) {
		// Inglés Básico – G2 es de Bruno, en Satélite. Ahí Ana no puede.
		var id string
		for _, g := range datos.Grupos {
			if g.Nombre == "Inglés Básico – G2" {
				id = g.ID
			}
		}
		if id == "" {
			t.Fatal("no se encontró Inglés Básico – G2 en los datos de demostración")
		}
		grupo, err := st.ObtenerGrupo(ctx, id)
		if err != nil {
			t.Fatalf("ObtenerGrupo() error = %v", err)
		}
		e := GrupoEntrada{CicloID: grupo.Grupo.CicloID, MateriaID: grupo.Grupo.MateriaID, ProfesorID: &demo.ana.ID, Nombre: grupo.Grupo.Nombre}
		for _, b := range grupo.Bloques {
			e.Bloques = append(e.Bloques, BloqueEntrada{DiaSemana: b.DiaSemana, InicioMin: b.InicioMin, DuracionMin: b.DuracionMin,
				DescansoMin: b.DescansoMin, DescansoEnMin: b.DescansoEnMin, Modalidad: b.Modalidad, AulaID: b.AulaID})
		}
		_, err = grupos.Actualizar(ctx, id, e)
		if tipo, api := tipoDeError(t, err); tipo != tipoValidacion || api.Errores[0].Campo != "profesorId" {
			t.Errorf("Actualizar() error = %s %+v, se esperaba validacion en profesorId", tipo, api.Errores)
		}
	})

	t.Run("la revisión en vivo dice qué puede el profesor en la sede del grupo", func(t *testing.T) {
		// En Centro: lunes y miércoles de 10:00 a 13:00, martes y jueves de 16:00 a
		// 19:00, día por día.
		e := enLinea(demo.ana, demo.centro, demo.actual, "Prueba – D8", 5, 8*60, 60)
		quiere := []scheduling.FranjaSemanal{{DiaSemana: 1, Inicio: 600, Fin: 780}, {DiaSemana: 2, Inicio: 960, Fin: 1140},
			{DiaSemana: 3, Inicio: 600, Fin: 780}, {DiaSemana: 4, Inicio: 960, Fin: 1140}}
		if r := revisar(t, e); !slices.Equal(r.Disponibilidad, quiere) {
			t.Errorf("Revisar().Disponibilidad = %+v, se esperaba %+v", r.Disponibilidad, quiere)
		}
	})
}

func TestDisponibilidadDelProfesor(t *testing.T) {
	conexion, datos := nuevaTiendaDeServicio(t)
	demo := demoDeDisponibilidadDe(t, datos)
	servicio := &ProfesoresService{conexion: conexion}
	grupos := &GruposService{conexion: conexion}
	ctx := t.Context()

	// franja arma lo que se captura de una disponibilidad: unos días y un tramo, en una sede.
	franja := func(sede domain.Sede, dias []int, inicio, fin int) FranjaEntrada {
		return FranjaEntrada{SedeID: sede.ID, Dias: dias, InicioMin: inicio, FinMin: fin}
	}
	guardada := func(t *testing.T, profesor *domain.Profesor) []FranjaEntrada {
		t.Helper()
		got, err := servicio.ObtenerDisponibilidad(ctx, profesor.ID)
		if err != nil {
			t.Fatalf("ObtenerDisponibilidad() error = %v", err)
		}
		return got.Franjas
	}

	t.Run("lo que no se capturó no restringe nada", func(t *testing.T) {
		if got := guardada(t, demo.felipe); len(got) != 0 {
			t.Errorf("Felipe no tiene disponibilidad capturada y devolvió %+v", got)
		}
	})

	t.Run("la capturada se lee por sede y por tramo de horas", func(t *testing.T) {
		// Del más temprano al más tarde: Centro de 10:00, Del Valle de 12:00, Centro de 16:00.
		quiere := []FranjaEntrada{
			franja(demo.centro, []int{1, 3}, 10*60, 13*60),
			franja(demo.delValle, []int{1, 3}, 12*60, 13*60),
			franja(demo.centro, []int{2, 4}, 16*60, 19*60),
		}
		if got := guardada(t, demo.ana); !franjasIguales(got, quiere) {
			t.Errorf("la disponibilidad de Ana es %+v, se esperaba %+v", got, quiere)
		}
	})

	t.Run("un profesor que no existe", func(t *testing.T) {
		_, err := servicio.ObtenerDisponibilidad(ctx, "no-existe")
		if tipo, api := tipoDeError(t, err); tipo != tipoNoEncontrado {
			t.Errorf("ObtenerDisponibilidad() error = %s (%s), se esperaba noEncontrado", tipo, api.Mensaje)
		}
		_, err = servicio.GuardarDisponibilidad(ctx, "no-existe", DisponibilidadEntrada{})
		if tipo, api := tipoDeError(t, err); tipo != tipoNoEncontrado {
			t.Errorf("GuardarDisponibilidad() error = %s (%s), se esperaba noEncontrado", tipo, api.Mensaje)
		}
	})

	t.Run("valida cada franja", func(t *testing.T) {
		casos := []struct {
			nombre string
			franja FranjaEntrada
			quiere string
		}{
			{"sin sede", FranjaEntrada{Dias: []int{1}, InicioMin: 600, FinMin: 700}, "franjas.0.sedeId"},
			{"sin días", franja(demo.centro, nil, 600, 700), "franjas.0.dias"},
			{"un día que no es de la semana", franja(demo.centro, []int{8}, 600, 700), "franjas.0.dias"},
			{"días repetidos", franja(demo.centro, []int{1, 1}, 600, 700), "franjas.0.dias"},
			{"que empieza antes de medianoche", franja(demo.centro, []int{1}, -5, 600), "franjas.0.inicioMin"},
			{"que termina cuando empieza", franja(demo.centro, []int{1}, 600, 600), "franjas.0.finMin"},
			{"que cruza la medianoche", franja(demo.centro, []int{1}, 23*60, 25*60), "franjas.0.finMin"},
		}
		for _, caso := range casos {
			t.Run(caso.nombre, func(t *testing.T) {
				_, err := servicio.GuardarDisponibilidad(ctx, demo.felipe.ID, DisponibilidadEntrada{Franjas: []FranjaEntrada{caso.franja}})
				tipo, api := tipoDeError(t, err)
				if tipo != tipoValidacion || len(api.Errores) != 1 || api.Errores[0].Campo != caso.quiere {
					t.Errorf("GuardarDisponibilidad() error = %s %+v, se esperaba validacion en %s", tipo, api.Errores, caso.quiere)
				}
			})
		}
		if got := guardada(t, demo.felipe); len(got) != 0 {
			t.Error("alguna franja inválida quedó guardada")
		}
	})

	t.Run("una sede que no existe", func(t *testing.T) {
		e := DisponibilidadEntrada{Franjas: []FranjaEntrada{franja(domain.Sede{ID: "no-existe"}, []int{1}, 600, 700)}}
		_, err := servicio.GuardarDisponibilidad(ctx, demo.felipe.ID, e)
		if tipo, api := tipoDeError(t, err); tipo != tipoReferenciaInvalida {
			t.Errorf("GuardarDisponibilidad() error = %s (%s), se esperaba referenciaInvalida", tipo, api.Mensaje)
		}
	})

	t.Run("no se guarda si deja un grupo fuera", func(t *testing.T) {
		// Felipe da clase en Del Valle: el intensivo de lunes a viernes y el semestre
		// los lunes y miércoles por la noche. Si solo pudiera en Centro, ambos quedan fuera.
		e := DisponibilidadEntrada{Franjas: []FranjaEntrada{franja(demo.centro, []int{1, 2, 3, 4, 5}, 9*60, 10*60)}}
		_, err := servicio.GuardarDisponibilidad(ctx, demo.felipe.ID, e)
		tipo, api := tipoDeError(t, err)
		if tipo != tipoConflicto || len(api.Errores) != 2 {
			t.Fatalf("GuardarDisponibilidad() error = %s (%s) %+v, se esperaba un conflicto con dos grupos", tipo, api.Mensaje, api.Errores)
		}
		// Cada grupo que lo impide, con su nombre y su sede.
		mensajes := api.Errores[0].Mensaje + " " + api.Errores[1].Mensaje
		for _, parte := range []string{"«Conversación – Intensivo» en Del Valle", "«Inglés Intermedio – Semestral» en Del Valle", "no tiene disponibilidad en esa sede"} {
			if !strings.Contains(mensajes, parte) {
				t.Errorf("el error no dice %q: %s", parte, mensajes)
			}
		}
		for _, e := range api.Errores {
			if e.Campo != "franjas" {
				t.Errorf("el error del grupo va en el campo %q, se esperaba franjas", e.Campo)
			}
		}
		if got := guardada(t, demo.felipe); len(got) != 0 {
			t.Errorf("la disponibilidad que dejaba grupos fuera quedó guardada: %+v", got)
		}
	})

	t.Run("se guarda cuando todo lo asignado cabe", func(t *testing.T) {
		e := DisponibilidadEntrada{Franjas: []FranjaEntrada{
			franja(demo.delValle, []int{1, 2, 3, 4, 5}, 8*60, 10*60),
			franja(demo.delValle, []int{1, 3}, 18*60, 20*60),
		}}
		got, err := servicio.GuardarDisponibilidad(ctx, demo.felipe.ID, e)
		if err != nil {
			t.Fatalf("GuardarDisponibilidad() error = %v", err)
		}
		quiere := []FranjaEntrada{franja(demo.delValle, []int{1, 2, 3, 4, 5}, 8*60, 10*60), franja(demo.delValle, []int{1, 3}, 18*60, 20*60)}
		if leido := guardada(t, demo.felipe); !franjasIguales(got.Franjas, quiere) || !franjasIguales(leido, quiere) {
			t.Errorf("lo guardado es %+v y lo leído %+v, se esperaba %+v", got.Franjas, leido, quiere)
		}

		// Desde entonces, un grupo suyo fuera de ahí ya no se guarda.
		_, err = grupos.Crear(ctx, grupoEnLinea(demo.materia.ID, demo.felipe, demo.satelite.ID, demo.actual, "Prueba – D9", 6, 10*60, 60))
		if tipo, api := tipoDeError(t, err); tipo != tipoValidacion || api.Errores[0].Campo != "profesorId" {
			t.Errorf("Crear() error = %s %+v, se esperaba validacion en profesorId por la disponibilidad guardada", tipo, api.Errores)
		}
	})

	t.Run("vaciar la disponibilidad le quita la restricción", func(t *testing.T) {
		// Del caso anterior, Felipe quedó con disponibilidad solo en Del Valle.
		if _, err := servicio.GuardarDisponibilidad(ctx, demo.felipe.ID, DisponibilidadEntrada{}); err != nil {
			t.Fatalf("GuardarDisponibilidad() sin franjas error = %v", err)
		}
		if got := guardada(t, demo.felipe); len(got) != 0 {
			t.Errorf("sin franjas siguió con %+v", got)
		}
		suelto := grupoEnLinea(demo.materia.ID, demo.felipe, demo.satelite.ID, demo.actual, "Prueba – D9", 6, 10*60, 60)
		guardado, err := grupos.Crear(ctx, suelto)
		if err != nil {
			t.Errorf("Crear() sin disponibilidad capturada error = %v", err)
		} else if err := grupos.Eliminar(ctx, guardado.Grupo.ID); err != nil {
			t.Errorf("Eliminar() el grupo de prueba error = %v", err)
		}
	})

	t.Run("lo capturado dos veces se guarda una vez", func(t *testing.T) {
		manana := franja(demo.delValle, []int{1, 2, 3, 4, 5}, 8*60, 10*60)
		noche := franja(demo.delValle, []int{1, 3}, 18*60, 20*60)
		// La primera, repetida; y de nuevo solo el lunes, que es una de sus filas.
		e := DisponibilidadEntrada{Franjas: []FranjaEntrada{manana, noche, manana, franja(demo.delValle, []int{1}, 8*60, 10*60)}}
		if _, err := servicio.GuardarDisponibilidad(ctx, demo.felipe.ID, e); err != nil {
			t.Fatalf("GuardarDisponibilidad() error = %v", err)
		}
		if got := guardada(t, demo.felipe); !franjasIguales(got, []FranjaEntrada{manana, noche}) {
			t.Errorf("la disponibilidad guardada es %+v, se esperaba %+v", got, []FranjaEntrada{manana, noche})
		}
		// Y un grupo fuera de esas franjas ya no se guarda.
		if _, err := grupos.Crear(ctx, grupoEnLinea(demo.materia.ID, demo.felipe, demo.satelite.ID, demo.actual, "Prueba – D9", 6, 10*60, 60)); err == nil {
			t.Error("un grupo fuera de la disponibilidad quedó guardado")
		}
	})

	t.Run("los grupos de ciclos terminados no estorban", func(t *testing.T) {
		nuevo, err := servicio.Crear(ctx, ProfesorEntrada{Nombres: "Marina", Apellidos: "Prueba", RFC: "MAPR000000X01", Email: "marina@example.com"})
		if err != nil {
			t.Fatalf("Crear() del profesor error = %v", err)
		}
		// Un grupo suyo en el ciclo anterior, que ya terminó: a las 10:00 en Centro.
		if _, err := grupos.Crear(ctx, grupoEnLinea(demo.materia.ID, &nuevo, demo.centro.ID, demo.anterior, "Historial – G1", 1, 10*60, 60)); err != nil {
			t.Fatalf("Crear() del grupo histórico error = %v", err)
		}
		// Que solo pueda los sábados en Satélite no choca con ese historial.
		e := DisponibilidadEntrada{Franjas: []FranjaEntrada{franja(demo.satelite, []int{6}, 10*60, 13*60)}}
		if _, err := servicio.GuardarDisponibilidad(ctx, nuevo.ID, e); err != nil {
			t.Errorf("GuardarDisponibilidad() error = %v, un grupo de un ciclo terminado no debe impedirlo", err)
		}
	})

	t.Run("la lista de profesores dice en qué sedes tiene disponibilidad", func(t *testing.T) {
		lista, err := servicio.Listar(ctx, "")
		if err != nil {
			t.Fatalf("Listar() error = %v", err)
		}
		for _, p := range lista {
			var quiere []string
			switch p.Profesor.ID {
			case demo.ana.ID:
				quiere = []string{demo.centro.ID, demo.delValle.ID}
			case demo.felipe.ID:
				// Del caso anterior quedó con una franja en Del Valle.
				quiere = []string{demo.delValle.ID}
			default:
				continue
			}
			if !mismoConjunto(p.SedesDisponibles, quiere) {
				t.Errorf("%s tiene disponibilidad en %v, se esperaba %v", p.Profesor.NombreCompleto(), p.SedesDisponibles, quiere)
			}
		}
		// Gabriela no la tiene capturada: la lista llega vacía, no nula.
		for _, p := range lista {
			if p.SedesDisponibles == nil {
				t.Errorf("%s llegó con sedesDisponibles nulas", p.Profesor.NombreCompleto())
			}
		}
	})
}

// franjasIguales compara dos listas de franjas, en el mismo orden y con los
// mismos días en cada una.
func franjasIguales(a, b []FranjaEntrada) bool {
	return slices.EqualFunc(a, b, func(x, y FranjaEntrada) bool {
		return x.SedeID == y.SedeID && x.InicioMin == y.InicioMin && x.FinMin == y.FinMin && slices.Equal(x.Dias, y.Dias)
	})
}

// mismoConjunto compara dos listas sin mirar el orden.
func mismoConjunto(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	x, y := slices.Clone(a), slices.Clone(b)
	slices.Sort(x)
	slices.Sort(y)
	return slices.Equal(x, y)
}
