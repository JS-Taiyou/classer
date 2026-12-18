// Package storetest ayuda a los tests de integración que comparten una misma
// base de datos de pruebas, aunque vivan en paquetes distintos.
package storetest

import (
	"context"
	"database/sql"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/JS-Taiyou/classer/internal/config"

	// El driver en modo database/sql: la cerradura se toma con una conexión
	// propia, aparte del pool de la aplicación.
	_ "github.com/jackc/pgx/v5/stdlib"
)

// claveDeCerradura identifica la cerradura de advisory lock de PostgreSQL. Es
// un número cualquiera, mientras todos los tests usen el mismo.
const claveDeCerradura = 0x43535452 // "CSTR", de Classer store

// DSNDePruebas es la cadena de conexión a la base de pruebas: la de
// CLASSER_TEST_DSN o, si no está definida, database.dsnPruebas de la
// configuración local. Si no hay ninguna, omite el test.
func DSNDePruebas(t testing.TB) string {
	t.Helper()
	dsn := os.Getenv("CLASSER_TEST_DSN")
	if dsn == "" {
		if cfg, err := config.Cargar(); err == nil {
			dsn = cfg.Database.DSNPruebas
		}
	}
	if dsn == "" {
		t.Skip("no hay base de datos de pruebas: define CLASSER_TEST_DSN o database.dsnPruebas en la configuración local")
	}
	return dsn
}

// EsBaseDePruebas indica si la cadena de conexión apunta a una base cuyo
// nombre termina en "test". Los tests de integración borran todo lo que tocan,
// así que solo deben correr contra una base que lo declare.
func EsBaseDePruebas(dsn string) bool {
	return strings.HasSuffix(nombreDeLaBase(dsn), "test")
}

// nombreDeLaBase extrae el nombre de la base de una cadena de conexión: sea
// una URL (postgres://usuario:clave@servidor/basedatos) o pares clave=valor.
func nombreDeLaBase(dsn string) string {
	if u, err := url.Parse(dsn); err == nil && u.Path != "" {
		return strings.TrimPrefix(u.Path, "/")
	}
	for parte := range strings.FieldsSeq(dsn) {
		if valor, ok := strings.CutPrefix(parte, "dbname="); ok {
			return valor
		}
	}
	return ""
}

// Reservar evita que dos binarios de test usen la base de pruebas a la vez.
// `go test` corre los paquetes en paralelo, y los tests de integración de
// Classer borran y recargan la base: sin coordinarse, uno le quita el esquema
// al otro. Se toma una cerradura de PostgreSQL y se retiene hasta que termina
// el test; el que llegue mientras tanto espera.
//
// Requiere que el DSN sea de PostgreSQL. Si la base no responde, el test
// termina aquí con un error claro.
func Reservar(t testing.TB, dsn string) {
	t.Helper()
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatalf("abrir conexión para reservar la base de pruebas: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	conn, err := db.Conn(context.Background())
	if err != nil {
		t.Fatalf("tomar conexión para reservar la base de pruebas: %v", err)
	}
	if _, err := conn.ExecContext(context.Background(), "SELECT pg_advisory_lock($1)", claveDeCerradura); err != nil {
		_ = conn.Close()
		t.Fatalf("reservar la base de pruebas: %v", err)
	}
	// La cerradura es por sesión: se libera en la misma conexión, al terminar.
	// Los limpiadores corren en orden inverso, así que esta va primero.
	t.Cleanup(func() {
		_, _ = conn.ExecContext(context.Background(), "SELECT pg_advisory_unlock($1)", claveDeCerradura)
		_ = conn.Close()
	})
}
