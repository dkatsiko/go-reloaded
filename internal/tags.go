package internal

import (
	"strconv"
	"strings"
)

func ProcessTags(text string) string {
	words := strings.Fields(text)
	result := []string{}

	for _, w := range words {
		if w == "(up)" || w == "(low)" || w == "(cap)" || w == "(hex)" || w == "(bin)" {
			last := len(result) - 1
			result[last] = ApplyTag(result[last], w)
		} else {
			result = append(result, w)
		}
	}

	processedText := strings.Join(result, " ")
	processedText = FixArticles(processedText)
	return FixPunctuation(processedText)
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
		return strings.ToUpper(word[:1]) + strings.ToLower(word[1:])
	}
	if tag == "(hex)" {
		n, err := strconv.ParseInt(word, 16, 64)
		if err != nil {
			return word
		}
		return strconv.FormatInt(n, 10)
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
