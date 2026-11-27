package internal

import "strings"

// ProcessTags διαβάζει το κείμενο λέξη-λέξη. Όταν βρει tag,
// αλλάζει την προηγούμενη λέξη και το tag δεν μπαίνει στο αποτέλεσμα.
func ProcessTags(text string) string {
    words := strings.Fields(text)
    result := []string{}

    for _, w := range words {
        if w == "(up)" || w == "(low)" || w == "(cap)" {
            last := len(result) - 1
            result[last] = ApplyTag(result[last], w)
        } else {
            result = append(result, w)
        }
    }

   processedText := strings.Join(result, " ")
	return FixPunctuation(processedText)
}

// ApplyTag αλλάζει μία λέξη ανάλογα με το tag.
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
    return word
}
