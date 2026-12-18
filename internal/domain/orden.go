package domain

import (
	"slices"

	"golang.org/x/text/collate"
	"golang.org/x/text/language"
)

// ComparadorDeTexto devuelve una comparación de textos con el orden del
// español, para ordenar por varias claves de una sola pasada:
//
//	comparar := domain.ComparadorDeTexto()
//	slices.SortStableFunc(lista, func(a, b Fila) int {
//		return cmp.Or(comparar(a.Apellidos, b.Apellidos), comparar(a.Nombres, b.Nombres))
//	})
//
// Cada ordenación crea el suyo: el cotejo guarda estado entre comparaciones y
// no admite que varias goroutines lo usen a la vez.
func ComparadorDeTexto() func(a, b string) int {
	return collate.New(language.Spanish).CompareString
}

// Ordenar devuelve una copia de la lista ordenada por el texto que devuelve
// clave, con las reglas del español. Se ordena en Go y no en la base para que
// el resultado sea el mismo en cualquier dialecto y con cualquier collation del
// servidor. Con una lista vacía devuelve una lista vacía, no nula: así se
// puede mandar tal cual a la interfaz.
func Ordenar[T any](items []T, clave func(T) string) []T {
	ordenada := make([]T, len(items))
	copy(ordenada, items)
	comparar := ComparadorDeTexto()
	slices.SortStableFunc(ordenada, func(a, b T) int { return comparar(clave(a), clave(b)) })
	return ordenada
}
