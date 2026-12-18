// Package reports genera los archivos que exporta Classer. No toca la base de
// datos: recibe los datos ya consultados y devuelve el archivo.
package reports

import (
	"bytes"
	"fmt"
	"sort"
	"strings"

	"github.com/JS-Taiyou/classer/internal/domain"
	"github.com/JS-Taiyou/classer/internal/scheduling"
	"github.com/xuri/excelize/v2"
	"golang.org/x/text/collate"
	"golang.org/x/text/language"
)

// NombreHojaProfesores es la hoja final del libro, con todos los profesores.
const NombreHojaProfesores = "Profesores"

// hojaBase es la hoja con la que arranca un libro nuevo de excelize.
const hojaBase = "Sheet1"

// Los títulos de la última columna de cada hoja. Van cortos y con la columna
// a su medida: el encabezado mide dos renglones de alto, y un título más largo
// se parte en tres y sale cortado.
const (
	// columnaHorasSede es las horas semanales de cada grupo, en las hojas de sede.
	columnaHorasSede = "Horas de clase"
	// columnaHorasProfesor es la suma de las horas de los grupos de cada profesor.
	columnaHorasProfesor = "Total de horas asignadas"
)

// etiquetaTotal encabeza la fila de suma de cada hoja de sede.
const etiquetaTotal = "Total en la sede"

// DatosCiclo es lo que hace falta para exportar un ciclo.
type DatosCiclo struct {
	// Sedes son todas las sedes: cada una recibe su hoja, tenga o no grupos.
	Sedes      []domain.Sede
	Grupos     []domain.GrupoDetalle
	Profesores []domain.Profesor
}

// estilos guarda los identificadores de estilo de un libro, que se crean una
// sola vez y se aplican en todas las hojas.
type estilos struct {
	encabezado int
	texto      int
}

func nuevosEstilos(f *excelize.File) (estilos, error) {
	encabezado, err := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"DDEBF7"}, Pattern: 1},
		Alignment: &excelize.Alignment{Vertical: "center", WrapText: true},
	})
	if err != nil {
		return estilos{}, err
	}
	texto, err := f.NewStyle(&excelize.Style{
		Alignment: &excelize.Alignment{Vertical: "top", WrapText: true},
	})
	return estilos{encabezado: encabezado, texto: texto}, err
}

// NombreArchivoCiclo propone cómo llamar al archivo de un ciclo. Los caracteres
// que no valen en un nombre de archivo se cambian por guiones.
func NombreArchivoCiclo(ciclo domain.Ciclo) string {
	nombre := strings.TrimSpace(ciclo.Nombre)
	if nombre == "" {
		nombre = "ciclo"
	}
	nombre = strings.Map(func(r rune) rune {
		if strings.ContainsRune(`<>:"/\|?*`, r) || r < 32 {
			return '-'
		}
		return r
	}, nombre)
	return "Classer - " + nombre + ".xlsx"
}

// CicloExcel genera el libro de un ciclo: una hoja por sede, con la lista de
// sus grupos, la materia, el profesor y el horario de cada uno, y una hoja final
// con todos los profesores y las horas que tienen asignadas en el ciclo.
func CicloExcel(datos DatosCiclo) (*bytes.Buffer, error) {
	f := excelize.NewFile()
	e, err := nuevosEstilos(f)
	if err != nil {
		return nil, err
	}

	usados := map[string]bool{NombreHojaProfesores: true}
	for _, sede := range domain.Ordenar(datos.Sedes, func(s domain.Sede) string { return s.Nombre }) {
		grupos := make([]domain.GrupoDetalle, 0)
		for _, grupo := range datos.Grupos {
			if grupo.Grupo.SedeID == sede.ID {
				grupos = append(grupos, grupo)
			}
		}
		if err := hojaDeSede(f, e, nombreHoja(sede.Nombre, usados), grupos); err != nil {
			return nil, fmt.Errorf("no se pudo generar la hoja de la sede %s: %w", sede.Nombre, err)
		}
	}
	if err := hojaDeProfesores(f, e, datos); err != nil {
		return nil, fmt.Errorf("no se pudo generar la hoja de profesores: %w", err)
	}
	if err := f.DeleteSheet(hojaBase); err != nil {
		return nil, err
	}
	return f.WriteToBuffer()
}

// columnasSede son los títulos de las hojas de sede: tres columnas fijas, una
// por día de la semana y las horas.
func columnasSede() []string {
	titulos := []string{"Grupo", "Materia", "Profesor"}
	for dia := 1; dia <= 7; dia++ {
		titulos = append(titulos, scheduling.NombreDia(dia))
	}
	return append(titulos, columnaHorasSede)
}

// hojaDeSede escribe la lista de grupos de una sede en el ciclo: un grupo por
// fila, con su horario repartido en columnas de lunes a domingo.
func hojaDeSede(f *excelize.File, e estilos, hoja string, grupos []domain.GrupoDetalle) error {
	if _, err := f.NewSheet(hoja); err != nil {
		return err
	}
	titulos := columnasSede()
	if err := f.SetSheetRow(hoja, "A1", &titulos); err != nil {
		return err
	}
	ultima, _ := excelize.ColumnNumberToName(len(titulos))

	// Por materia y luego por grupo, con el orden del español.
	c := collate.New(language.Spanish)
	sort.SliceStable(grupos, func(i, j int) bool {
		if orden := c.CompareString(grupos[i].Materia.Nombre, grupos[j].Materia.Nombre); orden != 0 {
			return orden < 0
		}
		return c.CompareString(grupos[i].Grupo.Nombre, grupos[j].Grupo.Nombre) < 0
	})

	totalMin := 0
	for i, grupo := range grupos {
		porDia := map[int][]string{}
		for _, bloque := range bloquesOrdenados(grupo) {
			porDia[bloque.DiaSemana] = append(porDia[bloque.DiaSemana], textoBloque(bloque, grupo.Aulas))
		}
		valores := []interface{}{grupo.Grupo.Nombre, grupo.Materia.Nombre, nombreProfesor(grupo.Profesor)}
		for dia := 1; dia <= 7; dia++ {
			valores = append(valores, strings.Join(porDia[dia], "\n\n"))
		}
		minutos := scheduling.HorasSemanales(grupo.Bloques).ClaseMin
		totalMin += minutos
		valores = append(valores, horas(minutos))

		celda, _ := excelize.CoordinatesToCellName(1, i+2)
		if err := f.SetSheetRow(hoja, celda, &valores); err != nil {
			return err
		}
	}

	if len(grupos) > 0 {
		ultimaFila := len(grupos) + 1
		// Debajo de los grupos, la suma de horas de la sede.
		filaTotal := make([]interface{}, len(titulos))
		filaTotal[0] = etiquetaTotal
		filaTotal[len(filaTotal)-1] = horas(totalMin)
		celda, _ := excelize.CoordinatesToCellName(1, ultimaFila+1)
		if err := f.SetSheetRow(hoja, celda, &filaTotal); err != nil {
			return err
		}
		if err := f.SetCellStyle(hoja, "A2", fmt.Sprintf("%s%d", ultima, ultimaFila+1), e.texto); err != nil {
			return err
		}
		if err := f.AutoFilter(hoja, fmt.Sprintf("A1:%s%d", ultima, ultimaFila), []excelize.AutoFilterOptions{}); err != nil {
			return err
		}
	}
	if err := f.SetCellStyle(hoja, "A1", ultima+"1", e.encabezado); err != nil {
		return err
	}
	if err := f.SetRowHeight(hoja, 1, 28); err != nil {
		return err
	}
	for i, ancho := range []float64{26, 24, 26, 19, 19, 19, 19, 19, 19, 19, 16} {
		desde, _ := excelize.ColumnNumberToName(i + 1)
		if err := f.SetColWidth(hoja, desde, desde, ancho); err != nil {
			return err
		}
	}
	// Quedan fijos los títulos y las tres primeras columnas al desplazarse.
	return f.SetPanes(hoja, &excelize.Panes{Freeze: true, XSplit: 3, YSplit: 1, TopLeftCell: "D2", ActivePane: "bottomRight"})
}

// hojaDeProfesores escribe todos los profesores, con las sedes y los grupos que
// tienen en el ciclo y la suma de sus horas de clase semanales.
func hojaDeProfesores(f *excelize.File, e estilos, datos DatosCiclo) error {
	hoja := NombreHojaProfesores
	titulos := []string{"Profesor", "Correo", "Teléfonos", "Sedes", "Grupos", columnaHorasProfesor}
	if _, err := f.NewSheet(hoja); err != nil {
		return err
	}
	if err := f.SetSheetRow(hoja, "A1", &titulos); err != nil {
		return err
	}

	// Lo que tiene cada profesor en este ciclo.
	type carga struct {
		sedes   map[string]string
		grupos  []string
		minutos int
	}
	porProfesor := map[string]*carga{}
	for _, grupo := range datos.Grupos {
		if grupo.Profesor == nil {
			continue
		}
		id := grupo.Profesor.ID
		if porProfesor[id] == nil {
			porProfesor[id] = &carga{sedes: map[string]string{}}
		}
		miCarga := porProfesor[id]
		miCarga.sedes[grupo.Sede.Nombre] = grupo.Sede.Nombre
		miCarga.grupos = append(miCarga.grupos, grupo.Grupo.Nombre)
		miCarga.minutos += scheduling.HorasSemanales(grupo.Bloques).ClaseMin
	}

	for i, profesor := range domain.Ordenar(datos.Profesores, func(p domain.Profesor) string { return p.ClaveDeOrden() }) {
		miCarga := carga{sedes: map[string]string{}}
		if c := porProfesor[profesor.ID]; c != nil {
			miCarga = *c
		}
		sedes := make([]string, 0, len(miCarga.sedes))
		for _, sede := range miCarga.sedes {
			sedes = append(sedes, sede)
		}
		valores := []interface{}{
			profesor.NombreCompleto(),
			profesor.Email,
			strings.Join(profesor.Telefonos, ", "),
			strings.Join(domain.Ordenar(sedes, func(s string) string { return s }), ", "),
			strings.Join(domain.Ordenar(miCarga.grupos, func(g string) string { return g }), ", "),
			horas(miCarga.minutos),
		}
		celda, _ := excelize.CoordinatesToCellName(1, i+2)
		if err := f.SetSheetRow(hoja, celda, &valores); err != nil {
			return err
		}
	}

	if len(datos.Profesores) > 0 {
		ultimaFila := len(datos.Profesores) + 1
		if err := f.SetCellStyle(hoja, "A2", fmt.Sprintf("F%d", ultimaFila), e.texto); err != nil {
			return err
		}
		if err := f.AutoFilter(hoja, fmt.Sprintf("A1:F%d", ultimaFila), []excelize.AutoFilterOptions{}); err != nil {
			return err
		}
	}
	if err := f.SetCellStyle(hoja, "A1", "F1", e.encabezado); err != nil {
		return err
	}
	if err := f.SetRowHeight(hoja, 1, 28); err != nil {
		return err
	}
	for i, ancho := range []float64{30, 30, 26, 22, 40, 26} {
		desde, _ := excelize.ColumnNumberToName(i + 1)
		if err := f.SetColWidth(hoja, desde, desde, ancho); err != nil {
			return err
		}
	}
	return f.SetPanes(hoja, &excelize.Panes{Freeze: true, YSplit: 1, TopLeftCell: "A2", ActivePane: "bottomLeft"})
}

// bloquesOrdenados devuelve los bloques por día y por hora de inicio.
func bloquesOrdenados(grupo domain.GrupoDetalle) []domain.BloqueHorario {
	bloques := append([]domain.BloqueHorario(nil), grupo.Bloques...)
	sort.SliceStable(bloques, func(i, j int) bool {
		if bloques[i].DiaSemana != bloques[j].DiaSemana {
			return bloques[i].DiaSemana < bloques[j].DiaSemana
		}
		return bloques[i].InicioMin < bloques[j].InicioMin
	})
	return bloques
}

// textoBloque describe una reunión: el horario en la primera línea y, debajo,
// el aula (o que es a distancia) y el descanso si lo hay.
func textoBloque(b domain.BloqueHorario, aulas []domain.Aula) string {
	texto := domain.FormatearMinutos(b.InicioMin) + "–" + domain.FormatearMinutos(scheduling.Fin(b))
	var detalles []string
	switch {
	case b.Modalidad == domain.ModalidadDistancia:
		detalles = append(detalles, "A distancia")
	case b.AulaID != nil:
		nombre := "En aula"
		for _, aula := range aulas {
			if aula.ID == *b.AulaID {
				nombre = aula.Nombre
			}
		}
		detalles = append(detalles, nombre)
	}
	if b.DescansoMin > 0 {
		detalles = append(detalles, "descanso de "+domain.FormatearDuracion(b.DescansoMin))
	}
	if len(detalles) == 0 {
		return texto
	}
	return texto + "\n" + strings.Join(detalles, " · ")
}

// nombreProfesor es el nombre para mostrar, o "Sin asignar" si no lo hay.
func nombreProfesor(p *domain.Profesor) string {
	if p == nil {
		return "Sin asignar"
	}
	return p.NombreCompleto()
}

// horas convierte minutos de clase en horas con decimales, como número.
func horas(minutos int) float64 {
	return float64(minutos) / 60
}

// nombreHoja adapta un texto al nombre de una hoja de Excel: como máximo 31
// caracteres, sin []:*?/\ ni caracteres de control, y distinto de los ya usados.
func nombreHoja(texto string, usados map[string]bool) string {
	limpio := strings.Map(func(r rune) rune {
		if strings.ContainsRune(`[]:*?/\`, r) || r < 32 {
			return -1
		}
		return r
	}, texto)
	limpio = strings.Join(strings.Fields(limpio), " ")
	// Excel no acepta nombres que empiecen o terminen con apóstrofo.
	limpio = strings.Trim(limpio, "'")
	if limpio == "" {
		limpio = "Sin nombre"
	}
	if largo := []rune(limpio); len(largo) > 31 {
		limpio = string(largo[:31])
	}
	nombre := limpio
	base := []rune(limpio)
	for n := 2; usados[nombre]; n++ {
		sufijo := []rune(fmt.Sprintf(" (%d)", n))
		// Se acorta el nombre para que, con el sufijo, no pase de 31.
		if corte := 31 - len(sufijo); len(base) > corte {
			base = base[:corte]
		}
		nombre = string(base) + string(sufijo)
	}
	usados[nombre] = true
	return nombre
}
