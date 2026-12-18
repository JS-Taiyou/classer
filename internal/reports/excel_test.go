package reports

import (
	"strings"
	"testing"

	"github.com/JS-Taiyou/classer/internal/domain"
	"github.com/xuri/excelize/v2"
)

// datosDeEjemplo arma un ciclo con dos sedes (una sin grupos), dos grupos que
// ejercitan todas las variantes de horario y dos profesores (uno sin grupos).
func datosDeEjemplo() DatosCiclo {
	centro := domain.Sede{Modelo: domain.Modelo{ID: "centro"}, Nombre: "Centro"}
	valle := domain.Sede{Modelo: domain.Modelo{ID: "valle"}, Nombre: "Del Valle"}
	ana := domain.Profesor{Modelo: domain.Modelo{ID: "ana"}, Nombres: "Ana Elena", Apellidos: "Torres Rangel",
		Email: "ana@example.com", Telefonos: []string{"55 0000 0001", "55 0000 0002"}}
	felipe := domain.Profesor{Modelo: domain.Modelo{ID: "felipe"}, Nombres: "Felipe", Apellidos: "Ríos Duarte",
		Email: "felipe@example.com"}

	aula1 := domain.Aula{Modelo: domain.Modelo{ID: "aula1"}, SedeID: "centro", Nombre: "Aula 1"}
	laboratorio := domain.Aula{Modelo: domain.Modelo{ID: "lab"}, SedeID: "centro", Nombre: "Laboratorio"}
	idAula1, idLab := aula1.ID, laboratorio.ID
	bloque := func(dia, inicio, duracion int, alterar func(*domain.BloqueHorario)) domain.BloqueHorario {
		b := domain.BloqueHorario{DiaSemana: dia, InicioMin: inicio, DuracionMin: duracion, Modalidad: domain.ModalidadAula}
		if alterar != nil {
			alterar(&b)
		}
		return b
	}

	ingles := domain.GrupoDetalle{
		Grupo:    domain.Grupo{Modelo: domain.Modelo{ID: "g1"}, SedeID: "centro", Nombre: "Inglés – G1"},
		Sede:     centro,
		Materia:  domain.Materia{Modelo: domain.Modelo{ID: "m1"}, Nombre: "Inglés Intermedio"},
		Profesor: &ana,
		Aulas:    []domain.Aula{aula1, laboratorio},
		Bloques: []domain.BloqueHorario{
			// Viernes a distancia, 15:00 a 17:00.
			bloque(5, 900, 120, func(b *domain.BloqueHorario) { b.Modalidad = domain.ModalidadDistancia }),
			// Miércoles 9:00 a 12:20: 180 min de clase y 20 de descanso.
			bloque(3, 540, 180, func(b *domain.BloqueHorario) { b.DescansoMin, b.DescansoEnMin, b.AulaID = 20, 90, &idLab }),
			// Lunes 10:00 a 12:00 en el Aula 1.
			bloque(1, 600, 120, func(b *domain.BloqueHorario) { b.AulaID = &idAula1 }),
		},
	}
	conversacion := domain.GrupoDetalle{
		Grupo:   domain.Grupo{Modelo: domain.Modelo{ID: "g2"}, SedeID: "centro", Nombre: "Conversación – G1"},
		Sede:    centro,
		Materia: domain.Materia{Modelo: domain.Modelo{ID: "m2"}, Nombre: "Conversación"},
		// Sin profesor y sin aula asignada; dos reuniones el mismo sábado.
		Bloques: []domain.BloqueHorario{bloque(6, 960, 120, nil), bloque(6, 600, 60, nil)},
	}

	return DatosCiclo{
		Sedes:      []domain.Sede{valle, centro},
		Grupos:     []domain.GrupoDetalle{ingles, conversacion},
		Profesores: []domain.Profesor{felipe, ana},
	}
}

// leer abre el libro generado y devuelve sus hojas y filas tal como las leería Excel.
func leer(t *testing.T, datos DatosCiclo) (*excelize.File, map[string][][]string) {
	t.Helper()
	buf, err := CicloExcel(datos)
	if err != nil {
		t.Fatalf("CicloExcel() error = %v", err)
	}
	f, err := excelize.OpenReader(buf)
	if err != nil {
		t.Fatalf("el libro generado no se puede abrir: %v", err)
	}
	hojas := map[string][][]string{}
	for _, nombre := range f.GetSheetList() {
		filas, err := f.GetRows(nombre)
		if err != nil {
			t.Fatalf("GetRows(%s) error = %v", nombre, err)
		}
		hojas[nombre] = filas
	}
	return f, hojas
}

func TestCicloExcel(t *testing.T) {
	_, hojas := leer(t, datosDeEjemplo())

	t.Run("una hoja por sede y al final la de profesores", func(t *testing.T) {
		got := make([]string, 0, len(hojas))
		for _, nombre := range []string{"Centro", "Del Valle", "Profesores"} {
			if _, ok := hojas[nombre]; !ok {
				t.Errorf("falta la hoja %s", nombre)
			}
		}
		for nombre := range hojas {
			got = append(got, nombre)
		}
		if len(hojas) != 3 {
			t.Errorf("hojas = %v, se esperaban solo Centro, Del Valle y Profesores", got)
		}
	})

	t.Run("encabezados de la hoja de sede", func(t *testing.T) {
		quiero := "Grupo|Materia|Profesor|Lunes|Martes|Miércoles|Jueves|Viernes|Sábado|Domingo|Horas de clase por semana"
		if got := strings.Join(hojas["Centro"][0], "|"); got != quiero {
			t.Errorf("encabezado = %q", got)
		}
		if len(hojas["Centro"][0]) != 11 {
			t.Errorf("la hoja de sede tiene %d columnas, se esperaban 11", len(hojas["Centro"][0]))
		}
	})

	t.Run("una sede sin grupos se queda solo con los títulos", func(t *testing.T) {
		if len(hojas["Del Valle"]) != 1 {
			t.Errorf("la hoja Del Valle tiene %d filas, se esperaba solo el encabezado", len(hojas["Del Valle"]))
		}
	})

	t.Run("los grupos van por materia y luego por nombre", func(t *testing.T) {
		filas := hojas["Centro"]
		if len(filas) != 4 {
			t.Fatalf("la hoja Centro tiene %d filas, se esperaban 4 (títulos, 2 grupos, total)", len(filas))
		}
		if filas[1][0] != "Conversación – G1" || filas[2][0] != "Inglés – G1" {
			t.Errorf("orden de los grupos = %q, %q", filas[1][0], filas[2][0])
		}
	})

	t.Run("el horario queda repartido por día", func(t *testing.T) {
		fila := hojas["Centro"][2]
		casos := map[string]struct {
			columna int
			quiero  string
		}{
			"grupo":            {0, "Inglés – G1"},
			"materia":          {1, "Inglés Intermedio"},
			"profesor":         {2, "Ana Elena Torres Rangel"},
			"lunes en aula":    {3, "10:00–12:00\nAula 1"},
			"martes libre":     {4, ""},
			"miércoles":        {5, "9:00–12:20\nLaboratorio · descanso de 20 min"},
			"viernes":          {7, "15:00–17:00\nA distancia"},
			"horas por semana": {10, "7"},
		}
		for nombre, caso := range casos {
			if got := fila[caso.columna]; got != caso.quiero {
				t.Errorf("%s = %q, se esperaba %q", nombre, got, caso.quiero)
			}
		}
	})

	t.Run("dos reuniones el mismo día y grupo sin profesor", func(t *testing.T) {
		fila := hojas["Centro"][1]
		if got := fila[8]; got != "10:00–11:00\n\n16:00–18:00" {
			t.Errorf("sábado = %q", got)
		}
		if got := fila[2]; got != "Sin asignar" {
			t.Errorf("profesor = %q, se esperaba Sin asignar", got)
		}
		if got := fila[10]; got != "3" {
			t.Errorf("horas = %q, se esperaba 3", got)
		}
	})

	t.Run("la suma de la sede no cuenta los descansos como clase", func(t *testing.T) {
		total := hojas["Centro"][3]
		if total[0] != "Total en la sede" || total[10] != "10" {
			t.Errorf("fila total = %q, se esperaba 10 horas (3 + 7)", strings.Join(total, "|"))
		}
	})

	t.Run("la hoja de profesores trae a todos, con sus horas", func(t *testing.T) {
		filas := hojas["Profesores"]
		if len(filas) != 3 {
			t.Fatalf("la hoja Profesores tiene %d filas, se esperaban 3", len(filas))
		}
		if got := strings.Join(filas[0], "|"); got != "Profesor|Correo|Teléfonos|Sedes|Grupos|Horas de clase por semana" {
			t.Errorf("encabezado = %q", got)
		}
		// Se ordena por apellidos: Ríos antes que Torres.
		if got := strings.Join(filas[1], "|"); got != "Felipe Ríos Duarte|felipe@example.com||||0" {
			t.Errorf("profesor sin grupos = %q", got)
		}
		quiero := "Ana Elena Torres Rangel|ana@example.com|55 0000 0001, 55 0000 0002|Centro|Inglés – G1|7"
		if got := strings.Join(filas[2], "|"); got != quiero {
			t.Errorf("profesor con grupos = %q, se esperaba %q", got, quiero)
		}
	})
}

func TestCicloExcelReparteUnProfesorEntreSedes(t *testing.T) {
	datos := datosDeEjemplo()
	// El mismo profesor da clase en las dos sedes: sus horas se suman.
	otro := datos.Grupos[1]
	otro.Grupo.SedeID = "valle"
	otro.Sede = datos.Sedes[0]
	otro.Profesor = &domain.Profesor{Modelo: domain.Modelo{ID: "ana"}, Nombres: "Ana Elena", Apellidos: "Torres Rangel"}
	datos.Grupos = append(datos.Grupos, otro)

	_, hojas := leer(t, datos)
	// Se ordena por apellidos: Ríos antes que Torres, así que Ana va segunda.
	fila := hojas["Profesores"][2]
	quiero := "Ana Elena Torres Rangel|ana@example.com|55 0000 0001, 55 0000 0002|Centro, Del Valle|Conversación – G1, Inglés – G1|10"
	if got := strings.Join(fila, "|"); got != quiero {
		t.Errorf("fila de la profesora = %q, se esperaba %q", got, quiero)
	}
	if len(hojas["Del Valle"]) != 3 {
		t.Errorf("la hoja Del Valle tiene %d filas, se esperaban 3 (títulos, grupo, total)", len(hojas["Del Valle"]))
	}
}

func TestCicloExcelSinDatos(t *testing.T) {
	buf, err := CicloExcel(DatosCiclo{})
	if err != nil {
		t.Fatalf("CicloExcel(vacío) error = %v", err)
	}
	f, err := excelize.OpenReader(buf)
	if err != nil {
		t.Fatalf("el libro vacío no se puede abrir: %v", err)
	}
	if got := strings.Join(f.GetSheetList(), "|"); got != "Profesores" {
		t.Errorf("hojas = %q, se esperaba solo Profesores", got)
	}
}

func TestNombreHoja(t *testing.T) {
	casos := []struct {
		nombre  string
		entrada string
		quiero  string
	}{
		{"tal cual", "Centro", "Centro"},
		{"quita caracteres prohibidos", "Sede Norte/Sur: Sur [2]", "Sede NorteSur Sur 2"},
		{"recorta a 31 caracteres", strings.Repeat("á", 40), strings.Repeat("á", 31)},
		{"sin apóstrofos en los extremos", "'Del Valle'", "Del Valle"},
		{"sin nombre", "///", "Sin nombre"},
	}
	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			if got := nombreHoja(caso.entrada, map[string]bool{}); got != caso.quiero {
				t.Errorf("nombreHoja(%q) = %q, se esperaba %q", caso.entrada, got, caso.quiero)
			}
		})
	}

	t.Run("dos sedes que coinciden se numeran", func(t *testing.T) {
		usados := map[string]bool{}
		got := []string{nombreHoja("Sur", usados), nombreHoja("Sur", usados)}
		if got[0] != "Sur" || got[1] != "Sur (2)" {
			t.Errorf("nombres = %v, se esperaba [Sur Sur (2)]", got)
		}
	})

	t.Run("un nombre reservado se desplaza", func(t *testing.T) {
		if got := nombreHoja("Profesores", map[string]bool{"Profesores": true}); got != "Profesores (2)" {
			t.Errorf("nombreHoja(Profesores) = %q", got)
		}
	})
}

func TestNombreArchivoCiclo(t *testing.T) {
	casos := map[string]string{
		"Ciclo actual":            "Classer - Ciclo actual.xlsx",
		"  Intensivo: mayo 2027 ": "Classer - Intensivo- mayo 2027.xlsx",
		"":                        "Classer - ciclo.xlsx",
	}
	for entrada, quiero := range casos {
		ciclo := domain.Ciclo{Nombre: entrada}
		if got := NombreArchivoCiclo(ciclo); got != quiero {
			t.Errorf("NombreArchivoCiclo(%q) = %q, se esperaba %q", entrada, got, quiero)
		}
	}
}
