package scheduling

import (
	"fmt"
	"slices"
	"testing"

	"github.com/JS-Taiyou/classer/internal/domain"
)

func TestSemanaDe(t *testing.T) {
	ciclo := cicloDe("2026-12-10", "2027-01-08")
	ciclo.Nombre = "Diciembre 2026"
	tarde := de("g1", "Inglés Intermedio – G1", ciclo, ana, clase("b1", 3, 18*60, 90), clase("b2", 1, 10*60, 120))
	tarde.Materia.ID = "m-ingles"
	tarde.Materia.Color = "#2563eb"
	// Sin profesor, con aula asignada.
	idAula := "aula1"
	sinProfesor := detalleDe("g2", "centro", "Francés A1 – G1", ciclo, nil, clase("b3", 1, 10*60, 60))
	sinProfesor.Bloques[0].Modalidad = domain.ModalidadAula
	sinProfesor.Bloques[0].AulaID = &idAula
	sinProfesor.Bloques[0].Aula = &domain.Aula{Nombre: "Aula 1"}
	sinProfesor.Materia.ID = "m-frances"
	sinProfesor.Materia.Nombre = "Francés A1"

	semana := SemanaDe([]domain.GrupoDetalle{sinProfesor, tarde}, nil, nil)

	// Por día, hora y grupo: a las diez del lunes sale antes Francés A1.
	if len(semana.Clases) != 3 {
		t.Fatalf("salieron %d clases, se esperaban 3: %+v", len(semana.Clases), semana.Clases)
	}
	orden := ""
	for _, clase := range semana.Clases {
		orden += clase.Bloque.ID + " "
	}
	if orden != "b3 b2 b1 " {
		t.Errorf("las clases no van por día, hora y grupo: %s", orden)
	}

	sinAsignar := semana.Clases[0]
	if sinAsignar.ProfesorID != nil || sinAsignar.ProfesorNombre != "" || sinAsignar.AulaNombre != "Aula 1" {
		t.Errorf("la clase sin profesor no viene bien: %+v", sinAsignar)
	}
	lunes := semana.Clases[1]
	if lunes.GrupoID != "g1" || lunes.ProfesorID == nil || *lunes.ProfesorID != "ana" || lunes.ProfesorNombre != "Ana Elena Torres Rangel" {
		t.Errorf("la clase no trae a su profesor: %+v", lunes)
	}
	if lunes.CicloNombre != "Diciembre 2026" || lunes.SedeNombre != "Sede centro" {
		t.Errorf("la clase no trae su ciclo y su sede: %+v", lunes)
	}
	if lunes.EnColision || lunes.SoloPorColision {
		t.Errorf("sin colisiones nada se marca: %+v", lunes)
	}
	if lunes.AulaNombre != "" {
		t.Errorf("una clase a distancia no tiene aula: %+v", lunes)
	}

	// Horas por materia y por profesor, solo de clase.
	if len(semana.PorMateria) != 2 {
		t.Fatalf("salieron %d materias, se esperaban 2", len(semana.PorMateria))
	}
	if semana.PorMateria[0].Materia.Nombre != "Francés A1" || semana.PorMateria[0].Minutos != 60 {
		t.Errorf("la primera materia debe ser Francés A1 con 60 min: %+v", semana.PorMateria[0])
	}
	if semana.PorMateria[1].Materia.Nombre != "Materia de Inglés Intermedio – G1" || semana.PorMateria[1].Minutos != 210 {
		t.Errorf("la segunda materia debe sumar 210 min: %+v", semana.PorMateria[1])
	}
	if len(semana.PorProfesor) != 1 || semana.PorProfesor[0].ProfesorID != "ana" || semana.PorProfesor[0].Minutos != 210 {
		t.Errorf("las horas por profesor solo cuentan a los que tienen grupo: %+v", semana.PorProfesor)
	}
	if semana.PorProfesor[0].Color == "" {
		t.Errorf("cada profesor trae el color con que se dibuja: %+v", semana.PorProfesor[0])
	}
	if len(semana.Sedes) != 1 || semana.Sedes[0].Nombre != "Sede centro" || semana.Sedes[0].Color == "" || semana.Sedes[0].Minutos != 270 {
		t.Errorf("la sede de la semana viene con su color y sus horas (270 min): %+v", semana.Sedes)
	}
	// Una materia con color se pinta con el suyo; una sin color, con uno fijo.
	if lunes.MateriaColor != "#2563eb" || sinAsignar.MateriaColor == "" || sinAsignar.MateriaColor == "#2563eb" {
		t.Errorf("materiaColor = %q y %q, se esperaba el de la materia y otro para la que no tiene", lunes.MateriaColor, sinAsignar.MateriaColor)
	}
}

func TestSemanaVaciaNoDevuelveListasNulas(t *testing.T) {
	semana := SemanaDe(nil, nil, nil)
	if semana.Clases == nil || semana.PorMateria == nil || semana.PorProfesor == nil || semana.Sedes == nil {
		t.Errorf("una semana sin grupos debe traer listas vacías, no nulas: %+v", semana)
	}
	if len(semana.Clases) != 0 {
		t.Errorf("sin grupos no hay clases, salieron %d", len(semana.Clases))
	}
}

func TestSemanaMuestraJuntasLasClasesQueSePisan(t *testing.T) {
	// El calendario muestra el ciclo actual. Ana tiene además un grupo del ciclo
	// próximo, que se solapa con el actual, y dos clases suyas se pisan el lunes.
	actual := cicloDe("2026-12-10", "2027-01-08")
	proximo := cicloDe("2027-01-05", "2027-02-04")
	proximo.Nombre = "Enero 2027"
	delCalendario := de("g1", "Inglés Intermedio – G1", actual, ana,
		clase("b1", 1, 10*60, 120), clase("b2", 2, 18*60, 90))
	deOtroCiclo := de("g2", "Inglés Básico – G1", proximo, ana,
		clase("b3", 1, 10*60+30, 90), clase("b4", 5, 8*60, 60))
	colisiones := ColisionesExistentes([]domain.GrupoDetalle{delCalendario, deOtroCiclo}, nil)
	if len(colisiones) != 1 {
		t.Fatalf("se esperaba una colisión entre b1 y b3, salieron %+v", colisiones)
	}

	semana := SemanaDe([]domain.GrupoDetalle{delCalendario}, colisiones, []domain.GrupoDetalle{delCalendario, deOtroCiclo})

	// b1 se marca; b3, que es de otro ciclo, se dibuja a su lado; b4 no.
	// b2 no está en la colisión y sigue normal.
	porID := map[string]ClaseDelCalendario{}
	for _, clase := range semana.Clases {
		porID[clase.Bloque.ID] = clase
	}
	if len(semana.Clases) != 3 {
		t.Fatalf("salieron %d clases, se esperaban b1, b2 y b3: %+v", len(semana.Clases), semana.Clases)
	}
	if !porID["b1"].EnColision || porID["b1"].SoloPorColision {
		t.Errorf("b1 debe quedar en colisión sin ser una clase añadida: %+v", porID["b1"])
	}
	b3 := porID["b3"]
	if !b3.EnColision || !b3.SoloPorColision || b3.CicloNombre != "Enero 2027" || b3.GrupoID != "g2" {
		t.Errorf("la clase del otro ciclo debe dibujarse por la colisión: %+v", b3)
	}
	if porID["b2"].EnColision {
		t.Errorf("b2 no está en la colisión: %+v", porID["b2"])
	}

	// La leyenda de horas no cuenta la clase que solo se dibuja por la colisión.
	if len(semana.PorProfesor) != 1 || semana.PorProfesor[0].Minutos != 210 {
		t.Errorf("las horas solo cuentan lo que pasa el filtro: %+v", semana.PorProfesor)
	}
}

func TestSemanaSoloMarcaLasColisionesQueLaTocan(t *testing.T) {
	// Una colisión entre dos grupos que el calendario no muestra no añade nada.
	actual := cicloDe("2026-12-10", "2027-01-08")
	otro := cicloDe("2026-12-11", "2027-01-09")
	fuera1 := de("g1", "Fuera – G1", actual, ana, clase("b1", 1, 10*60, 120))
	fuera2 := de("g2", "Fuera – G2", otro, ana, clase("b2", 1, 10*60, 60))
	mostrado := de("g3", "Dentro – G1", actual, ana, clase("b3", 3, 10*60, 60))
	colisiones := ColisionesExistentes([]domain.GrupoDetalle{fuera1, fuera2, mostrado}, nil)

	semana := SemanaDe([]domain.GrupoDetalle{mostrado}, colisiones, []domain.GrupoDetalle{fuera1, fuera2, mostrado})

	if len(semana.Clases) != 1 || semana.Clases[0].Bloque.ID != "b3" || semana.Clases[0].EnColision {
		t.Errorf("una colisión ajena al calendario no se dibuja: %+v", semana.Clases)
	}
}

func TestRepartirColores(t *testing.T) {
	// El que trae color lo conserva; los demás reciben uno distinto, en el
	// orden de la lista y sin repetir el que ya lleva otro.
	colores := repartirColores([]string{"a", "b", "c"}, map[string]string{"a": paleta[0]})
	if colores["a"] != paleta[0] || colores["b"] != paleta[1] || colores["c"] != paleta[2] {
		t.Errorf("repartirColores() = %v, se esperaba el propio para a y la paleta sin repetir para b y c", colores)
	}
	// Con más ids sin color que colores en la paleta no se cuelga y siguen
	// tocando colores de la paleta.
	ids := make([]string, len(paleta)+3)
	for i := range ids {
		ids[i] = fmt.Sprintf("id-%d", i)
	}
	todos := repartirColores(ids, nil)
	distintos := map[string]bool{}
	for _, id := range ids {
		if !slices.Contains(paleta[:], todos[id]) {
			t.Errorf("repartirColores(%s) = %q, no es de la paleta", id, todos[id])
		}
		distintos[todos[id]] = true
	}
	if len(distintos) != len(paleta) {
		t.Errorf("con %d ids sin color se usaron %d colores, se esperaban los %d de la paleta", len(ids), len(distintos), len(paleta))
	}
	if len(repartirColores(nil, nil)) != 0 {
		t.Error("sin ids no hay colores que repartir")
	}
	for _, color := range paleta {
		// El rojo se reserva para las colisiones.
		if color == "#dc2626" || color == "#ef4444" {
			t.Errorf("la paleta no debe llevar rojo: %s", color)
		}
	}
}
