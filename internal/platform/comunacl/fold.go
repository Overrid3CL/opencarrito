package comunacl

import (
	"strings"
	"unicode"
)

// foldRunes lleva a su forma base las letras con tilde o diéresis y la ñ, y
// unifica los apóstrofos tipográficos. Es una tabla propia: no hace falta una
// dependencia para el español.
var foldRunes = map[rune]rune{
	'á': 'a', 'à': 'a', 'ä': 'a', 'â': 'a',
	'é': 'e', 'è': 'e', 'ë': 'e', 'ê': 'e',
	'í': 'i', 'ì': 'i', 'ï': 'i', 'î': 'i',
	'ó': 'o', 'ò': 'o', 'ö': 'o', 'ô': 'o',
	'ú': 'u', 'ù': 'u', 'ü': 'u', 'û': 'u',
	'ñ': 'n',
	'’': '\'', '‘': '\'', '´': '\'', '`': '\'', 'ʼ': '\'',
}

// Fold normaliza un texto para compararlo: minúsculas, sin tildes ni
// diéresis, la ñ como n, apóstrofos tipográficos como ', espacios repetidos
// como uno y sin espacios en los extremos.
func Fold(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		r = unicode.ToLower(r)
		if base, ok := foldRunes[r]; ok {
			r = base
		}
		if unicode.IsSpace(r) {
			r = ' '
		}
		b.WriteRune(r)
	}
	return strings.Join(strings.Fields(b.String()), " ")
}
