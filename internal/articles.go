package internal

import "strings"

var uWords = map[string]bool{ // λέξεις με u που παίρνουν "a" (ακούγονται "γιου")
	"user":       true,
	"university": true,
	"unit":       true,
	"union":      true,
	"uniform":    true,
	"useful":     true,
}

var hWords = map[string]bool{ // λέξεις με h που παίρνουν "an" (το h δεν ακούγεται)
	"hour":   true,
	"honest": true,
	"honor":  true,
	"heir":   true,
}

func FixArticles(text string) string {
	words := strings.Fields(text) // words Είναι μια μεταβλητή που κρατά το αποτέλεσμα της κλήσης strings.Fields(text), δηλαδή τη λίστα με τις λέξεις.

	for i := 0; i < len(words)-1; i++ {
		if words[i] == "a" || words[i] == "A" {
			clean := strings.ToLower(strings.Trim(words[i+1], ".,!'?:;")) // η ToLower αλλάζει το γράμμα της επόμενης λέξης words[i+1]
			//Το Trim κόβει τα σημεία στίξης από την αρχή και το τέλος της λέξης: το hour, γίνεται hour. Στη μέση της λέξης δεν αγγίζει τίποτα, γι' αυτό το don't μένει ίδιο.
			if clean == "" { //αν δεν έμεινε τίποτα, πήγαινε στην επόμενη λέξη
				continue
			}

			first := clean[:1] //παίρνει το πρώτο γράμμα του clean

			useAn := false
			if strings.Contains("aeio", first) {
				useAn = true
			} else if first == "u" {
				useAn = !uWords[clean]
			} else if first == "h" {
				useAn = hWords[clean] //αν η λέξη είναι στο λεξικό, βγαίνει true και βάζεις an.
			}

			if useAn { // αν ειναι false δεν γινεται κατι απο τα παρακάτω
				if words[i] == "a" {
					words[i] = "an"
				} else {
					words[i] = "An"
				}
			}
		}
	}

	return strings.Join(words, " ") //ενώνει με ένα κενό " "
}
