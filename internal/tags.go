package internal

import (
	"strconv"
	"strings"
)

// αν θέλω αλλαγές μονο η ApplyTag θα αλλάξει πχ hello (rev)
func ProcessTags(text string) string { //η ApplyTag δεν ξέρει ποια λέξη θα αλλάξει ούτε πόσες, γι' αυτό τη χρησιμοποιεί η ProcessTags.
	words := strings.Fields(text)
	result := []string{}

	for i := 0; i < len(words); i++ {
		w := words[i]

		// tag με αριθμό, π.χ. (up, 2): το Fields το έσπασε σε "(up," και "2)"
		isNTag := strings.HasPrefix(w, "(up,") || strings.HasPrefix(w, "(low,") || strings.HasPrefix(w, "(cap,")
		if isNTag && i+1 < len(words) && strings.HasSuffix(words[i+1], ")") {
			numText := strings.TrimSuffix(words[i+1], ")")
			n, err := strconv.Atoi(numText)
			if err == nil {
				tag := strings.TrimSuffix(w, ",") + ")"

				// από ποιο κουτάκι ξεκινάω να αλλάζω
				start := len(result) - n
				if start < 0 {
					start = 0
				}

				// πάω προς τα δεξιά μέχρι το τέλος και αλλάζω κάθε λέξη
				for k := start; k < len(result); k++ {
					result[k] = ApplyTag(result[k], tag)
				}

				i++ // προσπερνάω τη λέξη με τον αριθμό (το "2)")
				continue
			}
		}

		if w == "(up)" || w == "(low)" || w == "(cap)" || w == "(hex)" || w == "(bin)" {
			if len(result) == 0 { // εάν είναι άδειο, προσπέρασέ το
				continue
			}
			last := len(result) - 1
			result[last] = ApplyTag(result[last], w)
		} else {
			result = append(result, w)
		}
	}

	processedText := strings.Join(result, " ")
	processedText = FixArticles(processedText)
	return FixQuotes(FixPunctuation(processedText))
}

func ProcessLines(text string) string {
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		lines[i] = ProcessTags(line)
	}
	return strings.Join(lines, "\n")
}

func ApplyTag(word string, tag string) string {
	if tag == "(up)" {
		return strings.ToUpper(word)
	}
	if tag == "(low)" {
		return strings.ToLower(word)
	}
	if tag == "(cap)" {
		return capitalize(word)
	}

	if tag == "(hex)" {
		n, err := strconv.ParseInt(word, 16, 64) //hex (16ψήφιος) int64 Παίρνει ένα κείμενο ("1E") και το κάνει αριθμό, διαβάζοντάς το σε μια συγκεκριμένη βάση.
		if err != nil {
			return word
		}
		return strconv.FormatInt(n, 10) //παίρνει τον αριθμό n και τον γράφει ως κείμενο, στη βάση 10 (το κανονικό δεκαδικό που ξέρουμε). Χρειάζεται γιατί η ApplyTag πρέπει να επιστρέψει string, όχι αριθμό
	}
	if tag == "(bin)" {
		n, err := strconv.ParseInt(word, 2, 64)
		if err != nil {
			return word
		}
		return strconv.FormatInt(n, 10)
	}
	return word
}

func capitalize(word string) string {
	r := []rune(word)

	if len(r) == 0 {
		return "" // τι επιστρέφεις για κενή λέξη;
	}

	first := strings.ToUpper(string(r[:1])) // [0]
	rest := strings.ToLower(string(r[1:]))
	return first + rest
}
