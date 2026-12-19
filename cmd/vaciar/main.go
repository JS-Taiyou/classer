// vaciar deja sin datos la base de datos que use la aplicación: la de
// CLASSER_DB_DSN o, si no, la de la configuración local. El esquema queda
// intacto, así que sirve para quitar los datos de demostración y empezar a
// capturar los reales. Pide confirmar a menos que se le pase -si.
//
//	go run ./cmd/vaciar          # pregunta antes de borrar
//	go run ./cmd/vaciar -si      # borra sin preguntar
//	go run ./cmd/vaciar -dsn "…" # usa otra base
package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/JS-Taiyou/classer/internal/config"
	"github.com/JS-Taiyou/classer/internal/store"
)

// confirmacion es lo que hay que escribir para que el comando borre. Se pide
// una palabra a propósito: no vale un «sí» dado sin leer.
const confirmacion = "borrar"

// nombres es como se presenta al usuario cada tabla de datos, en el orden en
// que se listan. Una tabla que no esté aquí se muestra con su nombre propio.
var nombres = [...]struct{ tabla, singular, plural string }{
	{"sedes", "sede", "sedes"},
	{"aulas", "aula", "aulas"},
	{"profesores", "profesor", "profesores"},
	{"materias", "materia", "materias"},
	{"ciclos", "ciclo", "ciclos"},
	{"grupos", "grupo", "grupos"},
	{"bloques_horario", "bloque de horario", "bloques de horario"},
}

func main() {
	si := flag.Bool("si", false, "no pregunta: borra directamente")
	dsn := flag.String("dsn", "", "cadena de conexión (por defecto, la configurada en Classer)")
	flag.Parse()
	os.Exit(ejecutar(*dsn, *si, os.Stdin, os.Stdout, os.Stderr))
}

// ejecutar vacía la base y devuelve el código de salida.
func ejecutar(dsn string, si bool, entrada io.Reader, salida, errores io.Writer) int {
	dsn, err := config.DSNDeAplicacion(dsn)
	if err != nil {
		fmt.Fprintln(errores, err)
		return 1
	}
	if strings.TrimSpace(dsn) == "" {
		fmt.Fprintln(errores, "no hay base de datos configurada: abre Classer y configura la conexión, o usa -dsn.")
		return 1
	}

	st, err := store.Abrir(dsn)
	if err != nil {
		fmt.Fprintln(errores, err)
		return 1
	}
	defer st.Cerrar()
	if err := st.Migrar(); err != nil {
		fmt.Fprintln(errores, "no se pudo preparar el esquema de la base de datos:", err)
		return 1
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	conteo, err := st.Conteo(ctx)
	if err != nil {
		fmt.Fprintln(errores, "no se pudo revisar la base de datos:", err)
		return 1
	}
	donde := config.DescripcionDeBase(dsn)
	if total(conteo) == 0 {
		fmt.Fprintf(salida, "Nada que borrar: %s ya está vacía.\n", donde)
		return 0
	}

	fmt.Fprintf(salida, "Se borrará TODO de %s:\n  %s.\n", donde, resumen(conteo))
	fmt.Fprintln(salida, "Los ajustes globales se conservan. Esto no se puede deshacer.")
	if !si && !confirmar(entrada, salida) {
		fmt.Fprintln(salida, "No se borró nada.")
		return 1
	}

	borrado, err := st.Vaciar(ctx)
	if err != nil {
		fmt.Fprintln(errores, "no se pudieron borrar los datos:", err)
		return 1
	}
	fmt.Fprintf(salida, "Base vacía: se borraron %s.\n", resumen(borrado))
	fmt.Fprintln(salida, "Abre Classer para capturar los datos reales. Si ya estaba abierto, vuelve a entrar a la vista para verla vacía.")
	return 0
}

// confirmar pide la palabra de confirmación y dice si se escribió. Solo vale
// esa palabra, en mayúsculas o minúsculas; un fin de archivo tampoco cuenta.
func confirmar(entrada io.Reader, salida io.Writer) bool {
	fmt.Fprintf(salida, "Escribe «%s» para confirmar: ", confirmacion)
	linea, err := bufio.NewReader(entrada).ReadString('\n')
	if err != nil && linea == "" {
		return false
	}
	return strings.EqualFold(strings.TrimSpace(linea), confirmacion)
}

// total suma las filas de todas las tablas.
func total(conteo map[string]int64) int64 {
	var filas int64
	for _, n := range conteo {
		filas += n
	}
	return filas
}

// resumen dice en una línea cuántas filas hay en cada tabla: «3 sedes, 6 aulas
// y 20 grupos». Las tablas sin filas no se mencionan.
func resumen(conteo map[string]int64) string {
	piezas := make([]string, 0, len(conteo))
	conocidas := make(map[string]bool, len(nombres))
	for _, n := range nombres {
		conocidas[n.tabla] = true
		if filas := conteo[n.tabla]; filas > 0 {
			piezas = append(piezas, contar(filas, n.singular, n.plural))
		}
	}
	// Por si el esquema crece y alguna tabla nueva no tiene nombre propio.
	var resto []string
	for tabla, filas := range conteo {
		if !conocidas[tabla] && filas > 0 {
			resto = append(resto, tabla)
		}
	}
	slices.Sort(resto)
	for _, tabla := range resto {
		piezas = append(piezas, contar(conteo[tabla], tabla, tabla))
	}

	ultima := len(piezas) - 1
	switch ultima {
	case -1:
		return "nada"
	case 0:
		return piezas[0]
	}
	return strings.Join(piezas[:ultima], ", ") + " y " + piezas[ultima]
}

func contar(filas int64, singular, plural string) string {
	if filas == 1 {
		return "1 " + singular
	}
	return fmt.Sprintf("%d %s", filas, plural)
}
