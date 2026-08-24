package resolver

import (
	"strings"
	"unicode"
)

func Normalize(input string) string {
	var b strings.Builder
	lastSpace := true

	for _, r := range strings.ToLower(strings.TrimSpace(input)) {
		if unicode.IsSpace(r) {
			if !lastSpace {
				b.WriteByte(' ')
				lastSpace = true
			}
			continue
		}

		for _, mapped := range removeAccent(r) {
			b.WriteRune(mapped)
		}
		lastSpace = false
	}

	return strings.TrimSpace(b.String())
}

func removeAccent(r rune) string {
	switch r {
	case 'á', 'à', 'ã', 'â', 'ä':
		return "a"
	case 'é', 'è', 'ê', 'ë':
		return "e"
	case 'í', 'ì', 'î', 'ï':
		return "i"
	case 'ó', 'ò', 'õ', 'ô', 'ö':
		return "o"
	case 'ú', 'ù', 'û', 'ü':
		return "u"
	case 'ç':
		return "c"
	default:
		return string(r)
	}
}
