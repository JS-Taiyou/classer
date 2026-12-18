package scheduling

import (
	"testing"

	"github.com/JS-Taiyou/classer/internal/domain"
)

// clase arma un bloque ya guardado, con su identificador: es lo que distingue
// a una clase de otra al comparar colisiones de antes y de después.
func clase(id string, dia, inicio, duracion int) domain.BloqueHorario {
	b := bloque(dia, inicio, duracion, 0, 0)
	b.ID = id
	return b
}

// conDescanso le pone descanso a una clase.
func conDescanso(b domain.BloqueHorario, descanso, descansoEn int) domain.BloqueHorario {
	b.DescansoMin = descanso
	b.DescansoEnMin = descansoEn
	return b
}

// de crea un grupo del profesor indicado, con sus clases. El profesor va
// completo porque las colisiones se ordenan por sus apellidos.
func de(id, nombre string, ciclo domain.Ciclo, profesor domain.Profesor, bloques ...domain.BloqueHorario) domain.GrupoDetalle {
	detalle := detalleDe(id, "centro", nombre, ciclo, &profesor.ID, bloques...)
	detalle.Profesor = &profesor
	return detalle
}

// profesorDe da de alta un profesor de prueba.
func profesorDe(id, nombres, apellidos string) domain.Profesor {
	p := domain.Profesor{Nombres: nombres, Apellidos: apellidos}
	p.ID = id
	return p
}

var (
	ana   = profesorDe("ana", "Ana Elena", "Torres Rangel")
	bruno = profesorDe("bruno", "Bruno", "Medina Solís")
)

// nombresDe lista los nombres de grupo de las clases de una colisión.
func nombresDe(colision Colision) string {
	nombres := ""
	for _, clase := range colision.Clases {
		if nombres != "" {
			nombres += ", "
		}
		nombres += clase.GrupoNombre
	}
	return nombres
}

func TestColisionesExistentes(t *testing.T) {
	diciembre := cicloDe("2026-12-10", "2027-01-08")
	intensivo := cicloDe("2026-12-01", "2026-12-19")
	septiembre := cicloDe("2026-09-01", "2026-09-30")

	casos := []struct {
		nombre  string
		grupos  []domain.GrupoDetalle
		quiero  []string // clases de cada colisión, en orden
		ninguna bool
	}{
		{
			nombre: "dos clases del mismo profesor que se pisan",
			grupos: []domain.GrupoDetalle{
				de("g1", "Inglés Intermedio – G1", diciembre, ana, clase("b1", 1, 10*60, 120)),
				de("g2", "Inglés Básico – G1", intensivo, ana, clase("b2", 1, 11*60, 120)),
			},
			quiero: []string{"Inglés Intermedio – G1, Inglés Básico – G1"},
		},
		{
			nombre: "clases pegadas no chocan",
			grupos: []domain.GrupoDetalle{
				de("g1", "A", diciembre, ana, clase("b1", 1, 10*60, 120)),
				de("g2", "B", diciembre, ana, clase("b2", 1, 12*60, 60)),
			},
			ninguna: true,
		},
		{
			nombre: "el descanso cuenta como tiempo ocupado",
			grupos: []domain.GrupoDetalle{
				// 90 min de clase y 30 de descanso: ocupa hasta las 12:00.
				de("g1", "A", diciembre, ana, conDescanso(clase("b1", 1, 10*60, 90), 30, 45)),
				// Empieza a las 11:45, dentro del descanso de la otra.
				de("g2", "B", diciembre, ana, clase("b2", 1, 11*60+45, 60)),
			},
			quiero: []string{"A, B"},
		},
		{
			nombre: "otro día no choca",
			grupos: []domain.GrupoDetalle{
				de("g1", "A", diciembre, ana, clase("b1", 1, 10*60, 120)),
				de("g2", "B", diciembre, ana, clase("b2", 2, 10*60, 120)),
			},
			ninguna: true,
		},
		{
			nombre: "dos profesores distintos no chocan",
			grupos: []domain.GrupoDetalle{
				de("g1", "A", diciembre, ana, clase("b1", 1, 10*60, 120)),
				de("g2", "B", diciembre, bruno, clase("b2", 1, 10*60, 120)),
			},
			ninguna: true,
		},
		{
			nombre: "ciclos que no se solapan no chocan",
			grupos: []domain.GrupoDetalle{
				de("g1", "A", diciembre, ana, clase("b1", 1, 10*60, 120)),
				de("g2", "B", septiembre, ana, clase("b2", 1, 10*60, 120)),
			},
			ninguna: true,
		},
		{
			nombre: "un grupo sin profesor no choca con nadie",
			grupos: []domain.GrupoDetalle{
				detalleDe("g1", "centro", "A", diciembre, nil, clase("b1", 1, 10*60, 120)),
				de("g2", "B", diciembre, ana, clase("b2", 1, 10*60, 120)),
			},
			ninguna: true,
		},
		{
			nombre: "tres clases en cadena cuentan como una",
			grupos: []domain.GrupoDetalle{
				de("g1", "A", diciembre, ana, clase("b1", 1, 10*60, 120)),
				de("g2", "B", diciembre, ana, clase("b2", 1, 11*60, 120)),
				de("g3", "C", diciembre, ana, clase("b3", 1, 12*60+30, 60)),
			},
			quiero: []string{"A, B, C"},
		},
		{
			nombre: "dos choques del mismo profesor van por día y hora",
			grupos: []domain.GrupoDetalle{
				de("g1", "Tarde", diciembre, ana, clase("b1", 3, 18*60, 120)),
				de("g2", "Tarde dos", intensivo, ana, clase("b2", 3, 19*60, 60)),
				de("g3", "Mañana", diciembre, ana, clase("b3", 1, 8*60, 120)),
				de("g4", "Mañana dos", intensivo, ana, clase("b4", 1, 8*60, 60)),
			},
			// Lunes antes que miércoles, aunque se hayan dado al revés.
			quiero: []string{"Mañana, Mañana dos", "Tarde, Tarde dos"},
		},
		{
			nombre: "van por el orden del apellido del profesor",
			grupos: []domain.GrupoDetalle{
				de("g3", "Clase de Ana", diciembre, ana, clase("b3", 2, 8*60, 60)),
				de("g4", "Otra de Ana", intensivo, ana, clase("b4", 2, 8*60, 60)),
				de("g1", "Su clase", diciembre, bruno, clase("b1", 1, 8*60, 60)),
				de("g2", "Su otra clase", intensivo, bruno, clase("b2", 1, 8*60, 60)),
			},
			// Medina va antes que Torres, aunque Ana se haya dado primero.
			quiero: []string{"Su clase, Su otra clase", "Clase de Ana, Otra de Ana"},
		},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			colisiones := ColisionesExistentes(caso.grupos, nil)
			if caso.ninguna {
				if colisiones != nil {
					t.Fatalf("no debió haber colisiones, salieron %+v", colisiones)
				}
				return
			}
			if len(colisiones) != len(caso.quiero) {
				t.Fatalf("salieron %d colisiones, se esperaban %d: %+v", len(colisiones), len(caso.quiero), colisiones)
			}
			for i, colision := range colisiones {
				if got := nombresDe(colision); got != caso.quiero[i] {
					t.Errorf("colisión %d = %q, se esperaba %q", i, got, caso.quiero[i])
				}
			}
		})
	}
}

func TestColisionTraeLosDatosParaExplicarla(t *testing.T) {
	ciclo := domain.Ciclo{Nombre: "Diciembre 2026", FechaInicio: "2026-12-10", FechaFin: "2027-01-08"}
	ciclo.ID = "ciclo1"
	grupoA := de("g1", "Inglés Intermedio – G1", ciclo, ana, clase("b1", 1, 10*60, 120))
	grupoA.Materia.Color = "#2563eb"
	grupoB := de("g2", "Inglés Básico – G1", ciclo, ana, clase("b2", 1, 11*60, 120))

	colisiones := ColisionesExistentes([]domain.GrupoDetalle{grupoA, grupoB}, nil)
	if len(colisiones) != 1 {
		t.Fatalf("se esperaba una colisión, salieron %+v", colisiones)
	}
	c := colisiones[0]
	if c.ProfesorID != "ana" || c.ProfesorNombres != "Ana Elena" || c.ProfesorApellidos != "Torres Rangel" {
		t.Errorf("la colisión no trae al profesor: %+v", c)
	}
	if c.DiaSemana != 1 || c.Inicio != 10*60 || c.Fin != 13*60 {
		t.Errorf("la colisión no abarca sus clases: día %d, %d–%d", c.DiaSemana, c.Inicio, c.Fin)
	}
	if len(c.Clases) != 2 {
		t.Fatalf("se esperaban dos clases, salieron %+v", c.Clases)
	}
	primera := c.Clases[0]
	if primera.BloqueID != "b1" || primera.GrupoID != "g1" || primera.GrupoNombre != "Inglés Intermedio – G1" {
		t.Errorf("la primera clase no trae su grupo: %+v", primera)
	}
	if primera.SedeNombre != "Sede centro" || primera.CicloID != "ciclo1" || primera.CicloNombre != "Diciembre 2026" {
		t.Errorf("la primera clase no trae su sede ni su ciclo: %+v", primera)
	}
	if primera.MateriaNombre != "Materia de Inglés Intermedio – G1" || primera.MateriaColor != "#2563eb" {
		t.Errorf("la primera clase no trae su materia: %+v", primera)
	}
	if c.Clases[1].BloqueID != "b2" || c.Clases[1].Inicio != 11*60 || c.Clases[1].Fin != 13*60 {
		t.Errorf("la segunda clase no trae su tramo: %+v", c.Clases[1])
	}
}

func TestColisionesExistentesSoloDeUnosGrupos(t *testing.T) {
	ciclo := cicloDe("2026-12-01", "2026-12-31")
	grupos := []domain.GrupoDetalle{
		de("g1", "A", ciclo, ana, clase("b1", 1, 8*60, 60)),
		de("g2", "B", ciclo, ana, clase("b2", 1, 8*60, 60)),
		de("g3", "C", ciclo, ana, clase("b3", 2, 8*60, 60)),
		de("g4", "D", ciclo, ana, clase("b4", 2, 8*60, 60)),
	}
	// Solo las colisiones donde entra el grupo C.
	delGrupoC := func(g domain.GrupoDetalle) bool { return g.Grupo.ID == "g3" }
	colisiones := ColisionesExistentes(grupos, delGrupoC)
	if len(colisiones) != 1 || nombresDe(colisiones[0]) != "C, D" {
		t.Errorf("solo debe salir el choque del grupo C, salió %+v", colisiones)
	}
	// Y con todos, los dos.
	if todas := ColisionesExistentes(grupos, nil); len(todas) != 2 {
		t.Errorf("sin filtro deben salir los dos choques, salieron %+v", todas)
	}
}

func TestColisionesNuevas(t *testing.T) {
	a := Colision{Clases: []ClaseEnColision{{BloqueID: "b1"}, {BloqueID: "b2"}}}
	// La misma colisión, con las clases en otro orden.
	igual := Colision{Clases: []ClaseEnColision{{BloqueID: "b2"}, {BloqueID: "b1"}}}
	otra := Colision{Clases: []ClaseEnColision{{BloqueID: "b3"}, {BloqueID: "b4"}}}
	// A la colisión de antes se le suma una clase.
	crecio := Colision{Clases: []ClaseEnColision{{BloqueID: "b1"}, {BloqueID: "b2"}, {BloqueID: "b5"}}}

	casos := []struct {
		nombre  string
		antes   []Colision
		despues []Colision
		quiero  []Colision
	}{
		{"el mismo choque no es nuevo", []Colision{a}, []Colision{igual}, nil},
		{"un choque que aparece es nuevo", nil, []Colision{a}, []Colision{a}},
		{"junto a otro ya conocido", []Colision{a}, []Colision{igual, otra}, []Colision{otra}},
		{"una clase que se suma al choque", []Colision{a}, []Colision{crecio}, []Colision{crecio}},
		{"si el choque desaparece no hay nada nuevo", []Colision{a}, nil, nil},
	}
	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			got := ColisionesNuevas(caso.antes, caso.despues)
			if len(got) != len(caso.quiero) {
				t.Fatalf("ColisionesNuevas() devolvió %d, se esperaban %d: %+v", len(got), len(caso.quiero), got)
			}
			for i := range got {
				if got[i].clave() != caso.quiero[i].clave() {
					t.Errorf("colisión %d = %q, se esperaba %q", i, got[i].clave(), caso.quiero[i].clave())
				}
			}
		})
	}
}

func TestCuentaClases(t *testing.T) {
	colisiones := []Colision{
		{Clases: []ClaseEnColision{{BloqueID: "b1"}, {BloqueID: "b2"}}},
		{Clases: []ClaseEnColision{{BloqueID: "b2"}, {BloqueID: "b3"}}},
	}
	// La clase b2 está en dos choques: cuenta una vez.
	if got := CuentaClases(colisiones); got != 3 {
		t.Errorf("CuentaClases() = %d, se esperaban 3 clases distintas", got)
	}
	if got := CuentaClases(nil); got != 0 {
		t.Errorf("sin colisiones no hay clases que contar, salieron %d", got)
	}
}
