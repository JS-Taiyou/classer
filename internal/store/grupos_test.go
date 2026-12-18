package store

import (
	"context"
	"errors"
	"sort"
	"strings"
	"testing"

	"github.com/JS-Taiyou/classer/internal/domain"
)

// clavesDe nombra cada grupo como «sede: nombre», en orden, para comparar
// listados.
func clavesDe(detalles []domain.GrupoDetalle) string {
	claves := make([]string, 0, len(detalles))
	for _, detalle := range detalles {
		claves = append(claves, detalle.Sede.Nombre+": "+detalle.Grupo.Nombre)
	}
	sort.Strings(claves)
	return strings.Join(claves, "|")
}

func TestGruposListarYFiltrar(t *testing.T) {
	st := tiendaDePrueba(t)
	ctx := context.Background()
	datos := cargarDatosDePrueba(t, st)
	centro, valle := datos.Sedes[0], datos.Sedes[1]
	ana, felipe := datos.Profesores[0], datos.Profesores[1]
	ingles := datos.Materias[0]
	febrero := datos.Ciclos[1]
	const ambos = "Centro: Inglés – G1|Del Valle: Inglés – G1"

	casos := []struct {
		nombre string
		filtro FiltroGrupo
		quiero string
	}{
		{"sin filtro", FiltroGrupo{}, ambos},
		{"por sede", FiltroGrupo{SedeID: centro.ID}, "Centro: Inglés – G1"},
		{"por ciclo", FiltroGrupo{CicloID: febrero.ID}, ""},
		{"por profesor", FiltroGrupo{ProfesorID: ana.ID}, "Centro: Inglés – G1"},
		{"por profesor sin grupos", FiltroGrupo{ProfesorID: felipe.ID}, ""},
		{"por materia", FiltroGrupo{MateriaID: ingles.ID}, ambos},
		{"por día: lunes", FiltroGrupo{Dia: 1}, "Centro: Inglés – G1"},
		{"por día: martes", FiltroGrupo{Dia: 2}, "Del Valle: Inglés – G1"},
		{"por día: domingo", FiltroGrupo{Dia: 7}, ""},
		{"texto en el nombre del grupo", FiltroGrupo{Texto: "g1"}, ambos},
		{"texto en la materia", FiltroGrupo{Texto: "inglés"}, ambos},
		{"texto en la sede", FiltroGrupo{Texto: "centro"}, "Centro: Inglés – G1"},
		{"texto en el profesor", FiltroGrupo{Texto: "torres"}, "Centro: Inglés – G1"},
		{"dos filtros a la vez", FiltroGrupo{SedeID: valle.ID, Dia: 1}, ""},
		{"sin coincidencias", FiltroGrupo{Texto: "zzz"}, ""},
	}
	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			got, err := st.ListarGrupos(ctx, caso.filtro)
			if err != nil {
				t.Fatalf("ListarGrupos() error = %v", err)
			}
			if clave := clavesDe(got); clave != caso.quiero {
				t.Errorf("ListarGrupos() = %q, se esperaba %q", clave, caso.quiero)
			}
		})
	}

	t.Run("obtener trae el grupo completo", func(t *testing.T) {
		g1, err := st.ObtenerGrupo(ctx, datos.Grupos[0].ID)
		if err != nil {
			t.Fatalf("ObtenerGrupo() error = %v", err)
		}
		if g1.Sede.Nombre != "Centro" || g1.Ciclo.Nombre != "Enero" || g1.Materia.Nombre != "Inglés" ||
			g1.Profesor == nil || g1.Profesor.Apellidos != "Torres" || len(g1.Bloques) != 2 || len(g1.Aulas) != 1 {
			t.Errorf("ObtenerGrupo() dejó el grupo incompleto: %+v", g1)
		}
		if _, err := st.ObtenerGrupo(ctx, "no-existe"); !errors.Is(err, ErrNoEncontrado) {
			t.Errorf("ObtenerGrupo(inexistente) error = %v, se esperaba ErrNoEncontrado", err)
		}
	})

	t.Run("solo los de ciclos que no han terminado", func(t *testing.T) {
		antiguo := domain.Ciclo{Nombre: "Hace años", Duracion: domain.CicloMensual, FechaInicio: "2020-01-06", FechaFin: "2020-02-02"}
		if err := st.CrearCiclo(ctx, &antiguo); err != nil {
			t.Fatalf("CrearCiclo() error = %v", err)
		}
		idAna := ana.ID
		viejo := &domain.Grupo{SedeID: centro.ID, CicloID: antiguo.ID, MateriaID: ingles.ID, ProfesorID: &idAna, Nombre: "Inglés – viejo"}
		viejo.Normalizar()
		if err := st.CrearGrupo(ctx, viejo, nil); err != nil {
			t.Fatalf("CrearGrupo() error = %v", err)
		}
		if got, _ := st.ListarGrupos(ctx, FiltroGrupo{}); clavesDe(got) != "Centro: Inglés – G1|Centro: Inglés – viejo|Del Valle: Inglés – G1" {
			t.Errorf("sin filtro deben salir todos, salió %q", clavesDe(got))
		}
		if got, _ := st.ListarGrupos(ctx, FiltroGrupo{Vigentes: true}); clavesDe(got) != ambos {
			t.Errorf("ListarGrupos(vigentes) = %q, se esperaba %q", clavesDe(got), ambos)
		}
		// Con un ciclo concreto no aplica el filtro de vigentes.
		if got, _ := st.ListarGrupos(ctx, FiltroGrupo{Vigentes: true, CicloID: antiguo.ID}); clavesDe(got) != "Centro: Inglés – viejo" {
			t.Errorf("ListarGrupos(ciclo antiguo) = %q", clavesDe(got))
		}
	})
}

// contieneGrupo indica si la lista trae un grupo con ese identificador.
func contieneGrupo(detalles []domain.GrupoDetalle, id string) bool {
	for _, detalle := range detalles {
		if detalle.Grupo.ID == id {
			return true
		}
	}
	return false
}

func TestGruposCRUD(t *testing.T) {
	st := tiendaDePrueba(t)
	ctx := context.Background()
	datos := cargarDatosDePrueba(t, st)
	centro, valle := datos.Sedes[0], datos.Sedes[1]
	ana, felipe := datos.Profesores[0], datos.Profesores[1]
	ingles := datos.Materias[0]
	enero := datos.Ciclos[0]
	aula1 := datos.Aulas[0]
	aulaAjena := domain.Aula{SedeID: valle.ID, Nombre: "Aula Valle"}
	if err := st.CrearAula(ctx, &aulaAjena); err != nil {
		t.Fatalf("CrearAula() error = %v", err)
	}

	idFelipe := felipe.ID
	idAna := ana.ID
	enAula := func(aula domain.Aula, dia int) domain.BloqueHorario {
		id := aula.ID
		return domain.BloqueHorario{DiaSemana: dia, InicioMin: 480, DuracionMin: 90, Modalidad: domain.ModalidadAula, AulaID: &id}
	}
	enLinea := func(dia int) domain.BloqueHorario {
		return domain.BloqueHorario{DiaSemana: dia, InicioMin: 480, DuracionMin: 60, Modalidad: domain.ModalidadDistancia}
	}
	nuevo := func(nombre string) *domain.Grupo {
		grupo := &domain.Grupo{SedeID: centro.ID, CicloID: enero.ID, MateriaID: ingles.ID, ProfesorID: &idFelipe, Nombre: nombre}
		// El servicio normaliza antes de llamar a la tienda; aquí igual.
		grupo.Normalizar()
		return grupo
	}

	t.Run("crear guarda el grupo con sus bloques", func(t *testing.T) {
		grupo := nuevo("Inglés – G2")
		bloques := []domain.BloqueHorario{enAula(aula1, 2), enLinea(4)}
		if err := st.CrearGrupo(ctx, grupo, bloques); err != nil {
			t.Fatalf("CrearGrupo() error = %v", err)
		}
		if grupo.ID == "" {
			t.Fatal("CrearGrupo() no asignó identificador al grupo")
		}
		guardado, err := st.ObtenerGrupo(ctx, grupo.ID)
		if err != nil {
			t.Fatalf("ObtenerGrupo() error = %v", err)
		}
		if len(guardado.Bloques) != 2 || len(guardado.Aulas) != 1 || guardado.Bloques[0].GrupoID != grupo.ID {
			t.Errorf("los bloques no quedaron ligados al grupo: %+v", guardado)
		}
		// Los bloques del llamador reciben su identificador.
		if bloques[0].ID == "" || bloques[0].GrupoID != grupo.ID {
			t.Errorf("CrearGrupo() no completó los bloques del llamador: %+v", bloques[0])
		}
	})

	t.Run("el nombre no se repite en el mismo ciclo y sede", func(t *testing.T) {
		err := st.CrearGrupo(ctx, nuevo("  inglés – g1 "), []domain.BloqueHorario{enLinea(5)})
		var duplicado *ErrorDuplicado
		if !errors.As(err, &duplicado) {
			t.Fatalf("CrearGrupo() con nombre repetido error = %v, se esperaba ErrorDuplicado", err)
		}
		// En la otra sede sí cabe: cada sede numera sus grupos.
		enValle := nuevo("Inglés – G2")
		enValle.SedeID = valle.ID
		enValle.ProfesorID = &idAna
		if err := st.CrearGrupo(ctx, enValle, []domain.BloqueHorario{enLinea(5)}); err != nil {
			t.Errorf("el mismo nombre en otra sede es válido, error = %v", err)
		}
	})

	t.Run("un aula de otra sede se rechaza y señala el bloque", func(t *testing.T) {
		err := st.CrearGrupo(ctx, nuevo("Inglés – G3"), []domain.BloqueHorario{enLinea(1), enAula(aulaAjena, 3)})
		var validacion domain.ErroresValidacion
		if !errors.As(err, &validacion) || len(validacion) != 1 || validacion[0].Campo != "bloques.1.aulaId" {
			t.Fatalf("CrearGrupo() con aula ajena error = %v, se esperaba un error en bloques.1.aulaId", err)
		}
		// Nada de ese grupo entró.
		if got, _ := st.ListarGrupos(ctx, FiltroGrupo{SedeID: centro.ID, Texto: "G3"}); len(got) != 0 {
			t.Errorf("el grupo con aula ajena quedó guardado: %+v", got)
		}
	})

	t.Run("una referencia que no existe se rechaza", func(t *testing.T) {
		grupo := nuevo("Inglés – G3")
		grupo.ProfesorID = nil
		idInexistente := "no-existe"
		grupo.ProfesorID = &idInexistente
		if err := st.CrearGrupo(ctx, grupo, []domain.BloqueHorario{enLinea(1)}); !errors.Is(err, ErrReferenciaInvalida) {
			t.Errorf("profesor inexistente error = %v, se esperaba ErrReferenciaInvalida", err)
		}
	})

	t.Run("editar reemplaza el horario y no cambia de sede", func(t *testing.T) {
		guardado, err := st.ObtenerGrupo(ctx, datos.Grupos[0].ID)
		if err != nil {
			t.Fatalf("ObtenerGrupo() error = %v", err)
		}
		grupo := guardado.Grupo
		grupo.Nombre = "Inglés – G1 vespertino"
		grupo.ProfesorID = &idFelipe
		grupo.SedeID = valle.ID // se ignora: el grupo vive en su sede
		if err := st.ActualizarGrupo(ctx, &grupo, []domain.BloqueHorario{enLinea(6)}); err != nil {
			t.Fatalf("ActualizarGrupo() error = %v", err)
		}
		editado, err := st.ObtenerGrupo(ctx, grupo.ID)
		if err != nil {
			t.Fatalf("ObtenerGrupo() error = %v", err)
		}
		if editado.Grupo.Nombre != "Inglés – G1 vespertino" || editado.Profesor == nil || editado.Profesor.Apellidos != "Ríos" {
			t.Errorf("ActualizarGrupo() no guardó los campos: %+v", editado.Grupo)
		}
		if editado.Sede.Nombre != "Centro" {
			t.Errorf("el grupo cambió de sede: %+v", editado.Sede)
		}
		if len(editado.Bloques) != 1 || editado.Bloques[0].DiaSemana != 6 || editado.Bloques[0].ID == datos.Bloques[0].ID {
			t.Errorf("el horario no se reemplazó: %+v", editado.Bloques)
		}
		if usuarios, _ := st.GruposQueUsanAulas(ctx, []string{aula1.ID}, ""); contieneGrupo(usuarios, datos.Grupos[0].ID) {
			t.Errorf("el grupo editado sigue usando su aula antigua: %+v", usuarios)
		}
		// El nombre repetido también se revisa al editar.
		otro := nuevo("Inglés – G4")
		if err := st.CrearGrupo(ctx, otro, []domain.BloqueHorario{enLinea(7)}); err != nil {
			t.Fatalf("CrearGrupo() error = %v", err)
		}
		otro.Nombre = "inglés – g2"
		err = st.ActualizarGrupo(ctx, otro, []domain.BloqueHorario{enLinea(7)})
		var duplicado *ErrorDuplicado
		if !errors.As(err, &duplicado) {
			t.Errorf("ActualizarGrupo() con nombre repetido error = %v, se esperaba ErrorDuplicado", err)
		}
		inexistente := nuevo("Inglés – G9")
		inexistente.ID = "no-existe"
		if err := st.ActualizarGrupo(ctx, inexistente, []domain.BloqueHorario{enLinea(7)}); !errors.Is(err, ErrNoEncontrado) {
			t.Errorf("ActualizarGrupo(inexistente) error = %v, se esperaba ErrNoEncontrado", err)
		}
	})

	t.Run("borrar se lleva los bloques", func(t *testing.T) {
		var bloques int64
		if err := st.db.Model(&domain.BloqueHorario{}).Where("grupo_id = ?", datos.Grupos[1].ID).Count(&bloques).Error; err != nil || bloques != 1 {
			t.Fatalf("bloques del grupo antes de borrar = %d (err %v)", bloques, err)
		}
		if err := st.EliminarGrupo(ctx, datos.Grupos[1].ID); err != nil {
			t.Fatalf("EliminarGrupo() error = %v", err)
		}
		if err := st.db.Model(&domain.BloqueHorario{}).Where("grupo_id = ?", datos.Grupos[1].ID).Count(&bloques).Error; err != nil || bloques != 0 {
			t.Errorf("bloques del grupo tras borrar = %d (err %v): la cascada no funcionó", bloques, err)
		}
		if err := st.EliminarGrupo(ctx, datos.Grupos[1].ID); !errors.Is(err, ErrNoEncontrado) {
			t.Errorf("EliminarGrupo(repetido) error = %v, se esperaba ErrNoEncontrado", err)
		}
	})

	t.Run("siguiente número y quién usa un aula", func(t *testing.T) {
		// En Centro hay: G1 (editado, sigue siendo de Inglés), G2 y G4; en Valle, G2.
		n, err := st.SiguienteNumeroDeGrupo(ctx, centro.ID, ingles.ID, enero.ID)
		if err != nil || n != 4 {
			t.Errorf("SiguienteNumeroDeGrupo() = %d (err %v), se esperaba 4", n, err)
		}
		if n, err := st.SiguienteNumeroDeGrupo(ctx, valle.ID, ingles.ID, enero.ID); err != nil || n != 2 {
			t.Errorf("SiguienteNumeroDeGrupo(Valle) = %d (err %v), se esperaba 2", n, err)
		}
		// G1 ya no usa el aula 1 desde que se editó; G2 sí, los martes.
		usuarios, err := st.GruposQueUsanAulas(ctx, []string{aula1.ID}, "")
		if err != nil || clavesDe(usuarios) != "Centro: Inglés – G2" {
			t.Errorf("GruposQueUsanAulas() = %q (err %v)", clavesDe(usuarios), err)
		}
		g2ID := ""
		for _, detalle := range usuarios {
			g2ID = detalle.Grupo.ID
		}
		if usuarios, err := st.GruposQueUsanAulas(ctx, []string{aula1.ID}, g2ID); err != nil || len(usuarios) != 0 {
			t.Errorf("GruposQueUsanAulas(excepto el propio) = %q (err %v)", clavesDe(usuarios), err)
		}
		if usuarios, err := st.GruposQueUsanAulas(ctx, nil, ""); err != nil || len(usuarios) != 0 {
			t.Errorf("GruposQueUsanAulas(sin aulas) = %q (err %v)", clavesDe(usuarios), err)
		}
	})

	t.Run("una transacción que falla no deja nada a medio hacer", func(t *testing.T) {
		antes, _ := st.ListarGrupos(ctx, FiltroGrupo{SedeID: centro.ID})
		fallo := errors.New("cortar aquí")
		err := st.EnTransaccion(ctx, func(tx *Store) error {
			if err := tx.CrearGrupo(ctx, nuevo("Inglés – efímero"), []domain.BloqueHorario{enLinea(1)}); err != nil {
				return err
			}
			return fallo
		})
		if !errors.Is(err, fallo) {
			t.Fatalf("EnTransaccion() error = %v, se esperaba el fallo devuelto", err)
		}
		despues, _ := st.ListarGrupos(ctx, FiltroGrupo{SedeID: centro.ID})
		if len(despues) != len(antes) {
			t.Errorf("la transacción no se revirtió: %d grupos antes y %d después", len(antes), len(despues))
		}
	})
}

func TestGruposConProfesor(t *testing.T) {
	st := tiendaDePrueba(t)
	ctx := context.Background()
	datos := cargarDatosDePrueba(t, st)
	centro, ana, ingles, enero := datos.Sedes[0], datos.Profesores[0], datos.Materias[0], datos.Ciclos[0]

	conProfesor := &domain.Grupo{SedeID: centro.ID, CicloID: enero.ID, MateriaID: ingles.ID, ProfesorID: &ana.ID, Nombre: "Con profesor"}
	sinProfesor := &domain.Grupo{SedeID: centro.ID, CicloID: enero.ID, MateriaID: ingles.ID, Nombre: "Sin profesor"}
	bloques := []domain.BloqueHorario{{DiaSemana: 1, InicioMin: 480, DuracionMin: 60, Modalidad: domain.ModalidadDistancia}}
	for _, grupo := range []*domain.Grupo{conProfesor, sinProfesor} {
		grupo.Normalizar()
		if err := st.CrearGrupo(ctx, grupo, bloques); err != nil {
			t.Fatalf("CrearGrupo(%s) error = %v", grupo.Nombre, err)
		}
	}

	todos, err := st.ListarGrupos(ctx, FiltroGrupo{})
	if err != nil {
		t.Fatalf("ListarGrupos() error = %v", err)
	}
	conProfesores, err := st.GruposConProfesor(ctx)
	if err != nil {
		t.Fatalf("GruposConProfesor() error = %v", err)
	}
	// Quedan fuera todos los grupos sin profesor, contados sobre el listado completo.
	sinProfesorTotal := 0
	for _, detalle := range todos {
		if detalle.Profesor == nil {
			sinProfesorTotal++
		}
	}
	if len(conProfesores) != len(todos)-sinProfesorTotal {
		t.Errorf("GruposConProfesor() devolvió %d de %d grupos, se esperaban %d", len(conProfesores), len(todos), len(todos)-sinProfesorTotal)
	}
	for _, detalle := range conProfesores {
		if detalle.Profesor == nil || detalle.Profesor.ID == "" {
			t.Errorf("salió un grupo sin profesor: %+v", detalle.Grupo)
		}
		if len(detalle.Bloques) == 0 {
			t.Errorf("el grupo viene sin sus bloques: %+v", detalle.Grupo)
		}
	}
	if contieneGrupo(conProfesores, sinProfesor.ID) {
		t.Error("GruposConProfesor() incluyó al grupo sin profesor")
	}
	if !contieneGrupo(conProfesores, conProfesor.ID) {
		t.Error("GruposConProfesor() dejó fuera al grupo con profesor")
	}
}
