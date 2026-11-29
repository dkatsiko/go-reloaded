package internal

import "strings"

func FixArticles(text string) string {
	words := strings.Fields(text)

	for i := 0; i < len(words)-1; i++ {
		if words[i] == "a" || words[i] == "A" {
			first := strings.ToLower(words[i+1][:1])
			if strings.Contains("aeiouh", first) {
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
