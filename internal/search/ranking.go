package search

import (
	"sort"
	"strings"

	"example.com/archive-curation-lab/internal/domain"
)

type Hit struct {
	Record domain.Record
	Score  int
}

func Rank(records []domain.Record, query string) []Hit {
	query = strings.ToLower(strings.TrimSpace(query))
	hits := make([]Hit, 0, len(records))
	for _, record := range records {
		score := scoreRecord(record, query)
		if score > 0 {
			hits = append(hits, Hit{Record: record, Score: score})
		}
	}
	sort.SliceStable(hits, func(left, right int) bool {
		if hits[left].Score == hits[right].Score {
			return hits[left].Record.ID < hits[right].Record.ID
		}
		return hits[left].Score > hits[right].Score
	})
	return hits
}

func scoreRecord(record domain.Record, query string) int {
	if query == "" {
		return 0
	}
	score := 0
	title := strings.ToLower(record.Title)
	summary := strings.ToLower(record.Summary)
	if strings.Contains(title, query) {
		score += 5
	}
	if strings.Contains(summary, query) {
		score += 2
	}
	for _, tag := range record.Tags {
		if strings.Contains(strings.ToLower(tag), query) {
			score += 3
		}
	}
	return score
}
