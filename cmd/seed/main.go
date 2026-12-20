// seed carga los datos de demostración de Classer en la base de datos que use
// la aplicación: la de CLASSER_DB_DSN o, si no, la de la configuración local.
//
//	go run ./cmd/seed              # carga los datos si la base está vacía
//	go run ./cmd/seed -reemplazar  # sustituye los datos actuales por los de demostración
//	go run ./cmd/seed -dsn "…"     # usa otra base
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/JS-Taiyou/classer/internal/config"
	"github.com/JS-Taiyou/classer/internal/domain"
	"github.com/JS-Taiyou/classer/internal/seed"
	"github.com/JS-Taiyou/classer/internal/store"
)

func main() {
	reemplazar := flag.Bool("reemplazar", false, "borra los datos actuales antes de cargar")
	dsn := flag.String("dsn", "", "cadena de conexión (por defecto, la configurada en Classer)")
	flag.Parse()
	os.Exit(ejecutar(*dsn, *reemplazar, os.Stdout, os.Stderr))
}

// ejecutar carga los datos y devuelve el código de salida.
func ejecutar(dsn string, reemplazar bool, salida, errores io.Writer) int {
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

	// Los ajustes globales deciden el máximo de horas y el margen entre sedes,
	// así que se comprueba el seed contra los valores reales.
	cfg, err := st.Configuracion(ctx)
	if err != nil {
		fmt.Fprintln(errores, "no se pudo leer la configuración:", err)
		return 1
	}
	hoy := domain.Hoy()
	datos := seed.Datos(hoy)
	avisos, err := seed.Verificar(&datos, hoy, cfg)
	if err != nil {
		fmt.Fprintln(errores, err)
		return 1
	}

	hay, err := st.HayDatos(ctx)
	if err != nil {
		fmt.Fprintln(errores, "no se pudo revisar la base de datos:", err)
		return 1
	}
	if hay && !reemplazar {
		fmt.Fprintln(errores, "la base ya tiene datos. Para sustituirlos por los de demostración usa -reemplazar.")
		return 1
	}
	if err := st.CargarDatos(ctx, &datos); err != nil {
		fmt.Fprintln(errores, "no se pudieron cargar los datos:", err)
		return 1
	}

	fmt.Fprintf(salida, "Datos de demostración cargados (%s):\n", hoy)
	fmt.Fprintf(salida, "  %d sedes, %d aulas, %d profesores, %d materias, %d ciclos, %d grupos y %d bloques de horario.\n",
		len(datos.Sedes), len(datos.Aulas), len(datos.Profesores), len(datos.Materias),
		len(datos.Ciclos), len(datos.Grupos), len(datos.Bloques))
	fmt.Fprintln(salida, "  Las fechas de los ciclos son relativas a hoy: siempre hay uno activo, uno por empezar y uno terminado.")
	if avisos > 0 {
		fmt.Fprintf(salida, "  Incluye %d casos de clases pegadas en sedes distintas, que provocan el aviso de traslado.\n", avisos)
	}
	// Cuántos profesores tienen disponibilidad capturada, que es lo que el
	// editor de grupos respeta.
	conDisponibilidad := map[string]bool{}
	for _, d := range datos.Disponibilidad {
		conDisponibilidad[d.ProfesorID] = true
	}
	if len(conDisponibilidad) > 0 {
		fmt.Fprintf(salida, "  %d profesores tienen disponibilidad capturada, por sede; los demás pueden en cualquier sede y a cualquier hora.\n", len(conDisponibilidad))
	}
	fmt.Fprintln(salida, "Abre Classer para verlos. Para repetir la carga otro día, con las fechas recalculadas: go run ./cmd/seed -reemplazar")
	return 0
}
