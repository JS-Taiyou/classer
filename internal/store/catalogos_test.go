package store

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/JS-Taiyou/classer/internal/domain"
)

// cargarDatosDePrueba deja la base con el conjunto de datosDePrueba.
func cargarDatosDePrueba(t *testing.T, st *Store) Datos {
	t.Helper()
	datos := datosDePrueba()
	if err := st.CargarDatos(context.Background(), &datos); err != nil {
		t.Fatalf("CargarDatos() error = %v", err)
	}
	return datos
}

// nombresDe extrae los nombres completos de una lista de profesores.
func nombresDe(profesores []domain.Profesor) string {
	nombres := make([]string, 0, len(profesores))
	for _, p := range profesores {
		nombres = append(nombres, p.NombreCompleto())
	}
	return strings.Join(nombres, "|")
}

func TestProfesoresCRUD(t *testing.T) {
	st := tiendaDePrueba(t)
	ctx := context.Background()
	datos := cargarDatosDePrueba(t, st)
	// En datosDePrueba: Ana tiene un grupo; Felipe no.
	var ana, felipe domain.Profesor
	for _, p := range datos.Profesores {
		if p.Apellidos == "Torres" {
			ana = p
		} else {
			felipe = p
		}
	}

	t.Run("listar ordena por apellidos y busca en todos los campos salvo los teléfonos", func(t *testing.T) {
		todos, err := st.ListarProfesores(ctx, FiltroProfesor{})
		if err != nil || nombresDe(todos) != "Felipe Ríos|Ana Torres" {
			t.Fatalf("ListarProfesores() = (%v, %v)", nombresDe(todos), err)
		}
		// Cada campo buscable encuentra a Ana; el teléfono no.
		for _, texto := range []string{"ana", "TORRES", "tore850212", "ANA@"} {
			got, err := st.ListarProfesores(ctx, FiltroProfesor{Texto: texto})
			if err != nil || nombresDe(got) != "Ana Torres" {
				t.Errorf("buscar %q = (%v, %v), se esperaba solo Ana", texto, nombresDe(got), err)
			}
		}
		if got, err := st.ListarProfesores(ctx, FiltroProfesor{Texto: "0000 0001"}); err != nil || len(got) != 0 {
			t.Errorf("buscar un teléfono devolvió %v (err %v): los teléfonos no se buscan", nombresDe(got), err)
		}
	})

	t.Run("obtener", func(t *testing.T) {
		obtenido, err := st.ObtenerProfesor(ctx, ana.ID)
		if err != nil || obtenido.RFC != "TORE850212X01" || len(obtenido.Telefonos) != 2 {
			t.Errorf("ObtenerProfesor() = (%+v, %v)", obtenido, err)
		}
		if _, err := st.ObtenerProfesor(ctx, "no-existe"); !errors.Is(err, ErrNoEncontrado) {
			t.Errorf("ObtenerProfesor(no-existe) error = %v, se esperaba ErrNoEncontrado", err)
		}
	})

	t.Run("el RFC y el correo no se repiten", func(t *testing.T) {
		base := domain.Profesor{Nombres: "Nueva", Apellidos: "Persona", RFC: "PELN000101ABC", Email: "nueva@example.com"}
		conRFC := base
		conRFC.RFC = ana.RFC
		conCorreo := base
		conCorreo.Email = strings.ToUpper(felipe.Email)
		for nombre, p := range map[string]domain.Profesor{"el RFC": conRFC, "el correo": conCorreo} {
			err := st.CrearProfesor(ctx, &p)
			var duplicado *ErrorDuplicado
			if !errors.As(err, &duplicado) {
				t.Errorf("CrearProfesor con %s repetido error = %v, se esperaba ErrorDuplicado", nombre, err)
			}
		}
	})

	nueva := domain.Profesor{Nombres: "  Nueva  ", Apellidos: "Persona", RFC: "peln000101abc", Email: "Nueva@Example.com"}
	nueva.Normalizar()
	if err := st.CrearProfesor(ctx, &nueva); err != nil {
		t.Fatalf("CrearProfesor() error = %v", err)
	}

	t.Run("crear normaliza el RFC y el correo", func(t *testing.T) {
		obtenida, err := st.ObtenerProfesor(ctx, nueva.ID)
		if err != nil || obtenida.RFC != "PELN000101ABC" || obtenida.Email != "nueva@example.com" {
			t.Errorf("la profesora nueva quedó como %+v (err %v)", obtenida, err)
		}
	})

	t.Run("actualizar cambia los teléfonos", func(t *testing.T) {
		nueva.Nombres = "Nueva Elena"
		nueva.Telefonos = []string{"55 0000 0009"}
		if err := st.ActualizarProfesor(ctx, &nueva); err != nil {
			t.Fatalf("ActualizarProfesor() error = %v", err)
		}
		obtenida, _ := st.ObtenerProfesor(ctx, nueva.ID)
		if obtenida.Nombres != "Nueva Elena" || len(obtenida.Telefonos) != 1 || obtenida.Telefonos[0] != "55 0000 0009" {
			t.Errorf("tras actualizar quedó %+v", obtenida)
		}
		// Sin teléfonos también se guarda y se lee vacío.
		nueva.Telefonos = []string{}
		if err := st.ActualizarProfesor(ctx, &nueva); err != nil {
			t.Fatalf("ActualizarProfesor(sin teléfonos) error = %v", err)
		}
		obtenida, _ = st.ObtenerProfesor(ctx, nueva.ID)
		if len(obtenida.Telefonos) != 0 {
			t.Errorf("sin teléfonos se leyó %v", obtenida.Telefonos)
		}
		ausente := domain.Profesor{Modelo: domain.Modelo{ID: "no-existe"}, Nombres: "X", Apellidos: "Y", RFC: "XAXX010101000", Email: "x@example.com"}
		if err := st.ActualizarProfesor(ctx, &ausente); !errors.Is(err, ErrNoEncontrado) {
			t.Errorf("ActualizarProfesor(no-existe) error = %v, se esperaba ErrNoEncontrado", err)
		}
	})

	t.Run("no se elimina un profesor con grupos", func(t *testing.T) {
		err := st.EliminarProfesor(ctx, ana.ID)
		var enUso *ErrorEnUso
		if !errors.As(err, &enUso) {
			t.Fatalf("EliminarProfesor(con grupos) error = %v, se esperaba ErrorEnUso", err)
		}
		if enUso.Uso["grupos"] != 1 {
			t.Errorf("uso reportado = %v, se esperaba 1 grupo", enUso.Uso)
		}
		uso, err := st.DependenciasProfesor(ctx, felipe.ID)
		if err != nil || len(uso) != 0 {
			t.Errorf("DependenciasProfesor(sin grupos) = (%v, %v), se esperaba vacío", uso, err)
		}
	})

	t.Run("sus grupos traen el ciclo", func(t *testing.T) {
		grupos, err := st.GruposDeProfesores(ctx, []string{ana.ID, felipe.ID, "no-existe"})
		if err != nil || len(grupos) != 1 || grupos[0].Grupo.Nombre != "Inglés – G1" || grupos[0].Ciclo.Nombre != "Enero" {
			t.Errorf("GruposDeProfesores() = (%+v, %v)", grupos, err)
		}
		if vacio, err := st.GruposDeProfesores(ctx, nil); err != nil || len(vacio) != 0 {
			t.Errorf("GruposDeProfesores(sin ids) = (%+v, %v)", vacio, err)
		}
	})

	t.Run("se elimina un profesor sin grupos", func(t *testing.T) {
		if err := st.EliminarProfesor(ctx, nueva.ID); err != nil {
			t.Fatalf("EliminarProfesor() error = %v", err)
		}
		if _, err := st.ObtenerProfesor(ctx, nueva.ID); !errors.Is(err, ErrNoEncontrado) {
			t.Errorf("la profesora sigue existiendo: %v", err)
		}
		if err := st.EliminarProfesor(ctx, nueva.ID); !errors.Is(err, ErrNoEncontrado) {
			t.Errorf("EliminarProfesor(dos veces) error = %v, se esperaba ErrNoEncontrado", err)
		}
	})
}

func TestMateriasCRUD(t *testing.T) {
	st := tiendaDePrueba(t)
	ctx := context.Background()
	datos := cargarDatosDePrueba(t, st)
	ingles := datos.Materias[0] // tiene grupos

	t.Run("listar busca por nombre, código y descripción", func(t *testing.T) {
		nueva := domain.Materia{Nombre: "Francés A1", Codigo: &[]string{"FR-101"}[0], Descripcion: "Nivel inicial"}
		if err := st.CrearMateria(ctx, &nueva); err != nil {
			t.Fatalf("CrearMateria() error = %v", err)
		}
		for _, texto := range []string{"francés", "fr-101", "inicial"} {
			got, err := st.ListarMaterias(ctx, FiltroMateria{Texto: texto})
			if err != nil || len(got) != 1 || got[0].Nombre != "Francés A1" {
				t.Errorf("buscar %q devolvió %+v (err %v), se esperaba solo Francés A1", texto, got, err)
			}
		}
		todas, err := st.ListarMaterias(ctx, FiltroMateria{})
		if err != nil || len(todas) != 2 || todas[0].Nombre != "Francés A1" || todas[1].Nombre != "Inglés" {
			t.Errorf("ListarMaterias() = (%+v, %v)", todas, err)
		}
	})

	t.Run("el nombre y el código no se repiten", func(t *testing.T) {
		codigo := "fr-101"
		casos := map[string]domain.Materia{
			"el nombre": {Nombre: "inglés"},
			"el código": {Nombre: "Otra", Codigo: &codigo},
		}
		for nombre, m := range casos {
			err := st.CrearMateria(ctx, &m)
			var duplicado *ErrorDuplicado
			if !errors.As(err, &duplicado) {
				t.Errorf("CrearMateria con %s repetido error = %v, se esperaba ErrorDuplicado", nombre, err)
			}
		}
	})

	libre := domain.Materia{Nombre: "Taller de escritura", Descripcion: "Opcional", Color: "#10b981"}
	if err := st.CrearMateria(ctx, &libre); err != nil {
		t.Fatalf("CrearMateria() error = %v", err)
	}
	t.Run("actualizar", func(t *testing.T) {
		libre.Nombre = "Taller de redacción"
		libre.Codigo = &[]string{"TR-201"}[0]
		if err := st.ActualizarMateria(ctx, &libre); err != nil {
			t.Fatalf("ActualizarMateria() error = %v", err)
		}
		obtenida, _ := st.ObtenerMateria(ctx, libre.ID)
		if obtenida.Nombre != "Taller de redacción" || obtenida.Codigo == nil || *obtenida.Codigo != "TR-201" || obtenida.Color != "#10b981" {
			t.Errorf("tras actualizar quedó %+v", obtenida)
		}
		// Quitar el código también se guarda.
		libre.Codigo = nil
		if err := st.ActualizarMateria(ctx, &libre); err != nil {
			t.Fatalf("ActualizarMateria(sin código) error = %v", err)
		}
		obtenida, _ = st.ObtenerMateria(ctx, libre.ID)
		if obtenida.Codigo != nil {
			t.Errorf("el código debería haberse quitado, quedó %q", *obtenida.Codigo)
		}
	})

	t.Run("no se elimina una materia con grupos", func(t *testing.T) {
		err := st.EliminarMateria(ctx, ingles.ID)
		var enUso *ErrorEnUso
		if !errors.As(err, &enUso) || enUso.Uso["grupos"] != 2 {
			t.Errorf("EliminarMateria(con grupos) error = %v, se esperaba ErrorEnUso de 2 grupos", err)
		}
	})

	t.Run("se elimina una materia sin grupos", func(t *testing.T) {
		if err := st.EliminarMateria(ctx, libre.ID); err != nil {
			t.Fatalf("EliminarMateria() error = %v", err)
		}
		if _, err := st.ObtenerMateria(ctx, libre.ID); !errors.Is(err, ErrNoEncontrado) {
			t.Errorf("la materia sigue existiendo: %v", err)
		}
	})

	t.Run("sus grupos en un ciclo", func(t *testing.T) {
		enero := datos.Ciclos[0]
		febrero := datos.Ciclos[1]
		got, err := st.GruposDeMateriaEnCiclo(ctx, ingles.ID, enero.ID)
		if err != nil || len(got) != 2 {
			t.Errorf("GruposDeMateriaEnCiclo(enero) = (%d grupos, %v), se esperaban 2", len(got), err)
		}
		if got, err := st.GruposDeMateriaEnCiclo(ctx, ingles.ID, febrero.ID); err != nil || len(got) != 0 {
			t.Errorf("GruposDeMateriaEnCiclo(febrero) = (%d grupos, %v), se esperaba ninguno", len(got), err)
		}
	})
}

func TestCiclosCRUD(t *testing.T) {
	st := tiendaDePrueba(t)
	ctx := context.Background()
	datos := cargarDatosDePrueba(t, st)
	enero := datos.Ciclos[0] // tiene grupos

	t.Run("el nombre no se repite", func(t *testing.T) {
		err := st.CrearCiclo(ctx, &domain.Ciclo{Nombre: "enero", Duracion: domain.CicloMensual, FechaInicio: "2028-01-03", FechaFin: "2028-01-30"})
		var duplicado *ErrorDuplicado
		if !errors.As(err, &duplicado) {
			t.Errorf("CrearCiclo(nombre repetido) error = %v, se esperaba ErrorDuplicado", err)
		}
	})

	libre := domain.Ciclo{Nombre: "Marzo", Duracion: domain.CicloMensual, FechaInicio: "2027-03-01", FechaFin: "2027-03-26"}
	if err := st.CrearCiclo(ctx, &libre); err != nil {
		t.Fatalf("CrearCiclo() error = %v", err)
	}
	t.Run("actualizar", func(t *testing.T) {
		libre.Duracion = domain.CicloTrimestral
		libre.FechaFin = "2027-05-28"
		if err := st.ActualizarCiclo(ctx, &libre); err != nil {
			t.Fatalf("ActualizarCiclo() error = %v", err)
		}
		obtenido, _ := st.ObtenerCiclo(ctx, libre.ID)
		if obtenido.Duracion != domain.CicloTrimestral || obtenido.FechaFin != "2027-05-28" {
			t.Errorf("tras actualizar quedó %+v", obtenido)
		}
		// Tomar el nombre de otro ciclo tampoco vale.
		libre.Nombre = "Febrero"
		err := st.ActualizarCiclo(ctx, &libre)
		var duplicado *ErrorDuplicado
		if !errors.As(err, &duplicado) {
			t.Errorf("ActualizarCiclo(nombre tomado) error = %v, se esperaba ErrorDuplicado", err)
		}
	})

	t.Run("no se elimina un ciclo con grupos", func(t *testing.T) {
		err := st.EliminarCiclo(ctx, enero.ID)
		var enUso *ErrorEnUso
		if !errors.As(err, &enUso) || enUso.Uso["grupos"] != 2 {
			t.Errorf("EliminarCiclo(con grupos) error = %v, se esperaba ErrorEnUso de 2 grupos", err)
		}
	})

	t.Run("se elimina un ciclo sin grupos", func(t *testing.T) {
		uso, err := st.DependenciasCiclo(ctx, libre.ID)
		if err != nil || len(uso) != 0 {
			t.Fatalf("DependenciasCiclo(libre) = (%v, %v), se esperaba vacío", uso, err)
		}
		if err := st.EliminarCiclo(ctx, libre.ID); err != nil {
			t.Fatalf("EliminarCiclo() error = %v", err)
		}
		if _, err := st.ObtenerCiclo(ctx, libre.ID); !errors.Is(err, ErrNoEncontrado) {
			t.Errorf("el ciclo sigue existiendo: %v", err)
		}
	})
}
