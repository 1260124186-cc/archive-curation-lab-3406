package metrics

import "example.com/archive-curation-lab/internal/domain"

type Quality struct {
	WithTags    int
	WithSummary int
	Total       int
}

func Assess(records []domain.Record) Quality {
	result := Quality{Total: len(records)}
	for _, record := range records {
		if len(record.Tags) > 0 {
			result.WithTags++
		}
		if len(record.Summary) >= 12 {
			result.WithSummary++
		}
	}
	return result
}

func (quality Quality) Complete() bool {
	return quality.Total > 0 && quality.WithTags == quality.Total && quality.WithSummary == quality.Total
}
