package search

import "example.com/archive-curation-lab/internal/domain"

func TagCounts(records []domain.Record) map[string]int {
	counts := make(map[string]int)
	for _, record := range records {
		for _, tag := range record.Tags {
			counts[tag]++
		}
	}
	return counts
}
