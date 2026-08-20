package catalog

import (
	"sort"
	"strings"

	"example.com/archive-curation-lab/internal/domain"
)

type Filter struct {
	Status domain.RecordStatus
	Tag    string
	Source string
	Query  string
}

func Matches(record domain.Record, filter Filter) bool {
	if filter.Status != "" && record.Status != filter.Status {
		return false
	}
	if filter.Tag != "" && !hasTag(record.Tags, filter.Tag) {
		return false
	}
	if filter.Source != "" && !strings.EqualFold(record.Source, filter.Source) {
		return false
	}
	if filter.Query != "" && !strings.Contains(strings.ToLower(record.Title+" "+record.Summary), strings.ToLower(filter.Query)) {
		return false
	}
	return true
}

func hasTag(tags []string, wanted string) bool {
	for _, tag := range tags {
		if strings.EqualFold(tag, wanted) {
			return true
		}
	}
	return false
}

func FilterRecords(records []domain.Record, filter Filter) []domain.Record {
	result := make([]domain.Record, 0, len(records))
	for _, record := range records {
		if Matches(record, filter) {
			result = append(result, record)
		}
	}
	sort.Slice(result, func(left, right int) bool { return result[left].SubmittedAt.Before(result[right].SubmittedAt) })
	return result
}
