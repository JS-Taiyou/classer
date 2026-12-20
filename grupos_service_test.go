package main

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/JS-Taiyou/classer/internal/domain"
	"github.com/JS-Taiyou/classer/internal/seed"
	"github.com/JS-Taiyou/classer/internal/store"
	"github.com/JS-Taiyou/classer/internal/store/storetest"
)

// nuevaTiendaDeServicio abre la base de pruebas y la deja con los datos de
// demostración, que ya ejercitan cada regla de horario: un profesor justo en su
// máximo de horas y clases pegadas en sedes distintas. La base queda reservada
// mientras dura el test (ver storetest.Reservar).
func nuevaTiendaDeServicio(t *testing.T) (*conexion, store.Datos) {
	t.Helper()
	dsn := storetest.DSNDePruebas(t)
	// Cinturón de seguridad: CargarDatos borra todo, así que la base debe
	// declarar que es de pruebas.
	if !storetest.EsBaseDePruebas(dsn) {
		t.Fatalf("la base de datos de pruebas debe terminar en \"test\"")
	}
	storetest.Reservar(t, dsn)

	st, err := store.Abrir(dsn)
	if err != nil {
		t.Fatalf("Abrir() error = %v", err)
	}
	t.Cleanup(func() { _ = st.Cerrar() })
	if err := st.Migrar(); err != nil {
		t.Fatalf("Migrar() error = %v", err)
	}
	datos := seed.Datos(domain.Hoy())
	if err := st.CargarDatos(context.Background(), &datos); err != nil {
		t.Fatalf("CargarDatos() error = %v", err)
	}
	// Los ajustes globales no forman parte de los datos de demostración: se
	// dejan por defecto para que las pruebas no dependan de lo que hubiera
	// dejado otra ejecución contra la misma base.
	cfg := domain.ConfiguracionPorDefecto()
	if err := st.GuardarConfiguracion(context.Background(), &cfg); err != nil {
		t.Fatalf("GuardarConfiguracion() error = %v", err)
	}
	return &conexion{tienda: st}, datos
}

// tipoDeError revisa que el error sea de la API y devuelve su tipo y su detalle.
func tipoDeError(t *testing.T, err error) (string, *ErrorAPI) {
	t.Helper()
	var api *ErrorAPI
	if !errors.As(err, &api) {
		t.Fatalf("se esperaba un ErrorAPI, vino %v", err)
	}
	return api.Tipo, api
}

// cuantosGrupos dice cuántos grupos hay cuyo nombre contiene el texto.
func cuantosGrupos(t *testing.T, st *store.Store, texto string) int {
	t.Helper()
	grupos, err := st.ListarGrupos(t.Context(), store.FiltroGrupo{Texto: texto})
	if err != nil {
		t.Fatalf("ListarGrupos() error = %v", err)
	}
	return len(grupos)
}

// grupoEnLinea arma la entrada de un grupo a distancia, con una clase el día
// indicado. Sin profesor si profesor es nil.
func grupoEnLinea(materiaID string, profesor *domain.Profesor, sedeID string, ciclo domain.Ciclo, nombre string, dia, inicio, duracion int) GrupoEntrada {
	e := GrupoEntrada{SedeID: sedeID, CicloID: ciclo.ID, MateriaID: materiaID, Nombre: nombre,
		Bloques: []BloqueEntrada{{DiaSemana: dia, InicioMin: inicio, DuracionMin: duracion, Modalidad: domain.ModalidadDistancia}}}
	if profesor != nil {
		e.ProfesorID = &profesor.ID
	}
	return e
}

func TestGruposCriteriosDeAceptacion(t *testing.T) {
	conexion, datos := nuevaTiendaDeServicio(t)
	servicio := &GruposService{conexion: conexion}
	ctx := context.Background()
	st := conexion.obtener()

	var ana, bruno, carolina, felipe *domain.Profesor
	for i := range datos.Profesores {
		switch datos.Profesores[i].Apellidos {
		case "Torres Rangel":
			ana = &datos.Profesores[i]
		case "Medina Solís":
			bruno = &datos.Profesores[i]
		case "Pérez Laguna":
			carolina = &datos.Profesores[i]
		case "Ríos Duarte":
			felipe = &datos.Profesores[i]
		}
	}
	sede := func(nombre string) domain.Sede {
		for _, s := range datos.Sedes {
			if s.Nombre == nombre {
				return s
			}
		}
		t.Fatalf("no está la sede %s en los datos de demostración", nombre)
		return domain.Sede{}
	}
	centro, delValle, satelite := sede("Centro"), sede("Del Valle"), sede("Satélite")
	var materiaPrueba domain.Materia
	for _, m := range datos.Materias {
		if m.Nombre == "Inglés Básico" {
			materiaPrueba = m
		}
	}
	var aula1Centro domain.Aula
	for _, a := range datos.Aulas {
		if a.SedeID == centro.ID && a.Nombre == "Aula 1" {
			aula1Centro = a
		}
	}
	// Los ciclos de demostración se distinguen por su fecha de inicio, relativa a hoy.
	hoy := domain.Hoy()
	ciclos := map[string]domain.Ciclo{}
	for _, c := range datos.Ciclos {
		switch c.FechaInicio {
		case hoy.AgregarDias(-8):
			ciclos["actual"] = c
		case hoy.AgregarDias(-45):
			ciclos["anterior"] = c
		case hoy.AgregarDias(23):
			ciclos["proximo"] = c
		case hoy.AgregarDias(-60):
			ciclos["semestre"] = c
		}
	}
	if len(ciclos) != 4 {
		t.Fatalf("no se reconocieron los ciclos de demostración: %+v", datos.Ciclos)
	}

	// enLinea arma la entrada de un grupo a distancia, con una clase por día indicado.
	enLinea := func(profesor *domain.Profesor, sede domain.Sede, ciclo domain.Ciclo, nombre string, dia, inicio, duracion int) GrupoEntrada {
		return grupoEnLinea(materiaPrueba.ID, profesor, sede.ID, ciclo, nombre, dia, inicio, duracion)
	}

	t.Run("no se guarda un grupo que pisa otra clase del profesor", func(t *testing.T) {
		// Ana ya da clase los lunes de 10:00 a 12:00 en Centro.
		e := enLinea(ana, centro, ciclos["actual"], "Prueba – G1", 1, 11*60, 60)
		antes := cuantosGrupos(t, st, "Prueba – G1")
		_, err := servicio.Crear(t.Context(), e)
		tipo, api := tipoDeError(t, err)
		if tipo != tipoConflicto {
			t.Fatalf("Crear() tipo de error = %s (%s), se esperaba conflicto", tipo, api.Mensaje)
		}
		if api.Revision == nil || len(api.Revision.Conflictos) != 1 {
			t.Fatalf("la revisión no trae el conflicto: %+v", api.Revision)
		}
		// El mensaje nombra al grupo, la materia y la sede (§7.1).
		con := api.Revision.Conflictos[0].Con
		if con.GrupoNombre != "Inglés Intermedio – G1" || con.MateriaNombre != "Inglés Intermedio" || con.SedeNombre != "Centro" ||
			con.Bloque.DiaSemana != 1 || con.Bloque.InicioMin != 600 {
			t.Errorf("el conflicto no explica contra quién es: %+v", con)
		}
		if despues := cuantosGrupos(t, st, "Prueba – G1"); despues != antes {
			t.Errorf("el grupo con conflicto quedó guardado: había %d y hay %d", antes, despues)
		}
	})

	t.Run("clases pegadas en sedes distintas avisan y, al confirmar, se guardan", func(t *testing.T) {
		// Carolina empieza a las 8:00 en Del Valle: terminar a las 7:45 en Centro deja
		// poco margen. A esa hora puede en Centro, así que con su disponibilidad
		// capturada el aviso de traslado sale igual que sin ella.
		e := enLinea(carolina, centro, ciclos["actual"], "Prueba – G5", 1, 7*60, 45)
		revisado, err := servicio.Revisar(t.Context(), "", e)
		if err != nil {
			t.Fatalf("Revisar() error = %v", err)
		}
		if revisado.Revision.Bloquea() || len(revisado.Revision.Traslados) != 1 {
			t.Fatalf("Revisar() = %+v, se esperaba un solo aviso de traslado que no bloquee", revisado.Revision)
		}
		aviso := revisado.Revision.Traslados[0]
		if aviso.HolguraMin != 15 || aviso.Con.SedeNombre != "Del Valle" || revisado.MargenEntreSedesMin != 30 {
			t.Errorf("el aviso de traslado no explica el caso: %+v (margen %d)", aviso, revisado.MargenEntreSedesMin)
		}
		// La vista previa trae las clases que el profesor ya tiene en los ciclos que se solapan.
		if len(revisado.Semana) != 6 {
			t.Errorf("Revisar().Semana trae %d clases, se esperaban 6 (los tres grupos de Ana del ciclo actual)", len(revisado.Semana))
		}

		_, err = servicio.Crear(t.Context(), e)
		tipo, api := tipoDeError(t, err)
		if tipo != tipoConfirmacion {
			t.Fatalf("Crear() sin confirmar tipo de error = %s (%s), se esperaba confirmacion", tipo, api.Mensaje)
		}
		if cuantosGrupos(t, st, "Prueba – G5") != 0 {
			t.Fatal("el grupo se guardó sin confirmar el traslado")
		}
		e.ConfirmarTraslado = true
		if _, err := servicio.Crear(t.Context(), e); err != nil {
			t.Fatalf("Crear() con confirmación error = %v", err)
		}
		if cuantosGrupos(t, st, "Prueba – G5") != 1 {
			t.Error("al confirmar el traslado el grupo debió guardarse")
		}
	})

	t.Run("con un hueco entre clases sí se guarda", func(t *testing.T) {
		// Los martes Ana da clase de 16:00 a 18:00 en Centro: justo después hay hueco.
		e := enLinea(ana, centro, ciclos["actual"], "Prueba – G2", 2, 18*60, 60)
		guardado, err := servicio.Crear(t.Context(), e)
		if err != nil {
			t.Fatalf("Crear() error = %v", err)
		}
		if guardado.Profesor == nil || guardado.Profesor.ID != ana.ID || len(guardado.Bloques) != 1 {
			t.Errorf("Crear() guardó otra cosa: %+v", guardado)
		}
	})

	t.Run("el mismo horario se acepta en un ciclo que no se solapa", func(t *testing.T) {
		// En el ciclo anterior (ya terminado) Ana no tiene clase los lunes a las 10:00.
		e := enLinea(ana, centro, ciclos["anterior"], "Prueba – G3", 1, 10*60, 120)
		if _, err := servicio.Crear(t.Context(), e); err != nil {
			t.Fatalf("Crear() error = %v, el ciclo anterior no se solapa con el actual", err)
		}
	})

	t.Run("por encima del máximo de horas no se guarda", func(t *testing.T) {
		// Bruno está justo en las 30 horas: una hora más lo pasa del máximo.
		e := enLinea(bruno, satelite, ciclos["actual"], "Prueba – G4", 6, 8*60, 60)
		_, err := servicio.Crear(t.Context(), e)
		tipo, api := tipoDeError(t, err)
		if tipo != tipoConflicto || api.Revision == nil || api.Revision.ExcesoDeHoras == nil {
			t.Fatalf("Crear() error = %+v, se esperaba un conflicto por exceso de horas", api)
		}
		if api.Revision.ExcesoDeHoras.TotalMin != 31*60 || api.Revision.ExcesoDeHoras.MaximoMin != 30*60 {
			t.Errorf("exceso = %+v, se esperaban 31 h contra un máximo de 30 h", api.Revision.ExcesoDeHoras)
		}
		if cuantosGrupos(t, st, "Prueba – G4") != 0 {
			t.Error("el grupo que deja a Bruno por encima de su máximo quedó guardado")
		}
	})

	t.Run("el aula ocupada solo avisa", func(t *testing.T) {
		// El Aula 1 de Centro está ocupada los lunes de 10:00 a 12:00; Felipe está libre a esa hora.
		idAula := aula1Centro.ID
		e := GrupoEntrada{SedeID: centro.ID, CicloID: ciclos["actual"].ID, MateriaID: materiaPrueba.ID, ProfesorID: &felipe.ID,
			Nombre:  "Prueba – G6",
			Bloques: []BloqueEntrada{{DiaSemana: 1, InicioMin: 11 * 60, DuracionMin: 60, Modalidad: domain.ModalidadAula, AulaID: &idAula}}}
		revisado, err := servicio.Revisar(t.Context(), "", e)
		if err != nil {
			t.Fatalf("Revisar() error = %v", err)
		}
		if revisado.Revision.Bloquea() || len(revisado.Revision.AvisosAula) != 1 || revisado.Revision.AvisosAula[0].Con.GrupoNombre != "Inglés Intermedio – G1" {
			t.Fatalf("Revisar() = %+v, se esperaba un aviso de aula que no bloquee", revisado.Revision)
		}
		if _, err := servicio.Crear(t.Context(), e); err != nil {
			t.Errorf("un aviso de aula no impide guardar, error = %v", err)
		}
	})

	t.Run("editar un grupo no lo hace chocar consigo mismo", func(t *testing.T) {
		var basico *domain.GrupoDetalle
		for _, g := range datos.Grupos {
			if g.Nombre == "Inglés Básico – G1" && g.SedeID == centro.ID && g.CicloID == ciclos["actual"].ID {
				detalle, err := st.ObtenerGrupo(ctx, g.ID)
				if err != nil {
					t.Fatalf("ObtenerGrupo() error = %v", err)
				}
				basico = &detalle
			}
		}
		if basico == nil {
			t.Fatal("no se encontró Inglés Básico – G1 en el ciclo actual")
		}
		var bloques []BloqueEntrada
		for _, b := range basico.Bloques {
			bloques = append(bloques, BloqueEntrada{DiaSemana: b.DiaSemana, InicioMin: b.InicioMin, DuracionMin: b.DuracionMin,
				DescansoMin: b.DescansoMin, DescansoEnMin: b.DescansoEnMin, Modalidad: b.Modalidad, AulaID: b.AulaID})
		}
		e := GrupoEntrada{CicloID: basico.Grupo.CicloID, MateriaID: basico.Grupo.MateriaID, ProfesorID: basico.Grupo.ProfesorID,
			Nombre: "Inglés Básico – G1 vespertino", Bloques: bloques}
		// La revisión en vivo de una edición tampoco debe chocar con el propio grupo.
		revisado, err := servicio.Revisar(t.Context(), basico.Grupo.ID, e)
		if err != nil {
			t.Fatalf("Revisar() del grupo que se edita error = %v", err)
		}
		if revisado.Revision.Bloquea() || len(revisado.Revision.AvisosAula) != 0 {
			t.Errorf("Revisar() del grupo que se edita = %+v, se comparó consigo mismo", revisado.Revision)
		}
		// Y sin excluirlo, sí: es lo que se ve al abrir un grupo nuevo en su mismo horario.
		if revisado, err := servicio.Revisar(t.Context(), "", e); err != nil || len(revisado.Revision.Conflictos) != 2 {
			t.Errorf("Revisar() de un grupo nuevo sobre el horario de otro error = %v, conflictos = %+v", err, revisado.Revision.Conflictos)
		}
		guardado, err := servicio.Actualizar(t.Context(), basico.Grupo.ID, e)
		if err != nil {
			t.Fatalf("Actualizar() con el mismo horario error = %v", err)
		}
		if guardado.Grupo.Nombre != "Inglés Básico – G1 vespertino" || len(guardado.Bloques) != 2 {
			t.Errorf("Actualizar() guardó otra cosa: %+v", guardado.Grupo)
		}
		// Un grupo sin profesor no choca con nadie.
		e.ProfesorID = nil
		e.Bloques = append(bloques, BloqueEntrada{DiaSemana: 5, InicioMin: 16 * 60, DuracionMin: 60, Modalidad: domain.ModalidadDistancia})
		if _, err := servicio.Actualizar(t.Context(), basico.Grupo.ID, e); err != nil {
			t.Errorf("Actualizar() sin profesor error = %v", err)
		}
		// Pero dos clases del propio grupo que se pisan sí se rechazan, con su propio mensaje.
		e.Bloques = append(e.Bloques, BloqueEntrada{DiaSemana: 5, InicioMin: 16*60 + 30, DuracionMin: 60, Modalidad: domain.ModalidadDistancia})
		_, err = servicio.Actualizar(t.Context(), basico.Grupo.ID, e)
		if tipo, api := tipoDeError(t, err); tipo != tipoConflicto || !strings.Contains(api.Mensaje, "Dos clases de este grupo") {
			t.Errorf("Actualizar() con clases que se pisan error = %s (%s)", tipo, api.Mensaje)
		}
	})

	t.Run("valida los campos antes de guardar", func(t *testing.T) {
		casos := []struct {
			nombre string
			cambia func(e *GrupoEntrada)
		}{
			{"sin nombre", func(e *GrupoEntrada) { e.Nombre = "   " }},
			{"sin clases", func(e *GrupoEntrada) { e.Bloques = nil }},
			{"clase demasiado corta", func(e *GrupoEntrada) { e.Bloques[0].DuracionMin = 10 }},
			{"sin materia", func(e *GrupoEntrada) { e.MateriaID = "no-existe" }},
			{"sin ciclo", func(e *GrupoEntrada) { e.CicloID = "no-existe" }},
			{"sin profesor", func(e *GrupoEntrada) { id := "no-existe"; e.ProfesorID = &id }},
		}
		quiere := map[string]string{
			"sin nombre": "nombre", "sin clases": "bloques", "clase demasiado corta": "bloques.0.duracionMin",
			"sin materia": "materiaId", "sin ciclo": "cicloId", "sin profesor": "profesorId",
		}
		for _, caso := range casos {
			t.Run(caso.nombre, func(t *testing.T) {
				e := enLinea(ana, centro, ciclos["actual"], "Prueba – G7", 5, 8*60, 60)
				caso.cambia(&e)
				_, err := servicio.Crear(t.Context(), e)
				tipo, api := tipoDeError(t, err)
				if tipo != tipoValidacion || len(api.Errores) == 0 || api.Errores[0].Campo != quiere[caso.nombre] {
					t.Errorf("Crear() error = %s %+v, se esperaba validacion en %s", tipo, api.Errores, quiere[caso.nombre])
				}
			})
		}
		if cuantosGrupos(t, st, "Prueba – G7") != 0 {
			t.Error("algún grupo inválido quedó guardado")
		}
	})

	t.Run("el nombre repetido en el mismo ciclo y sede se rechaza", func(t *testing.T) {
		// El viernes Felipe empieza a las 9:00 en Del Valle: a las 7:00 en Centro no hay aviso de traslado.
		e := enLinea(felipe, centro, ciclos["actual"], "inglés básico – g1 vespertino", 5, 7*60, 60)
		_, err := servicio.Crear(t.Context(), e)
		if tipo, api := tipoDeError(t, err); tipo != tipoDuplicado {
			t.Errorf("Crear() tipo de error = %s (%s), se esperaba duplicado", tipo, api.Mensaje)
		}
		// El nombre repetido se avisa aunque el horario pida confirmación.
		e.Bloques[0].InicioMin = 8 * 60
		_, err = servicio.Crear(t.Context(), e)
		if tipo, api := tipoDeError(t, err); tipo != tipoDuplicado {
			t.Errorf("Crear() nombre repetido con traslado tipo de error = %s (%s), se esperaba duplicado", tipo, api.Mensaje)
		}
	})

	t.Run("sugerir nombre y listar", func(t *testing.T) {
		// En el ciclo próximo, Centro ya tiene un grupo de Inglés Básico.
		nombre, err := servicio.SugerirNombre(t.Context(), centro.ID, materiaPrueba.ID, ciclos["proximo"].ID)
		if err != nil || nombre != "Inglés Básico – G2" {
			t.Errorf("SugerirNombre() = %q (err %v), se esperaba «Inglés Básico – G2»", nombre, err)
		}

		lista, err := servicio.Listar(t.Context(), FiltroGrupos{Vigentes: true})
		if err != nil {
			t.Fatalf("Listar() error = %v", err)
		}
		// Vigentes: el ciclo actual (11 grupos), el intensivo (1), el semestre (2)
		// y el próximo (4), más los tres grupos de prueba guardados en el ciclo
		// actual. El ciclo anterior ya terminó y no cuenta.
		if len(lista) != 11+1+2+4+3 {
			t.Errorf("Listar(vigentes) trae %d grupos, se esperaban %d", len(lista), 11+1+2+4+3)
		}
		// Del ciclo más reciente al más antiguo.
		if len(lista) > 0 && (lista[0].Resumen.CicloID != ciclos["proximo"].ID || lista[len(lista)-1].Resumen.CicloID != ciclos["semestre"].ID) {
			t.Errorf("Listar() no va del ciclo más reciente al más antiguo: primero %+v, último %+v",
				lista[0].Resumen.Ciclo, lista[len(lista)-1].Resumen.Ciclo)
		}
		todo, err := servicio.Listar(t.Context(), FiltroGrupos{})
		if err != nil || len(todo) != len(lista)+2+1 {
			t.Errorf("Listar(sin filtro) = %d (err %v), se esperaban los vigentes más los 3 del ciclo anterior", len(todo), err)
		}
		porDia, err := servicio.Listar(t.Context(), FiltroGrupos{Vigentes: true, Dia: 6, SedeID: delValle.ID})
		if err != nil || len(porDia) != 0 {
			t.Errorf("Listar(sábado en Del Valle) = %d (err %v), se esperaba ninguno", len(porDia), err)
		}
	})
}
