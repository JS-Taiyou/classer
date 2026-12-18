package domain

import (
	"sort"

	"golang.org/x/text/collate"
	"golang.org/x/text/language"
)

// Ordenar devuelve una copia de la lista ordenada por el texto que devuelve
// nombre, con las reglas del español. Se ordena en Go y no en la base para que
// el resultado sea el mismo en cualquier dialecto y con cualquier collation del
// servidor. Con una lista vacía devuelve una lista vacía, no nula: así se
// puede mandar tal cual a la interfaz.
func Ordenar[T any](items []T, nombre func(T) string) []T {
	ordenada := make([]T, len(items))
	copy(ordenada, items)
	c := collate.New(language.Spanish)
	sort.SliceStable(ordenada, func(i, j int) bool {
		return c.CompareString(nombre(ordenada[i]), nombre(ordenada[j])) < 0
	})
	return ordenada
}
