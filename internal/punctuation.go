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
			for len(result) > 0 && unicode.IsSpace(result[len(result)-1]) { //σβήνει τα κενά που έχουν ήδη μπει πριν από τη στίξη (από το τέλος του result). Έτσι το there , γίνεται there,
				result = result[:len(result)-1] //δημιουργεί ένα νέο slice χωρίς τον τελευταίο χαρακτήρα.
			}

			result = append(result, r) //βάζει την στίξη

			for i+1 < len(runes) && unicode.IsSpace(runes[i+1]) { //προσπερνά τα κενά που υπάρχουν μετά τη στίξη στο αρχικό κείμενο. Μετά το τελευταίο if βάζει ακριβώς ένα κενό, αν χρειάζετα
				i++
			}

			if i+1 < len(runes) && !isPunctuation(runes[i+1]) { //υπάρχει επόμενος χαρακτήρας (δεν είμαστε στο τέλος) && ο επόμενος δεν είναι στίξη.
				result = append(result, ' ')
			}
		} else {
			result = append(result, r)
		}
	}

	return strings.TrimSpace(string(result)) //κόβει τα κενά και από την αρχή και από το τέλος συνάρτηση προσθέτει ή αφήνει κενά κοντά στη στίξη, και μπορεί να περισσέψει κάποιο στην άκρη. Το TrimSpace καθαρίζει το τελικό αποτέλεσμα.
}

func isPunctuation(r rune) bool {
	return strings.ContainsRune(".,!?:;", r)
}
