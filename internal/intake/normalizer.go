package intake

import "strings"

func NormalizeTitle(value string) string {
	words := strings.Fields(value)
	for index, word := range words {
		words[index] = strings.Trim(word, "，。；:：")
	}
	return strings.Join(words, " ")
}

func NormalizeSummary(value string) string {
	return strings.Join(strings.Fields(strings.TrimSpace(value)), " ")
}
