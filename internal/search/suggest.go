package search

import (
	"sort"
	"strings"

	"example.com/archive-curation-lab/internal/domain"
)

func Suggestions(records []domain.Record, prefix string, limit int) []string {
	prefix = strings.ToLower(strings.TrimSpace(prefix))
	seen := map[string]bool{}
	result := make([]string, 0)
	for _, record := range records {
		for _, tag := range record.Tags {
			if strings.HasPrefix(strings.ToLower(tag), prefix) && !seen[tag] {
				seen[tag] = true
				result = append(result, tag)
			}
		}
	}
	sort.Strings(result)
	if limit > 0 && len(result) > limit {
		result = result[:limit]
	}
	return result
}
func PrefixMatches(values []string, prefix string) []string {
	result := make([]string, 0)
	for _, value := range values {
		if strings.HasPrefix(strings.ToLower(value), strings.ToLower(prefix)) {
			result = append(result, value)
		}
	}
	return result
}
