package config

import (
	"fmt"
	"net/url"
	"strings"
)

// DSNDeAplicacion es la cadena de conexión que debe usar un comando de línea de
// comandos: la que recibe y, si viene vacía, la que tiene configurada Classer.
func DSNDeAplicacion(dsn string) (string, error) {
	if strings.TrimSpace(dsn) != "" {
		return dsn, nil
	}
	cfg, err := Cargar()
	if err != nil {
		return "", fmt.Errorf("no se pudo leer la configuración: %w", err)
	}
	return cfg.DSNDeBaseDeDatos(), nil
}

// DescripcionDeBase nombra una base de datos sin revelar la contraseña: el
// nombre de la base, el servidor y el usuario. Sirve para que un comando diga
// contra cuál va a trabajar. Acepta la cadena como URL o como pares
// clave=valor.
func DescripcionDeBase(dsn string) string {
	campos := map[string]string{}
	if u, err := url.Parse(dsn); err == nil && u.Scheme != "" {
		campos["dbname"] = strings.TrimPrefix(u.Path, "/")
		campos["host"] = u.Host
		if usuario := u.User.Username(); usuario != "" {
			campos["user"] = usuario
		}
	} else {
		for parte := range strings.FieldsSeq(dsn) {
			if clave, valor, ok := strings.Cut(parte, "="); ok {
				campos[strings.ToLower(clave)] = strings.Trim(valor, `"'`)
			}
		}
	}

	piezas := make([]string, 0, 3)
	if campos["dbname"] != "" {
		piezas = append(piezas, "la base "+campos["dbname"])
	}
	if campos["host"] != "" {
		piezas = append(piezas, "en "+campos["host"])
	}
	if campos["user"] != "" {
		piezas = append(piezas, "con el usuario "+campos["user"])
	}
	if len(piezas) == 0 {
		return "la base configurada"
	}
	return strings.Join(piezas, " ")
}
