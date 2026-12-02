package internal

import (
	"strings"
	"unicode"
)

func FixPunctuation(text string) string {
	runes := []rune(text)
	result := []rune{}

	for i := 0; i < len(runes); i++ {
		r := runes[i] //παίρνουμε τον χαρακτήρα που βρίσκεται στη θέση i του slice runes και τον αποθηκεύουμε στη μεταβλητή r.

		if isPunctuation(r) {
			for len(result) > 0 && unicode.IsSpace(result[len(result)-1]) {
				result = result[:len(result)-1] //δημιουργεί ένα νέο slice χωρίς τον τελευταίο χαρακτήρα.
			}

			result = append(result, r)

			for i+1 < len(runes) && unicode.IsSpace(runes[i+1]) {
				i++
			}

			if i+1 < len(runes) && !isPunctuation(runes[i+1]) {
				result = append(result, ' ')
			}
		} else {
			result = append(result, r)
		}
	}

	return strings.TrimSpace(string(result))
}

func isPunctuation(r rune) bool {
	return strings.ContainsRune(".,!?:;", r)
}
