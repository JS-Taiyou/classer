package store

import (
	"context"
	"errors"
	"maps"
	"testing"

	"github.com/JS-Taiyou/classer/internal/domain"
)

func TestConfiguracion(t *testing.T) {
	st := tiendaDePrueba(t)
	ctx := context.Background()

	inicial, err := st.Configuracion(ctx)
	if err != nil || inicial.DuracionCicloPorDefecto != domain.DefaultDuracionCiclo {
		t.Fatalf("Configuracion() inicial = (%+v, %v)", inicial, err)
	}

	cambio := inicial
	cambio.DuracionCicloPorDefecto = domain.CicloCuatrimestral
	cambio.MaximoHorasProfesor = 24
	cambio.MargenEntreSedesMin = 45
	if err := st.GuardarConfiguracion(ctx, &cambio); err != nil {
		t.Fatalf("GuardarConfiguracion() error = %v", err)
	}
	guardada, err := st.Configuracion(ctx)
	if err != nil || guardada.DuracionCicloPorDefecto != domain.CicloCuatrimestral ||
		guardada.MaximoHorasProfesor != 24 || guardada.MargenEntreSedesMin != 45 {
		t.Errorf("Configuracion() tras guardar = (%+v, %v)", guardada, err)
	}
	if !guardada.UpdatedAt.After(guardada.CreatedAt) {
		t.Errorf("updated_at debería ser posterior a created_at: %+v", guardada.Modelo)
	}

	// El tope de la base no deja guardar un ajuste imposible aunque la
	// aplicación no validara.
	malo := guardada
	malo.MaximoHorasProfesor = 0
	if err := st.GuardarConfiguracion(ctx, &malo); err == nil {
		t.Error("la base aceptó un máximo de 0 horas")
	}
}

// datosDePrueba arma un conjunto mínimo y coherente: dos sedes, un profesor con
// teléfonos y otro sin, dos ciclos y dos grupos en el primero.
func datosDePrueba() Datos {
	nuevo := func() domain.Modelo { return domain.Modelo{ID: domain.NuevoID()} }
	centro := domain.Sede{Modelo: nuevo(), Nombre: "Centro"}
	valle := domain.Sede{Modelo: nuevo(), Nombre: "Del Valle"}
	aula1 := domain.Aula{Modelo: nuevo(), SedeID: centro.ID, Nombre: "Aula 1"}
	ana := domain.Profesor{Modelo: nuevo(), Nombres: "Ana", Apellidos: "Torres",
		RFC: "TORE850212X01", Email: "ana@example.com", Telefonos: []string{"55 0000 0001", "55 0000 0002"}}
	felipe := domain.Profesor{Modelo: nuevo(), Nombres: "Felipe", Apellidos: "Ríos",
		RFC: "RIDF9902158H3", Email: "felipe@example.com"}
	ingles := domain.Materia{Modelo: nuevo(), Nombre: "Inglés"}
	enero := domain.Ciclo{Modelo: nuevo(), Nombre: "Enero",
		Duracion: domain.CicloMensual, FechaInicio: "2027-01-05", FechaFin: "2027-02-01"}
	febrero := domain.Ciclo{Modelo: nuevo(), Nombre: "Febrero",
		Duracion: domain.CicloMensual, FechaInicio: "2027-02-02", FechaFin: "2027-03-01"}
	idAna := ana.ID
	g1 := domain.Grupo{Modelo: nuevo(), SedeID: centro.ID, CicloID: enero.ID,
		MateriaID: ingles.ID, ProfesorID: &idAna, Nombre: "Inglés – G1"}
	g2 := domain.Grupo{Modelo: nuevo(), SedeID: valle.ID, CicloID: enero.ID,
		MateriaID: ingles.ID, Nombre: "Inglés – G1"}
	enAula := func(grupoID string, dia int) domain.BloqueHorario {
		return domain.BloqueHorario{Modelo: nuevo(), GrupoID: grupoID, DiaSemana: dia,
			InicioMin: 600, DuracionMin: 120, Modalidad: domain.ModalidadAula, AulaID: &aula1.ID}
	}
	enLinea := domain.BloqueHorario{Modelo: nuevo(), GrupoID: g2.ID, DiaSemana: 2,
		InicioMin: 600, DuracionMin: 90, Modalidad: domain.ModalidadDistancia}
	// Ana solo puede dar clase en Centro los lunes y miércoles de 10:00 a 12:00,
	// que es justo cuando tiene su grupo. Felipe no tiene disponibilidad capturada.
	disponibilidad := []domain.Disponibilidad{
		{Modelo: nuevo(), ProfesorID: ana.ID, SedeID: centro.ID, DiaSemana: 1, InicioMin: 600, FinMin: 720},
		{Modelo: nuevo(), ProfesorID: ana.ID, SedeID: centro.ID, DiaSemana: 3, InicioMin: 600, FinMin: 720},
	}
	return Datos{
		Sedes:          []domain.Sede{centro, valle},
		Aulas:          []domain.Aula{aula1},
		Profesores:     []domain.Profesor{ana, felipe},
		Disponibilidad: disponibilidad,
		Materias:       []domain.Materia{ingles},
		Ciclos:         []domain.Ciclo{enero, febrero},
		Grupos:         []domain.Grupo{g1, g2},
		Bloques:        []domain.BloqueHorario{enAula(g1.ID, 1), enAula(g1.ID, 3), enLinea},
	}
}

func TestCargarDatosYGruposDeCiclo(t *testing.T) {
	st := tiendaDePrueba(t)
	ctx := context.Background()

	if hay, err := st.HayDatos(ctx); err != nil || hay {
		t.Fatalf("HayDatos() en base vacía = (%v, %v), se esperaba false", hay, err)
	}

	datos := datosDePrueba()
	if err := st.CargarDatos(ctx, &datos); err != nil {
		t.Fatalf("CargarDatos() error = %v", err)
	}
	if hay, err := st.HayDatos(ctx); err != nil || !hay {
		t.Fatalf("HayDatos() tras cargar = (%v, %v), se esperaba true", hay, err)
	}

	t.Run("si algo falla no entra nada", func(t *testing.T) {
		rota := datosDePrueba()
		rota.Bloques = append(rota.Bloques, domain.BloqueHorario{GrupoID: "no-existe", DiaSemana: 1,
			InicioMin: 600, DuracionMin: 60, Modalidad: domain.ModalidadDistancia})
		if err := st.CargarDatos(ctx, &rota); err == nil {
			t.Fatal("CargarDatos() aceptó un bloque huérfano")
		}
		var sedes int64
		if err := st.db.Model(&domain.Sede{}).Count(&sedes).Error; err != nil || sedes != 2 {
			t.Errorf("sedes tras una carga fallida = %d (err %v): la transacción no se revirtió", sedes, err)
		}
	})

	t.Run("los grupos traen su sede, materia, profesor, bloques y aula", func(t *testing.T) {
		// El mismo nombre en dos sedes distintas es válido: cada sede numera sus grupos.
		detalles, err := st.GruposDeCiclo(ctx, datos.Ciclos[0].ID)
		if err != nil {
			t.Fatalf("GruposDeCiclo() error = %v", err)
		}
		if len(detalles) != 2 {
			t.Fatalf("GruposDeCiclo() devolvió %d grupos, se esperaban 2", len(detalles))
		}
		var conProfesor, sinProfesor domain.GrupoDetalle
		for _, d := range detalles {
			if d.Profesor != nil {
				conProfesor = d
			} else {
				sinProfesor = d
			}
		}
		if conProfesor.Grupo.Nombre != "Inglés – G1" || conProfesor.Sede.Nombre != "Centro" ||
			conProfesor.Materia.Nombre != "Inglés" || conProfesor.Profesor.NombreCompleto() != "Ana Torres" {
			t.Errorf("detalle del grupo con profesor = %+v", conProfesor)
		}
		if len(conProfesor.Bloques) != 2 || conProfesor.Bloques[0].DiaSemana != 1 || conProfesor.Bloques[1].DiaSemana != 3 {
			t.Errorf("bloques del grupo con profesor = %+v, se esperaban lunes y miércoles en orden", conProfesor.Bloques)
		}
		// Los dos bloques usan la misma aula: sale una sola vez.
		if len(conProfesor.Aulas) != 1 || conProfesor.Aulas[0].Nombre != "Aula 1" || conProfesor.Aulas[0].SedeID != conProfesor.Sede.ID {
			t.Errorf("aulas del grupo con profesor = %+v, se esperaba solo Aula 1", conProfesor.Aulas)
		}
		if sinProfesor.Grupo.Nombre != "Inglés – G1" || sinProfesor.Sede.Nombre != "Del Valle" || len(sinProfesor.Bloques) != 1 ||
			sinProfesor.Bloques[0].Modalidad != domain.ModalidadDistancia || len(sinProfesor.Aulas) != 0 {
			t.Errorf("detalle del grupo sin profesor = %+v", sinProfesor)
		}
	})

	t.Run("los teléfonos del profesor van y vuelven", func(t *testing.T) {
		profesores, err := st.ListarProfesores(ctx, FiltroProfesor{})
		if err != nil || len(profesores) != 2 {
			t.Fatalf("ListarProfesores() = (%+v, %v)", profesores, err)
		}
		// Se ordena por apellidos: Ríos antes que Torres.
		felipe, ana := profesores[0], profesores[1]
		if felipe.Apellidos != "Ríos" || ana.Apellidos != "Torres" {
			t.Fatalf("ListarProfesores() no ordenó por apellidos: %v / %v", felipe.NombreCompleto(), ana.NombreCompleto())
		}
		if len(ana.Telefonos) != 2 || ana.Telefonos[0] != "55 0000 0001" || ana.RFC != "TORE850212X01" {
			t.Errorf("teléfonos y RFC leídos = %v / %s", ana.Telefonos, ana.RFC)
		}
		if len(felipe.Telefonos) != 0 {
			t.Errorf("un profesor sin teléfonos debería leerse sin teléfonos, dio %v", felipe.Telefonos)
		}
	})

	t.Run("los ciclos se listan del más reciente al más antiguo", func(t *testing.T) {
		ciclos, err := st.ListarCiclos(ctx)
		if err != nil || len(ciclos) != 2 || ciclos[0].Nombre != "Febrero" || ciclos[1].Nombre != "Enero" {
			t.Errorf("ListarCiclos() = (%+v, %v)", ciclos, err)
		}
		if _, err := st.ObtenerCiclo(ctx, "no-existe"); !errors.Is(err, ErrNoEncontrado) {
			t.Errorf("ObtenerCiclo(no-existe) error = %v, se esperaba ErrNoEncontrado", err)
		}
	})

	t.Run("el nombre del grupo es único por ciclo y sede", func(t *testing.T) {
		repetido := datos.Grupos[1]
		repetido.ID = domain.NuevoID()
		repetido.SedeID = datos.Grupos[0].SedeID
		datos.Grupos = append(datos.Grupos, repetido)
		if err := st.CargarDatos(ctx, &datos); err == nil {
			t.Fatal("la base aceptó dos grupos con el mismo nombre en el mismo ciclo y sede")
		}
	})
	t.Run("cargar de nuevo sustituye los datos", func(t *testing.T) {
		otra := datosDePrueba()
		if err := st.CargarDatos(ctx, &otra); err != nil {
			t.Fatalf("CargarDatos() error = %v", err)
		}
		var sedes int64
		if err := st.db.Model(&domain.Sede{}).Count(&sedes).Error; err != nil || sedes != int64(len(otra.Sedes)) {
			t.Errorf("sedes tras volver a cargar = %d (err %v), se esperaban %d", sedes, err, len(otra.Sedes))
		}
		var ajustes int64
		if err := st.db.Table("configuracion").Count(&ajustes).Error; err != nil || ajustes != 1 {
			t.Errorf("cargar datos tocó los ajustes globales: hay %d filas (err %v)", ajustes, err)
		}
	})
}

func TestVaciar(t *testing.T) {
	st := tiendaDePrueba(t)
	ctx := context.Background()

	// Con la base recién migrada no hay nada que borrar, y no falla.
	conteo, err := st.Conteo(ctx)
	if err != nil {
		t.Fatalf("Conteo() en base vacía error = %v", err)
	}
	if len(conteo) != len(tablasDeDatos) {
		t.Fatalf("Conteo() devolvió %d tablas, se esperaban %d", len(conteo), len(tablasDeDatos))
	}
	for tabla, filas := range conteo {
		if filas != 0 {
			t.Errorf("Conteo() en base vacía encontró %d filas en %s", filas, tabla)
		}
	}
	if borrado, err := st.Vaciar(ctx); err != nil {
		t.Fatalf("Vaciar() en base vacía error = %v", err)
	} else {
		for tabla, filas := range borrado {
			if filas != 0 {
				t.Errorf("Vaciar() en base vacía dice haber borrado %d filas de %s", filas, tabla)
			}
		}
	}

	// Un ajuste global cambiado debe sobrevivir: no es un dato de demostración.
	ajustes := domain.ConfiguracionPorDefecto()
	ajustes.MaximoHorasProfesor = 24
	if err := st.GuardarConfiguracion(ctx, &ajustes); err != nil {
		t.Fatalf("GuardarConfiguracion() error = %v", err)
	}

	datos := datosDePrueba()
	if err := st.CargarDatos(ctx, &datos); err != nil {
		t.Fatalf("CargarDatos() error = %v", err)
	}
	esperado := map[string]int64{
		"sedes": 2, "aulas": 1, "profesores": 2, "disponibilidad": 2, "materias": 1, "ciclos": 2, "grupos": 2, "bloques_horario": 3,
	}
	conteo, err = st.Conteo(ctx)
	if err != nil {
		t.Fatalf("Conteo() error = %v", err)
	}
	if !maps.Equal(conteo, esperado) {
		t.Fatalf("Conteo() = %v, se esperaba %v", conteo, esperado)
	}

	borrado, err := st.Vaciar(ctx)
	if err != nil {
		t.Fatalf("Vaciar() error = %v", err)
	}
	if !maps.Equal(borrado, esperado) {
		t.Errorf("Vaciar() dice haber borrado %v, se esperaba %v", borrado, esperado)
	}
	if hay, err := st.HayDatos(ctx); err != nil || hay {
		t.Errorf("HayDatos() tras vaciar = (%v, %v), se esperaba false", hay, err)
	}
	if conteo, err = st.Conteo(ctx); err != nil {
		t.Fatalf("Conteo() tras vaciar error = %v", err)
	}
	for tabla, filas := range conteo {
		if filas != 0 {
			t.Errorf("tras vaciar quedan %d filas en %s", filas, tabla)
		}
	}
	// Y la base sigue sirviendo: se puede cargar de nuevo.
	otra := datosDePrueba()
	if err := st.CargarDatos(ctx, &otra); err != nil {
		t.Errorf("CargarDatos() tras vaciar error = %v", err)
	}

	guardada, err := st.Configuracion(ctx)
	if err != nil || guardada.MaximoHorasProfesor != 24 {
		t.Errorf("Configuracion() tras vaciar = (%+v, %v): vaciar tocó los ajustes globales", guardada, err)
	}
}
