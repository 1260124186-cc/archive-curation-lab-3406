package search

import (
	"regexp"
	"strings"
)

var tokenPattern = regexp.MustCompile(`[[:alnum:]一-龥]+`)

func Tokens(text string) []string {
	raw := tokenPattern.FindAllString(strings.ToLower(text), -1)
	result := make([]string, 0, len(raw))
	for _, token := range raw {
		if len(token) > 1 {
			result = append(result, token)
		}
	}
	return result
}

func TokenSet(text string) map[string]bool {
	result := make(map[string]bool)
	for _, token := range Tokens(text) {
		result[token] = true
	}
	return result
}

func Overlap(left, right string) int {
	a, b := TokenSet(left), TokenSet(right)
	count := 0
	for token := range a {
		if b[token] {
			count++
		}
	}
	return count
}
