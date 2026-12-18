package domain

import (
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestParsearFecha(t *testing.T) {
	for _, texto := range []string{"2026-09-01", " 2026-09-01 "} {
		got, err := ParsearFecha(texto)
		if err != nil || got != Date("2026-09-01") {
			t.Errorf("ParsearFecha(%q) = (%q, %v)", texto, got, err)
		}
	}
	for _, texto := range []string{"", "01/09/2026", "2026-13-01", "2026-02-30", "mañana"} {
		if _, err := ParsearFecha(texto); err == nil {
			t.Errorf("ParsearFecha(%q) no dio error", texto)
		}
	}
}

func TestFechaAgregarMeses(t *testing.T) {
	casos := []struct {
		inicio string
		meses  int
		quiero string
	}{
		{"2026-01-31", 1, "2026-02-28"},
		{"2024-01-31", 1, "2024-02-29"},
		{"2026-09-01", 3, "2026-12-01"},
		{"2026-11-15", 2, "2027-01-15"},
		{"2026-03-31", 12, "2027-03-31"},
	}
	for _, caso := range casos {
		if got := Date(caso.inicio).AgregarMeses(caso.meses); got != Date(caso.quiero) {
			t.Errorf("%s + %d meses = %s, se esperaba %s", caso.inicio, caso.meses, got, caso.quiero)
		}
	}
}

func TestFechaEntre(t *testing.T) {
	if !Date("2026-09-01").Entre(Date("2026-09-01"), Date("2026-11-30")) ||
		!Date("2026-11-30").Entre(Date("2026-09-01"), Date("2026-11-30")) {
		t.Error("los extremos del rango deben quedar incluidos")
	}
	if Date("2026-12-01").Entre(Date("2026-09-01"), Date("2026-11-30")) {
		t.Error("un día después del fin no debe estar en el rango")
	}
}

func TestFechaScanYValue(t *testing.T) {
	var d Date
	if err := d.Scan(time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC)); err != nil || d != Date("2026-09-01") {
		t.Errorf("Scan(time.Time) = (%q, %v)", d, err)
	}
	if err := d.Scan([]byte("2027-01-15")); err != nil || d != Date("2027-01-15") {
		t.Errorf("Scan([]byte) = (%q, %v)", d, err)
	}
	if err := d.Scan(nil); err != nil || !d.EsCero() {
		t.Errorf("Scan(nil) = (%q, %v)", d, err)
	}

	vacio := Date("")
	if valor, err := vacio.Value(); err != nil || valor != nil {
		t.Errorf("Value() de una fecha vacía = (%v, %v), se esperaba (nil, nil)", valor, err)
	}
	malo := Date("1999-99-99")
	if _, err := malo.Value(); err == nil {
		t.Error("Value() de una fecha inválida debe fallar")
	}
}

func TestFormatearMinutos(t *testing.T) {
	casos := map[int]string{0: "0:00", 420: "7:00", 705: "11:45", 1380: "23:00"}
	for minutos, quiero := range casos {
		if got := FormatearMinutos(minutos); got != quiero {
			t.Errorf("FormatearMinutos(%d) = %q, se esperaba %q", minutos, got, quiero)
		}
	}
}

func TestFormatearDuracion(t *testing.T) {
	casos := map[int]string{45: "45 min", 60: "1 h", 90: "1 h 30 min", 330: "5 h 30 min"}
	for minutos, quiero := range casos {
		if got := FormatearDuracion(minutos); got != quiero {
			t.Errorf("FormatearDuracion(%d) = %q, se esperaba %q", minutos, got, quiero)
		}
	}
}

func TestValidaciones(t *testing.T) {
	sede := Sede{Nombre: "  Norte  ", Direccion: "  Calle 1  "}
	sede.Normalizar()
	if sede.Nombre != "Norte" || sede.Direccion != "Calle 1" {
		t.Errorf("Normalizar() dejó la sede en %+v", sede)
	}
	if errs := (Sede{Nombre: enBlanco}).Validar(); len(errs) != 1 || errs[0].Campo != "nombre" {
		t.Errorf("una sede sin nombre debe fallar solo en nombre, dio %v", errs)
	}
	if errs := (Sede{Nombre: "Norte"}).Validar(); !errs.Valida() {
		t.Errorf("una sede con solo nombre es válida, dio %v", errs)
	}

	ciclo := Ciclo{Nombre: "T1", Duracion: CicloTrimestral, FechaInicio: "2026-11-01", FechaFin: "2026-09-30"}
	errs := ciclo.Validar()
	if len(errs) != 1 || errs[0].Campo != "fechaFin" {
		t.Errorf("un ciclo que termina antes de empezar debe fallar en fechaFin, dio %v", errs)
	}
	// Los ciclos son globales: no llevan sede.
	if _, tiene := reflect.TypeOf(Ciclo{}).FieldByName("SedeID"); tiene {
		t.Error("Ciclo ya no debería tener SedeID")
	}
}

const enBlanco = "   "

// punteroDe devuelve un puntero al texto, para los campos opcionales.
func punteroDe(texto string) *string { return &texto }

func TestMateriaNormalizarYValidar(t *testing.T) {
	m := Materia{Nombre: "  Inglés I  ", Codigo: punteroDe("  ING-101  "), Descripcion: " x ", Color: " #2563EB "}
	m.Normalizar()
	if m.Nombre != "Inglés I" || m.Codigo == nil || *m.Codigo != "ING-101" || m.Descripcion != "x" || m.Color != "#2563eb" {
		t.Errorf("Normalizar() dejó la materia en %+v (código %v)", m, m.Codigo)
	}
	// Un código en blanco equivale a no tener código.
	sinCodigo := Materia{Nombre: "Inglés I", Codigo: punteroDe("  ")}
	sinCodigo.Normalizar()
	if sinCodigo.Codigo != nil {
		t.Errorf("un código en blanco debe quedar sin código, quedó %q", *sinCodigo.Codigo)
	}

	campos := func(m Materia) []string {
		var nombres []string
		for _, err := range m.Validar() {
			nombres = append(nombres, err.Campo)
		}
		return nombres
	}
	if errs := (Materia{Nombre: "Inglés I"}).Validar(); !errs.Valida() {
		t.Errorf("una materia con solo nombre es válida, dio %v", errs)
	}
	if got := campos(Materia{}); len(got) != 1 || got[0] != "nombre" {
		t.Errorf("una materia vacía debe fallar solo en nombre, falló en %v", got)
	}
	// El color es opcional, pero si está debe ser hexadecimal de seis dígitos.
	for _, color := range []string{"2563eb", "#2563e", "#2563ebff", "rojo"} {
		if got := campos(Materia{Nombre: "Inglés I", Color: color}); len(got) != 1 || got[0] != "color" {
			t.Errorf("color %q debe fallar solo en color, falló en %v", color, got)
		}
	}
	if got := campos(Materia{Nombre: "Inglés I", Color: "#2563eb"}); len(got) != 0 {
		t.Errorf("un color hexadecimal es válido, falló en %v", got)
	}
}

func TestProfesorNormalizar(t *testing.T) {
	p := Profesor{
		Nombres:   "  ana elena ",
		Apellidos: " torres rangel ",
		RFC:       " tore850212x01 ",
		Email:     " Ana.Torres@Example.com ",
		Telefonos: []string{" 55 0000 0001 ", "", "   ", "55 0000 0002"},
	}
	p.Normalizar()
	if p.Nombres != "ana elena" || p.Apellidos != "torres rangel" || p.RFC != "TORE850212X01" ||
		p.Email != "ana.torres@example.com" {
		t.Errorf("Normalizar() dejó el profesor en %+v", p)
	}
	if !reflect.DeepEqual(p.Telefonos, []string{"55 0000 0001", "55 0000 0002"}) {
		t.Errorf("Telefonos = %#v, se esperaba %#v", p.Telefonos, []string{"55 0000 0001", "55 0000 0002"})
	}
	if p.NombreCompleto() != "ana elena torres rangel" {
		t.Errorf("NombreCompleto() = %q", p.NombreCompleto())
	}
	if p.ClaveDeOrden() != "torres rangel, ana elena" {
		t.Errorf("ClaveDeOrden() = %q", p.ClaveDeOrden())
	}
}

func TestProfesorValidar(t *testing.T) {
	valido := Profesor{Nombres: "Ana", Apellidos: "Torres", RFC: "TORE850212X01", Email: "ana@example.com"}
	if errs := valido.Validar(); !errs.Valida() {
		t.Fatalf("un profesor completo debe ser válido, dio %v", errs)
	}

	campos := func(p Profesor) []string {
		var nombres []string
		for _, err := range p.Validar() {
			nombres = append(nombres, err.Campo)
		}
		return nombres
	}

	// Todos los campos son obligatorios salvo los teléfonos.
	vacio := Profesor{Telefonos: []string{}}
	if got := campos(vacio); len(got) != 4 {
		t.Errorf("un profesor vacío debe fallar en 4 campos, falló en %v", got)
	}

	for nombre, rfc := range map[string]string{
		"corto":              "TORE850212X0",
		"con guion":          "TORE-850212-X01",
		"solo persona moral": "XAXX010101000",
	} {
		p := valido
		p.RFC = rfc
		if rfc == "XAXX010101000" {
			// El RFC genérico de persona moral tiene 12 caracteres y es válido.
			if got := campos(p); len(got) != 0 {
				t.Errorf("RFC %s (%q) debería ser válido, falló en %v", nombre, rfc, got)
			}
			continue
		}
		if got := campos(p); len(got) != 1 || got[0] != "rfc" {
			t.Errorf("RFC %s (%q) debe fallar solo en rfc, falló en %v", nombre, rfc, got)
		}
	}

	for _, correo := range []string{"ana", "ana@", "Ana Torres <ana@example.com>"} {
		p := valido
		p.Email = correo
		if got := campos(p); len(got) != 1 || got[0] != "email" {
			t.Errorf("correo %q debe fallar solo en email, falló en %v", correo, got)
		}
	}

	// Los teléfonos son opcionales: cero, uno o varios.
	p := valido
	if got := campos(p); len(got) != 0 {
		t.Errorf("un profesor sin teléfonos es válido, falló en %v", got)
	}
	p.Telefonos = []string{"55 0000 0001", "55 0000 0002"}
	if got := campos(p); len(got) != 0 {
		t.Errorf("un profesor con dos teléfonos es válido, falló en %v", got)
	}
	p.Telefonos = []string{strings.Repeat("5", 41)}
	if got := campos(p); len(got) != 1 || got[0] != "telefonos" {
		t.Errorf("un teléfono demasiado largo debe fallar en telefonos, falló en %v", got)
	}
}

func TestConfiguracion(t *testing.T) {
	cfg := ConfiguracionPorDefecto()
	if cfg.ID != IDConfiguracion || cfg.DuracionCicloPorDefecto != CicloMensual ||
		cfg.MaximoHorasProfesor != 30 || cfg.MargenEntreSedesMin != 30 {
		t.Errorf("ConfiguracionPorDefecto() = %+v", cfg)
	}
	if errs := cfg.Validar(); !errs.Valida() {
		t.Errorf("los valores por defecto deben ser válidos, dieron %v", errs)
	}

	// Un margen de 0 apaga el aviso y es válido; 0 horas no lo es.
	cfg.MargenEntreSedesMin = 0
	if errs := cfg.Validar(); !errs.Valida() {
		t.Errorf("margen 0 debe ser válido, dio %v", errs)
	}
	cfg.MaximoHorasProfesor = 0
	cfg.MargenEntreSedesMin = 300
	errs := cfg.Validar()
	if len(errs) != 2 || errs[0].Campo != "maximoHorasProfesor" || errs[1].Campo != "margenEntreSedesMin" {
		t.Errorf("horas 0 y margen 300 deben fallar en sus dos campos, dio %v", errs)
	}
}

func TestOrdenar(t *testing.T) {
	nombres := []string{"Sede Sur", "Ávila", "Ñuñoa", "sede norte", "Zamora"}
	got := Ordenar(nombres, func(n string) string { return n })
	quiero := []string{"Ávila", "Ñuñoa", "sede norte", "Sede Sur", "Zamora"}
	if strings.Join(got, "|") != strings.Join(quiero, "|") {
		t.Errorf("Ordenar() = %v, se esperaba %v", got, quiero)
	}
	if strings.Join(nombres, "|") != "Sede Sur|Ávila|Ñuñoa|sede norte|Zamora" {
		t.Errorf("Ordenar() modificó la lista original: %v", nombres)
	}
}

func TestFechaAgregarDias(t *testing.T) {
	if got := Date("2026-12-31").AgregarDias(1); got != Date("2027-01-01") {
		t.Errorf("2026-12-31 + 1 día = %s", got)
	}
	if got := Date("2024-03-01").AgregarDias(-1); got != Date("2024-02-29") {
		t.Errorf("2024-03-01 - 1 día = %s", got)
	}
}
