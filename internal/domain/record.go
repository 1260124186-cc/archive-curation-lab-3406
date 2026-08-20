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
	for _, tag := range tags {
		value := strings.TrimSpace(tag)
		if value != "" {
			result = append(result, value)
		}
	}
	return result
}
