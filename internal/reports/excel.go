// Package reports genera los archivos que exporta Classer. No toca la base de
// datos: recibe los datos ya consultados y devuelve el archivo.
package reports

import (
	"bytes"
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/JS-Taiyou/classer/internal/domain"
	"github.com/JS-Taiyou/classer/internal/scheduling"
	"github.com/xuri/excelize/v2"
)

// NombreHojaProfesores es la primera hoja del libro de un ciclo, con todos los
// profesores.
const NombreHojaProfesores = "Profesores"

// NombreHojaResumen es la primera hoja del horario de un profesor, con sus
// datos y el resumen de sus ciclos.
const NombreHojaResumen = "Resumen"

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
	// columnaHorasClase son las de cada clase, en las hojas de ciclo del
	// horario de un profesor.
	columnaHorasClase = "Horas de clase"
	// columnaHorasCiclo son las horas semanales del profesor en cada ciclo, en
	// la hoja de resumen de su horario.
	columnaHorasCiclo = "Horas de clase por semana"
)

// etiquetaTotal encabeza la fila de suma de cada hoja de sede.
const etiquetaTotal = "Total en la sede"

// etiquetaTotalSemana encabeza la fila de suma de cada hoja de ciclo del
// horario de un profesor.
const etiquetaTotalSemana = "Total por semana"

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

// NombreArchivoCiclo propone cómo llamar al archivo de un ciclo.
func NombreArchivoCiclo(ciclo domain.Ciclo) string {
	nombre := strings.TrimSpace(ciclo.Nombre)
	if nombre == "" {
		nombre = "ciclo"
	}
	return "Classer - " + nombreDeArchivo(nombre) + ".xlsx"
}

// NombreArchivoProfesor propone cómo llamar al archivo del horario de un
// profesor.
func NombreArchivoProfesor(profesor domain.Profesor) string {
	nombre := strings.TrimSpace(profesor.NombreCompleto())
	if nombre == "" {
		nombre = "profesor"
	}
	return "Classer - Horario de " + nombreDeArchivo(nombre) + ".xlsx"
}

// nombreDeArchivo cambia por guiones los caracteres que no valen en un nombre
// de archivo.
func nombreDeArchivo(texto string) string {
	return strings.Map(func(r rune) rune {
		if strings.ContainsRune(`<>:"/\|?*`, r) || r < 32 {
			return '-'
		}
		return r
	}, texto)
}

// CicloExcel genera el libro de un ciclo: una hoja con todos los profesores y
// las horas que tienen asignadas en el ciclo, y una hoja por sede con la lista
// de sus grupos, la materia, el profesor y el horario de cada uno.
//
// La de profesores va primero, y el libro abre en ella. Excel muestra las
// hojas en el orden en que se crean, así que se crea antes que las de sede.
func CicloExcel(datos DatosCiclo) (*bytes.Buffer, error) {
	f := excelize.NewFile()
	e, err := nuevosEstilos(f)
	if err != nil {
		return nil, err
	}

	if err := hojaDeProfesores(f, e, datos); err != nil {
		return nil, fmt.Errorf("no se pudo generar la hoja de profesores: %w", err)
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

	// Por materia y luego por grupo, con el orden del español.
	comparar := domain.ComparadorDeTexto()
	slices.SortStableFunc(grupos, func(a, b domain.GrupoDetalle) int {
		return cmp.Or(comparar(a.Materia.Nombre, b.Materia.Nombre), comparar(a.Grupo.Nombre, b.Grupo.Nombre))
	})

	totalMin := 0
	for i, grupo := range grupos {
		porDia := map[int][]string{}
		for _, bloque := range bloquesOrdenados(grupo) {
			porDia[bloque.DiaSemana] = append(porDia[bloque.DiaSemana], textoBloque(bloque, grupo.Aulas))
		}
		valores := []any{grupo.Grupo.Nombre, grupo.Materia.Nombre, nombreProfesor(grupo.Profesor)}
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

	// Debajo de los grupos, la suma de horas de la sede.
	return remateDeHoja(f, e, hoja, len(grupos), etiquetaTotal, horas(totalMin), []float64{26, 24, 26, 19, 19, 19, 19, 19, 19, 19, 16}, 3)
}

// remateDeHoja cierra una hoja de lista con el encabezado en el primer renglón.
// Con filas, deja debajo la del total y el filtro; siempre deja el encabezado
// con su estilo y su alto, las columnas a su medida y, fijos al desplazarse,
// el encabezado y las primeras columnas.
func remateDeHoja(f *excelize.File, e estilos, hoja string, filas int, etiqueta string, total float64, anchos []float64, columnasFijas int) error {
	ultima, _ := excelize.ColumnNumberToName(len(anchos))
	if filas > 0 {
		ultimaFila := filas + 1
		filaTotal := make([]any, len(anchos))
		filaTotal[0] = etiqueta
		filaTotal[len(filaTotal)-1] = total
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
	for i, ancho := range anchos {
		desde, _ := excelize.ColumnNumberToName(i + 1)
		if err := f.SetColWidth(hoja, desde, desde, ancho); err != nil {
			return err
		}
	}
	origen, _ := excelize.CoordinatesToCellName(columnasFijas+1, 2)
	return f.SetPanes(hoja, &excelize.Panes{Freeze: true, XSplit: columnasFijas, YSplit: 1, TopLeftCell: origen, ActivePane: "bottomRight"})
}

// hojaDeProfesores escribe todos los profesores, con las sedes y los grupos que
// tienen en el ciclo y la suma de sus horas de clase semanales. Cada profesor
// ocupa una sola fila aunque dé clase en varias sedes: sus horas se suman.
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
		valores := []any{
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
	bloques := slices.Clone(grupo.Bloques)
	slices.SortStableFunc(bloques, func(a, b domain.BloqueHorario) int {
		return cmp.Or(cmp.Compare(a.DiaSemana, b.DiaSemana), cmp.Compare(a.InicioMin, b.InicioMin))
	})
	return bloques
}

// textoBloque describe una reunión: el horario en la primera línea y, debajo,
// el aula (o que es a distancia) y el descanso si lo hay.
func textoBloque(b domain.BloqueHorario, aulas []domain.Aula) string {
	texto := domain.FormatearMinutos(b.InicioMin) + "–" + domain.FormatearMinutos(scheduling.Fin(b))
	var detalles []string
	if lugar := lugarDelBloque(b, aulas); lugar != "" {
		detalles = append(detalles, lugar)
	}
	if b.DescansoMin > 0 {
		detalles = append(detalles, "descanso de "+domain.FormatearDuracion(b.DescansoMin))
	}
	if len(detalles) == 0 {
		return texto
	}
	return texto + "\n" + strings.Join(detalles, " · ")
}

// lugarDelBloque nombra dónde se da la clase: el aula, o que es a distancia.
// Queda vacío si es en aula pero todavía sin aula asignada.
func lugarDelBloque(b domain.BloqueHorario, aulas []domain.Aula) string {
	switch {
	case b.Modalidad == domain.ModalidadDistancia:
		return "A distancia"
	case b.AulaID != nil:
		for _, aula := range aulas {
			if aula.ID == *b.AulaID {
				return aula.Nombre
			}
		}
		return "En aula"
	}
	return ""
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

// DatosProfesor es lo que hace falta para exportar el horario de un profesor.
type DatosProfesor struct {
	Profesor domain.Profesor
	// Ciclos son los que se exportan, en el orden en que van en el libro:
	// cada uno recibe su hoja, tenga o no clases.
	Ciclos []domain.Ciclo
	// Grupos son los del profesor en esos ciclos.
	Grupos []domain.GrupoDetalle
}

// ProfesorExcel genera el libro del horario de un profesor: una hoja de
// resumen con sus datos y, de cada ciclo, sus fechas y sus horas de clase por
// semana, y una hoja por ciclo con sus clases por día y por hora.
func ProfesorExcel(datos DatosProfesor) (*bytes.Buffer, error) {
	f := excelize.NewFile()
	e, err := nuevosEstilos(f)
	if err != nil {
		return nil, err
	}
	// El resumen va primero: se crea antes que las hojas de los ciclos.
	if _, err := f.NewSheet(NombreHojaResumen); err != nil {
		return nil, err
	}

	usados := map[string]bool{NombreHojaResumen: true}
	horasPorCiclo := make([]float64, len(datos.Ciclos))
	for i, ciclo := range datos.Ciclos {
		grupos := make([]domain.GrupoDetalle, 0)
		for _, grupo := range datos.Grupos {
			if grupo.Ciclo.ID == ciclo.ID {
				grupos = append(grupos, grupo)
			}
		}
		if err := hojaDeCicloDelProfesor(f, e, nombreHoja(ciclo.Nombre, usados), grupos); err != nil {
			return nil, fmt.Errorf("no se pudo generar la hoja del ciclo %s: %w", ciclo.Nombre, err)
		}
		for _, grupo := range grupos {
			horasPorCiclo[i] += horas(scheduling.HorasSemanales(grupo.Bloques).ClaseMin)
		}
	}
	if err := hojaDeResumenDelProfesor(f, e, datos, horasPorCiclo); err != nil {
		return nil, fmt.Errorf("no se pudo generar la hoja de resumen: %w", err)
	}
	if err := f.DeleteSheet(hojaBase); err != nil {
		return nil, err
	}
	return f.WriteToBuffer()
}

// hojaDeCicloDelProfesor escribe las clases del profesor en un ciclo: una
// fila por clase, por día y por hora, con el grupo, la sede y el aula.
func hojaDeCicloDelProfesor(f *excelize.File, e estilos, hoja string, grupos []domain.GrupoDetalle) error {
	if _, err := f.NewSheet(hoja); err != nil {
		return err
	}
	titulos := []string{"Día", "Inicio", "Fin", "Grupo", "Materia", "Sede", "Aula", columnaHorasClase}
	if err := f.SetSheetRow(hoja, "A1", &titulos); err != nil {
		return err
	}

	type clase struct {
		grupo  domain.GrupoDetalle
		bloque domain.BloqueHorario
	}
	clases := make([]clase, 0)
	for _, grupo := range grupos {
		for _, bloque := range grupo.Bloques {
			clases = append(clases, clase{grupo, bloque})
		}
	}
	// Por día y por hora de inicio; a la misma hora, por materia y por grupo.
	comparar := domain.ComparadorDeTexto()
	slices.SortStableFunc(clases, func(a, b clase) int {
		return cmp.Or(
			cmp.Compare(a.bloque.DiaSemana, b.bloque.DiaSemana),
			cmp.Compare(a.bloque.InicioMin, b.bloque.InicioMin),
			comparar(a.grupo.Materia.Nombre, b.grupo.Materia.Nombre),
			comparar(a.grupo.Grupo.Nombre, b.grupo.Grupo.Nombre),
		)
	})

	totalMin := 0
	for i, c := range clases {
		valores := []any{
			scheduling.NombreDia(c.bloque.DiaSemana),
			domain.FormatearMinutos(c.bloque.InicioMin),
			domain.FormatearMinutos(scheduling.Fin(c.bloque)),
			c.grupo.Grupo.Nombre,
			c.grupo.Materia.Nombre,
			c.grupo.Sede.Nombre,
			lugarDelBloque(c.bloque, c.grupo.Aulas),
			horas(c.bloque.DuracionMin),
		}
		totalMin += c.bloque.DuracionMin
		celda, _ := excelize.CoordinatesToCellName(1, i+2)
		if err := f.SetSheetRow(hoja, celda, &valores); err != nil {
			return err
		}
	}

	// Debajo de las clases, la suma de horas de la semana.
	return remateDeHoja(f, e, hoja, len(clases), etiquetaTotalSemana, horas(totalMin), []float64{12, 9, 9, 28, 26, 16, 18, 14}, 1)
}

// hojaDeResumenDelProfesor presenta al profesor y resume sus ciclos: las
// fechas y las horas de clase por semana de cada uno.
func hojaDeResumenDelProfesor(f *excelize.File, e estilos, datos DatosProfesor, horasPorCiclo []float64) error {
	hoja := NombreHojaResumen
	// Arriba, quién es el profesor.
	datosAbiertos := [][]any{{"Profesor", datos.Profesor.NombreCompleto()}}
	if datos.Profesor.Email != "" {
		datosAbiertos = append(datosAbiertos, []any{"Correo", datos.Profesor.Email})
	}
	for i, fila := range datosAbiertos {
		celda, _ := excelize.CoordinatesToCellName(1, i+1)
		if err := f.SetSheetRow(hoja, celda, &fila); err != nil {
			return err
		}
	}

	// Un renglón de aire, y la tabla de ciclos.
	const primera = 4
	titulos := []string{"Ciclo", "Inicia", "Termina", columnaHorasCiclo}
	if err := f.SetSheetRow(hoja, "A4", &titulos); err != nil {
		return err
	}
	for i, ciclo := range datos.Ciclos {
		fila := []any{ciclo.Nombre, ciclo.FechaInicio.String(), ciclo.FechaFin.String(), horasPorCiclo[i]}
		celda, _ := excelize.CoordinatesToCellName(1, primera+1+i)
		if err := f.SetSheetRow(hoja, celda, &fila); err != nil {
			return err
		}
	}
	ultimaFila := fmt.Sprintf("D%d", primera+len(datos.Ciclos))
	if err := f.SetCellStyle(hoja, "A2", ultimaFila, e.texto); err != nil {
		return err
	}
	if err := f.SetCellStyle(hoja, "A4", "D4", e.encabezado); err != nil {
		return err
	}
	if err := f.SetRowHeight(hoja, primera, 28); err != nil {
		return err
	}
	for i, ancho := range []float64{30, 14, 14, 26} {
		desde, _ := excelize.ColumnNumberToName(i + 1)
		if err := f.SetColWidth(hoja, desde, desde, ancho); err != nil {
			return err
		}
	}
	// Quedan fijos los datos del profesor y el encabezado al desplazarse.
	return f.SetPanes(hoja, &excelize.Panes{Freeze: true, YSplit: primera, TopLeftCell: "A5", ActivePane: "bottomLeft"})
}
