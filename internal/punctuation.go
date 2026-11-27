package internal

func FixPunctuation(text string) string {
    runes := []rune(text)
    result := []rune{}

    for _, r := range runes {
        if r == '!' {
            if len(result) > 0 && result[len(result)-1] == ___ {
                result = result[:___]
            }
        }
        result = append(result, r)
    }

    return string(result)
}
