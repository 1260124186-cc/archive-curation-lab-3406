package search

import (
	"sort"
	"strings"

	"example.com/archive-curation-lab/internal/domain"
)

func Suggestions(records []domain.Record, prefix string, limit int) []string {
	prefix = strings.TrimSpace(prefix)
	needle := strings.ToLower(prefix)
	seen := map[string]bool{}
	result := make([]string, 0)
	for _, record := range records {
		for _, tag := range record.Tags {
			// Tags are stored canonically (lower-cased, trimmed), so matching
			// against the lower-cased prefix keeps suggestions stable across
			// case and whitespace variants of the same topic.
			if !strings.HasPrefix(strings.ToLower(tag), needle) {
				continue
			}
			if seen[tag] {
				continue
			}
			seen[tag] = true
			result = append(result, tag)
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
