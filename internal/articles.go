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
	words := strings.Fields(text)

	for i := 0; i < len(words)-1; i++ {
		if words[i] == "a" || words[i] == "A" {
			clean := strings.ToLower(strings.Trim(words[i+1], ".,!'?:;"))

			if clean == "" {
				continue
			}

			first := clean[:1]

			useAn := false
			if strings.Contains("aeio", first) {
				useAn = true
			} else if first == "u" {
				useAn = !uWords[clean]
			} else if first == "h" {
				useAn = hWords[clean]
			}

			if useAn {
				if words[i] == "a" {
					words[i] = "an"
				} else {
					words[i] = "An"
				}
			}
		}
	}

	return strings.Join(words, " ")
}
