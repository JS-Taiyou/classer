package scheduling

import (
	"strconv"
	"strings"
	"testing"

	"github.com/JS-Taiyou/classer/internal/domain"
)

// filasDe arma la disponibilidad guardada de un profesor a partir de
// franjas escritas como «sede:día:inicio-fin».
func filasDe(tramos ...string) []domain.Disponibilidad {
	var filas []domain.Disponibilidad
	for _, tramo := range tramos {
		sede, resto, _ := strings.Cut(tramo, ":")
		diaTexto, horas, _ := strings.Cut(resto, ":")
		inicioTexto, finTexto, _ := strings.Cut(horas, "-")
		dia, _ := strconv.Atoi(diaTexto)
		inicio, _ := strconv.Atoi(inicioTexto)
		fin, _ := strconv.Atoi(finTexto)
		filas = append(filas, domain.Disponibilidad{SedeID: sede, DiaSemana: dia, InicioMin: inicio, FinMin: fin})
	}
	return filas
}

func TestNuevaDisponibilidadUneLosTramos(t *testing.T) {
	// En Centro, dos franjas que se tocan y una suelta; en Satélite, una el
	// mismo lunes: puede en las dos sedes a la misma hora.
	d := NuevaDisponibilidad(filasDe(
		"centro:1:420-540", "centro:1:540-600", "centro:1:900-1080",
		"satelite:1:420-540",
	))
	if tramos := d["centro"][1]; len(tramos) != 2 || tramos[0] != (FranjaHoraria{420, 600}) || tramos[1] != (FranjaHoraria{900, 1080}) {
		t.Errorf("lo de Centro el lunes = %v, se esperaba [420–600, 900–1080]", tramos)
	}
	if tramos := d["satelite"][1]; len(tramos) != 1 || tramos[0] != (FranjaHoraria{420, 540}) {
		t.Errorf("lo de Satélite el lunes = %v: se mezcló con lo de Centro", tramos)
	}
	// Lo de una sede no cuenta en la otra: en Satélite solo puede hasta las 9:00.
	if !d.Cubre("centro", 1, 540, 600) || d.Cubre("satelite", 1, 540, 600) {
		t.Error("Cubre() no distingue las sedes")
	}
	if d.Cubre("centro", 2, 420, 540) || d.Cubre("otra", 1, 420, 480) {
		t.Error("Cubre() dio por cubierto un día o una sede sin disponibilidad")
	}
}

// TestFueraDeDisponibilidad es la regla de disponibilidad: cada clase tiene
// que caber entera en lo que el profesor puede en la sede del grupo, el mismo
// día. Las franjas de otra sede no le sirven.
func TestFueraDeDisponibilidad(t *testing.T) {
	// Puede en Centro los lunes y miércoles de 7:00 a 10:00 y de 16:00 a 20:00,
	// y en Satélite solo los martes de 7:00 a 10:00.
	d := NuevaDisponibilidad(filasDe(
		"centro:1:420-600", "centro:1:960-1200", "centro:3:420-600", "centro:3:960-1200",
		"satelite:2:420-600",
	))

	t.Run("sin disponibilidad capturada no restringe", func(t *testing.T) {
		candidatos := []domain.BloqueHorario{bloque(6, 0, 720, 0, 0)}
		if errs := FueraDeDisponibilidad(candidatos, "centro", Disponibilidad{}); len(errs) != 0 {
			t.Errorf("con la disponibilidad vacía devolvió %+v", errs)
		}
	})

	t.Run("las que caben no dan error, ni el descanso fuera de la clase", func(t *testing.T) {
		candidatos := []domain.BloqueHorario{
			bloque(1, 420, 180, 0, 0),   // lunes de 7:00 a 10:00
			bloque(3, 960, 120, 60, 60), // miércoles de 16:00 a 19:00, descanso incluido
			bloque(3, 420, 180, 0, 0),   // miércoles de 7:00 a 10:00
		}
		if errs := FueraDeDisponibilidad(candidatos, "centro", d); len(errs) != 0 {
			t.Errorf("clases que caben dieron %+v", errs)
		}
	})

	t.Run("una clase puede abarcar dos franjas pegadas", func(t *testing.T) {
		// Dos franjas pegadas el jueves: de 7:00 a 9:00 y de 9:00 a 12:00.
		pegadas := NuevaDisponibilidad(filasDe("centro:4:420-540", "centro:4:540-720"))
		if errs := FueraDeDisponibilidad([]domain.BloqueHorario{bloque(4, 480, 120, 0, 0)}, "centro", pegadas); len(errs) != 0 {
			t.Errorf("una clase de 8:00 a 10:00 sobre dos franjas pegadas dio %+v", errs)
		}
	})

	t.Run("una sede en la que no puede dar clase es un error del profesor", func(t *testing.T) {
		candidatos := []domain.BloqueHorario{bloque(2, 420, 60, 0, 0), bloque(2, 480, 60, 0, 0)}
		errs := FueraDeDisponibilidad(candidatos, "valle", d)
		if len(errs) != 1 || errs[0].Campo != "profesorId" {
			t.Fatalf("en una sede sin disponibilidad devolvió %+v, se esperaba un solo error de profesorId", errs)
		}
		// En Satélite sí puede, pero solo los martes: el lunes no.
		errs = FueraDeDisponibilidad([]domain.BloqueHorario{bloque(1, 420, 60, 0, 0)}, "satelite", d)
		if len(errs) != 1 || errs[0].Campo != "bloques.0.diaSemana" || errs[0].Mensaje != "Este profesor no puede dar clase el lunes en esta sede." {
			t.Errorf("un lunes en Satélite devolvió %+v", errs)
		}
	})

	t.Run("el día cuenta, la hora cuenta y el descanso también", func(t *testing.T) {
		candidatos := []domain.BloqueHorario{
			bloque(1, 420, 60, 0, 0),    // lunes 7:00, cabe
			bloque(2, 420, 60, 0, 0),    // martes: ese día no puede en Centro
			bloque(1, 570, 60, 0, 0),    // lunes 9:30 a 10:30: se sale de la franja de la mañana
			bloque(3, 1140, 60, 0, 0),   // miércoles 19:00 a 20:00, en la franja de la tarde
			bloque(1, 1155, 45, 15, 15), // lunes 19:15: la clase acaba a las 20:00, pero con el descanso a las 20:15
			bloque(1, 1155, 45, 15, 15), // lo mismo otra vez: no se pasa por alto por repetirse
		}
		errs := FueraDeDisponibilidad(candidatos, "centro", d)
		quiero := domain.ErroresValidacion{
			{Campo: "bloques.1.diaSemana", Mensaje: "Este profesor no puede dar clase el martes en esta sede."},
			{Campo: "bloques.2.inicioMin", Mensaje: "Este profesor no puede a esta hora: el lunes puede de 7:00 a 10:00 y de 16:00 a 20:00 en esta sede."},
			{Campo: "bloques.4.inicioMin", Mensaje: "Este profesor no puede a esta hora: el lunes puede de 7:00 a 10:00 y de 16:00 a 20:00 en esta sede."},
			{Campo: "bloques.5.inicioMin", Mensaje: "Este profesor no puede a esta hora: el lunes puede de 7:00 a 10:00 y de 16:00 a 20:00 en esta sede."},
		}
		if len(errs) != len(quiero) {
			t.Fatalf("devolvió %+v, se esperaban %d errores", errs, len(quiero))
		}
		for i, err := range errs {
			if err != quiero[i] {
				t.Errorf("errores[%d] = %+v, se esperaba %+v", i, err, quiero[i])
			}
		}
	})

	t.Run("lo que puede en una sede no sirve en otra", func(t *testing.T) {
		// El martes de 7:00 a 8:00 puede en Satélite. En Centro, ese mismo día
		// y hora, no: que tenga el martes libre no basta si no es en esa sede.
		candidatos := []domain.BloqueHorario{bloque(2, 420, 60, 0, 0)}
		if errs := FueraDeDisponibilidad(candidatos, "satelite", d); len(errs) != 0 {
			t.Errorf("un martes en Satélite dio %+v", errs)
		}
		if errs := FueraDeDisponibilidad(candidatos, "centro", d); len(errs) != 1 {
			t.Errorf("un martes en Centro dio %+v, se esperaba un error", errs)
		}
	})

	t.Run("un bloque que ya es inválido no se revisa dos veces", func(t *testing.T) {
		candidatos := []domain.BloqueHorario{bloque(9, 420, 60, 0, 0), bloque(1, 420, 10, 0, 0)}
		if errs := FueraDeDisponibilidad(candidatos, "centro", d); len(errs) != 0 {
			t.Errorf("revisó bloques que ya no pasan su propia validación: %+v", errs)
		}
	})
}

// La revisión completa cuenta la disponibilidad: bloquea guardar y sus errores
// van con los de los bloques. Sin disponibilidad en el contexto, nada cambia.
func TestRevisarHorarioCuentaLaDisponibilidad(t *testing.T) {
	candidatos := []domain.BloqueHorario{bloque(1, 420, 60, 0, 0), bloque(2, 420, 60, 0, 0)}
	contexto := ContextoHorario{SedeID: "centro"}

	libre := RevisarHorario(candidatos, contexto)
	if len(libre.Errores) != 0 || libre.Bloquea() {
		t.Errorf("sin disponibilidad la revisión bloqueó: %+v", libre.Errores)
	}

	contexto.Disponibilidad = NuevaDisponibilidad(filasDe("centro:1:420-600"))
	revisada := RevisarHorario(candidatos, contexto)
	if len(revisada.Errores) != 1 || revisada.Errores[0].Campo != "bloques.1.diaSemana" || !revisada.Bloquea() {
		t.Errorf("con disponibilidad la revisión dio %+v (bloquea: %v)", revisada.Errores, revisada.Bloquea())
	}
}

func TestEnSede(t *testing.T) {
	d := NuevaDisponibilidad(filasDe("centro:3:960-1200", "centro:3:420-600", "centro:1:420-600", "satelite:2:420-600"))
	quiero := []FranjaSemanal{{1, 420, 600}, {3, 420, 600}, {3, 960, 1200}}
	if got := d.EnSede("centro"); len(got) != len(quiero) {
		t.Errorf("EnSede(centro) = %+v, se esperaba %+v", got, quiero)
	} else {
		for i := range quiero {
			if got[i] != quiero[i] {
				t.Errorf("EnSede(centro)[%d] = %+v, se esperaba %+v", i, got[i], quiero[i])
			}
		}
	}
	if got := d.EnSede("valle"); got == nil || len(got) != 0 {
		t.Errorf("EnSede(valle) = %+v, se esperaba una lista vacía", got)
	}
}

func TestDescribirTramos(t *testing.T) {
	casos := map[string]string{
		"420-600":                  "de 7:00 a 10:00",
		"420-600|960-1200":         "de 7:00 a 10:00 y de 16:00 a 20:00",
		"420-600|780-840|960-1200": "de 7:00 a 10:00, de 13:00 a 14:00 y de 16:00 a 20:00",
	}
	for tramos, quiero := range casos {
		franjas := []FranjaHoraria{}
		for tramo := range strings.SplitSeq(tramos, "|") {
			inicioTexto, finTexto, _ := strings.Cut(tramo, "-")
			inicio, _ := strconv.Atoi(inicioTexto)
			fin, _ := strconv.Atoi(finTexto)
			franjas = append(franjas, FranjaHoraria{inicio, fin})
		}
		if got := DescribirTramos(franjas); got != quiero {
			t.Errorf("DescribirTramos(%s) = %q, se esperaba %q", tramos, got, quiero)
		}
	}
}

func TestGruposFueraDeDisponibilidad(t *testing.T) {
	ciclo := cicloDe("2027-01-10", "2027-02-08")
	ana := "ana"
	d := NuevaDisponibilidad(filasDe("centro:1:420-600", "centro:3:420-600", "satelite:2:420-600"))
	grupos := []domain.GrupoDetalle{
		detalleDe("dentro", "centro", "Inglés – G1", ciclo, &ana, bloque(1, 420, 60, 0, 0), bloque(3, 480, 120, 0, 0)),
		detalleDe("una-clase-fuera", "centro", "Conversación – G1", ciclo, &ana, bloque(1, 420, 60, 0, 0), bloque(2, 420, 60, 0, 0)),
		detalleDe("en-otra-sede", "satelite", "Conversación – Sábado", ciclo, &ana, bloque(6, 600, 180, 0, 0)),
		detalleDe("sin-profesor", "valle", "Francés – G1", ciclo, nil, bloque(1, 420, 60, 0, 0)),
	}

	fuera := GruposFueraDeDisponibilidad(grupos, d)
	if len(fuera) != 2 {
		t.Fatalf("quedan fuera %+v, se esperaban dos grupos", fuera)
	}
	if fuera[0].GrupoID != "una-clase-fuera" || fuera[0].SinDisponibilidadEnLaSede || len(fuera[0].Clases) != 1 || fuera[0].Clases[0].DiaSemana != 2 {
		t.Errorf("el grupo con una clase fuera llegó mal: %+v", fuera[0])
	}
	// De ese día no puede nada: la lista de lo disponible viene vacía, para no inventar horas.
	if len(fuera[0].Clases[0].Disponible) != 0 {
		t.Errorf("lo disponible el martes en Centro = %v, se esperaba vacío", fuera[0].Clases[0].Disponible)
	}
	if quiero := "«Conversación – G1» en Sede centro: martes de 7:00 a 8:00."; fuera[0].Descripcion() != quiero {
		t.Errorf("Descripcion() = %q, se esperaba %q", fuera[0].Descripcion(), quiero)
	}
	// En Satélite puede, pero no el sábado: la clase de las 10:00 queda fuera,
	// y como ese día no puede nada, no se inventan horas.
	if fuera[1].GrupoID != "en-otra-sede" || len(fuera[1].Clases) != 1 || len(fuera[1].Clases[0].Disponible) != 0 {
		t.Errorf("el grupo de Satélite llegó mal: %+v", fuera[1])
	}

	t.Run("una sede en la que no puede dar clase", func(t *testing.T) {
		// Solo puede en Centro los lunes de 7:00 a 10:00.
		soloCentro := NuevaDisponibilidad(filasDe("centro:1:420-600"))
		f := GruposFueraDeDisponibilidad(grupos, soloCentro)
		// Cuentan los tres que tienen profesor: «dentro» tiene clase el miércoles,
		// «una-clase-fuera» el martes, y de «en-otra-sede» no puede en toda la sede.
		if len(f) != 3 {
			t.Fatalf("quedan fuera %+v, se esperaban tres grupos", f)
		}
		if f[0].GrupoID != "dentro" || f[0].SinDisponibilidadEnLaSede || len(f[0].Clases) != 1 || f[0].Clases[0].DiaSemana != 3 {
			t.Errorf("el grupo «dentro» llegó mal: %+v", f[0])
		}
		if quiero := "«Inglés – G1» en Sede centro: miércoles de 8:00 a 10:00."; f[0].Descripcion() != quiero {
			t.Errorf("Descripcion() = %q, se esperaba %q", f[0].Descripcion(), quiero)
		}
		if !f[2].SinDisponibilidadEnLaSede || len(f[2].Clases) != 1 {
			t.Errorf("el grupo de Satélite llegó mal: %+v", f[2])
		}
		if quiero := "«Conversación – Sábado» en Sede satelite: el profesor no tiene disponibilidad en esa sede."; f[2].Descripcion() != quiero {
			t.Errorf("Descripcion() = %q, se esperaba %q", f[2].Descripcion(), quiero)
		}
	})

	t.Run("sin disponibilidad capturada nadie queda fuera", func(t *testing.T) {
		if f := GruposFueraDeDisponibilidad(grupos, Disponibilidad{}); len(f) != 0 {
			t.Errorf("sin disponibilidad quedan fuera %+v", f)
		}
	})
}
