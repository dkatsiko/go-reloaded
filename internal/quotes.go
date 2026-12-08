package internal

import "unicode" // χρειάζομαι το unicode.IsSpace: "αυτός ο χαρακτήρας είναι κενό;"

func FixQuotes(text string) string {

	runes := []rune(text) // Έτσι μπορώ να κοιτάζω έναν-έναν τους χαρακτήρες.
	result := []rune{}    // Εδώ θα χτίσω το νέο κείμενο. Ξεκινά άδειο.
	inQuote := false      // Η "πόρτα": false = είμαι ΕΞΩ από εισαγωγικά, true = είμαι ΜΕΣΑ.
	// Το inQuote είναι μια πόρτα (true/false) που θυμάται αν έχει ανοίξει εισαγωγικό. Το ίδιο σύμβολο ' ανοίγει όταν η πόρτα είναι κλειστή και κλείνει όταν είναι ανοιχτή. Ένα ' με γράμμα πριν και μετά είναι απόστροφος και δεν αλλάζει την πόρτα
	for i := 0; i < len(runes); i++ {
		r := runes[i] // r = ο χαρακτήρας που κοιτάω αυτή τη στιγμή

		if r == '\'' {
			// Απόστροφος (π.χ. don't): γράμμα πριν ΚΑΙ γράμμα μετά.
			// Δεν είναι εισαγωγικό, οπότε το αντιγράφω και δεν αλλάζω την πόρτα.**
			if i+1 < len(runes) && i > 0 && unicode.IsLetter(runes[i-1]) && unicode.IsLetter(runes[i+1]) {
				result = append(result, r)
				continue
			}

			if !inQuote {
				// Η πόρτα ήταν κλειστή, άρα αυτό το ' ΑΝΟΙΓΕΙ ένα εισαγωγικό.

				result = append(result, r) // κρατάω το ' στο νέο κείμενο

				for i+1 < len(runes) && unicode.IsSpace(runes[i+1]) { // Προσπερνώ τα κενά που ακολουθούν.
					i++
				}

				inQuote = true // η πόρτα ΑΝΟΙΞΕ, τώρα είμαι ΜΕΣΑ
			} else {
				// Η πόρτα ήταν ανοιχτή, άρα αυτό το ' ΚΛΕΙΝΕΙ το εισαγωγικό.

				for len(result) > 0 && unicode.IsSpace(result[len(result)-1]) { // Σβήνω τα κενά που έχω ήδη αντιγράψει πριν από αυτό.
					result = result[:len(result)-1]
				}

				result = append(result, r) // τώρα κρατάω το ' (κολλημένο στη λέξη πριν)

				inQuote = false // η πόρτα ΕΚΛΕΙΣΕ, τώρα είμαι ΕΞΩ
			}
		} else {
			// Δεν είναι εισαγωγικό: το αντιγράφω όπως είναι.
			result = append(result, r)
		}
	}

	return string(result)
}
