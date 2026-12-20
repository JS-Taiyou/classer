package store

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/JS-Taiyou/classer/internal/domain"
	"github.com/JS-Taiyou/classer/internal/store/storetest"
	"gorm.io/gorm"
)

// tiendaDePrueba abre la base de datos de pruebas indicada en CLASSER_TEST_DSN
// o, si no está definida, en la configuración local (database.dsnPruebas).
// Deja el esquema limpio y recién migrado. Si no hay base de pruebas, omite el test.
//
// Solo se llama una vez por test: mientras dura, la base queda reservada para
// ese test (ver storetest.Reservar).
func tiendaDePrueba(t *testing.T) *Store {
	t.Helper()

	dsn := storetest.DSNDePruebas(t)
	storetest.Reservar(t, dsn)

	st, err := Abrir(dsn)
	if err != nil {
		t.Fatalf("Abrir() error = %v", err)
	}
	t.Cleanup(func() { _ = st.Cerrar() })

	// Cinturón de seguridad: los tests borran todo el esquema, así que solo
	// corren contra una base cuyo nombre declare que es de pruebas.
	var nombreBase string
	if err := st.db.Raw("SELECT current_database()").Scan(&nombreBase).Error; err != nil {
		t.Fatalf("no se pudo leer el nombre de la base: %v", err)
	}
	if !strings.HasSuffix(nombreBase, "test") {
		t.Fatalf("la base de datos de pruebas debe terminar en \"test\" y es %q", nombreBase)
	}

	// En orden inverso para no violar las claves foráneas.
	if err := st.db.Migrator().DropTable(
		"bloques_horario", "grupos", "disponibilidad", "ciclos", "materias", "profesores", "aulas", "sedes", "configuracion", "migraciones_esquema",
	); err != nil {
		t.Fatalf("DropTable() error = %v", err)
	}
	if err := st.Migrar(); err != nil {
		t.Fatalf("Migrar() error = %v", err)
	}
	return st
}

func nuevaSede(t *testing.T, st *Store, nombre string) domain.Sede {
	t.Helper()
	sede := domain.Sede{Nombre: nombre}
	if errs := sede.Validar(); !errs.Valida() {
		t.Fatalf("sede de prueba inválida: %v", errs)
	}
	if err := st.CrearSede(context.Background(), &sede); err != nil {
		t.Fatalf("CrearSede() error = %v", err)
	}
	return sede
}

func TestMigrarCreaElEsquemaCompleto(t *testing.T) {
	st := tiendaDePrueba(t)
	ctx := context.Background()

	for _, tabla := range []string{"sedes", "aulas", "profesores", "disponibilidad", "materias", "ciclos", "grupos", "bloques_horario", "configuracion"} {
		if !st.db.Migrator().HasTable(tabla) {
			t.Errorf("falta la tabla %s", tabla)
		}
	}

	restricciones := map[string][]string{
		"aulas":           {"chk_aulas_capacidad"},
		"ciclos":          {"chk_ciclos_fechas"},
		"bloques_horario": {"chk_bloques_dia", "chk_bloques_inicio", "chk_bloques_duracion", "chk_bloques_descanso", "chk_bloques_fin", "chk_bloques_regla_descanso", "chk_bloques_aula"},
		"disponibilidad":  {"chk_disponibilidad_dia", "chk_disponibilidad_inicio", "chk_disponibilidad_fin"},
		"configuracion":   {"chk_configuracion_horas", "chk_configuracion_margen"},
	}
	for tabla, nombres := range restricciones {
		for _, nombre := range nombres {
			if !st.db.Migrator().HasConstraint(tabla, nombre) {
				t.Errorf("falta la restricción %s en %s", nombre, tabla)
			}
		}
	}

	clavesForaneas := [][2]string{
		{"aulas", "fk_aulas_sede"},
		{"disponibilidad", "fk_disponibilidad_profesor"},
		{"disponibilidad", "fk_disponibilidad_sede"},
		{"grupos", "fk_grupos_sede"},
		{"grupos", "fk_grupos_ciclo"},
		{"grupos", "fk_grupos_materia"},
		{"grupos", "fk_grupos_profesor"},
		{"bloques_horario", "fk_bloques_horario_grupo"},
		{"bloques_horario", "fk_bloques_horario_aula"},
	}
	for _, par := range clavesForaneas {
		if !st.db.Migrator().HasConstraint(par[0], par[1]) {
			t.Errorf("falta la clave foránea %s en %s", par[1], par[0])
		}
	}

	t.Run("migrar dos veces no cambia nada", func(t *testing.T) {
		if err := st.Migrar(); err != nil {
			t.Fatalf("segunda Migrar() error = %v", err)
		}
		var conteo int64
		if err := st.db.Table("migraciones_esquema").Count(&conteo).Error; err != nil || conteo != int64(len(migraciones)) {
			t.Errorf("migraciones aplicadas = %d (err %v), se esperaban %d", conteo, err, len(migraciones))
		}
	})

	t.Run("una base que ya existía recibe la tabla con la migración nueva", func(t *testing.T) {
		// Se simula una base que se quedó en la migración inicial: sin la tabla
		// y con la migración de la disponibilidad sin aplicar.
		if err := st.db.Migrator().DropTable("disponibilidad"); err != nil {
			t.Fatalf("DropTable(disponibilidad) error = %v", err)
		}
		if err := st.db.Exec("DELETE FROM migraciones_esquema WHERE id = ?", "202612190001_disponibilidad").Error; err != nil {
			t.Fatalf("borrar la migración de la prueba: %v", err)
		}
		if err := st.Migrar(); err != nil {
			t.Fatalf("Migrar() sobre una base que ya existía error = %v", err)
		}
		if !st.db.Migrator().HasTable("disponibilidad") || !st.db.Migrator().HasConstraint("disponibilidad", "fk_disponibilidad_profesor") {
			t.Error("la migración nueva no creó la tabla de disponibilidad en una base que ya existía")
		}
		var conteo int64
		if err := st.db.Table("migraciones_esquema").Count(&conteo).Error; err != nil || conteo != int64(len(migraciones)) {
			t.Errorf("migraciones aplicadas = %d (err %v), se esperaban %d", conteo, err, len(migraciones))
		}
	})

	t.Run("los ajustes globales existen desde la migración", func(t *testing.T) {
		var filas int64
		if err := st.db.Table("configuracion").Count(&filas).Error; err != nil || filas != 1 {
			t.Errorf("filas de configuracion = %d (err %v), se esperaba 1", filas, err)
		}
		cfg, err := st.Configuracion(ctx)
		if err != nil || cfg.DuracionCicloPorDefecto != domain.DefaultDuracionCiclo ||
			cfg.MaximoHorasProfesor != domain.DefaultMaximoHorasProfesor || cfg.MargenEntreSedesMin != domain.DefaultMargenEntreSedesMin {
			t.Errorf("Configuracion() = (%+v, %v)", cfg, err)
		}
	})
}

func TestSedesCRUD(t *testing.T) {
	st := tiendaDePrueba(t)
	ctx := context.Background()

	norte := nuevaSede(t, st, "Sede Norte")
	sur := nuevaSede(t, st, "Sede Sur")

	t.Run("listar ordena por nombre en español", func(t *testing.T) {
		nuevaSede(t, st, "Ávila")
		sedes, err := st.ListarSedes(ctx, FiltroSede{})
		if err != nil {
			t.Fatalf("ListarSedes() error = %v", err)
		}
		quiero := []string{"Ávila", "Sede Norte", "Sede Sur"}
		if len(sedes) != len(quiero) {
			t.Fatalf("ListarSedes() devolvió %d sedes, se esperaban %d", len(sedes), len(quiero))
		}
		for i, nombre := range quiero {
			if sedes[i].Nombre != nombre {
				t.Errorf("sedes[%d] = %q, se esperaba %q", i, sedes[i].Nombre, nombre)
			}
		}
	})

	t.Run("buscar no distingue mayúsculas", func(t *testing.T) {
		sedes, err := st.ListarSedes(ctx, FiltroSede{Texto: "norte"})
		if err != nil || len(sedes) != 1 || sedes[0].ID != norte.ID {
			t.Errorf("ListarSedes(norte) = (%+v, %v)", sedes, err)
		}
	})

	t.Run("los comodines del usuario no cambian la búsqueda", func(t *testing.T) {
		if sedes, err := st.ListarSedes(ctx, FiltroSede{Texto: "%"}); err != nil || len(sedes) != 0 {
			t.Errorf("buscar \"%%\" devolvió %d sedes (err %v), se esperaba 0", len(sedes), err)
		}
	})

	t.Run("obtener", func(t *testing.T) {
		obtenida, err := st.ObtenerSede(ctx, sur.ID)
		if err != nil || obtenida.Nombre != "Sede Sur" {
			t.Errorf("ObtenerSede() = (%+v, %v)", obtenida, err)
		}
		if _, err := st.ObtenerSede(ctx, "no-existe"); !errors.Is(err, ErrNoEncontrado) {
			t.Errorf("ObtenerSede(no-existe) error = %v, se esperaba ErrNoEncontrado", err)
		}
	})

	t.Run("actualizar", func(t *testing.T) {
		cambio := domain.Sede{ID: norte.ID, Nombre: "Sede Norte Centro", Direccion: "Calle 1"}
		if err := st.ActualizarSede(ctx, &cambio); err != nil {
			t.Fatalf("ActualizarSede() error = %v", err)
		}
		obtenida, _ := st.ObtenerSede(ctx, norte.ID)
		if obtenida.Nombre != "Sede Norte Centro" || obtenida.Direccion != "Calle 1" {
			t.Errorf("la sede no se actualizó: %+v", obtenida)
		}
		ausente := domain.Sede{ID: "no-existe", Nombre: "X"}
		if err := st.ActualizarSede(ctx, &ausente); !errors.Is(err, ErrNoEncontrado) {
			t.Errorf("ActualizarSede(no-existe) error = %v, se esperaba ErrNoEncontrado", err)
		}
	})

	t.Run("nombre duplicado", func(t *testing.T) {
		err := st.CrearSede(ctx, &domain.Sede{Nombre: "sede sur"})
		if _, ok := errors.AsType[*ErrorDuplicado](err); !ok {
			t.Errorf("CrearSede(duplicada) error = %v, se esperaba ErrorDuplicado", err)
		}
	})

	t.Run("eliminar una sede libre", func(t *testing.T) {
		if err := st.EliminarSede(ctx, sur.ID); err != nil {
			t.Fatalf("EliminarSede() error = %v", err)
		}
		if _, err := st.ObtenerSede(ctx, sur.ID); !errors.Is(err, ErrNoEncontrado) {
			t.Errorf("la sede sigue existiendo: %v", err)
		}
		if err := st.EliminarSede(ctx, sur.ID); !errors.Is(err, ErrNoEncontrado) {
			t.Errorf("EliminarSede(dos veces) error = %v, se esperaba ErrNoEncontrado", err)
		}
	})
}

func TestAulasCRUD(t *testing.T) {
	st := tiendaDePrueba(t)
	ctx := context.Background()
	norte := nuevaSede(t, st, "Sede Norte")
	sur := nuevaSede(t, st, "Sede Sur")

	crear := func(sedeID, nombre string, capacidad int) domain.Aula {
		t.Helper()
		aula := domain.Aula{SedeID: sedeID, Nombre: nombre, Capacidad: &capacidad}
		if err := st.CrearAula(ctx, &aula); err != nil {
			t.Fatalf("CrearAula(%s) error = %v", nombre, err)
		}
		return aula
	}

	t.Run("el nombre es único dentro de la sede y no entre sedes", func(t *testing.T) {
		crear(norte.ID, "101", 30)
		crear(sur.ID, "101", 25)
		err := st.CrearAula(ctx, &domain.Aula{SedeID: norte.ID, Nombre: "101"})
		if _, ok := errors.AsType[*ErrorDuplicado](err); !ok {
			t.Errorf("CrearAula(duplicada) error = %v, se esperaba ErrorDuplicado", err)
		}
	})

	t.Run("listar filtra por sede y por texto", func(t *testing.T) {
		crear(norte.ID, "Laboratorio", 12)
		todas, err := st.ListarAulas(ctx, FiltroAula{SedeID: norte.ID})
		if err != nil || len(todas) != 2 || todas[0].Nombre != "101" || todas[1].Nombre != "Laboratorio" {
			t.Errorf("ListarAulas(Norte) = (%+v, %v)", todas, err)
		}
		busqueda, err := st.ListarAulas(ctx, FiltroAula{SedeID: norte.ID, Texto: "lab"})
		if err != nil || len(busqueda) != 1 || busqueda[0].Nombre != "Laboratorio" {
			t.Errorf("ListarAulas(Norte, lab) = (%+v, %v)", busqueda, err)
		}
	})

	t.Run("no se asigna a una sede inexistente", func(t *testing.T) {
		err := st.CrearAula(ctx, &domain.Aula{SedeID: "no-existe", Nombre: "201"})
		if !errors.Is(err, ErrReferenciaInvalida) {
			t.Errorf("CrearAula(sede inexistente) error = %v, se esperaba ErrReferenciaInvalida", err)
		}
	})

	t.Run("actualizar y eliminar", func(t *testing.T) {
		lab := domain.Aula{SedeID: norte.ID, Nombre: "Laboratorio"}
		var err error
		aulas, _ := st.ListarAulas(ctx, FiltroAula{SedeID: norte.ID, Texto: "lab"})
		if len(aulas) != 1 {
			t.Fatalf("no se encontró el laboratorio: %+v", aulas)
		}
		lab.Modelo = aulas[0].Modelo
		lab.Nombre = "Lab. de Cómputo"
		if err = st.ActualizarAula(ctx, &lab); err != nil {
			t.Fatalf("ActualizarAula() error = %v", err)
		}
		obtenida, _ := st.ObtenerAula(ctx, lab.ID)
		if obtenida.Nombre != "Lab. de Cómputo" || obtenida.Capacidad != nil {
			t.Errorf("el aula no se actualizó: %+v", obtenida)
		}
		if err = st.EliminarAula(ctx, lab.ID); err != nil {
			t.Fatalf("EliminarAula() error = %v", err)
		}
		if err = st.EliminarAula(ctx, lab.ID); !errors.Is(err, ErrNoEncontrado) {
			t.Errorf("EliminarAula(dos veces) error = %v, se esperaba ErrNoEncontrado", err)
		}
	})

	t.Run("no se elimina una sede con aulas", func(t *testing.T) {
		err := st.EliminarSede(ctx, norte.ID)
		var enUso *ErrorEnUso
		if !errors.As(err, &enUso) {
			t.Fatalf("EliminarSede(con aulas) error = %v, se esperaba ErrorEnUso", err)
		}
		if enUso.Uso["aulas"] != 1 {
			t.Errorf("uso reportado = %v, se esperaba 1 aula", enUso.Uso)
		}
	})
}

// TestLaBaseRechazaBloquesInvalidos comprueba que las restricciones CHECK del
// esquema son la última línea de defensa: aunque la aplicación no validara,
// la base no deja guardar un bloque que rompa la regla del descanso.
func TestLaBaseRechazaBloquesInvalidos(t *testing.T) {
	st := tiendaDePrueba(t)
	ctx := context.Background()
	sede := nuevaSede(t, st, "Sede Norte")

	materia := domain.Materia{ID: domain.NuevoID(), Nombre: "Matemáticas I"}
	ciclo := domain.Ciclo{
		ID:          domain.NuevoID(),
		Nombre:      "T1",
		Duracion:    domain.CicloTrimestral,
		FechaInicio: "2026-09-01",
		FechaFin:    "2026-11-30",
	}
	grupo := domain.Grupo{
		ID:        domain.NuevoID(),
		SedeID:    sede.ID,
		CicloID:   ciclo.ID,
		MateriaID: materia.ID,
		Nombre:    "Matemáticas I – G1",
	}
	for _, fila := range []any{&materia, &ciclo, &grupo} {
		if err := st.db.WithContext(ctx).Create(fila).Error; err != nil {
			t.Fatalf("crear fila de prueba: %v", err)
		}
	}

	t.Run("las fechas se guardan y se leen como AAAA-MM-DD", func(t *testing.T) {
		var leido domain.Ciclo
		if err := st.db.WithContext(ctx).First(&leido, "id = ?", ciclo.ID).Error; err != nil {
			t.Fatalf("leer ciclo: %v", err)
		}
		if leido.FechaInicio != "2026-09-01" || leido.FechaFin != "2026-11-30" {
			t.Errorf("fechas leídas = %q … %q", leido.FechaInicio, leido.FechaFin)
		}
	})

	aula := domain.Aula{SedeID: sede.ID, Nombre: "101"}
	if err := st.CrearAula(ctx, &aula); err != nil {
		t.Fatalf("CrearAula() error = %v", err)
	}

	valido := domain.BloqueHorario{
		GrupoID: grupo.ID, DiaSemana: 3, InicioMin: 420, DuracionMin: 90,
		DescansoMin: 30, DescansoEnMin: 45, Modalidad: domain.ModalidadDistancia,
	}
	casos := map[string]func(*domain.BloqueHorario){
		"descanso demasiado pronto": func(b *domain.BloqueHorario) { b.DescansoEnMin = 10 },
		"descanso demasiado tarde":  func(b *domain.BloqueHorario) { b.DescansoEnMin = 50 },
		"posición sin descanso":     func(b *domain.BloqueHorario) { b.DescansoMin, b.DescansoEnMin = 0, 20 },
		"termina después de medianoche": func(b *domain.BloqueHorario) {
			b.InicioMin, b.DuracionMin, b.DescansoMin, b.DescansoEnMin = 23*60+30, 60, 0, 0
		},
		"día 8":                func(b *domain.BloqueHorario) { b.DiaSemana = 8 },
		"a distancia con aula": func(b *domain.BloqueHorario) { b.AulaID = &aula.ID },
	}
	for nombre, alterar := range casos {
		t.Run(nombre, func(t *testing.T) {
			bloque := valido
			bloque.Modelo = domain.Modelo{ID: domain.NuevoID()}
			alterar(&bloque)
			if err := st.db.WithContext(ctx).Create(&bloque).Error; err == nil {
				t.Fatal("la base aceptó un bloque inválido")
			}
		})
	}

	t.Run("un bloque válido sí entra", func(t *testing.T) {
		bloque := valido
		bloque.Modelo = domain.Modelo{ID: domain.NuevoID()}
		if err := st.db.WithContext(ctx).Create(&bloque).Error; err != nil {
			t.Fatalf("la base rechazó un bloque válido: %v", err)
		}
	})

	t.Run("no se referencia un ciclo inexistente", func(t *testing.T) {
		huerfano := domain.Grupo{
			ID:        domain.NuevoID(),
			SedeID:    sede.ID,
			CicloID:   "no-existe",
			MateriaID: materia.ID,
			Nombre:    "Huerfano",
		}
		err := st.db.WithContext(ctx).Create(&huerfano).Error
		if !errors.Is(err, gorm.ErrForeignKeyViolated) {
			t.Errorf("crear grupo con ciclo inexistente error = %v, se esperaba ErrForeignKeyViolated", err)
		}
	})
}

// Si otra fila empieza a usar la que se borra entre el conteo y el borrado,
// la clave foránea impide borrarla y el error dice qué la usa ahora.
func TestEliminarConDependenciaCreadaAPosteriori(t *testing.T) {
	st := tiendaDePrueba(t)
	ctx := t.Context()
	sede := nuevaSede(t, st, "Centro")
	aula := domain.Aula{SedeID: sede.ID, Nombre: "Aula 1"}
	if err := st.CrearAula(ctx, &aula); err != nil {
		t.Fatalf("CrearAula() error = %v", err)
	}

	conteos := 0
	dependencias := func(ctx context.Context, id string) (map[string]int, error) {
		conteos++
		if conteos == 1 {
			return map[string]int{}, nil // el conteo quedó viejo: aún no había aulas
		}
		return st.DependenciasSede(ctx, id)
	}
	err := st.eliminarSiLibre(ctx, &domain.Sede{}, sede.ID, "la sede", dependencias)
	enUso, ok := errors.AsType[*ErrorEnUso](err)
	if !ok || enUso.Uso["aulas"] != 1 {
		t.Fatalf("eliminarSiLibre() con una dependencia creada a posteriori error = %v, se esperaba ErrorEnUso con 1 aula", err)
	}
	if _, err := st.ObtenerSede(ctx, sede.ID); err != nil {
		t.Errorf("la sede no debió borrarse: ObtenerSede() error = %v", err)
	}
}
