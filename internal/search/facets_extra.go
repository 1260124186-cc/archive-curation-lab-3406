package search

import (
	"sort"
	"strings"

	"example.com/archive-curation-lab/internal/domain"
)

type Facet struct {
	Value string
	Count int
}

func Facets(records []domain.Record) []Facet {
	counts := TagCounts(records)
	result := make([]Facet, 0, len(counts))
	for value, count := range counts {
		result = append(result, Facet{Value: value, Count: count})
	}
	sort.Slice(result, func(left, right int) bool {
		if result[left].Count == result[right].Count {
			return result[left].Value < result[right].Value
		}
		return result[left].Count > result[right].Count
	})
	return result
}
func FilterFacet(records []domain.Record, value string) []domain.Record {
	result := make([]domain.Record, 0)
	for _, record := range records {
		for _, tag := range record.Tags {
			if strings.EqualFold(tag, value) {
				result = append(result, record)
				break
			}
		}
	}
	return result
}
