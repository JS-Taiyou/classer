package scheduling

import (
	"testing"

	"github.com/JS-Taiyou/classer/internal/domain"
)

func TestSeSolapan(t *testing.T) {
	casos := []struct {
		nombre string
		a, b   domain.BloqueHorario
		quiero bool
	}{
		{"mismo día y misma hora", bloque(3, 420, 60, 0, 0), bloque(3, 420, 60, 0, 0), true},
		{"solape parcial", bloque(3, 420, 60, 0, 0), bloque(3, 450, 60, 0, 0), true},
		{"uno contiene al otro", bloque(3, 420, 300, 0, 0), bloque(3, 480, 60, 0, 0), true},
		{"seguido sin hueco", bloque(3, 420, 60, 0, 0), bloque(3, 480, 60, 0, 0), false},
		{"días distintos", bloque(3, 420, 60, 0, 0), bloque(4, 420, 60, 0, 0), false},
		{"el descanso cuenta como ocupado", bloque(3, 420, 120, 30, 60), bloque(3, 490, 60, 0, 0), true},
		{"otra clase termina justo cuando empieza", bloque(3, 360, 60, 0, 0), bloque(3, 420, 60, 0, 0), false},
	}
	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			if got := SeSolapan(caso.a, caso.b); got != caso.quiero {
				t.Errorf("SeSolapan() = %v, se esperaba %v", got, caso.quiero)
			}
		})
	}
}

func TestConflictos(t *testing.T) {
	candidatos := []domain.BloqueHorario{
		bloque(1, 420, 60, 0, 0), // lunes 07:00, libre
		bloque(3, 450, 60, 0, 0), // miércoles 07:30, choca con Matemáticas I
	}
	existentes := []BloqueExistente{
		{Bloque: bloque(3, 420, 60, 0, 0), GrupoID: "g2", GrupoNombre: "Matemáticas I – G1", MateriaNombre: "Matemáticas I", SedeNombre: "Sede Norte"},
		{Bloque: bloque(3, 600, 60, 0, 0), GrupoID: "g3", GrupoNombre: "Historia – G1", MateriaNombre: "Historia", SedeNombre: "Sede Sur"},
	}

	conflictos := Conflictos(candidatos, existentes)
	if len(conflictos) != 1 {
		t.Fatalf("Conflictos() devolvió %d conflictos, se esperaba 1: %+v", len(conflictos), conflictos)
	}
	c := conflictos[0]
	if c.IndiceBloque != 1 {
		t.Errorf("IndiceBloque = %d, se esperaba 1", c.IndiceBloque)
	}
	if c.Inicio != 450 || c.Fin != 480 {
		t.Errorf("solape = [%d, %d), se esperaba [450, 480)", c.Inicio, c.Fin)
	}
	if c.Con.GrupoNombre != "Matemáticas I – G1" || c.Con.SedeNombre != "Sede Norte" {
		t.Errorf("el conflicto no explica contra quién es: %+v", c.Con)
	}
}

func TestConflictosContraElMismoDiaEnVariosGrupos(t *testing.T) {
	candidatos := []domain.BloqueHorario{bloque(2, 420, 120, 0, 0)}
	existentes := []BloqueExistente{
		{Bloque: bloque(2, 480, 60, 0, 0), GrupoNombre: "A"},
		{Bloque: bloque(2, 530, 60, 0, 0), GrupoNombre: "B"},
	}
	if got := Conflictos(candidatos, existentes); len(got) != 2 {
		t.Errorf("Conflictos() devolvió %d conflictos, se esperaban 2", len(got))
	}
}

func TestConflictosInternos(t *testing.T) {
	candidatos := []domain.BloqueHorario{
		bloque(1, 420, 60, 0, 0),
		bloque(1, 480, 60, 0, 0), // sigue a la primera sin pisarla
		bloque(1, 510, 60, 0, 0), // pisa a la segunda
	}
	got := ConflictosInternos(candidatos)
	if len(got) != 1 {
		t.Fatalf("ConflictosInternos() devolvió %d, se esperaba 1: %+v", len(got), got)
	}
	if got[0].IndiceBloque != 2 || got[0].Inicio != 510 || got[0].Fin != 540 {
		t.Errorf("conflicto interno = %+v", got[0])
	}
}
