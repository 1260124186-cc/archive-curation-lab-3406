package domain

import (
	"strings"
	"time"
)

func NewRecord(id, title, source, summary string, tags []string, now time.Time) (Record, error) {
	record := Record{ID: strings.TrimSpace(id), Title: strings.TrimSpace(title), Source: strings.TrimSpace(source), Summary: strings.TrimSpace(summary), Tags: NormalizeTags(tags), Status: Draft, SubmittedAt: now, RevisedAt: now}
	if err := ValidateRecord(record); err != nil {
		return Record{}, err
	}
	return record, nil
}

func ValidateRecord(record Record) error {
	if len(record.ID) < 3 || len(record.Title) < 3 || len(record.Source) < 3 || len(record.Summary) < 12 {
		return ErrInvalidRecord
	}
	return nil
}

func NormalizeTags(tags []string) []string {
	result := make([]string, 0, len(tags))
	seen := map[string]bool{}
	for _, tag := range tags {
		value := NormalizeText(tag)
		if value == "" {
			continue
		}
		// Tags are case- and whitespace-insensitive identifiers: collapse
		// variants such as "River", "RIVER" and " River " into one canonical
		// topic at intake time so catalog lookups, suggestions and published
		// groupings stay stable.
		key := strings.ToLower(value)
		if seen[key] {
			continue
		}
		seen[key] = true
		result = append(result, key)
	}
	return result
}
