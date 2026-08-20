package domain

import "strings"

func NormalizeText(value string) string {
	return strings.Join(strings.Fields(strings.TrimSpace(value)), " ")
}

func NormalizeList(values []string) []string {
	result := make([]string, 0, len(values))
	seen := map[string]bool{}
	for _, value := range values {
		normalized := NormalizeText(value)
		if normalized != "" && !seen[normalized] {
			seen[normalized] = true
			result = append(result, normalized)
		}
	}
	return result
}

func ContainsFold(values []string, wanted string) bool {
	wanted = strings.ToLower(NormalizeText(wanted))
	for _, value := range values {
		if strings.ToLower(NormalizeText(value)) == wanted {
			return true
		}
	}
	return false
}

func MergeLists(left, right []string) []string {
	return NormalizeList(append(append([]string{}, left...), right...))
}
