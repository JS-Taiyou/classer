package reports

import (
	"bytes"
	"reflect"
	"strings"
	"testing"

	"github.com/JS-Taiyou/classer/internal/domain"
	"github.com/xuri/excelize/v2"
)

// datosDeEjemplo arma un ciclo con dos sedes (una sin grupos), dos grupos que
// ejercitan todas las variantes de horario y dos profesores (uno sin grupos).
func datosDeEjemplo() DatosCiclo {
	centro := domain.Sede{ID: "centro", Nombre: "Centro"}
	valle := domain.Sede{ID: "valle", Nombre: "Del Valle"}
	ana := domain.Profesor{ID: "ana", Nombres: "Ana Elena", Apellidos: "Torres Rangel",
		Email: "ana@example.com", Telefonos: []string{"55 0000 0001", "55 0000 0002"}}
	felipe := domain.Profesor{ID: "felipe", Nombres: "Felipe", Apellidos: "Ríos Duarte",
		Email: "felipe@example.com"}

	aula1 := domain.Aula{ID: "aula1", SedeID: "centro", Nombre: "Aula 1"}
	laboratorio := domain.Aula{ID: "lab", SedeID: "centro", Nombre: "Laboratorio"}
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
	return abrir(t, buf)
}

// abrir lee un libro ya generado: sus hojas y sus filas, tal como las leería
// Excel.
func abrir(t *testing.T, buf *bytes.Buffer) (*excelize.File, map[string][][]string) {
	t.Helper()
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

func TestProfesorExcel(t *testing.T) {
	ana := domain.Profesor{ID: "ana", Nombres: "Ana Elena", Apellidos: "Torres Rangel",
		Email: "ana@example.com"}
	actual := domain.Ciclo{ID: "c1", Nombre: "Noviembre 2026",
		FechaInicio: domain.NuevaFecha(2026, 11, 2), FechaFin: domain.NuevaFecha(2026, 11, 30)}
	// Un ciclo en el que el profesor no tiene clases: sale, con solo los títulos.
	sinClases := domain.Ciclo{ID: "c2", Nombre: "Enero 2027",
		FechaInicio: domain.NuevaFecha(2027, 1, 11), FechaFin: domain.NuevaFecha(2027, 1, 29)}
	ingles := datosDeEjemplo().Grupos[0]
	ingles.Ciclo = actual
	// Dos grupos a la misma hora del mismo lunes, en sedes distintas: van por
	// materia. El de francés es en aula, pero todavía sin aula asignada.
	frances := domain.GrupoDetalle{
		Grupo:   domain.Grupo{ID: "g3", SedeID: "valle", Nombre: "Francés A1 – G1"},
		Sede:    domain.Sede{ID: "valle", Nombre: "Del Valle"},
		Ciclo:   actual,
		Materia: domain.Materia{ID: "m3", Nombre: "Francés A1"},
		Bloques: []domain.BloqueHorario{{DiaSemana: 1, InicioMin: 7 * 60, DuracionMin: 90, Modalidad: domain.ModalidadAula}},
	}
	aleman := domain.GrupoDetalle{
		Grupo:   domain.Grupo{ID: "g4", SedeID: "centro", Nombre: "Alemán – G1"},
		Sede:    domain.Sede{ID: "centro", Nombre: "Centro"},
		Ciclo:   actual,
		Materia: domain.Materia{ID: "m4", Nombre: "Alemán"},
		Bloques: []domain.BloqueHorario{{DiaSemana: 1, InicioMin: 7 * 60, DuracionMin: 60, Modalidad: domain.ModalidadAula}},
	}

	buf, err := ProfesorExcel(DatosProfesor{
		Profesor: ana,
		Ciclos:   []domain.Ciclo{actual, sinClases},
		Grupos:   []domain.GrupoDetalle{ingles, frances, aleman},
	})
	if err != nil {
		t.Fatalf("ProfesorExcel() error = %v", err)
	}
	f, hojas := abrir(t, buf)

	t.Run("el resumen va primero y luego un ciclo por hoja", func(t *testing.T) {
		if got := strings.Join(f.GetSheetList(), "|"); got != "Resumen|Noviembre 2026|Enero 2027" {
			t.Errorf("hojas = %q", got)
		}
	})

	t.Run("el resumen presenta al profesor y resume sus ciclos", func(t *testing.T) {
		casos := map[string]string{
			"A1": "Profesor", "B1": "Ana Elena Torres Rangel",
			"A2": "Correo", "B2": "ana@example.com",
			"A4": "Ciclo", "B4": "Inicia", "C4": "Termina", "D4": "Horas de clase por semana",
			"A5": "Noviembre 2026", "B5": "2026-11-02", "C5": "2026-11-30", "D5": "9.5",
			"A6": "Enero 2027", "B6": "2027-01-11", "C6": "2027-01-29", "D6": "0",
		}
		for celda, quiero := range casos {
			got, err := f.GetCellValue("Resumen", celda)
			if err != nil {
				t.Fatalf("GetCellValue(Resumen!%s) error = %v", celda, err)
			}
			if got != quiero {
				t.Errorf("Resumen!%s = %q, se esperaba %q", celda, got, quiero)
			}
		}
	})

	t.Run("las clases van por día y por hora, y a la misma hora por materia", func(t *testing.T) {
		// El descanso no cuenta en las horas, pero sí alarga la clase: el fin
		// es el del bloque.
		quiero := [][]string{
			{"Día", "Inicio", "Fin", "Grupo", "Materia", "Sede", "Aula", "Horas de clase"},
			{"Lunes", "7:00", "8:00", "Alemán – G1", "Alemán", "Centro", "", "1"},
			{"Lunes", "7:00", "8:30", "Francés A1 – G1", "Francés A1", "Del Valle", "", "1.5"},
			{"Lunes", "10:00", "12:00", "Inglés – G1", "Inglés Intermedio", "Centro", "Aula 1", "2"},
			{"Miércoles", "9:00", "12:20", "Inglés – G1", "Inglés Intermedio", "Centro", "Laboratorio", "3"},
			{"Viernes", "15:00", "17:00", "Inglés – G1", "Inglés Intermedio", "Centro", "A distancia", "2"},
			{"Total por semana", "", "", "", "", "", "", "9.5"},
		}
		if got := hojas["Noviembre 2026"]; !reflect.DeepEqual(got, quiero) {
			t.Errorf("hoja del ciclo = %q, se esperaba %q", got, quiero)
		}
	})

	t.Run("un ciclo sin clases se queda solo con los títulos", func(t *testing.T) {
		if len(hojas["Enero 2027"]) != 1 {
			t.Errorf("la hoja Enero 2027 tiene %d filas, se esperaba solo el encabezado", len(hojas["Enero 2027"]))
		}
	})
}

func TestNombreArchivoProfesor(t *testing.T) {
	casos := map[string]domain.Profesor{
		"Classer - Horario de Ana Elena Torres Rangel.xlsx": {Nombres: "Ana Elena", Apellidos: "Torres Rangel"},
		"Classer - Horario de profesor.xlsx":                {},
	}
	for quiero, profesor := range casos {
		if got := NombreArchivoProfesor(profesor); got != quiero {
			t.Errorf("NombreArchivoProfesor(%q %q) = %q, se esperaba %q", profesor.Nombres, profesor.Apellidos, got, quiero)
		}
	}
}

func TestCicloExcel(t *testing.T) {
	f, hojas := leer(t, datosDeEjemplo())

	t.Run("la de profesores va primero y detrás una hoja por sede", func(t *testing.T) {
		// Excel muestra las hojas en el orden de esta lista.
		if got := strings.Join(f.GetSheetList(), "|"); got != "Profesores|Centro|Del Valle" {
			t.Errorf("hojas = %q, se esperaba Profesores|Centro|Del Valle", got)
		}
		// Y el libro abre en la primera: al borrar la hoja con la que arranca
		// excelize no se queda apuntando a una que ya no existe.
		if activa := f.GetActiveSheetIndex(); activa != 0 {
			t.Errorf("el libro abre en la hoja %d, se esperaba la primera", activa)
		}
	})

	t.Run("encabezados de la hoja de sede", func(t *testing.T) {
		quiero := "Grupo|Materia|Profesor|Lunes|Martes|Miércoles|Jueves|Viernes|Sábado|Domingo|Horas de clase"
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
		if got := strings.Join(filas[0], "|"); got != "Profesor|Correo|Teléfonos|Sedes|Grupos|Total de horas asignadas" {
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
	otro.Profesor = &domain.Profesor{ID: "ana", Nombres: "Ana Elena", Apellidos: "Torres Rangel"}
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
